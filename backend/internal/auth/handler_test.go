package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

// storeFalso guarda todo en memoria.
type storeFalso struct {
	cuentas  map[string]*Cuenta
	sesiones map[string]Usuario
	fallos   map[string]int
}

func (s *storeFalso) BuscarCuenta(_ context.Context, u string) (*Cuenta, error) {
	return s.cuentas[u], nil
}
func (s *storeFalso) RegistrarFallo(_ context.Context, id string) error { s.fallos[id]++; return nil }
func (s *storeFalso) LimpiarFallos(_ context.Context, id string) error  { s.fallos[id] = 0; return nil }
func (s *storeFalso) CrearSesion(_ context.Context, id, _, _ string) (string, error) {
	for _, c := range s.cuentas {
		if c.ID == id {
			s.sesiones["tok-"+id] = c.Usuario
		}
	}
	return "tok-" + id, nil
}
func (s *storeFalso) UsuarioDeSesion(_ context.Context, t string) (*Usuario, error) {
	if u, ok := s.sesiones[t]; ok {
		return &u, nil
	}
	return nil, ErrSinSesion
}
func (s *storeFalso) CerrarSesion(_ context.Context, t string) error {
	delete(s.sesiones, t)
	return nil
}

type auditoriaFalsa struct{ acciones []string }

func (a *auditoriaFalsa) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	a.acciones = append(a.acciones, args[1].(string))
	return pgconn.CommandTag{}, nil
}

func nuevoEntorno(t *testing.T) (*gin.Engine, *storeFalso, *auditoriaFalsa) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	hash, err := HashClave("clave-de-prueba-1")
	if err != nil {
		t.Fatal(err)
	}
	futuro := time.Now().Add(time.Hour)
	st := &storeFalso{
		sesiones: map[string]Usuario{},
		fallos:   map[string]int{},
		cuentas: map[string]*Cuenta{
			"ana":       {Usuario: Usuario{ID: "u1", Usuario: "ana", Nombre: "Ana", Rol: RolAnalista}, HashClave: hash, Activo: true},
			"root":      {Usuario: Usuario{ID: "u2", Usuario: "root", Nombre: "Root", Rol: RolAdministrador}, HashClave: hash, Activo: true},
			"inactivo":  {Usuario: Usuario{ID: "u3", Usuario: "inactivo", Rol: RolAnalista}, HashClave: hash, Activo: false},
			"bloqueada": {Usuario: Usuario{ID: "u4", Usuario: "bloqueada", Rol: RolAnalista}, HashClave: hash, Activo: true, BloqueadoHasta: &futuro},
		},
	}
	aud := &auditoriaFalsa{}
	h := &Handler{Store: st, Audit: aud, LimitePorIP: NewLimiter(5, time.Minute)}

	r := gin.New()
	r.POST("/login", h.Login)
	s := r.Group("", h.RequiereSesion())
	s.GET("/yo", h.Yo)
	s.GET("/solo-admin", h.RequierePermiso(EditarBancos), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	return r, st, aud
}

func login(r http.Handler, usuario, clave string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"usuario":"`+usuario+`","clave":"`+clave+`"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func TestLoginCorrectoAbreSesionConCookieSegura(t *testing.T) {
	r, _, aud := nuevoEntorno(t)
	w := login(r, "ana", "clave-de-prueba-1")
	if w.Code != http.StatusOK {
		t.Fatalf("esperaba 200, obtuve %d: %s", w.Code, w.Body)
	}
	c := w.Result().Cookies()
	if len(c) != 1 || c[0].Name != NombreCookie || !c[0].HttpOnly || c[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("la cookie debe ser HttpOnly y SameSite=Strict: %+v", c)
	}
	if strings.Contains(w.Body.String(), "hash") || strings.Contains(w.Body.String(), "$2a$") {
		t.Fatalf("la respuesta no debe incluir el hash: %s", w.Body)
	}
	if len(aud.acciones) == 0 || aud.acciones[0] != "login.ok" {
		t.Fatalf("debe auditar login.ok, auditó %v", aud.acciones)
	}
}

func TestLoginFallidoNoRevelaSiElUsuarioExiste(t *testing.T) {
	r, st, _ := nuevoEntorno(t)
	casos := []struct{ nombre, usuario, clave string }{
		{"clave errónea", "ana", "otra-clave-larga-1"},
		{"usuario inexistente", "nadie", "clave-de-prueba-1"},
		{"cuenta inactiva", "inactivo", "clave-de-prueba-1"},
		{"cuenta bloqueada con clave correcta", "bloqueada", "clave-de-prueba-1"},
	}
	var primero string
	for _, c := range casos {
		w := login(r, c.usuario, c.clave)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s: esperaba 401, obtuve %d", c.nombre, w.Code)
		}
		if primero == "" {
			primero = w.Body.String()
		} else if w.Body.String() != primero {
			t.Errorf("%s: la respuesta difiere y permite distinguir casos: %s", c.nombre, w.Body)
		}
		if len(w.Result().Cookies()) != 0 {
			t.Errorf("%s: no debe abrir sesión", c.nombre)
		}
	}
	if st.fallos["u1"] != 1 || st.fallos["u4"] != 0 {
		t.Errorf("solo debe sumar fallo a cuentas no bloqueadas, obtuve %v", st.fallos)
	}
}

func TestLoginLimitaIntentosFallidosPorIP(t *testing.T) {
	r, _, _ := nuevoEntorno(t)
	var ultimo int
	for i := 0; i < 7; i++ {
		ultimo = login(r, "nadie", "clave-de-prueba-1").Code
	}
	if ultimo != http.StatusTooManyRequests {
		t.Fatalf("tras superar el límite esperaba 429, obtuve %d", ultimo)
	}
}

func TestRutasProtegidas(t *testing.T) {
	r, _, _ := nuevoEntorno(t)
	pedir := func(ruta, token string) int {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, ruta, nil)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: NombreCookie, Value: token})
		}
		r.ServeHTTP(w, req)
		return w.Code
	}
	login(r, "ana", "clave-de-prueba-1")
	login(r, "root", "clave-de-prueba-1")

	if c := pedir("/yo", ""); c != http.StatusUnauthorized {
		t.Errorf("sin cookie esperaba 401, obtuve %d", c)
	}
	if c := pedir("/yo", "token-inventado"); c != http.StatusUnauthorized {
		t.Errorf("token inválido esperaba 401, obtuve %d", c)
	}
	if c := pedir("/yo", "tok-u1"); c != http.StatusOK {
		t.Errorf("sesión válida esperaba 200, obtuve %d", c)
	}
	if c := pedir("/solo-admin", "tok-u1"); c != http.StatusForbidden {
		t.Errorf("analista en ruta de administrador esperaba 403, obtuve %d", c)
	}
	if c := pedir("/solo-admin", "tok-u2"); c != http.StatusNoContent {
		t.Errorf("administrador esperaba 204, obtuve %d", c)
	}
}

func TestLosIniciosCorrectosNoConsumenElLimiteDeLaIP(t *testing.T) {
	r, _, _ := nuevoEntorno(t) // límite de 5 fallos por IP
	for i := 0; i < 10; i++ {
		if c := login(r, "ana", "clave-de-prueba-1").Code; c != http.StatusOK {
			t.Fatalf("el inicio correcto número %d fue rechazado con %d: en una oficina todos comparten IP", i+1, c)
		}
	}
}
