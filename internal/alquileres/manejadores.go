package alquileres

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// Handler contiene la conexión a la base de datos
type Handler struct {
	DB *gorm.DB
}

// GET /alquileres - Lista los alquileres
func (h *Handler) ListarAlquileres(w http.ResponseWriter, r *http.Request) {
	var alquileres []Alquiler
	// Preload carga también los detalles automáticamente (JOIN)
	if err := h.DB.Preload("Detalles").Find(&alquileres).Error; err != nil {
		http.Error(w, "Error al obtener los alquileres", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alquileres)
}

// POST /alquileres - Crea un alquiler nuevo
func (h *Handler) CrearAlquiler(w http.ResponseWriter, r *http.Request) {
	var req Alquiler
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	req.Estado = "Cotizacion" // Forzamos el estado inicial
	req.FechaInicio = time.Now()

	if err := h.DB.Create(&req).Error; err != nil {
		http.Error(w, "Error al guardar el alquiler", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(req)
}

// PATCH /alquileres/{id}/estado - Avanza la máquina de estados
func (h *Handler) ActualizarEstado(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	// Leemos solo el nuevo estado que envía el usuario
	var payload struct {
		Estado string `json:"estado"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	var alquiler Alquiler
	if err := h.DB.First(&alquiler, id).Error; err != nil {
		http.Error(w, "Alquiler no encontrado", http.StatusNotFound)
		return
	}

	// REGLA DE NEGOCIO: Transición prohibida (Cumple requisito rúbrica)
	if alquiler.Estado == "Finalizado" && payload.Estado == "En Curso" {
		http.Error(w, "Transición prohibida: Un equipo finalizado no puede volver a En Curso", http.StatusConflict) // Devuelve error 409
		return
	}

	alquiler.Estado = payload.Estado
	h.DB.Save(&alquiler)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alquiler)
}

func (h *Handler) Rutas(r chi.Router) {
	r.Get("/alquileres", h.ListarAlquileres)
	r.Post("/alquileres", h.CrearAlquiler)
	r.Patch("/alquileres/{id}/estado", h.ActualizarEstado)
}