package repositorio

import (
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
	"gorm.io/gorm"
)

// alquilerGormRepo es la implementación concreta usando GORM.
// Empieza en minúscula para que sea privada dentro del paquete.
type alquilerGormRepo struct {
	db *gorm.DB
}

// NuevoRepositorioGorm es el constructor. Devuelve la interfaz AlquilerRepository.
func NuevoRepositorioGorm(db *gorm.DB) AlquilerRepository {
	return &alquilerGormRepo{db: db}
}

// ObtenerTodos trae la lista completa de alquileres con sus relaciones
func (r *alquilerGormRepo) ObtenerTodos() ([]alquileres.Alquiler, error) {
	var lista []alquileres.Alquiler
	err := r.db.Preload("Evento").Preload("Detalles").Find(&lista).Error
	return lista, err
}

// Crear inserta un nuevo registro de alquiler en la base de datos
func (r *alquilerGormRepo) Crear(alquiler *alquileres.Alquiler) error {
	return r.db.Create(alquiler).Error
}

// ObtenerPorID busca un alquiler específico por su ID
func (r *alquilerGormRepo) ObtenerPorID(id int) (*alquileres.Alquiler, error) {
	var t alquileres.Alquiler
	err := r.db.First(&t, id).Error
	return &t, err
}

// Guardar actualiza un registro existente en la base de datos
func (r *alquilerGormRepo) Guardar(alquiler *alquileres.Alquiler) error {
	return r.db.Save(alquiler).Error
}
