package ia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
)

var ErrProveedorNoDisponible = errors.New("el asistente de IA no está disponible en este momento")

type Asistente struct {
	DB     *gorm.DB
	Modelo Modelo
}

func NuevoAsistente(db *gorm.DB, modelo Modelo) *Asistente {
	return &Asistente{
		DB:     db,
		Modelo: modelo,
	}
}

type PeticionRecomendacion struct {
	TipoEvento  string  `json:"tipo_evento"`
	Asistentes  int     `json:"asistentes"`
	Dias        int     `json:"dias"`
	Presupuesto float64 `json:"presupuesto"`
	Descripcion string  `json:"descripcion"`
}

type ItemSugerido struct {
	EquipoID     uint    `json:"equipo_id"`
	Nombre       string  `json:"nombre"`
	Cantidad     int     `json:"cantidad"`
	TarifaDiaria float64 `json:"tarifa_diaria"`
	Subtotal     float64 `json:"subtotal"`
}

type RespuestaRecomendacion struct {
	Resumen       string         `json:"resumen"`
	Equipos       []ItemSugerido `json:"equipos"`
	TotalEstimado float64        `json:"total_estimado"`
	Consejo       string         `json:"consejo"`
}

func (a *Asistente) Recomendar(ctx context.Context, p PeticionRecomendacion) (*RespuestaRecomendacion, error) {
	if a.Modelo == nil {
		return nil, ErrProveedorNoDisponible
	}
	if p.Dias <= 0 {
		p.Dias = 1
	}

	var equipos []alquileres.Equipo
	if err := a.DB.WithContext(ctx).Find(&equipos).Error; err != nil {
		return nil, fmt.Errorf("error consultando catálogo: %w", err)
	}

	var catalogo strings.Builder
	for _, e := range equipos {
		fmt.Fprintf(&catalogo, "- ID: %d | Nombre: %s | Tarifa diaria: $%.2f | Depósito: $%.2f\n",
			e.ID, e.Nombre, e.TarifaDiaria, e.DepositoGarantia)
	}

	prompt := fmt.Sprintf(`Eres el asesor técnico de EquipRent (alquiler de equipos audiovisuales y para eventos).
Catálogo disponible en inventario:
%s
Solicitud del cliente:
- Tipo de evento: %s
- Asistentes estimados: %d
- Duración: %d días
- Presupuesto máximo: $%.2f
- Detalles adicionales: %s

Selecciona únicamente equipos del catálogo anterior que se ajusten al evento y presupuesto.
Responde EXCLUSIVAMENTE con un objeto JSON válido (sin bloques markdown, sin texto extra) con esta estructura exacta:
{
  "resumen": "breve explicación de la selección",
  "equipos": [
    {"equipo_id": 1, "nombre": "Nombre exacto", "cantidad": 1, "tarifa_diaria": 50.0, "subtotal": 50.0}
  ],
  "total_estimado": 50.0,
  "consejo": "recomendación logística breve"
}`, catalogo.String(), p.TipoEvento, p.Asistentes, p.Dias, p.Presupuesto, p.Descripcion)

	ctxIA, cancelar := context.WithTimeout(ctx, 6*time.Second)
	defer cancelar()

	textoJSON, err := a.Modelo.Completar(ctxIA, prompt)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrProveedorNoDisponible, err)
	}

	textoJSON = strings.TrimSpace(textoJSON)
	textoJSON = strings.TrimPrefix(textoJSON, "```json")
	textoJSON = strings.TrimSuffix(textoJSON, "```")

	var resultado RespuestaRecomendacion
	if err := json.Unmarshal([]byte(strings.TrimSpace(textoJSON)), &resultado); err != nil {
		return nil, fmt.Errorf("%w: respuesta inválida", ErrProveedorNoDisponible)
	}
	return &resultado, nil
}