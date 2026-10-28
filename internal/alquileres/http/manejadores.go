package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/services"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

// Handler ahora SOLO depende del servicio, cumpliendo la separación de capas
type Handler struct {
	servicio *services.AlquilerServicio
}

// NuevoManejador ya no inyecta el repositorio, solo el servicio
func NuevoManejador(servicio *services.AlquilerServicio) *Handler {
	return &Handler{
		servicio: servicio,
	}
}

func (h *Handler) ListarAlquileres(w http.ResponseWriter, r *http.Request) {
	// Delegamos la obtención al servicio
	lista, err := h.servicio.ObtenerTodos()
	if err != nil {
		errorServidor(w, "Error al obtener los alquileres")
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(lista)
}

func (h *Handler) CrearAlquiler(w http.ResponseWriter, r *http.Request) {
	var req alquileres.Alquiler
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorDatosInvalidos(w, "Datos inválidos")
		return
	}

	// La lógica de asignar "Cotizacion" y time.Now() se movió al Servicio.
	// El manejador solo se encarga de recibir HTTP y pasarle los datos al servicio.
	if err := h.servicio.Crear(&req); err != nil {
		errorServidor(w, "Error al guardar el alquiler")
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(req)
}

func (h *Handler) CambiarEstado(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		errorDatosInvalidos(w, "el id debe ser un número entero positivo")
		return
	}

	var pedido struct {
		Estado string `json:"estado"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		errorDatosInvalidos(w, "el cuerpo no es JSON válido")
		return
	}

	actualizado, err := h.servicio.CambiarEstado(id, pedido.Estado)
	if err != nil {
		manejarErrorCambioEstado(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(actualizado)
}

func (h *Handler) Rutas(r chi.Router, tokens *sesion.Tokens) {
	conSesion := r.With(tokens.Autenticar)
	conSesion.Get("/alquileres", h.ListarAlquileres)
	conSesion.Post("/alquileres", h.CrearAlquiler)

	soloOperario := conSesion.With(sesion.SoloRol(sesion.RolOperario))
	soloOperario.Patch("/alquileres/{id}/estado", h.CambiarEstado)
}
