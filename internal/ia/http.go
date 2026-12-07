package ia

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

type Manejador struct {
	Asistente *Asistente
}

func (m Manejador) Rutas(r chi.Router, tokens *sesion.Tokens) {
	r.With(tokens.Autenticar).Post("/ia/recomendar", m.Recomendar)
}

func (m Manejador) Recomendar(w http.ResponseWriter, r *http.Request) {
	var pedido PeticionRecomendacion
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "JSON inválido"})
		return
	}

	if pedido.TipoEvento == "" && pedido.Descripcion == "" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "indica tipo_evento o descripcion"})
		return
	}

	res, err := m.Asistente.Recomendar(r.Context(), pedido)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(res)
}
