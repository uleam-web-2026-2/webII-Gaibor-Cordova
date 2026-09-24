package pedidos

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

// TestCrear agrupa los casos de prueba para la ruta POST /pedidos.
// Cada fila de la tabla cuenta como un caso individual.
func TestCrear(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
		codigo int
	}{
		{
			// Caso 1: JSON mal formado
			nombre: "JSON roto responde 400",
			cuerpo: `{"descripcion": "Hamburguesa", "estado": `,
			codigo: http.StatusBadRequest,
		},
		{
			// Caso 2: Estado que no existe en el mapa estadosValidos
			nombre: "estado inventado responde 422",
			cuerpo: `{"descripcion": "Hamburguesa", "estado": "volando"}`,
			codigo: http.StatusUnprocessableEntity,
		},
		{
			// Caso 3: Tu regla de negocio propia
			nombre: "regla propia (descripcion vacia) responde 422",
			cuerpo: `{"descripcion": "   ", "estado": "pendiente"}`, // Asegúrate de usar un estado válido en tu sistema
			codigo: http.StatusUnprocessableEntity,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			peticion := httptest.NewRequest(http.MethodPost, "/pedidos", strings.NewReader(caso.cuerpo))
			grabadora := httptest.NewRecorder()

			enrutador().ServeHTTP(grabadora, peticion)

			if grabadora.Code != caso.codigo {
				t.Fatalf("se esperaba %d y llegó %d con cuerpo %s", caso.codigo, grabadora.Code, grabadora.Body.String())
			}
		})
	}
}

// Caso 4: Validar leerID en GET
func TestVerUnoConIDQueNoEsNumeroResponde400(t *testing.T) {
	peticion := httptest.NewRequest(http.MethodGet, "/pedidos/abc", nil)
	grabadora := httptest.NewRecorder()
	enrutador().ServeHTTP(grabadora, peticion)
	
	if grabadora.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400 y llegó %d", grabadora.Code)
	}
}

// Caso 5: Validar leerID en DELETE (Para completar los 5 casos requeridos sin usar la base)
func TestBorrarConIDQueNoEsNumeroResponde400(t *testing.T) {
	peticion := httptest.NewRequest(http.MethodDelete, "/pedidos/abc", nil)
	grabadora := httptest.NewRecorder()
	enrutador().ServeHTTP(grabadora, peticion)
	
	if grabadora.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400 y llegó %d", grabadora.Code)
	}
}