package respuesta

import (
	"encoding/json"
	"net/http"
)

// JSON envía una respuesta exitosa en formato JSON con la cabecera correcta
func JSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// Error envía un mensaje de error estructurado en formato JSON (ideal para el frontend)
func Error(w http.ResponseWriter, statusCode int, mensaje string) {
	JSON(w, statusCode, map[string]string{"error": mensaje})
}
