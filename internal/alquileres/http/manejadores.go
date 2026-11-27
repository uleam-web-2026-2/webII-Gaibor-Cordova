package http

import (
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/go-chi/chi/v5"

    "github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/services"
    "github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

type Handler struct {
    servicio *services.AlquilerServicio
}

func NuevoManejador(servicio *services.AlquilerServicio) *Handler {
    return &Handler{
        servicio: servicio,
    }
}

func (h *Handler) ListarAlquileres(w http.ResponseWriter, r *http.Request) {
    lista, err := h.servicio.ObtenerTodos()
    if err != nil {
        errorServidor(w, "Error al obtener los alquileres")
        return
    }

    // Convertir la lista de entidades a una lista de DTOs de respuesta
    var listaRespuesta []AlquilerRespuesta
    for _, a := range lista {
        listaRespuesta = append(listaRespuesta, nuevaRespuesta(a))
    }

    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    _ = json.NewEncoder(w).Encode(listaRespuesta)
}

func (h *Handler) CrearAlquiler(w http.ResponseWriter, r *http.Request) {
    var req AlquilerPeticion // Usar el DTO de entrada
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        errorDatosInvalidos(w, "Datos inválidos")
        return
    }

    // Convertir el DTO de entrada a la entidad de dominio
    nuevoAlquiler := req.aEntidad()

    if s, ok := sesion.De(r); ok && s.Rol == sesion.RolCliente {
        nuevoAlquiler.UsuarioID = s.UsuarioID
    }

    if err := h.servicio.Crear(&nuevoAlquiler); err != nil {
        errorServidor(w, "Error al guardar el alquiler")
        return
    }

    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.WriteHeader(http.StatusCreated)
    // Responder con el DTO de salida
    _ = json.NewEncoder(w).Encode(nuevaRespuesta(nuevoAlquiler))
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
    // Responder con el DTO de salida
    _ = json.NewEncoder(w).Encode(nuevaRespuesta(*actualizado))
}

func (h *Handler) Rutas(r chi.Router, tokens *sesion.Tokens) {
    conSesion := r.With(tokens.Autenticar)
    conSesion.Get("/alquileres", h.ListarAlquileres)
    conSesion.Post("/alquileres", h.CrearAlquiler)

    soloOperario := conSesion.With(sesion.SoloRol(sesion.RolOperario))
    soloOperario.Patch("/alquileres/{id}/estado", h.CambiarEstado)
}