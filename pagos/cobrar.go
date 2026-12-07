package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

type PedidoCobro struct {
	Clave      string `json:"clave"`
	AlquilerID uint   `json:"alquiler_id"`
	Monto      int    `json:"monto"` // centavos
	Cupon      string `json:"cupon"`
	Tarjeta    string `json:"tarjeta"`
}

type CobroResuelto struct {
	Clave        string `json:"clave"`
	AlquilerID   uint   `json:"alquiler_id"`
	Estado       string `json:"estado"` // aprobado o rechazado
	MontoCobrado int    `json:"monto_cobrado"`
	Motivo       string `json:"motivo"`
}

// procesarCobro ejecuta el cobro una sola vez por clave. Si la clave ya existe en
// cobros, devuelve el resultado guardado sin volver a cobrar.
func procesarCobro(ctx context.Context, dbPagos *sql.DB, p PedidoCobro) (CobroResuelto, error) {
	var res CobroResuelto
	res.Clave = p.Clave
	res.AlquilerID = p.AlquilerID

	// 1. Revisamos si ya se procesó antes (idempotencia)
	err := dbPagos.QueryRowContext(ctx,
		"SELECT estado, monto_cobrado, motivo FROM cobros WHERE clave = $1",
		p.Clave,
	).Scan(&res.Estado, &res.MontoCobrado, &res.Motivo)
	if err == nil {
		return res, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return res, err
	}

	// 2. Calculamos descuento y validamos tarjeta simulada
	montoFinal := aplicarCupon(p.Monto, p.Cupon)
	estado, motivo := validarTarjeta(p.Tarjeta)
	if estado == "aprobado" {
		res.MontoCobrado = montoFinal
	}
	res.Estado = estado
	res.Motivo = motivo

	// 3. Insertamos con ON CONFLICT DO NOTHING por si dos réplicas llegan a la vez
	_, err = dbPagos.ExecContext(ctx, `
		INSERT INTO cobros (clave, alquiler_id, monto_cobrado, estado, motivo)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (clave) DO NOTHING
	`, res.Clave, res.AlquilerID, res.MontoCobrado, res.Estado, res.Motivo)
	if err != nil {
		return res, err
	}

	// Leemos el registro definitivo de la base para asegurar consistencia
	err = dbPagos.QueryRowContext(ctx,
		"SELECT estado, monto_cobrado, motivo FROM cobros WHERE clave = $1",
		p.Clave,
	).Scan(&res.Estado, &res.MontoCobrado, &res.Motivo)
	return res, err
}

func aplicarCupon(monto int, cupon string) int {
	switch strings.ToUpper(strings.TrimSpace(cupon)) {
	case "BIENVENIDA", "DESCUENTO10":
		return monto * 90 / 100
	case "PROMO20":
		return monto * 80 / 100
	default:
		return monto
	}
}

func validarTarjeta(tarjeta string) (string, string) {
	t := strings.ReplaceAll(strings.TrimSpace(tarjeta), " ", "")
	if len(t) < 4 {
		return "rechazado", "numero de tarjeta invalido"
	}
	if strings.HasSuffix(t, "0000") {
		return "rechazado", "tarjeta rechazada por el emisor"
	}
	if strings.HasSuffix(t, "9999") {
		return "rechazado", "fondos insuficientes"
	}
	return "aprobado", ""
}

// atenderMensaje lee un PedidoCobro, lo procesa y deja CobroResuelto en la cola
// dentro de la misma transacción de la cola.
func atenderMensaje(ctx context.Context, dbPagos *sql.DB, txCola *sql.Tx, cuerpo []byte) error {
	var pedido PedidoCobro
	if err := json.Unmarshal(cuerpo, &pedido); err != nil {
		return nil // mensaje mal formado: se descarta
	}

	resuelto, err := procesarCobro(ctx, dbPagos, pedido)
	if err != nil {
		return err
	}

	salida, err := json.Marshal(resuelto)
	if err != nil {
		return err
	}

	_, err = txCola.ExecContext(ctx,
		"INSERT INTO cola.mensajes (tema, cuerpo) VALUES ($1, $2)",
		"cobro_resuelto", string(salida),
	)
	return err
}
