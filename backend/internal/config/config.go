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
	Host         string // interfaz donde escucha: 127.0.0.1 en desarrollo, 0.0.0.0 dentro de un contenedor
	MigracionURL string // usuario con permisos de DDL para las migraciones; si falta, DATABASE_URL
	DatabaseURL  string
	Origenes     []string // orígenes del navegador autorizados a escribir
	Proxies      []string // proxies de confianza para X-Forwarded-For
	CookieSegura bool     // true cuando se sirve por HTTPS
	CargasDir    string   // carpeta donde se conservan los archivos originales cargados
}

// Load lee el entorno. DATABASE_URL es obligatoria. Por defecto: PORT 8090 y orígenes locales del frontend.
func Load() (Config, error) {
	c := Config{
		Port:         os.Getenv("PORT"),
		Host:         os.Getenv("LISTEN_HOST"),
		MigracionURL: os.Getenv("MIGRATIONS_DATABASE_URL"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		CookieSegura: os.Getenv("COOKIE_SECURE") == "true",
		CargasDir:    os.Getenv("CARGAS_DIR"),
	}
	if c.Port == "" {
		c.Port = "8090"
	}
	if c.Host == "" {
		c.Host = "127.0.0.1"
	}
	if c.CargasDir == "" {
		c.CargasDir = "data/cargas"
	}
	if c.DatabaseURL == "" {
		return Config{}, errors.New("falta la variable de entorno DATABASE_URL")
	}
	if c.MigracionURL == "" {
		c.MigracionURL = c.DatabaseURL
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
	// Por defecto solo el propio equipo: el servidor de Next corre al lado del backend.
	proxies := os.Getenv("TRUSTED_PROXIES")
	if proxies == "" {
		proxies = "127.0.0.1,::1"
	}
	for _, p := range strings.Split(proxies, ",") {
		if p = strings.TrimSpace(p); p != "" {
			c.Proxies = append(c.Proxies, p)
		}
	}
	return c, nil
}
