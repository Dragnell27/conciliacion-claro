// Package config lee la configuración del backend desde variables de entorno.
package config

import (
	"errors"
	"os"
)

// Config reúne los valores que el backend necesita para arrancar.
type Config struct {
	Port        string
	DatabaseURL string
}

// Load lee el entorno. DATABASE_URL es obligatoria; PORT vale 8090 por defecto.
func Load() (Config, error) {
	c := Config{Port: os.Getenv("PORT"), DatabaseURL: os.Getenv("DATABASE_URL")}
	if c.Port == "" {
		c.Port = "8090"
	}
	if c.DatabaseURL == "" {
		return Config{}, errors.New("falta la variable de entorno DATABASE_URL")
	}
	return c, nil
}
