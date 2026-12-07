package main

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestMismoPagoDosVecesSeCobraUnaVez(t *testing.T) {
	url := os.Getenv("TEST_PAGOS_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_PAGOS_DATABASE_URL no definida")
	}

	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := migrarPagos(db); err != nil {
		t.Fatal(err)
	}

	clave := "clave-prueba-idempotencia-1"
	_, _ = db.Exec("DELETE FROM cobros WHERE clave = $1", clave)

	pedido := PedidoCobro{
		Clave:      clave,
		AlquilerID: 1,
		Monto:      5000,
		Cupon:      "BIENVENIDA",
		Tarjeta:    "4111111111111111",
	}

	res1, err := procesarCobro(context.Background(), db, pedido)
	if err != nil {
		t.Fatalf("primer cobro falló: %v", err)
	}
	res2, err := procesarCobro(context.Background(), db, pedido)
	if err != nil {
		t.Fatalf("segundo cobro falló: %v", err)
	}

	if res1 != res2 {
		t.Fatalf("resultados distintos: %+v vs %+v", res1, res2)
	}

	var totalFilas int
	if err := db.QueryRow("SELECT count(*) FROM cobros WHERE clave = $1", clave).Scan(&totalFilas); err != nil {
		t.Fatal(err)
	}
	if totalFilas != 1 {
		t.Fatalf("se esperaba 1 fila en cobros y hay %d", totalFilas)
	}
}