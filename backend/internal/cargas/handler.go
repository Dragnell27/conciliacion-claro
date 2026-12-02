package cargas

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"

	"conciliacion-claro/backend/internal/auth"
	"conciliacion-claro/backend/internal/httpx"
)

// MaxArchivo es el tamaño máximo de un archivo subido. El router permite este cuerpo solo en la ruta de carga.
const MaxArchivo = 25 << 20

// procesando limita cuántos archivos se leen y validan a la vez (protege la memoria del servidor).
var procesando = make(chan struct{}, 2)

// Handler expone los endpoints de cargas. La ruta ya exige sesión y permiso.
type Handler struct{ Store Store }

// Cargar recibe un archivo (multipart: banco_id, fuente, archivo), lo lee, lo valida y lo deja en borrador.
func (h Handler) Cargar(c *gin.Context) {
	// Se lee el formulario completo primero: así un cuerpo demasiado grande se reporta como tal
	// y no como un campo faltante.
	if err := c.Request.ParseMultipartForm(8 << 20); err != nil {
		var mb *http.MaxBytesError
		if errors.As(err, &mb) {
			httpx.WriteError(c, http.StatusRequestEntityTooLarge, "E413_ARCHIVO", "El archivo supera los 25 MB.")
			return
		}
		httpx.WriteError(c, http.StatusBadRequest, "E400_ARCHIVO", "Adjunta un archivo.")
		return
	}
	defer c.Request.MultipartForm.RemoveAll() //nolint:errcheck // limpieza de temporales
	fuente := c.PostForm("fuente")
	if fuente != "rcc" && fuente != "extracto" && fuente != "mayor" {
		httpx.WriteError(c, http.StatusBadRequest, "E400_FUENTE", "Elige qué archivo vas a cargar.")
		return
	}
	fh, err := c.FormFile("archivo")
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "E400_ARCHIVO", "Adjunta un archivo.")
		return
	}
	ctx := c.Request.Context()
	banco, err := h.Store.Banco(ctx, c.PostForm("banco_id"))
	if errors.Is(err, ErrNoEncontrado) || (err == nil && !banco.Activo) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "E422_BANCO", "Elige un banco activo.")
		return
	}
	if err != nil {
		httpx.WriteInfraError(c, "E503_CARGAS", "No se pudo preparar la carga", err)
		return
	}

	f, err := fh.Open()
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "E400_ARCHIVO", "No se pudo leer el archivo adjunto.")
		return
	}
	defer f.Close()
	datos, err := io.ReadAll(io.LimitReader(f, MaxArchivo+1))
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "E400_ARCHIVO", "No se pudo leer el archivo adjunto.")
		return
	}
	if len(datos) > MaxArchivo {
		httpx.WriteError(c, http.StatusRequestEntityTooLarge, "E413_ARCHIVO", "El archivo supera los 25 MB.")
		return
	}
	if len(datos) == 0 {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "E422_ARCHIVO", "El archivo está vacío.")
		return
	}

	// Leer y validar un archivo grande ocupa memoria: se procesan pocos a la vez.
	select {
	case procesando <- struct{}{}:
		defer func() { <-procesando }()
	default:
		httpx.WriteError(c, http.StatusServiceUnavailable, "E503_OCUPADO", "Hay otras cargas en proceso. Inténtalo de nuevo en un momento.")
		return
	}

	tabla, formato, err := Leer(datos)
	var r *Resultado
	if err == nil {
		switch fuente {
		case "rcc":
			r, err = ProcesarRCC(tabla)
		case "mayor":
			r, err = ProcesarMayor(tabla)
		default:
			texto := ""
			if banco.TextoExtracto != nil {
				texto = *banco.TextoExtracto
			}
			r, err = ProcesarExtracto(tabla, texto)
		}
	}
	var ea ErrArchivo
	if errors.As(err, &ea) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "E422_ARCHIVO", ea.Msg)
		return
	}
	if err != nil {
		httpx.WriteInfraError(c, "E503_CARGAS", "No se pudo leer el archivo", err)
		return
	}

	u, _ := auth.UsuarioActual(c)
	id, err := h.Store.Guardar(ctx, banco.ID, fuente, nombreSeguro(fh.Filename), formato, datos, r, u.ID, c.ClientIP())
	var dup ErrDuplicado
	if errors.As(err, &dup) {
		httpx.WriteError(c, http.StatusConflict, "E409_DUPLICADO", fmt.Sprintf(
			"Este archivo ya se cargó el %s (lote %s). Si quieres reemplazarlo, descarta primero ese lote.",
			dup.CargadoEn.Local().Format("02/01/2006 a las 15:04"), dup.LoteID[:8]))
		return
	}
	if err != nil {
		httpx.WriteInfraError(c, "E503_CARGAS", "No se pudo guardar la carga", err)
		return
	}
	d, err := h.Store.Obtener(ctx, id)
	if err != nil {
		httpx.WriteInfraError(c, "E503_CARGAS", "La carga se guardó pero no se pudo leer el resumen", err)
		return
	}
	c.JSON(http.StatusCreated, d)
}

// nombreSeguro deja solo el nombre base y quita caracteres de control: se guarda como dato, nunca como ruta.
func nombreSeguro(n string) string {
	n = filepath.Base(strings.ReplaceAll(n, "\\", "/"))
	n = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, n)
	if n == "" || n == "." || n == "/" {
		return "archivo"
	}
	return n
}

// Listar responde con los lotes recientes de un banco.
func (h Handler) Listar(c *gin.Context) {
	lotes, err := h.Store.Listar(c.Request.Context(), c.Query("banco_id"), c.Query("fuente"))
	if err != nil {
		httpx.WriteInfraError(c, "E503_CARGAS", "No se pudieron cargar los lotes", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"lotes": lotes})
}

// Obtener responde con el detalle de un lote: qué se cargó, muestra, errores y superposiciones.
func (h Handler) Obtener(c *gin.Context) {
	d, err := h.Store.Obtener(c.Request.Context(), c.Param("id"))
	if h.errorDe(c, err) {
		return
	}
	c.JSON(http.StatusOK, d)
}

// Confirmar deja el lote listo para conciliar.
func (h Handler) Confirmar(c *gin.Context) {
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.Confirmar(c.Request.Context(), c.Param("id"), u.ID, c.ClientIP())) {
		return
	}
	c.Status(http.StatusNoContent)
}

// Descartar anula un borrador.
func (h Handler) Descartar(c *gin.Context) {
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.Descartar(c.Request.Context(), c.Param("id"), u.ID, c.ClientIP())) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h Handler) errorDe(c *gin.Context, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrNoEncontrado):
		httpx.WriteError(c, http.StatusNotFound, "E404_LOTE", "No se encontró el lote.")
	case errors.Is(err, ErrEstado):
		httpx.WriteError(c, http.StatusConflict, "E409_ESTADO", "El lote ya no está en borrador o tiene errores: no se puede hacer esto.")
	default:
		httpx.WriteInfraError(c, "E503_CARGAS", "No se pudo actualizar el lote", err)
	}
	return true
}
