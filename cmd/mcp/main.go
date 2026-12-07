package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/config"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id"`
	Result  any    `json:"result,omitempty"`
	Error   any    `json:"error,omitempty"`
}

func main() {
	cfg, err := config.Cargar()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error de configuración:", err)
		os.Exit(1)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error conectando a PostgreSQL:", err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		linea := strings.TrimSpace(scanner.Text())
		if linea == "" {
			continue
		}

		var req rpcRequest
		if err := json.Unmarshal([]byte(linea), &req); err != nil {
			continue
		}

		if req.ID == nil {
			continue
		}

		resp := manejarPeticion(db, req)
		salida, _ := json.Marshal(resp)
		fmt.Println(string(salida))
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error leyendo entrada estándar:", err)
		os.Exit(1)
	}
}

func manejarPeticion(db *gorm.DB, req rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "equiprent-mcp",
					"version": "1.0.0",
				},
			},
		}

	case "tools/list":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"tools": []map[string]any{
					{
						"name":        "listar_equipos",
						"description": "Obtiene el catálogo de equipos disponibles para alquiler en EquipRent con tarifa diaria y depósito de garantía.",
						"inputSchema": map[string]any{
							"type":       "object",
							"properties": map[string]any{},
						},
					},
					{
						"name":        "consultar_alquileres",
						"description": "Consulta los alquileres registrados en EquipRent, incluyendo su estado actual y monto total.",
						"inputSchema": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"estado": map[string]any{
									"type":        "string",
									"description": "Filtrar opcionalmente por estado (Solicitado, Reservado, Pagado, En curso, Devuelto)",
								},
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

		texto, err := ejecutarHerramienta(db, params.Name, params.Arguments)
		if err != nil {
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"content": []map[string]string{{"type": "text", "text": "Error: " + err.Error()}},
					"isError": true,
				},
			}
		}

		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]string{{"type": "text", "text": texto}},
			},
		}

	default:
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: map[string]any{
				"code":    -32601,
				"message": "método no soportado: " + req.Method,
			},
		}
	}
}

func ejecutarHerramienta(db *gorm.DB, nombre string, args map[string]any) (string, error) {
	switch nombre {
	case "listar_equipos":
		var equipos []alquileres.Equipo
		if err := db.Find(&equipos).Error; err != nil {
			return "", err
		}
		b, _ := json.MarshalIndent(equipos, "", "  ")
		return string(b), nil

	case "consultar_alquileres":
		var lista []alquileres.Alquiler
		q := db.Order("id desc").Limit(20)
		if est, ok := args["estado"].(string); ok && strings.TrimSpace(est) != "" {
			q = q.Where("estado = ?", strings.TrimSpace(est))
		}
		if err := q.Find(&lista).Error; err != nil {
			return "", err
		}
		b, _ := json.MarshalIndent(lista, "", "  ")
		return string(b), nil

	default:
		return "", fmt.Errorf("herramienta desconocida: %s", nombre)
	}
}