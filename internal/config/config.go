package config

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Puerto      string
	ClaveFirma  string
	Origenes    []string
	CabeceraIP  string
	ProveedorIA string // "gemini" (por defecto) o "groq"
	IAKey       string // GEMINI_API_KEY
	GroqKey     string // GROQ_API_KEY
}

func Cargar() (*Config, error) {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, errors.New("DATABASE_URL no está definida en el archivo .env")
	}

	puerto := os.Getenv("PUERTO")
	if puerto == "" {
		puerto = os.Getenv("PORT")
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

	proveedor := strings.ToLower(strings.TrimSpace(os.Getenv("PROVEEDOR_IA")))
	if proveedor == "" {
		proveedor = "gemini"
	}

	return &Config{
		DatabaseURL: dbURL,
		Puerto:      puerto,
		ClaveFirma:  claveFirma,
		Origenes:    origenes,
		CabeceraIP:  os.Getenv("CABECERA_IP"),
		ProveedorIA: proveedor,
		IAKey:       strings.TrimSpace(os.Getenv("GEMINI_API_KEY")),
		GroqKey:     strings.TrimSpace(os.Getenv("GROQ_API_KEY")),
	}, nil
}