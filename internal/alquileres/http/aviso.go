package http

import (
	"context"
	"net/http"
	"strconv"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/services"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

type Avisos struct {
	mu      sync.Mutex
	canales map[string]map[chan services.Aviso]struct{}
	porRol  map[string]map[chan services.Aviso]struct{}
	tokens  *sesion.Tokens
	origen  string
}

func NuevosAvisos(tokens *sesion.Tokens, origen string) *Avisos {
	return &Avisos{
		canales: make(map[string]map[chan services.Aviso]struct{}),
		porRol:  make(map[string]map[chan services.Aviso]struct{}),
		tokens:  tokens,
		origen:  origen,
	}
}

func (a *Avisos) Enviar(quien string, av services.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for c := range a.canales[quien] {
		select {
		case c <- av:
		default: // conexión lenta: se pierde este aviso
		}
	}
}

func (a *Avisos) EnviarAlNegocio(av services.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for c := range a.porRol[sesion.RolOperario] {
		select {
		case c <- av:
		default: // conexión lenta: se pierde este aviso
		}
	}
}

func (a *Avisos) suscribir(quien, rol string) (chan services.Aviso, func()) {
	c := make(chan services.Aviso, 16)
	a.mu.Lock()
	if a.canales[quien] == nil {
		a.canales[quien] = make(map[chan services.Aviso]struct{})
	}
	a.canales[quien][c] = struct{}{}

	if a.porRol[rol] == nil {
		a.porRol[rol] = make(map[chan services.Aviso]struct{})
	}
	a.porRol[rol][c] = struct{}{}
	a.mu.Unlock()

	cancelar := func() {
		a.mu.Lock()
		delete(a.canales[quien], c)
		if len(a.canales[quien]) == 0 {
			delete(a.canales, quien)
		}
		delete(a.porRol[rol], c)
		if len(a.porRol[rol]) == 0 {
			delete(a.porRol, rol)
		}
		a.mu.Unlock()
	}
	return c, cancelar
}

func (a *Avisos) Conectar(w http.ResponseWriter, r *http.Request) {
	s, err := a.tokens.Leer(r.URL.Query().Get("token"))
	if err != nil {
		responderError(w, http.StatusUnauthorized, "sin sesión: falta el token o no es válido")
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{a.origen},
	})
	if err != nil {
		return // Accept ya respondió el error (403 si el origen no es el permitido)
	}
	defer conn.CloseNow()

	// La llave del mapa es el UsuarioID en texto, igual que en servicios.go
	quien := strconv.Itoa(int(s.UsuarioID))
	ch, cancelar := a.suscribir(quien, s.Rol)
	defer cancelar()

	// context.Background() evita que middleware.Timeout corte el WebSocket
	ctx := conn.CloseRead(context.Background())

	for {
		select {
		case <-ctx.Done():
			return
		case av := <-ch:
			if err := wsjson.Write(ctx, conn, av); err != nil {
				return
			}
		}
	}
}