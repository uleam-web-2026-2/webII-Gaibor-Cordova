package alquileres

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

type Handler struct {
	DB *gorm.DB
}

func (h *Handler) ListarAlquileres(w http.ResponseWriter, r *http.Request) {
	var alquileres []Alquiler

	// AQUÍ ESTÁ LA SOLUCIÓN: Usamos Preload("Evento") para que GORM traiga los datos anidados
	if err := h.DB.Preload("Evento").Preload("Detalles").Find(&alquileres).Error; err != nil {
		http.Error(w, "Error al obtener los alquileres", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alquileres)
}

func (h *Handler) CrearAlquiler(w http.ResponseWriter, r *http.Request) {
	var req Alquiler
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	req.Estado = "Cotizacion"
	req.FechaInicio = time.Now()

	if err := h.DB.Create(&req).Error; err != nil {
		http.Error(w, "Error al guardar el alquiler", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(req)
}

func (h *Handler) ActualizarEstado(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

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

	if alquiler.Estado == "Finalizado" && payload.Estado == "En Curso" {
		http.Error(w, "Transición prohibida", http.StatusConflict)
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
