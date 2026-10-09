package alquileres // el MISMO paquete que manejadores.go

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

// enrutador arma el servidor de prueba SIN base de datos (DB: nil).
func enrutador() http.Handler {
	r := chi.NewRouter()
	(&Handler{DB: nil}).Rutas(r)
	return r
}

func TestCrearAlquiler(t *testing.T) {
	casos := []struct {
		nombre string // lo que imprime go test -v
		cuerpo string // el JSON que se envía
		codigo int    // el código que SU manejador devuelve
	}{
		{
			nombre: "JSON roto responde 400",
			cuerpo: `{"usuario_id": 1, "total": }`, // JSON mal formado
			codigo: http.StatusBadRequest,
		},
		// Puedes agregar más casos aquí si añades validaciones manuales a tu handler
		// antes de la inserción en la base de datos.
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			peticion := httptest.NewRequest(http.MethodPost, "/alquileres", strings.NewReader(caso.cuerpo))
			grabadora := httptest.NewRecorder()

			enrutador().ServeHTTP(grabadora, peticion)

			if grabadora.Code != caso.codigo {
				t.Fatalf("se esperaba %d y llegó %d con cuerpo %s",
					caso.codigo, grabadora.Code, grabadora.Body.String())
			}
		})
	}
}

// El id de la ruta se valida con strconv.Atoi antes de buscar en la BD.
func TestActualizarEstadoConIDQueNoEsNumeroResponde400(t *testing.T) {
	// Intentamos hacer PATCH a /alquileres/abc/estado enviando un JSON válido
	peticion := httptest.NewRequest(http.MethodPatch, "/alquileres/abc/estado", strings.NewReader(`{"estado": "En Curso"}`))
	grabadora := httptest.NewRecorder()

	enrutador().ServeHTTP(grabadora, peticion)

	if grabadora.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400 y llegó %d", grabadora.Code)
	}
}

func TestActualizarEstadoConJSONRotoResponde400(t *testing.T) {
	// ID válido (1) pero enviamos un JSON mal formado en el PATCH
	peticion := httptest.NewRequest(http.MethodPatch, "/alquileres/1/estado", strings.NewReader(`{"estado": `))
	grabadora := httptest.NewRecorder()

	enrutador().ServeHTTP(grabadora, peticion)

	if grabadora.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400 y llegó %d", grabadora.Code)
	}
}