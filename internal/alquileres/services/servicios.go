package services

import (
	"errors"
	"slices"
	"time" // Necesario para asignar la fecha al crear

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/repositorio"
)

var siguientes = map[string][]string{
	"Cotizacion": {"Reservado", "Cancelado"},
	"Reservado":  {"En Curso", "Cancelado"},
	"En Curso":   {"Finalizado"},
	"Finalizado": {},
	"Cancelado":  {},
}

func puedePasar(de, a string) bool {
	return slices.Contains(siguientes[de], a)
}

// CORRECCIÓN 1: Se quita el asterisco (*). Las interfaces en Go no llevan puntero.
type AlquilerServicio struct {
	repo repositorio.AlquilerRepository
}

// CORRECCIÓN 2: Se quita el asterisco (*) del parámetro repo.
func NuevoServicio(repo repositorio.AlquilerRepository) *AlquilerServicio {
	return &AlquilerServicio{repo: repo}
}

// CORRECCIÓN 3: Se agregan los métodos que el manejador ahora delega al servicio

func (s *AlquilerServicio) ObtenerTodos() ([]alquileres.Alquiler, error) {
	return s.repo.ObtenerTodos()
}

func (s *AlquilerServicio) Crear(alquiler *alquileres.Alquiler) error {
	// Lógica de negocio centralizada en el servicio
	alquiler.Estado = "Cotizacion"
	alquiler.FechaInicio = time.Now()

	return s.repo.Crear(alquiler)
}

// El método CambiarEstado se mantiene igual
func (s *AlquilerServicio) CambiarEstado(id int, nuevoEstado string) (*alquileres.Alquiler, error) {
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

	return t, nil
}
