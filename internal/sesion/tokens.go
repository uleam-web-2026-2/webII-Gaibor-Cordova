package sesion

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const Duracion = time.Hour

type Sesion struct {
	UsuarioID uint
	Nombre    string
	Rol       string
}

type datos struct {
	Nombre string `json:"nombre"`
	Rol    string `json:"rol"`
	jwt.RegisteredClaims
}

type Tokens struct {
	secreto []byte
}

func NuevosTokens(secreto string) *Tokens {
	return &Tokens{secreto: []byte(secreto)}
}

func (t Tokens) Emitir(u Usuario) (string, error) {
	ahora := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, datos{
		Nombre: u.Nombre,
		Rol:    u.Rol,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.Itoa(int(u.ID)),
			IssuedAt:  jwt.NewNumericDate(ahora),
			ExpiresAt: jwt.NewNumericDate(ahora.Add(Duracion)),
		},
	})
	return token.SignedString(t.secreto)
}

var ErrVencido = errors.New("el token está vencido")

func (t Tokens) Leer(texto string) (Sesion, error) {
	var d datos

	// AQUÍ ESTÁ LA CORRECCIÓN: _, err := en lugar de solo err :=
	_, err := jwt.ParseWithClaims(texto, &d,
		func(*jwt.Token) (any, error) { return t.secreto, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
	)
	if errors.Is(err, jwt.ErrTokenExpired) {
		return Sesion{}, ErrVencido
	}
	if err != nil {
		return Sesion{}, err
	}
	id, err := strconv.Atoi(d.Subject)
	if err != nil {
		return Sesion{}, err
	}
	return Sesion{UsuarioID: uint(id), Nombre: d.Nombre, Rol: d.Rol}, nil
}
