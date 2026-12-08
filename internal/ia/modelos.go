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
)

// Modelo abstrae cualquier proveedor de IA para desacoplar el negocio.
type Modelo interface {
	Completar(ctx context.Context, prompt string) (string, error)
}

// ElegirProveedor devuelve el adaptador configurado en PROVEEDOR_IA ("gemini" o "groq").
func ElegirProveedor(proveedor, geminiKey, groqKey string) Modelo {
	cliente := &http.Client{Timeout: 8 * time.Second}
	switch strings.ToLower(strings.TrimSpace(proveedor)) {
	case "groq":
		return &AdaptadorGroq{APIKey: groqKey, Client: cliente}
	default:
		return &AdaptadorGemini{APIKey: geminiKey, Client: cliente}
	}
}

// --- Adaptador Google Gemini ---
type AdaptadorGemini struct {
	APIKey string
	Client *http.Client
}

func (g *AdaptadorGemini) Completar(ctx context.Context, prompt string) (string, error) {
	if g.APIKey == "" {
		return "", errors.New("GEMINI_API_KEY no configurada")
	}
	cuerpo, _ := json.Marshal(map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"temperature":      0.2,
		},
	})

	url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-3.5-flash-lite:generateContent?key=" + g.APIKey
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(cuerpo))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	datos, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("gemini (%d): %s", resp.StatusCode, string(datos))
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
		return "", errors.New("respuesta inválida de Gemini")
	}
	return env.Candidates[0].Content.Parts[0].Text, nil
}

// --- Adaptador Groq ---
type AdaptadorGroq struct {
	APIKey string
	Client *http.Client
}

func (q *AdaptadorGroq) Completar(ctx context.Context, prompt string) (string, error) {
	if q.APIKey == "" {
		return "", errors.New("GROQ_API_KEY no configurada")
	}
	cuerpo, _ := json.Marshal(map[string]any{
		"model": "llama-3.3-70b-versatile",
		"messages": []map[string]string{
			{"role": "system", "content": "Responde exclusivamente en formato JSON válido."},
			{"role": "user", "content": prompt},
		},
		"response_format": map[string]string{"type": "json_object"},
		"temperature":     0.2,
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(cuerpo))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+q.APIKey)

	resp, err := q.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	datos, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("groq (%d): %s", resp.StatusCode, string(datos))
	}

	var env struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(datos, &env); err != nil || len(env.Choices) == 0 {
		return "", errors.New("respuesta inválida de Groq")
	}
	return env.Choices[0].Message.Content, nil
}