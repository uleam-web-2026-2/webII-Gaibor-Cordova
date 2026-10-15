package alquileres

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// Máquina de estados de EquipRent
var siguientes = map[string][]string{
	"Cotizacion": {"Reservado", "Cancelado"},
	"Reservado":  {"En Curso", "Cancelado"},
	"En Curso":   {"Finalizado"},
	"Finalizado": {},
	"Cancelado":  {},
}

func puedePasar(de, a string) bool {
	return slices.Contains(siguientes[de], a)
}

func (h *Handler) CambiarEstado(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		http.Error(w, "el id debe ser un número entero positivo", http.StatusBadRequest)
		return
	}

	var pedido struct {
		Estado string `json:"estado"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		http.Error(w, "el cuerpo no es JSON válido", http.StatusBadRequest)
		return
	}

	_, existe := siguientes[pedido.Estado]
	if !existe {
		http.Error(w, "estado no permitido: "+pedido.Estado, http.StatusUnprocessableEntity)
		return
	}

	var t Alquiler
	err = h.DB.First(&t, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "no existe el alquiler", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "no se pudo leer", http.StatusInternalServerError)
		return
	}

	if !puedePasar(t.Estado, pedido.Estado) {
		http.Error(w, "de "+t.Estado+" no se puede pasar a "+pedido.Estado, http.StatusUnprocessableEntity)
		return
	}

	t.Estado = pedido.Estado
	if err := h.DB.Save(&t).Error; err != nil {
		http.Error(w, "no se pudo guardar", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}
