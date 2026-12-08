package ia

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

type Manejador struct {
	Asistente *Asistente
}

func (m Manejador) Rutas(r chi.Router, tokens *sesion.Tokens) {
	limiteUsuario := httprate.Limit(10, time.Minute,
		httprate.WithKeyFuncs(func(r *http.Request) (string, error) {
			s, ok := sesion.De(r)
			if !ok {
				return "anon", nil
			}
			return strconv.Itoa(int(s.UsuarioID)), nil
		}),
		httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": "Has superado el límite de consultas al asistente de IA por minuto.",
			})
		}),
	)

	r.With(tokens.Autenticar, limiteUsuario).Post("/ia/recomendar", m.Recomendar)
}

func (m Manejador) Recomendar(w http.ResponseWriter, r *http.Request) {
	inicio := time.Now()
	s, _ := sesion.De(r)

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
	duracionMs := time.Since(inicio).Milliseconds()

	if err != nil {
		slog.Error("ia_fallo", "usuario", s.Nombre, "ms", duracionMs, "error", err.Error())
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "El asistente de IA no está disponible en este momento. Puedes seleccionar los equipos manualmente del catálogo.",
		})
		return
	}

	slog.Info("ia_ok", "usuario", s.Nombre, "ms", duracionMs)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(res)
}