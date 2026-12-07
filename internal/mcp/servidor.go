package mcp

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/services"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

type Manejador struct {
	Servicio *services.AlquilerServicio
	Tokens   *sesion.Tokens
}

type rpcReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResp struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id"`
	Result  any    `json:"result,omitempty"`
	Error   any    `json:"error,omitempty"`
}

func (m *Manejador) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	rawToken := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if rawToken == "" || rawToken == r.Header.Get("Authorization") {
		rawToken = r.URL.Query().Get("token")
	}
	if strings.TrimSpace(rawToken) == "" {
		http.Error(w, "401: token requerido", http.StatusUnauthorized)
		return
	}

	claims, err := m.Tokens.Leer(strings.TrimSpace(rawToken))
	if err != nil {
		http.Error(w, "401: token inválido", http.StatusUnauthorized)
		return
	}

	var req rpcReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if req.ID == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	resp := m.atender(claims, req)
	_ = json.NewEncoder(w).Encode(resp)
}

func (m *Manejador) atender(s sesion.Sesion, req rpcReq) rpcResp {
	switch req.Method {
	case "initialize":
		return rpcResp{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "equiprent-mcp", "version": "1.0.0"},
			},
		}

	case "tools/list":
		return rpcResp{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"tools": []map[string]any{
					{
						"name":        "mis_alquileres",
						"description": "Lista los alquileres visibles para el usuario autenticado (cliente ve solo los suyos; operario ve todos).",
						"inputSchema": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"estado": map[string]any{"type": "string", "description": "Filtro opcional por estado"},
							},
						},
					},
					{
						"name":        "ver_alquiler",
						"description": "Obtiene el detalle de un alquiler por su identificador.",
						"inputSchema": map[string]any{
							"type":     "object",
							"required": []string{"id"},
							"properties": map[string]any{
								"id": map[string]any{"type": "integer", "description": "ID del alquiler"},
							},
						},
					},
					{
						"name":        "cambiar_estado_alquiler",
						"description": "Cambia el estado de un alquiler (Reservado, En curso, Devuelto, Cancelado). Solo rol operario.",
						"inputSchema": map[string]any{
							"type":     "object",
							"required": []string{"id", "estado"},
							"properties": map[string]any{
								"id":     map[string]any{"type": "integer", "description": "ID del alquiler"},
								"estado": map[string]any{"type": "string", "description": "Nuevo estado"},
							},
						},
					},
				},
			},
		}

	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.Unmarshal(req.Params, &params)

		texto, err := m.ejecutar(s, params.Name, params.Arguments)
		resultado := "ok"
		if err != nil {
			resultado = err.Error()
		}
		slog.Info("mcp", "herramienta", params.Name, "usuario", s.Nombre, "resultado", resultado)

		if err != nil {
			return rpcResp{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"content": []map[string]string{{"type": "text", "text": err.Error()}},
					"isError": true,
				},
			}
		}
		return rpcResp{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]string{{"type": "text", "text": texto}},
			},
		}

	default:
		return rpcResp{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   map[string]any{"code": -32601, "message": "método no soportado"},
		}
	}
}

func (m *Manejador) ejecutar(s sesion.Sesion, nombre string, args map[string]any) (string, error) {
	switch nombre {
	case "mis_alquileres":
		lista, err := m.Servicio.ObtenerTodos()
		if err != nil {
			return "", err
		}
		if s.Rol != "operario" {
			var propios []any
			for _, a := range lista {
				if a.UsuarioID == s.UsuarioID {
					propios = append(propios, a)
				}
			}
			b, _ := json.Marshal(propios)
			return string(b), nil
		}
		b, _ := json.Marshal(lista)
		return string(b), nil

	case "ver_alquiler":
		idFloat, _ := args["id"].(float64)
		idBuscado := uint(idFloat)
		lista, err := m.Servicio.ObtenerTodos()
		if err != nil {
			return "", err
		}
		for _, a := range lista {
			if a.ID == idBuscado {
				if s.Rol != "operario" && a.UsuarioID != s.UsuarioID {
					return "", fmt.Errorf("403: no tienes permiso para ver este alquiler")
				}
				b, _ := json.Marshal(a)
				return string(b), nil
			}
		}
		return "", fmt.Errorf("404: alquiler no encontrado")

	case "cambiar_estado_alquiler":
		if s.Rol != "operario" {
			return "", fmt.Errorf("403: solo el rol operario puede cambiar el estado de un alquiler")
		}
		idFloat, _ := args["id"].(float64)
		estado, _ := args["estado"].(string)
		alq, err := m.Servicio.CambiarEstado(int(idFloat), estado)
		if err != nil {
			return "", fmt.Errorf("422: %w", err)
		}
		b, _ := json.Marshal(alq)
		return string(b), nil

	default:
		return "", fmt.Errorf("herramienta desconocida: %s", nombre)
	}
}