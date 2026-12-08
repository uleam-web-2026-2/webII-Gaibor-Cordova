package services

import (
	"crypto/rand"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
)

const (
	TemaCobroPedido   = alquileres.TemaCobroPedido
	TemaCobroResuelto = alquileres.TemaCobroResuelto

	PagoPendiente    = alquileres.PagoPendiente
	PagoPorConfirmar = alquileres.PagoPorConfirmar
	PagoAprobado     = alquileres.PagoAprobado
	PagoRechazado    = alquileres.PagoRechazado
	PagoAnulado      = alquileres.PagoAnulado
	PagoVencido      = alquileres.PagoVencido

	MedioTarjeta  = alquileres.MedioTarjeta
	MedioEfectivo = alquileres.MedioEfectivo
	MedioDeUna = alquileres.MedioDeUna
)

type PedidoCobro = alquileres.PedidoCobro
type CobroResuelto = alquileres.CobroResuelto

var (
	ErrNoEsSuyo    = errors.New("no_es_suyo")
	ErrSinPermiso  = errors.New("sin_permiso")
	ErrPagoEnCurso = errors.New("pago_en_curso")
	ErrSinPagos    = errors.New("sin_pagos")
	ErrPagoAnulado = errors.New("pago_anulado")
	ErrPagoVencido = errors.New("pago_vencido")
	ErrYaPagado    = errors.New("ya_pagado")
	ErrComprobanteRequerido = errors.New("comprobante_requerido")
)

type RepositorioPagos interface {
	PedirCobro(s *alquileres.SolicitudPago, m alquileres.PedidoCobro) error
	UltimoPago(alquilerID uint) (*alquileres.SolicitudPago, error)
	ResolverSolicitud(clave, estado string, montoCobrado int, motivo string) (bool, error)
	RegistrarPagoLocal(s *alquileres.SolicitudPago) error
	ConfirmarSolicitud(alquilerID uint, comprobante string, montoCobrado int) (*alquileres.SolicitudPago, error)
	MarcarVencido(id uint) error
	AnularPorConfirmar(alquilerID uint) error
}

func (s *AlquilerServicio) CobrarCon(rp RepositorioPagos) {
	s.pagos = rp
}

func (s *AlquilerServicio) validarDisponibleParaPagar(alq *alquileres.Alquiler) error {
	if alq.Estado == EstadoPagado {
		return ErrYaPagado
	}
	if !puedePasar(alq.Estado, EstadoPagado) {
		return errors.New("transicion_invalida")
	}

	if ultimo, err := s.pagos.UltimoPago(alq.ID); err == nil {
		switch ultimo.Estado {
		case PagoAprobado:
			return ErrYaPagado
		case PagoPendiente:
			return ErrPagoEnCurso
		case PagoPorConfirmar:
			if ultimo.VenceEn != nil && s.now().After(*ultimo.VenceEn) {
				_ = s.pagos.MarcarVencido(ultimo.ID)
			} else {
				return ErrPagoEnCurso
			}
		}
	}
	return nil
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

	if err := s.validarDisponibleParaPagar(alq); err != nil {
		return nil, err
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
		MedioPago:  MedioTarjeta,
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

// PagarEnEfectivo registra un pago en efectivo en local (vence en 2 horas, sin microservicio)
func (s *AlquilerServicio) PagarEnEfectivo(alquilerID uint, usuarioID uint, esAdmin bool) (*alquileres.SolicitudPago, error) {
	alq, err := s.repo.ObtenerPorID(int(alquilerID))
	if err != nil {
		return nil, errors.New("no_encontrado")
	}

	if !esAdmin && alq.UsuarioID != usuarioID {
		return nil, ErrNoEsSuyo
	}

	if err := s.validarDisponibleParaPagar(alq); err != nil {
		return nil, err
	}

	montoCentavos := int(math.Round(alq.Total * 100))
	if montoCentavos <= 0 {
		montoCentavos = 1000
	}

	vence := s.now().Add(2 * time.Hour)
	clave := rand.Text()
	sol := &alquileres.SolicitudPago{
		AlquilerID: alquilerID,
		Clave:      clave,
		MedioPago:  MedioEfectivo,
		Referencia: "EF-" + clave[:8],
		VenceEn:    &vence,
		Monto:      montoCentavos,
		Estado:     PagoPorConfirmar,
	}

	if err := s.pagos.RegistrarPagoLocal(sol); err != nil {
		return nil, err
	}
	return sol, nil
}

// PagarConDeUna registra un pago con DeUna (referencia única, vence en 24 horas)
func (s *AlquilerServicio) PagarConDeUna(alquilerID uint, usuarioID uint, esAdmin bool) (*alquileres.SolicitudPago, error) {
	alq, err := s.repo.ObtenerPorID(int(alquilerID))
	if err != nil {
		return nil, errors.New("no_encontrado")
	}

	if !esAdmin && alq.UsuarioID != usuarioID {
		return nil, ErrNoEsSuyo
	}

	if err := s.validarDisponibleParaPagar(alq); err != nil {
		return nil, err
	}

	montoCentavos := int(math.Round(alq.Total * 100))
	if montoCentavos <= 0 {
		montoCentavos = 1000
	}

	vence := s.now().Add(24 * time.Hour)
	clave := rand.Text()
	sol := &alquileres.SolicitudPago{
		AlquilerID: alquilerID,
		Clave:      clave,
		MedioPago:  MedioDeUna,
		Referencia: "DEUNA-" + clave[:8],
		VenceEn:    &vence,
		Monto:      montoCentavos,
		Estado:     PagoPorConfirmar,
	}

	if err := s.pagos.RegistrarPagoLocal(sol); err != nil {
		return nil, err
	}
	return sol, nil
}

// ConfirmarPago permite al rol del negocio confirmar un pago por confirmar
func (s *AlquilerServicio) ConfirmarPago(alquilerID uint, esAdmin bool, comprobante string) (*alquileres.SolicitudPago, error) {
	if !esAdmin {
		return nil, ErrSinPermiso
	}

	alq, err := s.repo.ObtenerPorID(int(alquilerID))
	if err != nil {
		return nil, errors.New("no_encontrado")
	}

	ultimo, err := s.pagos.UltimoPago(alquilerID)
	if err != nil {
		return nil, ErrSinPagos
	}

	if ultimo.Estado == PagoAnulado || alq.Estado == "Cancelado" {
		return nil, ErrPagoAnulado
	}
	if ultimo.Estado == PagoAprobado || alq.Estado == EstadoPagado {
		return nil, ErrYaPagado
	}
	if ultimo.Estado != PagoPorConfirmar {
		return nil, errors.New("transicion_invalida")
	}

	if ultimo.VenceEn != nil && s.now().After(*ultimo.VenceEn) {
		_ = s.pagos.MarcarVencido(ultimo.ID)
		return nil, ErrPagoVencido
	}
	
	if ultimo.MedioPago == MedioDeUna && strings.TrimSpace(comprobante) == "" {
		return nil, ErrComprobanteRequerido
	}

	confirmado, err := s.pagos.ConfirmarSolicitud(alquilerID, strings.TrimSpace(comprobante), ultimo.Monto)
	if err != nil {
		return nil, err
	}

	alq.Estado = EstadoPagado
	if err := s.repo.Guardar(alq); err != nil {
		return nil, err
	}

	if s.avisos != nil {
		s.avisos.Enviar(strconv.Itoa(int(alq.UsuarioID)), Aviso{
			Tipo:   "pago_aprobado",
			ID:     alq.ID,
			Estado: alq.Estado,
		})
	}

	return confirmado, nil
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