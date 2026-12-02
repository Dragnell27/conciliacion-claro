// Package api define las rutas HTTP del backend.
package api

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"conciliacion-claro/backend/internal/auth"
	"conciliacion-claro/backend/internal/bancos"
	"conciliacion-claro/backend/internal/cargas"
	"conciliacion-claro/backend/internal/cierre"
	"conciliacion-claro/backend/internal/conciliacion"
	"conciliacion-claro/backend/internal/httpx"
)

// Pinger lo implementa el pool de Postgres; permite probar sin base real.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Deps reúne lo que el router necesita.
type Deps struct {
	DB           Pinger
	Auth         *auth.Handler
	Bancos       bancos.Handler
	Cargas       cargas.Handler
	Conciliacion conciliacion.Handler
	Cierre       cierre.Handler
	Origenes     []string // orígenes del navegador autorizados a escribir (protección CSRF)
	Proxies      []string // proxies de los que se acepta X-Forwarded-For (el servidor de Next)
}

const (
	maxCuerpo  = 1 << 20 // 1 MB para cualquier petición
	rutaCargar = "/api/v1/cargas"
)

// NewRouter arma el servidor. gin.New evita el logger por defecto para controlar qué se escribe en el log.
func NewRouter(d Deps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), cabecerasAPI(), limitarCuerpo(), exigirOrigen(d.Origenes), exigirUTF8())
	// La IP del cliente sale de X-Forwarded-For solo si la petición llega de un proxy de confianza
	// (el servidor de Next en la misma máquina). Sin esto, el límite de intentos de acceso sería
	// global y la auditoría registraría siempre la IP del proxy.
	if err := r.SetTrustedProxies(d.Proxies); err != nil {
		panic(fmt.Sprintf("proxies de confianza inválidos: %v", err))
	}

	v1 := r.Group("/api/v1")
	v1.GET("/health", health(d.DB))

	v1.POST("/auth/login", d.Auth.Login)
	conSesion := v1.Group("", d.Auth.RequiereSesion())
	conSesion.POST("/auth/logout", d.Auth.Logout)
	conSesion.GET("/auth/yo", d.Auth.Yo)

	conSesion.GET("/bancos", d.Auth.RequierePermiso(auth.VerBancos), d.Bancos.Listar)
	conSesion.GET("/bancos/:id", d.Auth.RequierePermiso(auth.VerBancos), d.Bancos.Obtener)
	conSesion.POST("/bancos", d.Auth.RequierePermiso(auth.EditarBancos), d.Bancos.Crear)
	conSesion.PUT("/bancos/:id", d.Auth.RequierePermiso(auth.EditarBancos), d.Bancos.Actualizar)

	conSesion.GET("/cargas", d.Auth.RequierePermiso(auth.VerCargas), d.Cargas.Listar)
	conSesion.GET("/cargas/:id", d.Auth.RequierePermiso(auth.VerCargas), d.Cargas.Obtener)
	conSesion.POST("/cargas", d.Auth.RequierePermiso(auth.CargarFuentes), d.Cargas.Cargar)
	conSesion.POST("/cargas/:id/confirmar", d.Auth.RequierePermiso(auth.CargarFuentes), d.Cargas.Confirmar)
	conSesion.POST("/cargas/:id/descartar", d.Auth.RequierePermiso(auth.CargarFuentes), d.Cargas.Descartar)

	ver := d.Auth.RequierePermiso(auth.VerConciliacion)
	conSesion.GET("/conciliacion", ver, d.Conciliacion.Ultima)
	conSesion.POST("/conciliacion/ejecutar", d.Auth.RequierePermiso(auth.Conciliar), d.Conciliacion.Ejecutar)

	gestionar := d.Auth.RequierePermiso(auth.GestionarExcepcion)
	conSesion.GET("/excepciones", ver, d.Conciliacion.Excepciones)
	conSesion.GET("/excepciones/:id", ver, d.Conciliacion.Excepcion)
	conSesion.POST("/excepciones/:id/comentarios", gestionar, d.Conciliacion.Comentar)
	conSesion.POST("/excepciones/:id/tomar", gestionar, d.Conciliacion.Tomar)
	conSesion.POST("/excepciones/:id/resolver", gestionar, d.Conciliacion.Resolver)

	registrar := d.Auth.RequierePermiso(auth.RegistrarRetencion)
	conSesion.GET("/retenciones", ver, d.Conciliacion.Retenciones)
	conSesion.POST("/retenciones", registrar, d.Conciliacion.RegistrarRetencion)
	conSesion.POST("/retenciones/importar", registrar, d.Conciliacion.ImportarRetenciones)
	conSesion.DELETE("/retenciones/:id", registrar, d.Conciliacion.EliminarRetencion)

	conSesion.GET("/feriados", ver, d.Conciliacion.Feriados)
	conSesion.POST("/feriados", d.Auth.RequierePermiso(auth.EditarFeriados), d.Conciliacion.GuardarFeriado)
	conSesion.DELETE("/feriados/:fecha", d.Auth.RequierePermiso(auth.EditarFeriados), d.Conciliacion.EliminarFeriado)

	preparar := d.Auth.RequierePermiso(auth.PrepararCierre)
	conSesion.GET("/cierre", ver, d.Cierre.Estado)
	conSesion.POST("/cierre/preparar", preparar, d.Cierre.Preparar)
	conSesion.POST("/cierre/factura", preparar, d.Cierre.RegistrarFactura)
	conSesion.POST("/cierre/documentos/:id/aprobar", d.Auth.RequierePermiso(auth.AprobarCierre), d.Cierre.Aprobar)
	conSesion.POST("/cierre/documentos/:id/anular", d.Auth.RequierePermiso(auth.AnularCierre), d.Cierre.Anular)
	conSesion.GET("/cierre/documentos/:id/archivo", ver, d.Cierre.Archivo)
	return r
}

func health(db Pinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			httpx.WriteInfraError(c, "E503_DB", "La base de datos no responde", err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "db": "ok"})
	}
}

// cabecerasAPI evita que respuestas con datos del usuario se guarden en cachés.
func cabecerasAPI() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	}
}

// limitarCuerpo corta cualquier cuerpo de más de 1 MB, salvo la subida de archivos (25 MB y algo
// de margen para los campos del formulario multipart).
func limitarCuerpo() gin.HandlerFunc {
	return func(c *gin.Context) {
		max := int64(maxCuerpo)
		if c.Request.Method == http.MethodPost && c.FullPath() == rutaCargar {
			max = cargas.MaxArchivo + 1<<20
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)
		c.Next()
	}
}

// exigirUTF8 rechaza cuerpos JSON que no sean UTF-8 válido. Sin esto, el decodificador de Go
// reemplaza en silencio los bytes inválidos por "�" y el texto se guarda dañado (por ejemplo, una
// "ó" enviada en Windows-1252 desde una herramienta mal configurada).
func exigirUTF8() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body == nil || !strings.HasPrefix(c.ContentType(), "application/json") {
			c.Next()
			return
		}
		cuerpo, err := io.ReadAll(c.Request.Body)
		if err != nil {
			httpx.WriteError(c, http.StatusRequestEntityTooLarge, "E413_CUERPO", "La solicitud es demasiado grande.")
			return
		}
		if !utf8.Valid(cuerpo) {
			httpx.WriteError(c, http.StatusBadRequest, "E400_CODIFICACION", "El texto tiene caracteres con una codificación no válida. Escríbelo de nuevo.")
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(cuerpo))
		c.Next()
	}
}

// exigirOrigen rechaza escrituras (POST, PUT, PATCH, DELETE) cuyo Origin no sea uno de los autorizados.
// Junto con la cookie SameSite=Strict cubre el CSRF: los navegadores siempre envían Origin al escribir.
func exigirOrigen(permitidos []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		if !slices.Contains(permitidos, c.GetHeader("Origin")) {
			httpx.WriteError(c, http.StatusForbidden, "E403_ORIGEN", "La solicitud no viene de la aplicación.")
			return
		}
		c.Next()
	}
}
