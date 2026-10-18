package repositorio

import (
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
)


type AlquilerRepo struct {
	db *gorm.DB
}

// NuevoRepositorio es el constructor de la capa de datos
func NuevoRepositorio(db *gorm.DB) *AlquilerRepo {
	return &AlquilerRepo{db: db}
}

// ObtenerTodos trae la lista completa de alquileres con sus relaciones (para GET /alquileres)
func (r *AlquilerRepo) ObtenerTodos() ([]alquileres.Alquiler, error) {
	var lista []alquileres.Alquiler
	err := r.db.Preload("Evento").Preload("Detalles").Find(&lista).Error
	return lista, err
}

// Crear inserta un nuevo registro de alquiler en la base de datos (para POST /alquileres)
func (r *AlquilerRepo) Crear(alquiler *alquileres.Alquiler) error {
	return r.db.Create(alquiler).Error
}

// ObtenerPorID busca un alquiler específico por su ID (usado por el Servicio para validar el estado actual)
func (r *AlquilerRepo) ObtenerPorID(id int) (*alquileres.Alquiler, error) {
	var t alquileres.Alquiler
	err := r.db.First(&t, id).Error
	return &t, err
}

// Guardar actualiza un registro existente en la base de datos (usado por el Servicio tras cambiar el estado)
func (r *AlquilerRepo) Guardar(alquiler *alquileres.Alquiler) error {
	return r.db.Save(alquiler).Error
}

