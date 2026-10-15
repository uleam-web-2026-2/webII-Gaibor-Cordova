package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

// Config almacena las variables de entorno
type Config struct {
	DatabaseURL string
	Puerto      string
	ClaveFirma  string // NUEVO CAMPO AGREGADO
}

// Cargar lee el archivo .env y devuelve la configuración
func Cargar() (*Config, error) {
	// Intenta cargar el archivo .env (si existe en modo local)
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, errors.New("DATABASE_URL no está definida en el archivo .env")
	}

	puerto := os.Getenv("PUERTO")
	if puerto == "" {
		puerto = "3000" // Puerto por defecto si no se especifica
	}

	// LEEMOS LA CLAVE DEL TOKEN
	claveFirma := os.Getenv("CLAVE_FIRMA")
	if claveFirma == "" {
		return nil, errors.New("CLAVE_FIRMA no está definida en el archivo .env")
	}

	return &Config{
		DatabaseURL: dbURL,
		Puerto:      puerto,
		ClaveFirma:  claveFirma, // LO GUARDAMOS EN LA CONFIGURACIÓN
	}, nil
}
