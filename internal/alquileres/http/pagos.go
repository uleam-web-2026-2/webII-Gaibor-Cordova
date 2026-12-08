package http

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/services"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

func (h *Handler) PagarAlquiler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		errorDatosInvalidos(w, "el id debe ser un número entero positivo")
		return
	}

	var pedido struct {
		Tarjeta string `json:"tarjeta"`
		Cupon   string `json:"cupon"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		errorDatosInvalidos(w, "el cuerpo no es JSON válido")
		return
	}

	s, _ := sesion.De(r)
	esAdmin := s.Rol == sesion.RolOperario

	sol, err := h.servicio.Pagar(uint(id), s.UsuarioID, esAdmin, pedido.Tarjeta, pedido.Cupon)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrNoEsSuyo):
			responderError(w, http.StatusForbidden, "no puedes pagar un alquiler ajeno")
		case errors.Is(err, services.ErrPagoEnCurso), errors.Is(err, services.ErrYaPagado):
			responderError(w, http.StatusConflict, "este alquiler ya tiene un pago pendiente o aprobado")
		case err.Error() == "no_encontrado":
			responderError(w, http.StatusNotFound, "no existe el alquiler")
		case err.Error() == "transicion_invalida":
			responderError(w, http.StatusUnprocessableEntity, "el estado actual del alquiler no permite pagar")
		default:
			errorServidor(w, "error al registrar la solicitud de pago")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(sol)
}

func (h *Handler) PagarEnEfectivoAlquiler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		errorDatosInvalidos(w, "el id debe ser un número entero positivo")
		return
	}

	s, _ := sesion.De(r)
	esAdmin := s.Rol == sesion.RolOperario

	sol, err := h.servicio.PagarEnEfectivo(uint(id), s.UsuarioID, esAdmin)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrNoEsSuyo):
			responderError(w, http.StatusForbidden, "no puedes pagar un alquiler ajeno")
		case errors.Is(err, services.ErrPagoEnCurso), errors.Is(err, services.ErrYaPagado):
			responderError(w, http.StatusConflict, "este alquiler ya tiene un pago activo o aprobado")
		case err.Error() == "no_encontrado":
			responderError(w, http.StatusNotFound, "no existe el alquiler")
		case err.Error() == "transicion_invalida":
			responderError(w, http.StatusUnprocessableEntity, "el estado actual del alquiler no permite pagar")
		default:
			errorServidor(w, "error al registrar el pago en efectivo")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(sol)
}

func (h *Handler) PagarConDeUnaAlquiler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		errorDatosInvalidos(w, "el id debe ser un número entero positivo")
		return
	}

	s, _ := sesion.De(r)
	esAdmin := s.Rol == sesion.RolOperario

	sol, err := h.servicio.PagarConDeUna(uint(id), s.UsuarioID, esAdmin)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrNoEsSuyo):
			responderError(w, http.StatusForbidden, "no puedes pagar un alquiler ajeno")
		case errors.Is(err, services.ErrPagoEnCurso), errors.Is(err, services.ErrYaPagado):
			responderError(w, http.StatusConflict, "este alquiler ya tiene un pago activo o aprobado")
		case err.Error() == "no_encontrado":
			responderError(w, http.StatusNotFound, "no existe el alquiler")
		case err.Error() == "transicion_invalida":
			responderError(w, http.StatusUnprocessableEntity, "el estado actual del alquiler no permite pagar")
		default:
			errorServidor(w, "error al registrar el pago con DeUna")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(sol)
}

func (h *Handler) ConfirmarPagoAlquiler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		errorDatosInvalidos(w, "el id debe ser un número entero positivo")
		return
	}

	var pedido struct {
		Comprobante string `json:"comprobante"`
	}
	_ = json.NewDecoder(r.Body).Decode(&pedido)

	s, _ := sesion.De(r)
	esAdmin := s.Rol == sesion.RolOperario

	sol, err := h.servicio.ConfirmarPago(uint(id), esAdmin, pedido.Comprobante)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrSinPermiso):
			responderError(w, http.StatusForbidden, "solo el rol del negocio puede confirmar pagos")
		case errors.Is(err, services.ErrPagoAnulado):
			responderError(w, http.StatusConflict, "el pago fue anulado porque el alquiler fue cancelado")
		case errors.Is(err, services.ErrPagoVencido):
			responderError(w, http.StatusConflict, "el pago venció y ya no puede confirmarse")
		case errors.Is(err, services.ErrYaPagado):
			responderError(w, http.StatusConflict, "este alquiler ya fue pagado")
		case errors.Is(err, services.ErrSinPagos), err.Error() == "no_encontrado":
			responderError(w, http.StatusNotFound, "no se encontró un pago por confirmar")
		case err.Error() == "transicion_invalida":
			responderError(w, http.StatusUnprocessableEntity, "el pago no está pendiente de confirmación")
		default:
			errorServidor(w, "error al confirmar el pago")
		case errors.Is(err, services.ErrComprobanteRequerido):
			errorDatosInvalidos(w, "para confirmar un pago DeUna se requiere el número de comprobante")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(sol)
}

func (h *Handler) VerPagoAlquiler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		errorDatosInvalidos(w, "el id debe ser un número entero positivo")
		return
	}

	s, _ := sesion.De(r)
	esAdmin := s.Rol == sesion.RolOperario

	sol, err := h.servicio.VerPago(uint(id), s.UsuarioID, esAdmin)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrNoEsSuyo):
			responderError(w, http.StatusForbidden, "no puedes ver el pago de un alquiler ajeno")
		case errors.Is(err, services.ErrSinPagos), err.Error() == "no_encontrado":
			responderError(w, http.StatusNotFound, "no se encontró un pago para este alquiler")
		default:
			errorServidor(w, "error al consultar el pago")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(sol)
}

func (h *Handler) RutasDePago(r chi.Router, tokens *sesion.Tokens) {
	conSesion := r.With(tokens.Autenticar)
	conSesion.Post("/alquileres/{id}/pago", h.PagarAlquiler)
	conSesion.Post("/alquileres/{id}/pago/efectivo", h.PagarEnEfectivoAlquiler)
	conSesion.Post("/alquileres/{id}/pago/confirmar", h.ConfirmarPagoAlquiler)
	conSesion.Get("/alquileres/{id}/pago", h.VerPagoAlquiler)
	conSesion.Post("/alquileres/{id}/pago/deuna", h.PagarConDeUnaAlquiler)
}

// AtenderCobros es la puerta de entrada desde la cola para cobro_resuelto
func AtenderCobros(servicio *services.AlquilerServicio) func(ctx context.Context, cuerpo []byte) error {
	return func(ctx context.Context, cuerpo []byte) error {
		var m services.CobroResuelto
		if err := json.Unmarshal(cuerpo, &m); err != nil {
			slog.Warn("cola: mensaje cobro_resuelto inválido, se descarta", "err", err)
			return nil // se descarta para no trabar la cola
		}
		return servicio.ResolverPago(m)
	}
}