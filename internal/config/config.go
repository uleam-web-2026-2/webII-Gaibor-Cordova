package config

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config almacena las variables de entorno
type Config struct {
	DatabaseURL string
	Puerto      string
	ClaveFirma  string
	Origenes    []string // Fronts permitidos para CORS y WebSocket
	CabeceraIP  string   // Cabecera con la IP real del cliente ("" en local, "CF-Connecting-IP" en Render)
	IAKey       string   // Clave API de Gemini para el asistente de recomendación
}

// Cargar lee el archivo .env y devuelve la configuración
func Cargar() (*Config, error) {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, errors.New("DATABASE_URL no está definida en el archivo .env")
	}

	puerto := os.Getenv("PUERTO")
	if puerto == "" {
		puerto = os.Getenv("PORT") // El puerto que asigna Render (10000)
	}
	if puerto == "" {
		puerto = "3000"
	}

	claveFirma := os.Getenv("CLAVE_FIRMA")
	if claveFirma == "" {
		return nil, errors.New("CLAVE_FIRMA no está definida en el archivo .env")
	}

	origenesEnv := os.Getenv("ORIGENES_PERMITIDOS")
	if origenesEnv == "" {
		origenesEnv = "http://localhost:5173"
	}
	var origenes []string
	for _, o := range strings.Split(origenesEnv, ",") {
		if limpio := strings.TrimSpace(o); limpio != "" {
			origenes = append(origenes, limpio)
		}
	}

	cabeceraIP := os.Getenv("CABECERA_IP")
	iaKey := os.Getenv("GEMINI_API_KEY")

	return &Config{
		DatabaseURL: dbURL,
		Puerto:      puerto,
		ClaveFirma:  claveFirma,
		Origenes:    origenes,
		CabeceraIP:  cabeceraIP,
		IAKey:       iaKey,
	}, nil
}
