package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/services"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

const origenDePrueba = "http://localhost:5173"

func servidorWS() (*httptest.Server, *Avisos) {
	avisos := NuevosAvisos(tokensDePrueba, origenDePrueba)
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", avisos.Conectar)
	return httptest.NewServer(mux), avisos
}

func urlWS(base, token string) string {
	u := strings.Replace(base, "http://", "ws://", 1) + "/ws"
	if token != "" {
		u += "?token=" + token
	}
	return u
}

func TestWebSocketSinTokenResponde401(t *testing.T) {
	srv, _ := servidorWS()
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, resp, err := websocket.Dial(ctx, urlWS(srv.URL, ""), &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{origenDePrueba}},
	})
	if err == nil {
		t.Fatal("se esperaba error al conectar sin token")
	}
	if resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401 y llegó %v", resp)
	}
}

func TestWebSocketDesdeOtroOrigenResponde403(t *testing.T) {
	srv, _ := servidorWS()
	defer srv.Close()

	token, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, resp, err := websocket.Dial(ctx, urlWS(srv.URL, token), &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{"http://malo.example"}},
	})
	if err == nil {
		t.Fatal("se esperaba error desde otro origen")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("se esperaba 403 y llegó %v", resp)
	}
}

func TestElAvisoLlegaSoloAlDueno(t *testing.T) {
	srv, avisos := servidorWS()
	defer srv.Close()

	tokenAna, _ := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolCliente})
	tokenEva, _ := tokensDePrueba.Emitir(sesion.Usuario{ID: 2, Nombre: "eva", Rol: sesion.RolCliente})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	opts := &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{origenDePrueba}},
	}

	connAna, _, err := websocket.Dial(ctx, urlWS(srv.URL, tokenAna), opts)
	if err != nil {
		t.Fatalf("ana no pudo conectar: %v", err)
	}
	defer connAna.CloseNow()

	connEva, _, err := websocket.Dial(ctx, urlWS(srv.URL, tokenEva), opts)
	if err != nil {
		t.Fatalf("eva no pudo conectar: %v", err)
	}
	defer connEva.CloseNow()

	// Enviamos un aviso solo para ana (ID "1")
	esperado := services.Aviso{Tipo: "estado_cambiado", ID: 10, Estado: "Reservado"}
	avisos.Enviar("1", esperado)

	// Ana debe recibirlo
	var recibido services.Aviso
	if err := wsjson.Read(ctx, connAna, &recibido); err != nil {
		t.Fatalf("ana no recibió el aviso: %v", err)
	}
	if recibido != esperado {
		t.Fatalf("ana recibió %+v, se esperaba %+v", recibido, esperado)
	}

	// Eva NO debe recibir nada en medio segundo
	ctxEva, cancelEva := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancelEva()
	var nada services.Aviso
	if err := wsjson.Read(ctxEva, connEva, &nada); err == nil {
		t.Fatalf("eva no debía recibir nada, pero recibió %+v", nada)
	}
}

func TestRetoAvisaALosQueAdministran(t *testing.T) {
	srv, avisos := servidorWS()
	defer srv.Close()

	tokenLuis, _ := tokensDePrueba.Emitir(sesion.Usuario{ID: 2, Nombre: "luis", Rol: sesion.RolOperario})
	tokenPedro, _ := tokensDePrueba.Emitir(sesion.Usuario{ID: 4, Nombre: "pedro", Rol: sesion.RolOperario})
	tokenAna, _ := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolCliente})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	opts := &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{origenDePrueba}},
	}

	connLuis, _, err := websocket.Dial(ctx, urlWS(srv.URL, tokenLuis), opts)
	if err != nil {
		t.Fatalf("luis no pudo conectar: %v", err)
	}
	defer connLuis.CloseNow()

	connPedro, _, err := websocket.Dial(ctx, urlWS(srv.URL, tokenPedro), opts)
	if err != nil {
		t.Fatalf("pedro no pudo conectar: %v", err)
	}
	defer connPedro.CloseNow()

	connAna, _, err := websocket.Dial(ctx, urlWS(srv.URL, tokenAna), opts)
	if err != nil {
		t.Fatalf("ana no pudo conectar: %v", err)
	}
	defer connAna.CloseNow()

	esperado := services.Aviso{Tipo: "alquiler_nuevo", ID: 15, Estado: "Cotizacion"}
	avisos.EnviarAlNegocio(esperado)

	var recLuis, recPedro services.Aviso
	if err := wsjson.Read(ctx, connLuis, &recLuis); err != nil {
		t.Fatalf("luis no recibió el aviso: %v", err)
	}
	if recLuis != esperado {
		t.Fatalf("luis recibió %+v, se esperaba %+v", recLuis, esperado)
	}

	if err := wsjson.Read(ctx, connPedro, &recPedro); err != nil {
		t.Fatalf("pedro no recibió el aviso: %v", err)
	}
	if recPedro != esperado {
		t.Fatalf("pedro recibió %+v, se esperaba %+v", recPedro, esperado)
	}

	ctxAna, cancelAna := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancelAna()
	var nada services.Aviso
	if err := wsjson.Read(ctxAna, connAna, &nada); err == nil {
		t.Fatalf("ana no debía recibir el aviso del negocio, pero recibió %+v", nada)
	}
}