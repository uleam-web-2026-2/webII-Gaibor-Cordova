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

	return &Config{
		DatabaseURL: dbURL,
		Puerto:      puerto,
	}, nil
}
