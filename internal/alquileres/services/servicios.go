package services

import (
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/repositorio"
)

const EstadoPagado = "Pagado"

var siguientes = map[string][]string{
	"Cotizacion": {"Reservado", "Cancelado"},
	"Reservado":  {"Pagado", "En Curso", "Cancelado"},
	"Pagado":     {"En Curso", "Cancelado"},
	"En Curso":   {"Finalizado"},
	"Finalizado": {},
	"Cancelado":  {},
}

func puedePasar(de, a string) bool {
	return slices.Contains(siguientes[de], a)
}

type AlquilerServicio struct {
	repo   repositorio.AlquilerRepository
	avisos Avisador
	pagos  RepositorioPagos
	ahora  func() time.Time
}

func NuevoServicio(repo repositorio.AlquilerRepository) *AlquilerServicio {
	return &AlquilerServicio{repo: repo, ahora: time.Now}
}

func (s *AlquilerServicio) ConReloj(fn func() time.Time) {
	s.ahora = fn
}

func (s *AlquilerServicio) now() time.Time {
	if s.ahora != nil {
		return s.ahora()
	}
	return time.Now()
}

func (s *AlquilerServicio) AvisarCon(a Avisador) {
	s.avisos = a
}

func (s *AlquilerServicio) ObtenerTodos() ([]alquileres.Alquiler, error) {
	return s.repo.ObtenerTodos()
}

func (s *AlquilerServicio) Crear(alquiler *alquileres.Alquiler) error {
	// Lógica de negocio centralizada en el servicio
	alquiler.Estado = "Cotizacion"
	alquiler.FechaInicio = s.now()

	if err := s.repo.Crear(alquiler); err != nil {
		return err
	}

	// Después de guardar: avisa a quienes administran sin nombrar el rol en el servicio.
	if s.avisos != nil {
		s.avisos.EnviarAlNegocio(Aviso{
			Tipo:   "alquiler_nuevo",
			ID:     alquiler.ID,
			Estado: alquiler.Estado,
		})
	}

	return nil
}

func (s *AlquilerServicio) CambiarEstado(id int, nuevoEstado string) (*alquileres.Alquiler, error) {
	if nuevoEstado == EstadoPagado {
		return nil, errors.New("transicion_invalida") // solo el pago aprobado lo deja pagado
	}
	if _, existe := siguientes[nuevoEstado]; !existe {
		return nil, errors.New("estado_inexistente")
	}

	t, err := s.repo.ObtenerPorID(id)
	if err != nil {
		return nil, errors.New("no_encontrado")
	}

	if !puedePasar(t.Estado, nuevoEstado) {
		return nil, errors.New("transicion_invalida")
	}

	t.Estado = nuevoEstado
	if err := s.repo.Guardar(t); err != nil {
		return nil, errors.New("error_db")
	}

	// Criterio 9: si se cancela el alquiler, se anula cualquier pago por confirmar
	if nuevoEstado == "Cancelado" && s.pagos != nil {
		_ = s.pagos.AnularPorConfirmar(t.ID)
	}

	// Después de guardar: no se avisa de algo que no quedó en la base.
	// Se le avisa solo al dueño del alquiler.
	if s.avisos != nil {
		s.avisos.Enviar(strconv.Itoa(int(t.UsuarioID)), Aviso{
			Tipo:   "estado_cambiado",
			ID:     t.ID,
			Estado: t.Estado,
		})
	}

	return t, nil
}