package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

func get(t *testing.T, db Pinger) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	NewRouter(db).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	return w
}

func TestHealthOK(t *testing.T) {
	w := get(t, fakeDB{})
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"ok"`) {
		t.Fatalf("esperaba 200 ok, obtuve %d %s", w.Code, w.Body.String())
	}
}

func TestHealthDBCaidaNoFiltraElError(t *testing.T) {
	w := get(t, fakeDB{err: errors.New("password=secreta host=10.0.0.5")})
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
