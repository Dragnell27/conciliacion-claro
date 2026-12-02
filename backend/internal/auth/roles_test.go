package auth

import (
	"strings"
	"testing"
	"time"
)

func TestMatrizDePermisos(t *testing.T) {
	casos := []struct {
		rol  Rol
		perm Permiso
		ok   bool
	}{
		{RolAnalista, VerBancos, true},
		{RolAnalista, EditarBancos, false},
		{RolJefaTesoreria, EditarBancos, false},
		{RolGerente, EditarBancos, false},
		{RolAdministrador, EditarBancos, true},
		{Rol("desconocido"), VerBancos, false}, // se deniega todo lo que no figure
	}
	for _, c := range casos {
		if got := c.rol.Puede(c.perm); got != c.ok {
			t.Errorf("%s con %s: esperaba %v, obtuve %v", c.rol, c.perm, c.ok, got)
		}
	}
}

func TestPermisosDevuelveCopia(t *testing.T) {
	p := RolAnalista.Permisos()
	p[0] = EditarBancos
	if RolAnalista.Puede(EditarBancos) {
		t.Fatal("modificar el resultado no debe cambiar la matriz")
	}
}

func TestPoliticaDeClave(t *testing.T) {
	if ValidarClave("corta") == nil {
		t.Error("una clave de 5 caracteres debe rechazarse")
	}
	if ValidarClave(strings.Repeat("a", 73)) == nil {
		t.Error("más de 72 bytes debe rechazarse porque bcrypt los ignoraría")
	}
	if err := ValidarClave("una-clave-de-12+"); err != nil {
		t.Errorf("clave válida rechazada: %v", err)
	}
}

func TestHashYComparacion(t *testing.T) {
	h, err := HashClave("una-clave-de-12+")
	if err != nil {
		t.Fatal(err)
	}
	if !ClaveCorrecta(h, "una-clave-de-12+") || ClaveCorrecta(h, "otra-clave-larga") {
		t.Fatal("la comparación de claves falla")
	}
}

func TestLimitadorVentana(t *testing.T) {
	l := NewLimiter(2, time.Minute)
	t0 := time.Now()
	l.Registrar("ip", t0)
	if l.Excedido("ip", t0) {
		t.Fatal("con un evento no debe estar excedido")
	}
	l.Registrar("ip", t0)
	if !l.Excedido("ip", t0.Add(time.Second)) {
		t.Fatal("con dos eventos dentro de la ventana debe estar excedido")
	}
	if l.Excedido("otra", t0) {
		t.Fatal("otra clave no debe verse afectada")
	}
	if l.Excedido("ip", t0.Add(2*time.Minute)) {
		t.Fatal("pasada la ventana debe volver a permitir")
	}
}
