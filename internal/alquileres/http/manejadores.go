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

// responderError envía errores en formato JSON {"error": "..."} tal como define openapi.yaml
func responderError(w http.ResponseWriter, codigo int, mensaje string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": mensaje})
}

func (h *Handler) ListarAlquileres(w http.ResponseWriter, r *http.Request) {
	lista, err := h.repo.ObtenerTodos()
	if err != nil {
		responderError(w, http.StatusInternalServerError, "Error al obtener los alquileres")
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(lista)
}

func (h *Handler) CrearAlquiler(w http.ResponseWriter, r *http.Request) {
	var req alquileres.Alquiler
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responderError(w, http.StatusBadRequest, "Datos inválidos")
		return
	}

	req.Estado = "Cotizacion"
	req.FechaInicio = time.Now()

	if err := h.repo.Crear(&req); err != nil {
		responderError(w, http.StatusInternalServerError, "Error al guardar el alquiler")
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(req)
}

// CambiarEstado atiende la petición HTTP y delega la regla de negocio al Servicio
func (h *Handler) CambiarEstado(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		responderError(w, http.StatusBadRequest, "el id debe ser un número entero positivo")
		return
	}

	var pedido struct {
		Estado string `json:"estado"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		responderError(w, http.StatusBadRequest, "el cuerpo no es JSON válido")
		return
	}

	// El middleware sesion.SoloRol ya validó el permiso en la ruta.
	// Llamamos a la capa de servicio para validar la máquina de estados:
	actualizado, err := h.servicio.CambiarEstado(id, pedido.Estado)
	if err != nil {
		switch err.Error() {
		case "estado_inexistente", "transicion_invalida":
			responderError(w, http.StatusUnprocessableEntity, err.Error()) // 422 JSON
		case "no_encontrado":
			responderError(w, http.StatusNotFound, "no existe el alquiler") // 404 JSON
		default:
			responderError(w, http.StatusInternalServerError, "error al procesar el cambio de estado") // 500 JSON
		}
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(actualizado)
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