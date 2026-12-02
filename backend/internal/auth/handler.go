package auth

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"conciliacion-claro/backend/internal/audit"
	"conciliacion-claro/backend/internal/httpx"
)

// NombreCookie es la cookie de sesión: HttpOnly y SameSite=Strict, sin token en la URL ni en el cuerpo.
const NombreCookie = "cuadre_sesion"

const mensajeLoginFallido = "Usuario o contraseña incorrectos. Revisa los datos e inténtalo de nuevo."

const claveUsuario = "usuario_actual"

// Handler agrupa los endpoints de acceso.
type Handler struct {
	Store        Store
	Audit        audit.Ejecutor
	CookieSegura bool
	LimitePorIP  *Limiter
	Ahora        func() time.Time
}

func (h *Handler) ahora() time.Time {
	if h.Ahora != nil {
		return h.Ahora()
	}
	return time.Now()
}

type loginPeticion struct {
	Usuario string `json:"usuario" binding:"required,max=100"`
	Clave   string `json:"clave" binding:"required,max=200"`
}

// Login valida credenciales y abre la sesión. Responde igual ante usuario inexistente,
// clave errónea, cuenta inactiva o bloqueada, para no revelar qué usuarios existen.
func (h *Handler) Login(c *gin.Context) {
	var p loginPeticion
	if err := c.ShouldBindJSON(&p); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "E400_PETICION", "Escribe tu usuario y tu contraseña.")
		return
	}
	// Se limitan los intentos fallidos por IP, no todos: en una oficina varias personas salen con la
	// misma IP pública y sus inicios de sesión correctos no deben bloquearse entre sí.
	ip := c.ClientIP()
	if h.LimitePorIP.Excedido(ip, h.ahora()) {
		httpx.WriteError(c, http.StatusTooManyRequests, "E429_INTENTOS", "Demasiados intentos. Espera unos minutos y vuelve a intentarlo.")
		return
	}

	ctx := c.Request.Context()
	cuenta, err := h.Store.BuscarCuenta(ctx, strings.TrimSpace(p.Usuario))
	if err != nil {
		httpx.WriteInfraError(c, "E503_ACCESO", "No se pudo validar el acceso", err)
		return
	}

	hash := string(hashSenuelo)
	if cuenta != nil {
		hash = cuenta.HashClave
	}
	correcta := ClaveCorrecta(hash, p.Clave)
	bloqueada := cuenta != nil && cuenta.BloqueadoHasta != nil && cuenta.BloqueadoHasta.After(h.ahora())

	if cuenta == nil || !correcta || !cuenta.Activo || bloqueada {
		h.LimitePorIP.Registrar(ip, h.ahora())
		if cuenta != nil && !bloqueada {
			if err := h.Store.RegistrarFallo(ctx, cuenta.ID); err != nil {
				log.Printf("auth: no se pudo registrar el fallo de %s: %v", cuenta.ID, err)
			}
		}
		h.auditarFallo(c, cuenta, p.Usuario, ip, bloqueada)
		httpx.WriteError(c, http.StatusUnauthorized, "E401_CREDENCIALES", mensajeLoginFallido)
		return
	}

	if err := h.Store.LimpiarFallos(ctx, cuenta.ID); err != nil {
		httpx.WriteInfraError(c, "E503_ACCESO", "No se pudo validar el acceso", err)
		return
	}
	// Se audita antes de abrir la sesión: si no se puede dejar constancia, no se entra.
	if err := audit.Registrar(ctx, h.Audit, audit.Evento{UsuarioID: &cuenta.ID, Accion: "login.ok", Entidad: "usuario", EntidadID: cuenta.ID, IP: ip}); err != nil {
		httpx.WriteInfraError(c, "E503_ACCESO", "No se pudo validar el acceso", err)
		return
	}
	token, err := h.Store.CrearSesion(ctx, cuenta.ID, ip, c.Request.UserAgent())
	if err != nil {
		httpx.WriteInfraError(c, "E503_ACCESO", "No se pudo abrir la sesión", err)
		return
	}
	h.ponerCookie(c, token, int(DuracionAbsoluta.Seconds()))
	c.JSON(http.StatusOK, h.respuestaUsuario(cuenta.Usuario))
}

func (h *Handler) auditarFallo(c *gin.Context, cuenta *Cuenta, usuarioIntentado, ip string, bloqueada bool) {
	ev := audit.Evento{Accion: "login.fallido", Entidad: "usuario", IP: ip}
	if cuenta != nil {
		ev.UsuarioID, ev.EntidadID = &cuenta.ID, cuenta.ID
	}
	if bloqueada {
		ev.Accion = "login.bloqueado"
	}
	// El usuario escrito se guarda recortado; nunca la clave.
	if len(usuarioIntentado) > 60 {
		usuarioIntentado = usuarioIntentado[:60]
	}
	ev.Despues = map[string]string{"usuario_intentado": usuarioIntentado}
	if err := audit.Registrar(c.Request.Context(), h.Audit, ev); err != nil {
		log.Printf("auth: no se pudo auditar el intento fallido: %v", err)
	}
}

// Logout cierra la sesión actual y borra la cookie.
func (h *Handler) Logout(c *gin.Context) {
	if token, err := c.Cookie(NombreCookie); err == nil {
		if err := h.Store.CerrarSesion(c.Request.Context(), token); err != nil {
			log.Printf("auth: no se pudo cerrar la sesión: %v", err)
		}
	}
	if u, ok := UsuarioActual(c); ok {
		if err := audit.Registrar(c.Request.Context(), h.Audit, audit.Evento{UsuarioID: &u.ID, Accion: "logout", Entidad: "usuario", EntidadID: u.ID, IP: c.ClientIP()}); err != nil {
			log.Printf("auth: no se pudo auditar el cierre de sesión: %v", err)
		}
	}
	h.ponerCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

// Yo devuelve el usuario conectado y sus permisos.
func (h *Handler) Yo(c *gin.Context) {
	u, _ := UsuarioActual(c)
	c.JSON(http.StatusOK, h.respuestaUsuario(u))
}

type usuarioRespuesta struct {
	Usuario
	Permisos []Permiso `json:"permisos"`
}

func (h *Handler) respuestaUsuario(u Usuario) usuarioRespuesta {
	return usuarioRespuesta{Usuario: u, Permisos: u.Rol.Permisos()}
}

func (h *Handler) ponerCookie(c *gin.Context, valor string, maxAge int) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(NombreCookie, valor, maxAge, "/", "", h.CookieSegura, true)
}

// RequiereSesion rechaza con 401 si no hay una sesión válida y deja el usuario en el contexto.
func (h *Handler) RequiereSesion() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(NombreCookie)
		if err != nil || token == "" {
			httpx.WriteError(c, http.StatusUnauthorized, "E401_SESION", "Tu sesión terminó. Ingresa de nuevo.")
			return
		}
		u, err := h.Store.UsuarioDeSesion(c.Request.Context(), token)
		if errors.Is(err, ErrSinSesion) {
			h.ponerCookie(c, "", -1)
			httpx.WriteError(c, http.StatusUnauthorized, "E401_SESION", "Tu sesión terminó. Ingresa de nuevo.")
			return
		}
		if err != nil {
			httpx.WriteInfraError(c, "E503_ACCESO", "No se pudo validar la sesión", err)
			return
		}
		c.Set(claveUsuario, *u)
		c.Next()
	}
}

// RequierePermiso responde 403 si el rol del usuario no tiene el permiso. Se usa después de RequiereSesion.
func (h *Handler) RequierePermiso(p Permiso) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := UsuarioActual(c)
		if !ok || !u.Rol.Puede(p) {
			// Las denegaciones quedan en el log (ASVS 5.0, 16.3.2): un patrón de 403 puede ser un ataque.
			log.Printf("acceso denegado: usuario=%s rol=%s permiso=%s ip=%s %s %s", u.ID, u.Rol, p, c.ClientIP(), c.Request.Method, c.FullPath())
			httpx.WriteError(c, http.StatusForbidden, "E403_PERMISO", "No tienes permiso para hacer esto.")
			return
		}
		c.Next()
	}
}

// UsuarioActual devuelve el usuario puesto por RequiereSesion.
func UsuarioActual(c *gin.Context) (Usuario, bool) {
	v, ok := c.Get(claveUsuario)
	if !ok {
		return Usuario{}, false
	}
	u, ok := v.(Usuario)
	return u, ok
}
