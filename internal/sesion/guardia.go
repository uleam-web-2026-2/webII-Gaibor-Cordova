package sesion

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type clave struct{}

func De(r *http.Request) (Sesion, bool) {
	s, ok := r.Context().Value(clave{}).(Sesion)
	return s, ok
}

func (t *Tokens) Autenticar(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cabecera := r.Header.Get("Authorization")
		texto, ok := strings.CutPrefix(cabecera, "Bearer ")
		if !ok {
			responder(w, http.StatusUnauthorized, "falta el token: inicie sesión en POST /login")
			return
		}
		s, err := t.Leer(texto)
		if errors.Is(err, ErrVencido) {
			responder(w, http.StatusUnauthorized, "el token está vencido: inicie sesión otra vez")
			return
		}
		if err != nil {
			responder(w, http.StatusUnauthorized, "el token no es válido")
			return
		}
		ctx := context.WithValue(r.Context(), clave{}, s)
		siguiente.ServeHTTP(w, r.WithContext(ctx))
	})
}

func SoloRol(rol string) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s, ok := De(r)
			if !ok || s.Rol != rol {
				responder(w, http.StatusForbidden, "solo el rol "+rol+" puede hacer esto")
				return
			}
			siguiente.ServeHTTP(w, r)
		})
	}
}

func responder(w http.ResponseWriter, codigo int, mensaje string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(map[string]string{"error": mensaje})
}
