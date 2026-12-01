package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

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
