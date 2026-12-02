package bancos

import (
	"context"
	"testing"
)

func entradaValida() Entrada {
	iva, rr, ri := 15.0, 2.75, 20.0
	return Entrada{Nombre: "Cooperativa JEP", CodigoAxis: "coopjep", ToleranciaUSD: 0.05, IVAPct: &iva, RetRentaPct: &rr, RetIVAPct: &ri,
		ReglaDosCreditos: "menor_tiempo_aire", EntregaLinea: "manual", Activo: true}
}

func TestEntradaValidaNormaliza(t *testing.T) {
	e := entradaValida()
	vacio := "   "
	e.CuentaReceptora = &vacio
	if p := e.Validar(); len(p) != 0 {
		t.Fatalf("no esperaba problemas: %v", p)
	}
	if e.CodigoAxis != "COOPJEP" {
		t.Errorf("el código debe pasar a mayúsculas, obtuve %q", e.CodigoAxis)
	}
	if e.CuentaReceptora != nil {
		t.Error("un texto en blanco debe quedar como dato por confirmar (nulo)")
	}
}

func TestValidarRechaza(t *testing.T) {
	malo := "no-es-correo"
	pct, tol := 120.0, -1.0
	cero := 0.0
	e := Entrada{Nombre: "", CodigoAxis: "x y", CorreoLiquidacion: &malo, ComisionPct: &pct, ToleranciaUSD: tol,
		ReglaDosCreditos: "inventada", EntregaLinea: "ftp", Divisor13Digitos: &cero}
	p := e.Validar()
	for _, campo := range []string{"nombre", "codigo_axis", "correo_liquidacion", "comision_pct", "tolerancia_usd",
		"regla_dos_creditos", "entrega_linea", "divisor_13_digitos", "iva_pct", "ret_renta_pct", "ret_iva_pct"} {
		if p[campo] == "" {
			t.Errorf("debía rechazar %s", campo)
		}
	}
}

func TestIDInvalidoEsNoEncontrado(t *testing.T) {
	if _, err := obtener(context.Background(), nil, "1; DROP TABLE bancos"); err != ErrNoEncontrado {
		t.Fatalf("un ID sin formato de UUID debe dar ErrNoEncontrado sin tocar la base, obtuve %v", err)
	}
}
