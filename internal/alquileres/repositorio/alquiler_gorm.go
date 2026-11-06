package repositorio

import (
    "github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
    "gorm.io/gorm"
)

// AlquilerGormRepo es la implementación concreta usando GORM.
// Ahora es pública (empieza con mayúscula) para poder incrustarla en main.go
type AlquilerGormRepo struct {
    DB *gorm.DB
}

// NuevoRepositorioGorm es el constructor. Devuelve la interfaz AlquilerRepository.
func NuevoRepositorioGorm(db *gorm.DB) AlquilerRepository {
    return &AlquilerGormRepo{DB: db}
}

// ObtenerTodos trae la lista completa de alquileres con sus relaciones
func (r *AlquilerGormRepo) ObtenerTodos() ([]alquileres.Alquiler, error) {
    var lista []alquileres.Alquiler
    err := r.DB.Preload("Evento").Preload("Detalles").Find(&lista).Error
    return lista, err
}

// Crear inserta un nuevo registro de alquiler en la base de datos
func (r *AlquilerGormRepo) Crear(alquiler *alquileres.Alquiler) error {
    return r.DB.Create(alquiler).Error
}

// ObtenerPorID busca un alquiler específico por su ID
func (r *AlquilerGormRepo) ObtenerPorID(id int) (*alquileres.Alquiler, error) {
    var t alquileres.Alquiler
    err := r.DB.First(&t, id).Error
    return &t, err
}

// Guardar actualiza un registro existente en la base de datos
func (r *AlquilerGormRepo) Guardar(alquiler *alquileres.Alquiler) error {
    return r.DB.Save(alquiler).Error
}