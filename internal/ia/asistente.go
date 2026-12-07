package ia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
)

type Asistente struct {
	DB     *gorm.DB
	APIKey string
	Client *http.Client
}

func NuevoAsistente(db *gorm.DB, apiKey string) *Asistente {
	return &Asistente{
		DB:     db,
		APIKey: strings.TrimSpace(apiKey),
		Client: &http.Client{Timeout: 20 * time.Second},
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
	if a.APIKey == "" {
		return nil, errors.New("GEMINI_API_KEY no configurada en el servidor")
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

	cuerpoReq, _ := json.Marshal(map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"temperature":      0.2,
		},
	})

	url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-3.5-flash-lite:generateContent?key=" + a.APIKey
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(cuerpoReq))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error conectando con Gemini: %w", err)
	}
	defer resp.Body.Close()

	datos, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("error de Gemini (%d): %s", resp.StatusCode, string(datos))
	}

	var env struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(datos, &env); err != nil || len(env.Candidates) == 0 || len(env.Candidates[0].Content.Parts) == 0 {
		return nil, errors.New("respuesta vacía o inválida del modelo IA")
	}

	textoJSON := strings.TrimSpace(env.Candidates[0].Content.Parts[0].Text)
	textoJSON = strings.TrimPrefix(textoJSON, "```json")
	textoJSON = strings.TrimSuffix(textoJSON, "```")

	var resultado RespuestaRecomendacion
	if err := json.Unmarshal([]byte(strings.TrimSpace(textoJSON)), &resultado); err != nil {
		return nil, fmt.Errorf("no se pudo interpretar el JSON de IA: %w", err)
	}
	return &resultado, nil
}
