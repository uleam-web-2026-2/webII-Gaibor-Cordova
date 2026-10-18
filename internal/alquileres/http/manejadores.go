package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/repositorio"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/services"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

// Handler ya NO conoce a GORM (*gorm.DB). Solo conoce al repositorio y al servicio.
type Handler struct {
	repo     *repositorio.AlquilerRepo
	servicio *services.AlquilerServicio
}

// NuevoManejador es el constructor que llamaremos desde main.go
func NuevoManejador(repo *repositorio.AlquilerRepo, servicio *services.AlquilerServicio) *Handler {
	return &Handler{
		repo:     repo,
		servicio: servicio,
	}
}

func (h *Handler) ListarAlquileres(w http.ResponseWriter, r *http.Request) {
	// Llamamos al repositorio en lugar de usar h.DB directamente
	lista, err := h.repo.ObtenerTodos()
	if err != nil {
		http.Error(w, "Error al obtener los alquileres", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lista)
}

func (h *Handler) CrearAlquiler(w http.ResponseWriter, r *http.Request) {
	var req alquileres.Alquiler
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	req.Estado = "Cotizacion"
	req.FechaInicio = time.Now()

	// Llamamos al repositorio en lugar de h.DB.Create
	if err := h.repo.Crear(&req); err != nil {
		http.Error(w, "Error al guardar el alquiler", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(req)
}

// CambiarEstado atiende la petición HTTP y delega la regla de negocio al Servicio
func (h *Handler) CambiarEstado(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		http.Error(w, "el id debe ser un número entero positivo", http.StatusBadRequest)
		return
	}

	var pedido struct {
		Estado string `json:"estado"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		http.Error(w, "el cuerpo no es JSON válido", http.StatusBadRequest)
		return
	}

	// El middleware sesion.SoloRol ya validó el permiso en la ruta.
	// Llamamos a la capa de servicio para validar la máquina de estados:
	actualizado, err := h.servicio.CambiarEstado(id, pedido.Estado)
	if err != nil {
		switch err.Error() {
		case "estado_inexistente", "transicion_invalida":
			http.Error(w, err.Error(), http.StatusUnprocessableEntity) // 422
		case "no_encontrado":
			http.Error(w, "no existe el alquiler", http.StatusNotFound) // 404
		default:
			http.Error(w, "error al procesar el cambio de estado", http.StatusInternalServerError) // 500
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(actualizado)
}

func (h *Handler) Rutas(r chi.Router, tokens *sesion.Tokens) {
	// Nivel 2: Con sesión (cualquier usuario que haya iniciado sesión)
	conSesion := r.With(tokens.Autenticar)
	conSesion.Get("/alquileres", h.ListarAlquileres)
	conSesion.Post("/alquileres", h.CrearAlquiler)

	// Nivel 3: Solo Operario (el middleware devuelve 403 automáticamente si es otro rol)
	soloOperario := conSesion.With(sesion.SoloRol(sesion.RolOperario))
	soloOperario.Patch("/alquileres/{id}/estado", h.CambiarEstado)
}