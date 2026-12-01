// Package api define las rutas HTTP del backend.
package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Pinger lo implementa el pool de Postgres; permite probar sin base real.
type Pinger interface {
	Ping(ctx context.Context) error
}

// NewRouter arma el servidor. gin.New evita el logger y el recovery por defecto
// para controlar qué se escribe en el log.
func NewRouter(db Pinger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	_ = r.SetTrustedProxies(nil)

	v1 := r.Group("/api/v1")
	v1.GET("/health", health(db))
	return r
}

func health(db Pinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			writeInfraError(c, "E503_DB", "La base de datos no responde", err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "db": "ok"})
	}
}
