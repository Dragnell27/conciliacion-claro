package httpx

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteError responde con el formato estándar de error: código estable y mensaje apto para mostrar.
func WriteError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": errorBody{Code: code, Message: message}})
}

// WriteInfraError responde un fallo de infraestructura (base, red, driver) sin
// exponer el error: mensaje fijo con una referencia corta "(ref: xxxxxxxx)". El
// detalle completo, con la misma referencia, queda solo en el log del servidor.
func WriteInfraError(c *gin.Context, code, message string, err error) {
	ref := newErrorRef()
	log.Printf("infra: ref=%s %s %s code=%s: %v", ref, c.Request.Method, c.Request.URL.Path, code, err)
	WriteError(c, http.StatusServiceUnavailable, code, fmt.Sprintf("%s (ref: %s)", message, ref))
}

func newErrorRef() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "00000000"
	}
	return hex.EncodeToString(b)
}
