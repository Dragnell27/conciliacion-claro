package bancos

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"conciliacion-claro/backend/internal/auth"
	"conciliacion-claro/backend/internal/httpx"
)

// Handler expone los endpoints de bancos. Requiere que la ruta ya exija sesión y permiso.
type Handler struct{ Store Store }

// Listar responde con todos los bancos.
func (h Handler) Listar(c *gin.Context) {
	lista, err := h.Store.Listar(c.Request.Context())
	if err != nil {
		httpx.WriteInfraError(c, "E503_BANCOS", "No se pudieron cargar los bancos", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"bancos": lista})
}

// Obtener responde con un banco.
func (h Handler) Obtener(c *gin.Context) {
	b, err := h.Store.Obtener(c.Request.Context(), c.Param("id"))
	if h.errorDe(c, err) {
		return
	}
	c.JSON(http.StatusOK, b)
}

// Crear agrega un banco.
func (h Handler) Crear(c *gin.Context) {
	e, ok := leer(c)
	if !ok {
		return
	}
	u, _ := auth.UsuarioActual(c)
	b, err := h.Store.Crear(c.Request.Context(), e, u.ID, c.ClientIP())
	if h.errorDe(c, err) {
		return
	}
	c.JSON(http.StatusCreated, b)
}

// Actualizar modifica un banco.
func (h Handler) Actualizar(c *gin.Context) {
	e, ok := leer(c)
	if !ok {
		return
	}
	u, _ := auth.UsuarioActual(c)
	b, err := h.Store.Actualizar(c.Request.Context(), c.Param("id"), e, u.ID, c.ClientIP())
	if h.errorDe(c, err) {
		return
	}
	c.JSON(http.StatusOK, b)
}

// leer decodifica y valida el cuerpo. Rechaza campos desconocidos para evitar mass assignment.
func leer(c *gin.Context) (Entrada, bool) {
	var e Entrada
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "E400_PETICION", "Los datos enviados no son válidos.")
		return e, false
	}
	if problemas := e.Validar(); len(problemas) > 0 {
		c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": gin.H{
			"code": "E422_VALIDACION", "message": "Revisa los campos marcados.", "campos": problemas,
		}})
		return e, false
	}
	return e, true
}

// errorDe responde si hay error y devuelve true. Los errores de infraestructura no se exponen.
func (h Handler) errorDe(c *gin.Context, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrNoEncontrado):
		httpx.WriteError(c, http.StatusNotFound, "E404_BANCO", "No se encontró el banco.")
	case errors.Is(err, ErrCodigoRepetido):
		httpx.WriteError(c, http.StatusConflict, "E409_CODIGO", "Ya existe un banco con ese código de Axis.")
	default:
		httpx.WriteInfraError(c, "E503_BANCOS", "No se pudo guardar el banco", err)
	}
	return true
}
