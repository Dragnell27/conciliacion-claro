// Package config lee la configuración del backend desde variables de entorno.
package config

import (
	"errors"
	"os"
	"strings"
)

// Config reúne los valores que el backend necesita para arrancar.
type Config struct {
	Port         string
	DatabaseURL  string
	Origenes     []string // orígenes del navegador autorizados a escribir
	CookieSegura bool     // true cuando se sirve por HTTPS
	CargasDir    string   // carpeta donde se conservan los archivos originales cargados
}

// Load lee el entorno. DATABASE_URL es obligatoria. Por defecto: PORT 8090 y orígenes locales del frontend.
func Load() (Config, error) {
	c := Config{
		Port:         os.Getenv("PORT"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		CookieSegura: os.Getenv("COOKIE_SECURE") == "true",
		CargasDir:    os.Getenv("CARGAS_DIR"),
	}
	if c.Port == "" {
		c.Port = "8090"
	}
	if c.CargasDir == "" {
		c.CargasDir = "data/cargas"
	}
	if c.DatabaseURL == "" {
		return Config{}, errors.New("falta la variable de entorno DATABASE_URL")
	}
	origenes := os.Getenv("ALLOWED_ORIGINS")
	if origenes == "" {
		origenes = "http://127.0.0.1:3010,http://localhost:3010"
	}
	for _, o := range strings.Split(origenes, ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.Origenes = append(c.Origenes, o)
		}
	}
	return c, nil
}
