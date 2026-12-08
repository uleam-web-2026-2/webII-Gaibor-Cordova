package graphql

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

const MaxDepth = 5

type Manejador struct {
	DB *gorm.DB
}

func (m *Manejador) Rutas(r chi.Router, tokens *sesion.Tokens) {
	r.With(tokens.Autenticar).Post("/graphql", m.Atender)
}

func calcularProfundidad(query string) int {
	maxNivel, actual := 0, 0
	for _, ch := range query {
		if ch == '{' {
			actual++
			if actual > maxNivel {
				maxNivel = actual
			}
		} else if ch == '}' {
			actual--
		}
	}
	return maxNivel
}

func (m *Manejador) Atender(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	s, ok := sesion.De(r)
	if !ok || s.Rol != sesion.RolOperario {
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errors": []map[string]string{{"message": "403: solo el rol operario puede consultar reportes GraphQL"}},
		})
		return
	}

	var req struct {
		Query string `json:"query"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Query) == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errors": []map[string]string{{"message": "consulta GraphQL inválida"}},
		})
		return
	}

	if calcularProfundidad(req.Query) > MaxDepth {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errors": []map[string]string{{"message": "consulta rechazada: supera el límite máximo de profundidad (5)"}},
		})
		return
	}

	data := map[string]any{}

	if strings.Contains(req.Query, "reporteIngresos") {
		type filaIngreso struct {
			Estado         string  `json:"estado"`
			MedioPago      string  `json:"medioPago"`
			Cantidad       int     `json:"cantidad"`
			TotalRecaudado float64 `json:"totalRecaudado"`
		}
		var filas []filaIngreso
		_ = m.DB.Raw(`
			SELECT a.estado,
			       COALESCE(sp.medio_pago, 'sin_pago') AS medio_pago,
			       COUNT(DISTINCT a.id)::int AS cantidad,
			       COALESCE(SUM(a.total), 0)::float8 AS total_recaudado
			FROM alquilers a
			LEFT JOIN solicitud_pagos sp ON sp.alquiler_id = a.id AND sp.estado = 'aprobado'
			GROUP BY a.estado, COALESCE(sp.medio_pago, 'sin_pago')
		`).Scan(&filas).Error
		data["reporteIngresos"] = filas
	}

	if strings.Contains(req.Query, "equiposMasAlquilados") {
		type filaEquipo struct {
			Equipo          string  `json:"equipo"`
			VecesAlquilado  int     `json:"vecesAlquilado"`
			IngresosTotales float64 `json:"ingresosTotales"`
		}
		var filas []filaEquipo
		_ = m.DB.Raw(`
			SELECT e.nombre AS equipo,
			       COUNT(d.id)::int AS veces_alquilado,
			       COALESCE(SUM(d.subtotal), 0)::float8 AS ingresos_totales
			FROM equipos e
			LEFT JOIN detalles d ON d.equipo_id = e.id
			GROUP BY e.id, e.nombre
			ORDER BY veces_alquilado DESC
		`).Scan(&filas).Error
		data["equiposMasAlquilados"] = filas
	}

	if len(data) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errors": []map[string]string{{"message": "campo de consulta no soportado en Query"}},
		})
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}