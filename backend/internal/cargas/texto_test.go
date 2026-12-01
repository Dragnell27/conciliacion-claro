package cargas

import (
	"testing"
	"time"
)

func TestParseCentavos(t *testing.T) {
	casos := map[string]int64{
		"5.00":       500,
		"5":          500,
		"1842.36":    184236,
		"1842,36":    184236,
		"1.842,36":   184236,
		"1,842.36":   184236,
		"1,234,567":  123456700,
		"1.234.567":  123456700,
		"$ 10.5":     1050,
		"USD 0.005":  1, // mitad hacia arriba
		"0.004":      0,
		"-12.30":     -1230,
		"(12.30)":    -1230,
		"12.30-":     -1230,
		"  7 ":       700,
		"11874.2000": 1187420,
	}
	for in, want := range casos {
		got, err := parseCentavos(in)
		if err != nil || got != want {
			t.Errorf("parseCentavos(%q) = %d, %v; quería %d", in, got, err, want)
		}
	}
	for _, malo := range []string{"", "abc", "1e5", "1/2", "--"} {
		if _, err := parseCentavos(malo); err == nil {
			t.Errorf("parseCentavos(%q) debía fallar", malo)
		}
	}
}

func TestCentavosATexto(t *testing.T) {
	for c, want := range map[int64]string{0: "0.00", 5: "0.05", 184236: "1842.36", -1230: "-12.30"} {
		if got := centavosATexto(c); got != want {
			t.Errorf("centavosATexto(%d) = %q; quería %q", c, got, want)
		}
	}
}

func TestParseFechaDiaMesAnio(t *testing.T) {
	f, h, err := parseFecha("03/11/2026")
	if err != nil || f.Month() != time.November || f.Day() != 3 || h != nil {
		t.Fatalf("03/11/2026 debe ser 3 de noviembre sin hora: %v %v %v", f, h, err)
	}
	f, h, err = parseFecha("30/11/2026 23:58:41")
	if err != nil || f.Day() != 30 || h == nil || horaATexto(*h) != "23:58:41" {
		t.Fatalf("fecha con hora mal separada: %v %v %v", f, h, err)
	}
	f, _, err = parseFecha("2026-11-30")
	if err != nil || f.Day() != 30 {
		t.Fatalf("ISO no reconocida: %v %v", f, err)
	}
}

func TestParseFechaSerieExcel(t *testing.T) {
	// 46356 es el 30/11/2026 en el calendario de Excel; .5 es mediodía.
	f, h, err := parseFecha("46356.5")
	if err != nil || f.Format("2006-01-02") != "2026-11-30" || h == nil || horaATexto(*h) != "12:00:00" {
		t.Fatalf("serie de Excel mal convertida: %v %v %v", f, h, err)
	}
}

func TestParseFechaRechaza(t *testing.T) {
	for _, malo := range []string{"", "11/30/2026", "32/01/2026", "1/1/1990", "hoy", "123"} {
		if _, _, err := parseFecha(malo); err == nil {
			t.Errorf("parseFecha(%q) debía fallar", malo)
		}
	}
}

func TestParseHora(t *testing.T) {
	for in, want := range map[string]string{"23:58:41": "23:58:41", "7:05": "07:05:00", "0.25": "06:00:00", "3:04 PM": "15:04:00"} {
		d, err := parseHora(in)
		if err != nil || horaATexto(d) != want {
			t.Errorf("parseHora(%q) = %v, %v; quería %s", in, d, err, want)
		}
	}
}

func TestNormalizar(t *testing.T) {
	for in, want := range map[string]string{
		"Nº Documento":              "n documento",
		"  Información  ADICIONAL ": "informacion adicional",
		"Autorización Banco/Claro":  "autorizacion banco claro",
		"No. Asignación":            "no asignacion",
	} {
		if got := normalizar(in); got != want {
			t.Errorf("normalizar(%q) = %q; quería %q", in, got, want)
		}
	}
}

func TestEnmascararTelefono(t *testing.T) {
	for in, want := range map[string]string{"0991234512": "09******12", "593-99-123-4512": "59********12", "123": "****", "": ""} {
		if got := enmascararTelefono(in); got != want {
			t.Errorf("enmascararTelefono(%q) = %q; quería %q", in, got, want)
		}
	}
}
