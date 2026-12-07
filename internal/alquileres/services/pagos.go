package services

import (
	"crypto/rand"
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
)

const (
	TemaCobroPedido   = alquileres.TemaCobroPedido
	TemaCobroResuelto = alquileres.TemaCobroResuelto

	PagoPendiente = alquileres.PagoPendiente
	PagoAprobado  = alquileres.PagoAprobado
	PagoRechazado = alquileres.PagoRechazado
)

type PedidoCobro = alquileres.PedidoCobro
type CobroResuelto = alquileres.CobroResuelto

var (
	ErrNoEsSuyo    = errors.New("no_es_suyo")
	ErrPagoEnCurso = errors.New("pago_en_curso")
	ErrSinPagos    = errors.New("sin_pagos")
)

type RepositorioPagos interface {
	PedirCobro(s *alquileres.SolicitudPago, m alquileres.PedidoCobro) error
	UltimoPago(alquilerID uint) (*alquileres.SolicitudPago, error)
	ResolverSolicitud(clave, estado string, montoCobrado int, motivo string) (bool, error)
}

func (s *AlquilerServicio) CobrarCon(rp RepositorioPagos) {
	s.pagos = rp
}

// Pagar crea la solicitud pendiente y deja el mensaje en la cola en una transacción
func (s *AlquilerServicio) Pagar(alquilerID uint, usuarioID uint, esAdmin bool, tarjeta, cupon string) (*alquileres.SolicitudPago, error) {
	alq, err := s.repo.ObtenerPorID(int(alquilerID))
	if err != nil {
		return nil, errors.New("no_encontrado")
	}

	if !esAdmin && alq.UsuarioID != usuarioID {
		return nil, ErrNoEsSuyo
	}

	if !puedePasar(alq.Estado, EstadoPagado) {
		return nil, errors.New("transicion_invalida")
	}

	if ultimo, err := s.pagos.UltimoPago(alquilerID); err == nil {
		if ultimo.Estado == PagoPendiente || ultimo.Estado == PagoAprobado {
			return nil, ErrPagoEnCurso
		}
	}

	montoCentavos := int(math.Round(alq.Total * 100))
	if montoCentavos <= 0 {
		montoCentavos = 1000
	}

	clave := rand.Text()
	cuponLimpio := strings.ToUpper(strings.TrimSpace(cupon))

	sol := &alquileres.SolicitudPago{
		AlquilerID: alquilerID,
		Clave:      clave,
		Monto:      montoCentavos,
		Cupon:      cuponLimpio,
		Estado:     PagoPendiente,
	}

	msg := alquileres.PedidoCobro{
		Clave:      clave,
		AlquilerID: alquilerID,
		Monto:      montoCentavos,
		Cupon:      cuponLimpio,
		Tarjeta:    strings.TrimSpace(tarjeta),
	}

	if err := s.pagos.PedirCobro(sol, msg); err != nil {
		return nil, err
	}

	return sol, nil
}

func (s *AlquilerServicio) VerPago(alquilerID uint, usuarioID uint, esAdmin bool) (*alquileres.SolicitudPago, error) {
	alq, err := s.repo.ObtenerPorID(int(alquilerID))
	if err != nil {
		return nil, errors.New("no_encontrado")
	}
	if !esAdmin && alq.UsuarioID != usuarioID {
		return nil, ErrNoEsSuyo
	}
	sol, err := s.pagos.UltimoPago(alquilerID)
	if err != nil {
		return nil, ErrSinPagos
	}
	return sol, nil
}

// ResolverPago atiende el mensaje cobro_resuelto de forma idempotente
func (s *AlquilerServicio) ResolverPago(m alquileres.CobroResuelto) error {
	cambio, err := s.pagos.ResolverSolicitud(m.Clave, m.Estado, m.MontoCobrado, m.Motivo)
	if err != nil {
		return err
	}
	if !cambio {
		return nil
	}

	alq, err := s.repo.ObtenerPorID(int(m.AlquilerID))
	if err != nil {
		return nil
	}

	if m.Estado == PagoAprobado && puedePasar(alq.Estado, EstadoPagado) {
		alq.Estado = EstadoPagado
		if err := s.repo.Guardar(alq); err != nil {
			return err
		}
		if s.avisos != nil {
			s.avisos.Enviar(strconv.Itoa(int(alq.UsuarioID)), Aviso{
				Tipo:   "pago_aprobado",
				ID:     alq.ID,
				Estado: alq.Estado,
			})
		}
	} else if m.Estado == PagoRechazado && s.avisos != nil {
		s.avisos.Enviar(strconv.Itoa(int(alq.UsuarioID)), Aviso{
			Tipo:   "pago_rechazado",
			ID:     alq.ID,
			Estado: alq.Estado,
		})
	}

	return nil
}