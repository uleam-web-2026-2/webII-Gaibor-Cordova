package services

import (
	"errors"
	"slices"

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

type AlquilerServicio struct {
	repo *repositorio.AlquilerRepo
}

func NuevoServicio(repo *repositorio.AlquilerRepo) *AlquilerServicio {
	return &AlquilerServicio{repo: repo}
}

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