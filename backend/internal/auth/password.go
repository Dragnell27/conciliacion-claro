package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

const (
	bcryptCost   = 12
	claveMinima  = 12
	claveMaxByte = 72 // bcrypt ignora lo que pase de 72 bytes: se rechaza en vez de truncar en silencio.
)

// ErrClaveDebil se devuelve cuando la clave no cumple la política mínima.
var ErrClaveDebil = errors.New("la clave debe tener entre 12 y 72 caracteres")

// ValidarClave aplica la política: longitud mínima de 12 y máxima de 72 bytes.
func ValidarClave(clave string) error {
	if len(clave) < claveMinima || len(clave) > claveMaxByte {
		return ErrClaveDebil
	}
	return nil
}

// HashClave genera el hash bcrypt de la clave.
func HashClave(clave string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(clave), bcryptCost)
	return string(h), err
}

// ClaveCorrecta compara la clave con su hash en tiempo constante.
func ClaveCorrecta(hash, clave string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(clave)) == nil
}

// hashSenuelo se compara cuando el usuario no existe, para que responder a un usuario
// inexistente tarde lo mismo que a uno existente con clave errónea.
var hashSenuelo, _ = bcrypt.GenerateFromPassword([]byte("senuelo-sin-uso"), bcryptCost)
