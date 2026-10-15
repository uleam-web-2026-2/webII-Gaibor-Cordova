package alquileres

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	// Ajusta "webII-Gaibor-Cordova" si el nombre de tu módulo en go.mod es distinto
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

type Handler struct {
	DB *gorm.DB
}

func (h *Handler) ListarAlquileres(w http.ResponseWriter, r *http.Request) {
	var alquileres []Alquiler

	// Usamos Preload("Evento") para que GORM traiga los datos anidados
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

// NOTA: La función ActualizarEstado fue borrada de aquí.
// Ahora usamos CambiarEstado que debe estar en el nuevo archivo estado.go.

func (h *Handler) Rutas(r chi.Router, tokens *sesion.Tokens) {
	// Nivel 2: Con sesión (cualquier usuario que haya iniciado sesión)
	conSesion := r.With(tokens.Autenticar)
	conSesion.Get("/alquileres", h.ListarAlquileres)
	conSesion.Post("/alquileres", h.CrearAlquiler)

	// Nivel 3: Solo Operario (solo el operario puede cambiar los estados del alquiler)
	soloOperario := conSesion.With(sesion.SoloRol(sesion.RolOperario))
	soloOperario.Patch("/alquileres/{id}/estado", h.CambiarEstado)
}
