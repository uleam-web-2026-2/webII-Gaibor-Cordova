package repositorio

import (
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
)

// AlquilerRepository define los métodos que cualquier base de datos debe implementar.
type AlquilerRepository interface {
	ObtenerTodos() ([]alquileres.Alquiler, error)
	Crear(alquiler *alquileres.Alquiler) error
	ObtenerPorID(id int) (*alquileres.Alquiler, error)
	Guardar(alquiler *alquileres.Alquiler) error
}
