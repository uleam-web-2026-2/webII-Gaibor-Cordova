package pedidos // el MISMO paquete que manejadores.go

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
	(&Manejador{DB: nil}).Rutas(r)
	return r
}

func TestCrear(t *testing.T) {
	casos := []struct {
		nombre string // lo que imprime go test -v
		cuerpo string // el JSON que se envía
		codigo int    // el código que SU manejador devuelve
	}{
		{
			nombre: "JSON roto responde 400",
			cuerpo: `{"descripcion": "Café", "estado": }`, // JSON mal formado
			codigo: http.StatusBadRequest,
		},
		{
			nombre: "estado inventado responde 422",
			cuerpo: `{"descripcion": "Café", "estado": "volando"}`, // asumo que "volando" no es válido
			codigo: http.StatusUnprocessableEntity,
		},
		{
			nombre: "descripción vacía responde 422 (tu regla propia)",
			cuerpo: `{"descripcion": "   ", "estado": "pendiente"}`, // asumo que "pendiente" es válido
			codigo: http.StatusUnprocessableEntity,
		},
		{
			nombre: "falta campo descripción responde 422",
			cuerpo: `{"estado": "pendiente"}`,
			codigo: http.StatusUnprocessableEntity,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			peticion := httptest.NewRequest(http.MethodPost, "/pedidos", strings.NewReader(caso.cuerpo))
			grabadora := httptest.NewRecorder()

			enrutador().ServeHTTP(grabadora, peticion)

			if grabadora.Code != caso.codigo {
				t.Fatalf("se esperaba %d y llegó %d con cuerpo %s",
					caso.codigo, grabadora.Code, grabadora.Body.String())
			}
		})
	}
}

// El id de la ruta se valida antes de consultar en tu código (en la función leerID).
func TestVerUnoConIDQueNoEsNumeroResponde400(t *testing.T) {
	peticion := httptest.NewRequest(http.MethodGet, "/pedidos/abc", nil)
	grabadora := httptest.NewRecorder()

	enrutador().ServeHTTP(grabadora, peticion)

	if grabadora.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400 y llegó %d", grabadora.Code)
	}
}
