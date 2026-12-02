package cierre

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"conciliacion-claro/backend/internal/auth"
	"conciliacion-claro/backend/internal/cargas"
	"conciliacion-claro/backend/internal/httpx"
)

// Handler expone el cierre del mes. Las rutas ya exigen sesión y permiso; Aprobar además
// comprueba que el rol de la persona sea uno de los que aprueban la etapa.
type Handler struct {
	Store Store
	Ahora func() time.Time
}

func (h Handler) hoy() time.Time {
	if h.Ahora != nil {
		return h.Ahora()
	}
	return time.Now()
}

func (h Handler) errorDe(c *gin.Context, err error) bool {
	var req ErrRequisito
	switch {
	case err == nil:
		return false
	case errors.As(err, &req):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "E422_REQUISITO", req.Msg)
	case errors.Is(err, ErrNoEncontrado):
		httpx.WriteError(c, http.StatusNotFound, "E404", "No se encontró lo que buscas.")
	case errors.Is(err, ErrPropio):
		httpx.WriteError(c, http.StatusForbidden, "E403_PROPIO", "No puedes aprobar un documento que preparaste tú.")
	case errors.Is(err, ErrRolNoAprueba):
		httpx.WriteError(c, http.StatusForbidden, "E403_ROL", "Tu rol no aprueba esta etapa.")
	case errors.Is(err, ErrYaAprobado):
		httpx.WriteError(c, http.StatusConflict, "E409_APROBADO", "Tu rol ya aprobó este documento.")
	case errors.Is(err, ErrEstado):
		httpx.WriteError(c, http.StatusConflict, "E409_ESTADO", "El documento ya no está en revisión.")
	case errors.Is(err, ErrAlterado):
		httpx.WriteError(c, http.StatusConflict, "E409_HUELLA", "El contenido del documento no coincide con su huella: anúlalo y prepáralo otra vez.")
	default:
		httpx.WriteInfraError(c, "E503_CIERRE", "No se pudo completar la acción del cierre", err)
	}
	return true
}

func mesDe(s string) (time.Time, bool) {
	t, err := time.Parse("2006-01", s)
	return t, err == nil && t.Year() >= 2020 && t.Year() <= 2100
}

// Estado responde con el cierre del mes (?banco_id=...&mes=2026-11).
func (h Handler) Estado(c *gin.Context) {
	mes, ok := mesDe(c.Query("mes"))
	if !ok {
		httpx.WriteError(c, http.StatusBadRequest, "E400_MES", "Elige un mes.")
		return
	}
	r, err := h.Store.Estado(c.Request.Context(), c.Query("banco_id"), mes)
	if h.errorDe(c, err) {
		return
	}
	c.JSON(http.StatusOK, r)
}

type peticionPreparar struct {
	BancoID         string `json:"banco_id"`
	Mes             string `json:"mes"`
	Etapa           Etapa  `json:"etapa"`
	Producto        string `json:"producto"`
	CodigoProvision string `json:"codigo_provision"`
	MontoProvision  string `json:"monto_provision"`
}

// Preparar genera el documento de una etapa y lo deja en revisión.
func (h Handler) Preparar(c *gin.Context) {
	var p peticionPreparar
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil || !etapaValida(p.Etapa) {
		httpx.WriteError(c, http.StatusBadRequest, "E400_PETICION", "Los datos enviados no son válidos.")
		return
	}
	mes, ok := mesDe(p.Mes)
	if !ok {
		httpx.WriteError(c, http.StatusBadRequest, "E400_MES", "Elige un mes.")
		return
	}
	u, _ := auth.UsuarioActual(c)
	ctx, ip := c.Request.Context(), c.ClientIP()
	var err error
	switch p.Etapa {
	case EtapaConciliacion:
		_, err = h.Store.PrepararConciliacion(ctx, p.BancoID, mes, u, ip)
	case EtapaIOU:
		_, err = h.Store.PrepararIOU(ctx, p.BancoID, mes, p.Producto, h.hoy(), u, ip)
	case EtapaLiquidacion:
		_, err = h.Store.PrepararLiquidacion(ctx, p.BancoID, mes, h.hoy(), u, ip)
	case EtapaFI:
		monto, errMonto := cargas.ParseCentavos(p.MontoProvision)
		if errMonto != nil || monto <= 0 {
			err = ErrRequisito{Msg: "Escribe el monto de la provisión, por ejemplo 1.500,00."}
		} else {
			_, err = h.Store.PrepararFI(ctx, p.BancoID, mes, p.CodigoProvision, monto, h.hoy(), u, ip)
		}
	}
	if h.errorDe(c, err) {
		return
	}
	c.Status(http.StatusCreated)
}

// Aprobar registra la aprobación del rol de la persona.
func (h Handler) Aprobar(c *gin.Context) {
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.Aprobar(c.Request.Context(), c.Param("id"), u, c.ClientIP())) {
		return
	}
	c.Status(http.StatusNoContent)
}

// Anular deja sin efecto un documento y los que dependen de él: {"motivo": "..."}.
func (h Handler) Anular(c *gin.Context) {
	var p struct {
		Motivo string `json:"motivo"`
	}
	if err := json.NewDecoder(c.Request.Body).Decode(&p); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "E400_PETICION", "Los datos enviados no son válidos.")
		return
	}
	p.Motivo = strings.TrimSpace(p.Motivo)
	if p.Motivo == "" || len([]rune(p.Motivo)) > 500 {
		httpx.WriteError(c, http.StatusUnprocessableEntity, "E422_MOTIVO", "Escribe por qué se anula, en hasta 500 caracteres.")
		return
	}
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.Anular(c.Request.Context(), c.Param("id"), p.Motivo, u, c.ClientIP())) {
		return
	}
	c.Status(http.StatusNoContent)
}

// Archivo descarga el Excel o PDF generado.
func (h Handler) Archivo(c *gin.Context) {
	nombre, formato, datos, err := h.Store.Archivo(c.Request.Context(), c.Param("id"))
	if h.errorDe(c, err) {
		return
	}
	tipo := "application/pdf"
	if formato == "xlsx" {
		tipo = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}
	c.Header("Content-Disposition", `attachment; filename="`+nombre+`"`)
	c.Data(http.StatusOK, tipo, datos)
}

// RegistrarFactura guarda la factura del banco del mes.
func (h Handler) RegistrarFactura(c *gin.Context) {
	var p struct {
		BancoID  string `json:"banco_id"`
		Mes      string `json:"mes"`
		Numero   string `json:"numero"`
		Fecha    string `json:"fecha"`
		Subtotal string `json:"subtotal"`
		IVA      string `json:"iva"`
		Total    string `json:"total"`
	}
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "E400_PETICION", "Los datos enviados no son válidos.")
		return
	}
	mes, ok := mesDe(p.Mes)
	if !ok {
		httpx.WriteError(c, http.StatusBadRequest, "E400_MES", "Elige un mes.")
		return
	}
	campos := map[string]string{}
	f := Factura{Numero: strings.TrimSpace(p.Numero), Fecha: p.Fecha}
	if f.Numero == "" || len(f.Numero) > 60 {
		campos["numero"] = "Escribe el número de la factura."
	}
	for k, par := range map[string]struct {
		texto string
		dest  *int64
	}{"subtotal": {p.Subtotal, &f.Subtotal}, "iva": {p.IVA, &f.IVA}, "total": {p.Total, &f.Total}} {
		v, err := cargas.ParseCentavos(par.texto)
		if err != nil || v < 0 {
			campos[k] = "Escribe un importe, por ejemplo 2.250,00."
		}
		*par.dest = v
	}
	if _, err := time.Parse("2006-01-02", p.Fecha); err != nil {
		campos["fecha"] = "Elige la fecha de la factura."
	}
	if len(campos) > 0 {
		c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": gin.H{"code": "E422_VALIDACION", "message": "Revisa los campos marcados.", "campos": campos}})
		return
	}
	u, _ := auth.UsuarioActual(c)
	if h.errorDe(c, h.Store.RegistrarFactura(c.Request.Context(), p.BancoID, mes, f, u, c.ClientIP())) {
		return
	}
	c.Status(http.StatusCreated)
}
