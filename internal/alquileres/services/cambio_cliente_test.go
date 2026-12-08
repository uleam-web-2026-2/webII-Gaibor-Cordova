package services

import (
	"errors"
	"testing"
	"time"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
)

type repoAlquileresMem struct {
	datos map[int]*alquileres.Alquiler
}

func (r *repoAlquileresMem) ObtenerTodos() ([]alquileres.Alquiler, error) { return nil, nil }
func (r *repoAlquileresMem) ObtenerPorID(id int) (*alquileres.Alquiler, error) {
	a, ok := r.datos[id]
	if !ok {
		return nil, errors.New("no_encontrado")
	}
	return a, nil
}
func (r *repoAlquileresMem) Crear(a *alquileres.Alquiler) error {
	r.datos[int(a.ID)] = a
	return nil
}
func (r *repoAlquileresMem) Guardar(a *alquileres.Alquiler) error {
	r.datos[int(a.ID)] = a
	return nil
}

type repoPagosMem struct {
	pagos []*alquileres.SolicitudPago
	seq   uint
}

func (p *repoPagosMem) PedirCobro(s *alquileres.SolicitudPago, _ alquileres.PedidoCobro) error {
	p.seq++
	s.ID = p.seq
	p.pagos = append(p.pagos, s)
	return nil
}
func (p *repoPagosMem) RegistrarPagoLocal(s *alquileres.SolicitudPago) error {
	p.seq++
	s.ID = p.seq
	p.pagos = append(p.pagos, s)
	return nil
}
func (p *repoPagosMem) UltimoPago(alquilerID uint) (*alquileres.SolicitudPago, error) {
	for i := len(p.pagos) - 1; i >= 0; i-- {
		if p.pagos[i].AlquilerID == alquilerID {
			return p.pagos[i], nil
		}
	}
	return nil, errors.New("sin_pagos")
}
func (p *repoPagosMem) ResolverSolicitud(clave, estado string, montoCobrado int, motivo string) (bool, error) {
	return false, nil
}
func (p *repoPagosMem) ConfirmarSolicitud(alquilerID uint, comprobante string, montoCobrado int) (*alquileres.SolicitudPago, error) {
	for i := len(p.pagos) - 1; i >= 0; i-- {
		if p.pagos[i].AlquilerID == alquilerID && p.pagos[i].Estado == PagoPorConfirmar {
			p.pagos[i].Estado = PagoAprobado
			p.pagos[i].Comprobante = comprobante
			p.pagos[i].MontoCobrado = montoCobrado
			return p.pagos[i], nil
		}
	}
	return nil, errors.New("sin_pagos")
}
func (p *repoPagosMem) MarcarVencido(id uint) error {
	for _, s := range p.pagos {
		if s.ID == id && s.Estado == PagoPorConfirmar {
			s.Estado = PagoVencido
		}
	}
	return nil
}
func (p *repoPagosMem) AnularPorConfirmar(alquilerID uint) error {
	for _, s := range p.pagos {
		if s.AlquilerID == alquilerID && s.Estado == PagoPorConfirmar {
			s.Estado = PagoAnulado
		}
	}
	return nil
}

func TestCriterio8_PagoEfectivoConfirmarSinComprobanteYNoRepagar(t *testing.T) {
	alq := &alquileres.Alquiler{UsuarioID: 2, Estado: "Reservado", Total: 50}
	alq.ID = 10
	srv := NuevoServicio(&repoAlquileresMem{datos: map[int]*alquileres.Alquiler{10: alq}})
	srv.CobrarCon(&repoPagosMem{})

	sol, err := srv.PagarEnEfectivo(10, 2, false)
	if err != nil {
		t.Fatalf("esperaba registro en efectivo, error: %v", err)
	}
	if sol.MedioPago != MedioEfectivo || sol.Estado != PagoPorConfirmar {
		t.Fatalf("esperaba efectivo/por_confirmar, obtuvo %s/%s", sol.MedioPago, sol.Estado)
	}

	// Operario confirma sin número de comprobante
	if _, err := srv.ConfirmarPago(10, true, ""); err != nil {
		t.Fatalf("operario debía poder confirmar efectivo sin comprobante: %v", err)
	}
	if alq.Estado != EstadoPagado {
		t.Fatalf("alquiler debía pasar a Pagado, obtuvo %s", alq.Estado)
	}

	// Ya pagado en efectivo: no se puede volver a pagar
	if _, err := srv.PagarEnEfectivo(10, 2, false); !errors.Is(err, ErrYaPagado) {
		t.Fatalf("esperaba ErrYaPagado al intentar repagar, obtuvo %v", err)
	}
}

func TestCriterio8_PagoEfectivoSeVenceEn2HorasYQuedaLibre(t *testing.T) {
	base := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	reloj := base

	alq := &alquileres.Alquiler{UsuarioID: 2, Estado: "Reservado", Total: 80}
	alq.ID = 11
	srv := NuevoServicio(&repoAlquileresMem{datos: map[int]*alquileres.Alquiler{11: alq}})
	srv.ConReloj(func() time.Time { return reloj })
	srv.CobrarCon(&repoPagosMem{})

	if _, err := srv.PagarEnEfectivo(11, 2, false); err != nil {
		t.Fatalf("error al iniciar pago en efectivo: %v", err)
	}

	// Avanzamos el reloj 2 horas y 1 minuto sin esperar en tiempo real
	reloj = base.Add(2*time.Hour + time.Minute)

	if _, err := srv.ConfirmarPago(11, true, ""); !errors.Is(err, ErrPagoVencido) {
		t.Fatalf("esperaba ErrPagoVencido tras 2 horas, obtuvo %v", err)
	}

	// Registro vencido queda libre para pagarse otra vez
	nuevo, err := srv.PagarEnEfectivo(11, 2, false)
	if err != nil {
		t.Fatalf("tras vencer debía permitir pagar otra vez, error: %v", err)
	}
	if nuevo.Estado != PagoPorConfirmar {
		t.Fatalf("esperaba nuevo pago por_confirmar, obtuvo %s", nuevo.Estado)
	}
}

func TestCriterio9_CancelarAlquilerAnulaPagoPorConfirmar(t *testing.T) {
	alq := &alquileres.Alquiler{UsuarioID: 2, Estado: "Reservado", Total: 120}
	alq.ID = 12
	srv := NuevoServicio(&repoAlquileresMem{datos: map[int]*alquileres.Alquiler{12: alq}})
	srv.CobrarCon(&repoPagosMem{})

	if _, err := srv.PagarEnEfectivo(12, 2, false); err != nil {
		t.Fatalf("error iniciando pago: %v", err)
	}

	// Se cancela el alquiler mientras el pago está por confirmar
	if _, err := srv.CambiarEstado(12, "Cancelado"); err != nil {
		t.Fatalf("error cancelando alquiler: %v", err)
	}

	// Al llegar la confirmación después, debe responder conflicto (ErrPagoAnulado -> 409)
	if _, err := srv.ConfirmarPago(12, true, ""); !errors.Is(err, ErrPagoAnulado) {
		t.Fatalf("esperaba ErrPagoAnulado tras cancelar alquiler, obtuvo %v", err)
	}
	if alq.Estado != "Cancelado" {
		t.Fatalf("el alquiler debía seguir Cancelado, obtuvo %s", alq.Estado)
	}
}
func TestCriterio2_SoloOperarioConfirmaDeUnaConComprobante(t *testing.T) {
	alq := &alquileres.Alquiler{UsuarioID: 2, Estado: "Reservado", Total: 150}
	alq.ID = 20
	srv := NuevoServicio(&repoAlquileresMem{datos: map[int]*alquileres.Alquiler{20: alq}})
	srv.CobrarCon(&repoPagosMem{})

	sol, err := srv.PagarConDeUna(20, 2, false)
	if err != nil {
		t.Fatalf("error iniciando DeUna: %v", err)
	}
	if sol.MedioPago != MedioDeUna || sol.Estado != PagoPorConfirmar || sol.Referencia == "" {
		t.Fatalf("esperaba deuna/por_confirmar con referencia, obtuvo %+v", sol)
	}

	// Rol cliente intenta confirmar -> 403 (ErrSinPermiso)
	if _, err := srv.ConfirmarPago(20, false, "COMP-001"); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("cliente no debía poder confirmar, obtuvo %v", err)
	}

	// Operario sin comprobante -> ErrComprobanteRequerido
	if _, err := srv.ConfirmarPago(20, true, ""); !errors.Is(err, ErrComprobanteRequerido) {
		t.Fatalf("DeUna debía exigir comprobante, obtuvo %v", err)
	}

	// Operario con comprobante -> éxito y alquiler Pagado
	confirmado, err := srv.ConfirmarPago(20, true, "COMP-98765")
	if err != nil {
		t.Fatalf("operario debía poder confirmar con comprobante: %v", err)
	}
	if confirmado.Comprobante != "COMP-98765" || alq.Estado != EstadoPagado {
		t.Fatalf("esperaba comprobante guardado y estado Pagado, obtuvo %s / %s", confirmado.Comprobante, alq.Estado)
	}
}

func TestCriterio4_AlquilerPagadoNoSeVuelveAPagar(t *testing.T) {
	alq := &alquileres.Alquiler{UsuarioID: 2, Estado: "Reservado", Total: 200}
	alq.ID = 21
	srv := NuevoServicio(&repoAlquileresMem{datos: map[int]*alquileres.Alquiler{21: alq}})
	srv.CobrarCon(&repoPagosMem{})

	if _, err := srv.PagarConDeUna(21, 2, false); err != nil {
		t.Fatalf("error iniciando DeUna: %v", err)
	}
	if _, err := srv.ConfirmarPago(21, true, "COMP-444"); err != nil {
		t.Fatalf("error confirmando DeUna: %v", err)
	}

	// No se puede volver a pagar con DeUna, efectivo ni tarjeta
	if _, err := srv.PagarConDeUna(21, 2, false); !errors.Is(err, ErrYaPagado) {
		t.Fatalf("esperaba ErrYaPagado con DeUna, obtuvo %v", err)
	}
	if _, err := srv.PagarEnEfectivo(21, 2, false); !errors.Is(err, ErrYaPagado) {
		t.Fatalf("esperaba ErrYaPagado con efectivo, obtuvo %v", err)
	}
	if _, err := srv.Pagar(21, 2, false, "4242 4242 4242 4242", ""); !errors.Is(err, ErrYaPagado) {
		t.Fatalf("esperaba ErrYaPagado con tarjeta, obtuvo %v", err)
	}
}

func TestCriterio5_PagoDeUnaSeVenceEn24HorasYQuedaLibre(t *testing.T) {
	base := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	reloj := base

	alq := &alquileres.Alquiler{UsuarioID: 2, Estado: "Reservado", Total: 95}
	alq.ID = 22
	srv := NuevoServicio(&repoAlquileresMem{datos: map[int]*alquileres.Alquiler{22: alq}})
	srv.ConReloj(func() time.Time { return reloj })
	srv.CobrarCon(&repoPagosMem{})

	if _, err := srv.PagarConDeUna(22, 2, false); err != nil {
		t.Fatalf("error iniciando DeUna: %v", err)
	}

	// Avanzamos el reloj 24 horas y 1 minuto sin esperar en tiempo real
	reloj = base.Add(24*time.Hour + time.Minute)

	if _, err := srv.ConfirmarPago(22, true, "COMP-TARDE"); !errors.Is(err, ErrPagoVencido) {
		t.Fatalf("esperaba ErrPagoVencido tras 24 horas, obtuvo %v", err)
	}

	// Tras vencer, queda libre para pagarse otra vez (DeUna o tarjeta)
	nuevo, err := srv.PagarConDeUna(22, 2, false)
	if err != nil {
		t.Fatalf("debía permitir pagar de nuevo tras vencer: %v", err)
	}
	if nuevo.Estado != PagoPorConfirmar {
		t.Fatalf("esperaba nuevo pago por_confirmar, obtuvo %s", nuevo.Estado)
	}
}