package http

import (
	"encoding/json"
	"net/http"
)

// Función base que no se llama directamente desde el manejador
func responderError(w http.ResponseWriter, codigo int, mensaje string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": mensaje})
}

// Funciones específicas que el manejador sí llamará:

func errorServidor(w http.ResponseWriter, mensaje string) {
	responderError(w, http.StatusInternalServerError, mensaje)
}

func errorDatosInvalidos(w http.ResponseWriter, mensaje string) {
	responderError(w, http.StatusBadRequest, mensaje)
}

func manejarErrorCambioEstado(w http.ResponseWriter, err error) {
	switch err.Error() {
	case "estado_inexistente", "transicion_invalida":
		responderError(w, http.StatusUnprocessableEntity, err.Error())
	case "no_encontrado":
		responderError(w, http.StatusNotFound, "no existe el alquiler")
	default:
		responderError(w, http.StatusInternalServerError, "error al procesar el cambio de estado")
	}
}
