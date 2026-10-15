package alquileres

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// seCayo dice si el manejador llegó a usar la base, que en las pruebas
// no existe. Sirve para dar un mensaje claro en lugar de un pánico.
func seCayo(t *testing.T, f func()) (cayo bool) {
	t.Helper()
	defer func() {
		if recover() != nil {
			cayo = true
		}
	}()
	f()
	return false
}

// Prueba de integración: arma el servidor entero (rutas, guardia y
// manejadores) y le envía cada petición SIN token.
func TestSinTokenLasRutasProtegidasResponden401(t *testing.T) {
	// Aquí están tus 3 rutas protegidas (las que exigen sesión o rol de operario)
	protegidas := []struct{ metodo, ruta, cuerpo string }{
		{"GET", "/alquileres", ""},
		{"POST", "/alquileres", `{"usuario_id": 1, "evento_id": 1}`},
		{"PATCH", "/alquileres/1/estado", `{"estado":"En Curso"}`},
	}

	servidor := enrutadorCon("") // "" significa que nadie inició sesión

	for _, p := range protegidas {
		peticion := httptest.NewRequest(p.metodo, p.ruta, strings.NewReader(p.cuerpo))
		grabadora := httptest.NewRecorder()

		cayo := seCayo(t, func() { servidor.ServeHTTP(grabadora, peticion) })

		if cayo {
			t.Errorf("%s %s sin token: el guardia no la detuvo y la "+
				"petición llegó hasta la base de datos", p.metodo, p.ruta)
			continue
		}

		if grabadora.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sin token: se esperaba 401 y llegó %d",
				p.metodo, p.ruta, grabadora.Code)
		}
	}
}
