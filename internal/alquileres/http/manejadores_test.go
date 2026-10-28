package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/services"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

// Usamos el rol operario porque es el que tiene permisos para cambiar estados en EquipRent
const rolDePrueba = sesion.RolOperario

var tokensDePrueba = sesion.NuevosTokens("secreto-solo-de-las-pruebas")

// mockRepo es un simulacro falso que implementa la interfaz AlquilerRepository
// Esto nos permite probar la capa HTTP sin tocar la base de datos
type mockRepo struct{}

func (m *mockRepo) ObtenerTodos() ([]alquileres.Alquiler, error)      { return nil, nil }
func (m *mockRepo) Crear(a *alquileres.Alquiler) error                { return nil }
func (m *mockRepo) ObtenerPorID(id int) (*alquileres.Alquiler, error) { return nil, nil }
func (m *mockRepo) Guardar(a *alquileres.Alquiler) error              { return nil }

// enrutadorCon arma el servidor de prueba simulando una sesión iniciada con nuestra arquitectura de capas
func enrutadorCon(rol string) http.Handler {
	r := chi.NewRouter()

	// 1. Instanciamos el repositorio falso
	repoPrueba := &mockRepo{}
	// 2. Instanciamos el servicio pasándole el repositorio falso
	servicioPrueba := services.NuevoServicio(repoPrueba)

	// 3. Inicializamos el manejador usando el nuevo constructor que SOLO recibe el servicio
	manejador := NuevoManejador(servicioPrueba)
	manejador.Rutas(r, tokensDePrueba)

	if rol == "" {
		return r
	}

	token, err := tokensDePrueba.Emitir(
		sesion.Usuario{ID: 1, Nombre: "Juan Operario", Rol: rol})
	if err != nil {
		panic(err)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, p *http.Request) {
		p.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, p)
	})
}

// enrutador por defecto usa el rol con permisos (Operario)
func enrutador() http.Handler {
	return enrutadorCon(rolDePrueba)
}

func TestCrearAlquiler(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
		codigo int
	}{
		{
			nombre: "JSON roto responde 400",
			cuerpo: `{"usuario_id": 3, "evento_id": 1, "total": }`,
			codigo: http.StatusBadRequest,
		},
		{
			nombre: "JSON completamente vacío responde 400",
			cuerpo: ``,
			codigo: http.StatusBadRequest,
		},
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

func TestActualizarEstadoConIDQueNoEsNumeroResponde400(t *testing.T) {
	peticion := httptest.NewRequest(http.MethodPatch, "/alquileres/abc/estado", strings.NewReader(`{"estado": "Reservado"}`))
	grabadora := httptest.NewRecorder()
	enrutador().ServeHTTP(grabadora, peticion)

	if grabadora.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400 y llegó %d", grabadora.Code)
	}
}

func TestActualizarEstadoConJSONRotoResponde400(t *testing.T) {
	peticion := httptest.NewRequest(http.MethodPatch, "/alquileres/1/estado", strings.NewReader(`{"estado": `))
	grabadora := httptest.NewRecorder()
	enrutador().ServeHTTP(grabadora, peticion)

	if grabadora.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400 y llegó %d", grabadora.Code)
	}
}

func TestCambiarEstadoConRolClienteResponde403(t *testing.T) {
	peticion := httptest.NewRequest(http.MethodPatch, "/alquileres/1/estado", strings.NewReader(`{"estado": "En Curso"}`))
	grabadora := httptest.NewRecorder()

	// Simulamos petición con rol "Cliente" (no autorizado para despachar/cambiar estado)
	enrutadorCon("Cliente").ServeHTTP(grabadora, peticion)

	if grabadora.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 Forbidden para rol Cliente y llegó %d", grabadora.Code)
	}
}
