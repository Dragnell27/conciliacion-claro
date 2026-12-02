package conciliacion

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"conciliacion-claro/backend/internal/auth"
	"conciliacion-claro/backend/internal/cargas"
	"conciliacion-claro/backend/internal/httpx"
)

// Handler expone conciliación, excepciones, retenciones y feriados. Las rutas ya exigen sesión y permiso.
type Handler struct{ Store Store }

func mesDe(s string) (time.Time, bool) {
	t, err := time.Parse("2006-01", s)
	return t, err == nil && t.Year() >= 2020 && t.Year() <= 2100
}

func (h Handler) errorDe(c *gin.Context, err error, contexto string) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrNoEncontrado):
		httpx.WriteError(c, http.StatusNotFound, "E404", "No se encontró lo que buscas.")
	case errors.Is(err, ErrSinConciliar):
		httpx.WriteError(c, http.StatusNotFound, "E404_SIN_CONCILIAR", "Este mes todavía no se ha conciliado.")
	case errors.Is(err, ErrBloqueada):
		httpx.WriteError(c, http.StatusConflict, "E409_CIERRE", "La conciliación de este mes está en revisión o aprobada. Para volver a conciliar, anúlala primero en Cierre del mes.")
	case errors.Is(err, ErrEstado):
		httpx.WriteError(c, http.StatusConflict, "E409_ESTADO", "La excepción ya está resuelta.")
	case errors.Is(err, ErrNumeroRepetido):
		httpx.WriteError(c, http.StatusConflict, "E409_RETENCION", "Ya existe una retención con el número "+strings.TrimPrefix(err.Error(), ErrNumeroRepetido.Error()+": ")+".")
	default:
		httpx.WriteInfraError(c, "E503_CONCILIACION", contexto, err)
	}
	return true
}

func leerJSON(c *gin.Context, v any) bool {
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "E400_PETICION", "Los datos enviados no son válidos.")
		return false
	}
	return true
}

func validacion(c *gin.Context, campos map[string]string) {
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": gin.H{
		"code": "E422_VALIDACION", "message": "Revisa los campos marcados.", "campos": campos}})
}

// Ejecutar concilia el mes indicado: {"banco_id": "...", "mes": "2026-11"}.
func (h Handler) Ejecutar(c *gin.Context) {
	var p struct {
		BancoID string `json:"banco_id"`
		Mes     string `json:"mes"`
	}
	if !leerJSON(c, &p) {
		return
	}
	mes, ok := mesDe(p.Mes)
	if !ok {
		validacion(c, map[string]string{"mes": "Elige un mes."})
		return
	}
	u, _ := auth.UsuarioActual(c)
	if _, err := h.Store.Ejecutar(c.Request.Context(), p.BancoID, mes, u.ID, c.ClientIP()); h.errorDe(c, err, "No se pudo conciliar") {
		return
	}
	h.foto(c, p.BancoID, mes)
}

// Ultima responde con la última conciliación del mes (?banco_id=...&mes=2026-11).
func (h Handler) Ultima(c *gin.Context) {
	mes, ok := mesDe(c.Query("mes"))
	if !ok {
		httpx.WriteError(c, http.StatusBadRequest, "E400_MES", "Elige un mes.")
		return
	}
	h.foto(c, c.Query("banco_id"), mes)
}

func (h Handler) foto(c *gin.Context, bancoID string, mes time.Time) {
	f, err := h.Store.Ultima(c.Request.Context(), bancoID, mes)
	if h.errorDe(c, err, "No se pudo leer la conciliación") {
		return
	}
	c.JSON(http.StatusOK, f)
}

// Excepciones lista la bandeja (?banco_id=...&estado=abierta|resuelta).
func (h Handler) Excepciones(c *gin.Context) {
	estado := c.Query("estado")
	if estado != "" && estado != "abierta" && estado != "resuelta" {
		estado = ""
	}
	lista, err := h.Store.Excepciones(c.Request.Context(), c.Query("banco_id"), estado)
	if h.errorDe(c, err, "No se pudo leer la bandeja") {
		return
	}
	c.JSON(http.StatusOK, gin.H{"excepciones": lista})
}

// Excepcion responde con el detalle.
func (h Handler) Excepcion(c *gin.Context) {
	d, err := h.Store.Excepcion(c.Request.Context(), c.Param("id"))
	if h.errorDe(c, err, "No se pudo leer la excepción") {
		return
	}
	c.JSON(http.StatusOK, d)
}

func texto(c *gin.Context, obligatorio bool) (string, bool) {
	var p struct {
		Texto string `json:"texto"`
	}
	if !leerJSON(c, &p) {
		return "", false
	}
	p.Texto = strings.TrimSpace(p.Texto)
	if (obligatorio && p.Texto == "") || len([]rune(p.Texto)) > 2000 {
		validacion(c, map[string]string{"texto": "Escribe qué hiciste o qué falta, en hasta 2000 caracteres."})
		return "", false
	}
	return p.Texto, true
}

// Comentar agrega un comentario: {"texto": "..."}.
func (h Handler) Comentar(c *gin.Context) {
	t, ok := texto(c, true)
	if !ok {
		return
	}
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.Comentar(c.Request.Context(), c.Param("id"), u.ID, t, c.ClientIP()), "No se pudo guardar el comentario") {
		return
	}
	c.Status(http.StatusNoContent)
}

// Tomar asigna la excepción a quien la pide.
func (h Handler) Tomar(c *gin.Context) {
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.Tomar(c.Request.Context(), c.Param("id"), u.ID, c.ClientIP()), "No se pudo asignar") {
		return
	}
	c.Status(http.StatusNoContent)
}

// Resolver cierra la excepción con un comentario obligatorio: {"texto": "..."}.
func (h Handler) Resolver(c *gin.Context) {
	t, ok := texto(c, true)
	if !ok {
		return
	}
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.Resolver(c.Request.Context(), c.Param("id"), u.ID, t, c.ClientIP()), "No se pudo resolver") {
		return
	}
	c.Status(http.StatusNoContent)
}

// Retenciones lista las del mes (?banco_id=...&mes=2026-11).
func (h Handler) Retenciones(c *gin.Context) {
	mes, ok := mesDe(c.Query("mes"))
	if !ok {
		httpx.WriteError(c, http.StatusBadRequest, "E400_MES", "Elige un mes.")
		return
	}
	lista, err := h.Store.Retenciones(c.Request.Context(), c.Query("banco_id"), mes)
	if h.errorDe(c, err, "No se pudieron leer las retenciones") {
		return
	}
	c.JSON(http.StatusOK, gin.H{"retenciones": lista})
}

// RegistrarRetencion guarda una retención escrita a mano.
func (h Handler) RegistrarRetencion(c *gin.Context) {
	var p struct {
		BancoID  string  `json:"banco_id"`
		Numero   string  `json:"numero"`
		Fecha    string  `json:"fecha"`
		Producto string  `json:"producto"`
		Base     *string `json:"base"`
		Valor    string  `json:"valor"`
	}
	if !leerJSON(c, &p) {
		return
	}
	n := NuevaRetencion{Numero: p.Numero, Producto: p.Producto}
	campos := map[string]string{}
	if f, err := time.Parse("2006-01-02", p.Fecha); err == nil {
		n.Fecha = f
	}
	if v, err := cargas.ParseCentavos(p.Valor); err == nil {
		n.Valor = v
	} else {
		campos["valor"] = "Escribe el valor, por ejemplo 96,69."
	}
	if p.Base != nil && strings.TrimSpace(*p.Base) != "" {
		if b, err := cargas.ParseCentavos(*p.Base); err == nil {
			n.Base = &b
		} else {
			campos["base"] = "Escribe la base, por ejemplo 1.560,95."
		}
	}
	for k, v := range n.Validar() {
		if _, ya := campos[k]; !ya {
			campos[k] = v
		}
	}
	if len(campos) > 0 {
		validacion(c, campos)
		return
	}
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.RegistrarRetenciones(c.Request.Context(), p.BancoID, []NuevaRetencion{n}, u.ID, c.ClientIP(), "manual"), "No se pudo registrar la retención") {
		return
	}
	c.Status(http.StatusCreated)
}

// ImportarRetenciones registra las retenciones de una planilla (multipart: banco_id, archivo).
// Si alguna fila tiene error no se registra ninguna y se devuelven los errores.
func (h Handler) ImportarRetenciones(c *gin.Context) {
	// El router limita el cuerpo a 1 MB; una planilla de un mes pesa pocos KB.
	if err := c.Request.ParseMultipartForm(1 << 20); err != nil {
		var mb *http.MaxBytesError
		if errors.As(err, &mb) {
			httpx.WriteError(c, http.StatusRequestEntityTooLarge, "E413_ARCHIVO", "La planilla de retenciones supera 1 MB.")
			return
		}
		httpx.WriteError(c, http.StatusBadRequest, "E400_ARCHIVO", "Adjunta un archivo.")
		return
	}
	defer c.Request.MultipartForm.RemoveAll() //nolint:errcheck // limpieza de temporales
	fh, err := c.FormFile("archivo")
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "E400_ARCHIVO", "Adjunta un archivo.")
		return
	}
	f, err := fh.Open()
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "E400_ARCHIVO", "No se pudo leer el archivo adjunto.")
		return
	}
	defer f.Close()
	datos, err := io.ReadAll(f)
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "E400_ARCHIVO", "No se pudo leer el archivo adjunto.")
		return
	}
	tabla, _, err := cargas.Leer(datos)
	var filas []cargas.FilaRetencion
	var errores []cargas.ErrorFila
	if err == nil {
		filas, errores, err = cargas.ProcesarRetenciones(tabla)
	}
	var ea cargas.ErrArchivo
	if errors.As(err, &ea) {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "E422_ARCHIVO", ea.Msg)
		return
	}
	if err != nil {
		httpx.WriteInfraError(c, "E503_RETENCIONES", "No se pudo leer la planilla", err)
		return
	}
	if len(errores) > 0 {
		c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": gin.H{
			"code": "E422_FILAS", "message": "La planilla tiene errores; no se registró ninguna retención.", "filas": errores}})
		return
	}
	nuevas := make([]NuevaRetencion, len(filas))
	for i, r := range filas {
		nuevas[i] = NuevaRetencion{Numero: r.Numero, Fecha: r.Fecha, Producto: r.Producto, Base: r.Base, Valor: r.Valor}
	}
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.RegistrarRetenciones(c.Request.Context(), c.PostForm("banco_id"), nuevas, u.ID, c.ClientIP(), "archivo"), "No se pudieron registrar las retenciones") {
		return
	}
	c.JSON(http.StatusCreated, gin.H{"registradas": len(nuevas)})
}

// EliminarRetencion borra una retención.
func (h Handler) EliminarRetencion(c *gin.Context) {
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.EliminarRetencion(c.Request.Context(), c.Param("id"), u.ID, c.ClientIP()), "No se pudo eliminar la retención") {
		return
	}
	c.Status(http.StatusNoContent)
}

// Feriados lista los del año (?anio=2026).
func (h Handler) Feriados(c *gin.Context) {
	anio, err := strconv.Atoi(c.Query("anio"))
	if err != nil || anio < 2020 || anio > 2100 {
		anio = time.Now().Year()
	}
	lista, err := h.Store.Feriados(c.Request.Context(), anio)
	if h.errorDe(c, err, "No se pudieron leer los feriados") {
		return
	}
	c.JSON(http.StatusOK, gin.H{"feriados": lista})
}

// GuardarFeriado agrega o renombra un feriado: {"fecha": "2026-12-25", "nombre": "Navidad"}.
func (h Handler) GuardarFeriado(c *gin.Context) {
	var p Feriado
	if !leerJSON(c, &p) {
		return
	}
	campos := map[string]string{}
	fecha, err := time.Parse("2006-01-02", p.Fecha)
	if err != nil {
		campos["fecha"] = "Elige una fecha."
	}
	p.Nombre = strings.TrimSpace(p.Nombre)
	if p.Nombre == "" || len([]rune(p.Nombre)) > 80 {
		campos["nombre"] = "Escribe el nombre del feriado."
	}
	if len(campos) > 0 {
		validacion(c, campos)
		return
	}
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.GuardarFeriado(c.Request.Context(), fecha, p.Nombre, u.ID, c.ClientIP()), "No se pudo guardar el feriado") {
		return
	}
	c.Status(http.StatusNoContent)
}

// EliminarFeriado quita un feriado (/feriados/2026-12-25).
func (h Handler) EliminarFeriado(c *gin.Context) {
	fecha, err := time.Parse("2006-01-02", c.Param("fecha"))
	if err != nil {
		httpx.WriteError(c, http.StatusNotFound, "E404", "No se encontró el feriado.")
		return
	}
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.EliminarFeriado(c.Request.Context(), fecha, u.ID, c.ClientIP()), "No se pudo eliminar el feriado") {
		return
	}
	c.Status(http.StatusNoContent)
}
