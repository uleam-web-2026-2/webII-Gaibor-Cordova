package pedidos

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/webII-Gaibor-Alcivar/internal/respuesta" // CAMBIA "tu-modulo" POR EL TUYO
)

type Manejador struct{ DB *gorm.DB }

func (m *Manejador) Rutas(r chi.Router) {
	r.Post("/pedidos", m.crear)
	r.Get("/pedidos", m.listar)
	r.Get("/pedidos/{id}", m.verUno)
	r.Put("/pedidos/{id}", m.actualizar)
	r.Delete("/pedidos/{id}", m.borrar)
	
	
	r.Get("/mesas", m.listarMesas)
}

func leerID(w http.ResponseWriter, r *http.Request) (uint, bool) {
	n, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || n <= 0 {
		respuesta.Error(w, http.StatusBadRequest, "id_invalido", "El id debe ser numérico y positivo")
		return 0, false
	}
	return uint(n), true
}

func (m *Manejador) crear(w http.ResponseWriter, r *http.Request) {
	var p Pedido
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "JSON roto")
		return
	}
	p.ID = 0

	if !estadosValidos[p.Estado] {
		respuesta.Error(w, http.StatusUnprocessableEntity, "estado_invalido", "Estado no válido")
		return
	}

	
	if strings.TrimSpace(p.Descripcion) == "" {
		respuesta.Error(w, http.StatusUnprocessableEntity, "regla_negocio", "La descripción es obligatoria")
		return
	}

	if err := m.DB.Debug().Create(&p).Error; err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_bd", "No se pudo guardar")
		return
	}
	respuesta.Exito(w, http.StatusCreated, p)
}

func (m *Manejador) listar(w http.ResponseWriter, r *http.Request) {
	var lista []Pedido
	consulta := m.DB.Debug()
	
	
	estado := r.URL.Query().Get("estado")
	if estado != "" {
		consulta = consulta.Where("estado = ?", estado)
	}

	if err := consulta.Find(&lista).Error; err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_bd", "Error al listar")
		return
	}
	respuesta.Exito(w, http.StatusOK, lista)
}

func (m *Manejador) verUno(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok { return }

	var p Pedido
	if err := m.DB.First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respuesta.Error(w, http.StatusNotFound, "no_encontrado", "Pedido no existe")
			return
		}
		respuesta.Error(w, http.StatusInternalServerError, "error_bd", "Error de base de datos")
		return
	}
	respuesta.Exito(w, http.StatusOK, p)
}

func (m *Manejador) actualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok { return }

	var datosNuevos Pedido
	if err := json.NewDecoder(r.Body).Decode(&datosNuevos); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "JSON roto")
		return
	}

	if !estadosValidos[datosNuevos.Estado] {
		respuesta.Error(w, http.StatusUnprocessableEntity, "estado_invalido", "Estado no válido")
		return
	}

	
	var p Pedido
	if err := m.DB.First(&p, id).Error; err != nil {
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "Pedido no existe")
		return
	}

	p.Descripcion = datosNuevos.Descripcion
	p.Estado = datosNuevos.Estado
	
	if err := m.DB.Save(&p).Error; err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_bd", "No se pudo actualizar")
		return
	}
	respuesta.Exito(w, http.StatusOK, p)
}

func (m *Manejador) borrar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok { return }

	res := m.DB.Delete(&Pedido{}, id)
	if res.Error != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_bd", "Error al borrar")
		return
	}
	if res.RowsAffected == 0 {
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "Pedido no existe o conflicto de foránea")
		return
	}
	respuesta.Exito(w, http.StatusOK, map[string]string{"mensaje": "Borrado con éxito"})
}


func (m *Manejador) listarMesas(w http.ResponseWriter, r *http.Request) {
	var lista []Mesa
	
	if err := m.DB.Debug().Preload("Pedidos").Find(&lista).Error; err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_bd", "Error al listar")
		return
	}
	respuesta.Exito(w, http.StatusOK, lista)
}