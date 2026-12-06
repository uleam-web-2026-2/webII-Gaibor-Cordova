package services

import (
	"errors"
	"testing"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
)

type avisoEnviado struct {
	quien string
	av    Aviso
}

type avisadorFalso struct {
	enviados []avisoEnviado
}

func (a *avisadorFalso) Enviar(quien string, av Aviso) {
	a.enviados = append(a.enviados, avisoEnviado{quien: quien, av: av})
}

type repoFalsoAviso struct {
	alquileres map[int]*alquileres.Alquiler
}

func (r *repoFalsoAviso) ObtenerTodos() ([]alquileres.Alquiler, error) { return nil, nil }
func (r *repoFalsoAviso) Crear(a *alquileres.Alquiler) error           { return nil }
func (r *repoFalsoAviso) ObtenerPorID(id int) (*alquileres.Alquiler, error) {
	a, ok := r.alquileres[id]
	if !ok {
		return nil, errors.New("no_encontrado")
	}
	copia := *a
	return &copia, nil
}
func (r *repoFalsoAviso) Guardar(a *alquileres.Alquiler) error {
	copia := *a
	r.alquileres[int(a.ID)] = &copia
	return nil
}

func TestCambiarEstadoAvisaAlDueno(t *testing.T) {
	alq := &alquileres.Alquiler{UsuarioID: 7, Estado: "Cotizacion"}
	alq.ID = 10

	repo := &repoFalsoAviso{alquileres: map[int]*alquileres.Alquiler{10: alq}}
	avisos := &avisadorFalso{}

	svc := NuevoServicio(repo)
	svc.AvisarCon(avisos)

	_, err := svc.CambiarEstado(10, "Reservado")
	if err != nil {
		t.Fatalf("no se esperaba error y llegó: %v", err)
	}

	if len(avisos.enviados) != 1 {
		t.Fatalf("se esperaba 1 aviso y se enviaron %d", len(avisos.enviados))
	}

	env := avisos.enviados[0]
	if env.quien != "7" {
		t.Errorf("se esperaba avisar a '7' y se avisó a %q", env.quien)
	}
	if env.av.Tipo != "estado_cambiado" || env.av.ID != 10 || env.av.Estado != "Reservado" {
		t.Errorf("aviso inesperado: %+v", env.av)
	}
}

func TestTransicionProhibidaNoAvisa(t *testing.T) {
	alq := &alquileres.Alquiler{UsuarioID: 7, Estado: "Cotizacion"}
	alq.ID = 10

	repo := &repoFalsoAviso{alquileres: map[int]*alquileres.Alquiler{10: alq}}
	avisos := &avisadorFalso{}

	svc := NuevoServicio(repo)
	svc.AvisarCon(avisos)

	_, err := svc.CambiarEstado(10, "Finalizado")
	if err == nil {
		t.Fatal("se esperaba error por transición inválida")
	}

	if len(avisos.enviados) != 0 {
		t.Fatalf("no debía avisar en transición prohibida, pero envió %d avisos", len(avisos.enviados))
	}
}

func (f *avisadorFalso) EnviarAlNegocio(av Aviso) {}