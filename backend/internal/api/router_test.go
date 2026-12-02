package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"conciliacion-claro/backend/internal/auth"
)

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

func router(db Pinger) http.Handler {
	return NewRouter(Deps{DB: db, Auth: &auth.Handler{}, Origenes: []string{"http://127.0.0.1:3010"}})
}

func do(h http.Handler, method, path, origin string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, nil)
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	h.ServeHTTP(w, r)
	return w
}

func TestHealthOK(t *testing.T) {
	w := do(router(fakeDB{}), http.MethodGet, "/api/v1/health", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"ok"`) {
		t.Fatalf("esperaba 200 ok, obtuve %d %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("las respuestas de la API deben llevar Cache-Control: no-store")
	}
}

func TestHealthDBCaidaNoFiltraElError(t *testing.T) {
	w := do(router(fakeDB{err: errors.New("password=secreta host=10.0.0.5")}), http.MethodGet, "/api/v1/health", "")
	body := w.Body.String()
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("esperaba 503, obtuve %d", w.Code)
	}
	if strings.Contains(body, "secreta") || strings.Contains(body, "10.0.0.5") {
		t.Fatalf("la respuesta filtró el error interno: %s", body)
	}
	if !regexp.MustCompile(`\(ref: [0-9a-f]{8}\)`).MatchString(body) {
		t.Fatalf("falta la referencia (ref: xxxxxxxx): %s", body)
	}
}

func TestEscrituraSinOrigenSeRechaza(t *testing.T) {
	h := router(fakeDB{})
	casos := map[string]string{"sin Origin": "", "Origin ajeno": "https://malo.example"}
	for nombre, origen := range casos {
		if w := do(h, http.MethodPost, "/api/v1/auth/login", origen); w.Code != http.StatusForbidden {
			t.Errorf("%s: esperaba 403, obtuve %d", nombre, w.Code)
		}
	}
}

func TestLecturaNoExigeOrigen(t *testing.T) {
	if w := do(router(fakeDB{}), http.MethodGet, "/api/v1/health", ""); w.Code != http.StatusOK {
		t.Fatalf("GET no debe exigir Origin, obtuve %d", w.Code)
	}
}

func TestIPDelClienteSoloDesdeProxyDeConfianza(t *testing.T) {
	r := NewRouter(Deps{DB: fakeDB{}, Auth: &auth.Handler{}, Proxies: []string{"127.0.0.1", "::1"}})
	r.GET("/ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })
	ip := func(remoto, xff string) string {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ip", nil)
		req.RemoteAddr = remoto
		if xff != "" {
			req.Header.Set("X-Forwarded-For", xff)
		}
		r.ServeHTTP(w, req)
		return w.Body.String()
	}
	if got := ip("127.0.0.1:50000", "203.0.113.7"); got != "203.0.113.7" {
		t.Errorf("desde el proxy local debe usarse X-Forwarded-For, obtuve %q", got)
	}
	if got := ip("198.51.100.9:50000", "203.0.113.7"); got != "198.51.100.9" {
		t.Errorf("desde otra IP no debe creerse X-Forwarded-For, obtuve %q", got)
	}
	if got := ip("127.0.0.1:50000", ""); got != "127.0.0.1" {
		t.Errorf("sin encabezado queda la IP de conexión, obtuve %q", got)
	}
}

func TestTextoMalCodificadoSeRechaza(t *testing.T) {
	h := router(fakeDB{})
	w := httptest.NewRecorder()
	// "segregación" con la ó en Windows-1252 (0xF3): no es UTF-8 válido.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader("{\"usuario\":\"segregaci\xf3n\",\"clave\":\"x\"}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://127.0.0.1:3010")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "E400_CODIFICACION") {
		t.Fatalf("esperaba 400 por codificación, obtuve %d %s", w.Code, w.Body)
	}
}
