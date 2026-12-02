package conciliacion

import (
	"strings"
	"testing"
	"time"
)

var feriadosNov = map[string]bool{"2026-11-02": true, "2026-11-03": true}

func f(dia int) time.Time { return time.Date(2026, 11, dia, 0, 0, 0, 0, time.UTC) }

func fechas(ds []time.Time) string {
	var s []string
	for _, d := range ds {
		s = append(s, d.Format("02/01"))
	}
	return strings.Join(s, " ")
}

var jep = Parametros{IVA: 1500, RetRenta: 275, RetIVA: 2000, ToleranciaCent: 5, ReglaDosCreditos: "menor_tiempo_aire"}

func TestDiasDeVenta(t *testing.T) {
	casos := map[int]string{
		26: "25/11",                         // jueves: se paga lo del miércoles
		30: "27/11 28/11 29/11",             // lunes: viernes, sábado y domingo
		4:  "30/10 31/10 01/11 02/11 03/11", // miércoles tras feriados: desde el último hábil
	}
	for pago, want := range casos {
		if got := fechas(DiasDeVenta(f(pago), feriadosNov)); got != want {
			t.Errorf("pago %02d/11: días de venta %q, quería %q", pago, got, want)
		}
	}
}

func TestEsperado(t *testing.T) {
	// USD 100,00 con IVA incluido: base 86,96, IVA 13,04, renta 2,75 % = 2,39, IVA 20 % = 2,61.
	base, iva, rr, ri, cred := Esperado(10000, jep)
	if base != 8696 || iva != 1304 || rr != 239 || ri != 261 || cred != 9500 {
		t.Fatalf("esperado de 100,00: base=%d iva=%d renta=%d retIVA=%d crédito=%d", base, iva, rr, ri, cred)
	}
	if _, _, _, _, c := Esperado(0, jep); c != 0 {
		t.Fatal("sin ventas no se espera crédito")
	}
}

// escenario arma un mes con días bien pagados y agrega los casos especiales de la prueba.
type escenario struct {
	e Entrada
}

func nuevoEscenario() *escenario {
	return &escenario{e: Entrada{
		Mes: f(1), Parametros: jep, Feriados: feriadosNov,
		CoberturaVentas:   []Rango{{f(16), f(29)}},
		CoberturaCreditos: []Rango{{f(1), f(30)}},
	}}
}

func (s *escenario) venta(dia int, prod string, cent int64) {
	s.e.Ventas = append(s.e.Ventas, VentaDia{Fecha: f(dia), Producto: prod, Cantidad: 1, Cent: cent})
}

func (s *escenario) credito(dia int, cent int64, info string) {
	s.e.Creditos = append(s.e.Creditos, Credito{Fecha: f(dia), Cent: cent, Info: info, Asignacion: info})
}

func (s *escenario) retencion(dia int, prod string, cent int64) {
	s.e.Retenciones = append(s.e.Retenciones, Retencion{Fecha: f(dia), Producto: prod, Cent: cent, Numero: "R"})
}

// pagado registra ventas de un día y su crédito y retención exactos en el día de pago.
func (s *escenario) pagado(venta, pago int, ta, pq int64) {
	s.venta(venta, TiempoAire, ta)
	s.venta(venta, Paquetes, pq)
	for _, x := range []struct {
		prod string
		cent int64
	}{{TiempoAire, ta}, {Paquetes, pq}} {
		_, _, rr, ri, cred := Esperado(x.cent, jep)
		s.credito(pago, cred, "TRANSF "+x.prod)
		s.retencion(pago, "", rr+ri)
	}
}

func buscar(t *testing.T, r Resultado, pago int, prod string) Dia {
	t.Helper()
	for _, d := range r.Dias {
		if d.FechaPago.Equal(f(pago)) && d.Producto == prod {
			return d
		}
	}
	t.Fatalf("no hay resultado para %02d/11 %s", pago, prod)
	return Dia{}
}

func TestConciliarEscenarios(t *testing.T) {
	s := nuevoEscenario()

	// Pago exacto: ventas del 25, pagadas el 26.
	s.pagado(25, 26, 184236, 421050)

	// Fin de semana: viernes 27 a domingo 29, pagados el lunes 30.
	s.venta(27, TiempoAire, 200000)
	s.venta(28, TiempoAire, 150000)
	s.venta(29, TiempoAire, 162044)
	s.venta(27, Paquetes, 1187420)
	_, _, rrTA, riTA, credTA := Esperado(512044, jep)
	_, _, rrPQ, riPQ, credPQ := Esperado(1187420, jep)
	s.credito(30, credPQ, "TRANSF")
	s.credito(30, credTA, "TRANSF")
	s.retencion(30, "", rrTA+riTA)
	s.retencion(30, "", rrPQ+riPQ)

	// Crédito de ajuste: el banco paga de menos y transfiere la diferencia el mismo día.
	_, _, rr, ri, cred := Esperado(179510, jep)
	s.venta(18, TiempoAire, 179510)
	s.venta(18, Paquetes, 350000)
	_, _, rr2, ri2, cred2 := Esperado(350000, jep)
	s.credito(19, cred-841, "TRANSF")
	s.credito(19, 841, "TRANSF AJUSTE")
	s.credito(19, cred2, "TRANSF")
	s.retencion(19, TiempoAire, rr+ri)
	s.retencion(19, Paquetes, rr2+ri2)

	// Retención pendiente (Tiempo aire) y retención menor por 4,50 (Paquetes): ventas del 24, pago el 25.
	_, _, _, _, credTA24 := Esperado(191075, jep)
	_, _, rrP, riP, credP24 := Esperado(396000, jep)
	s.venta(24, TiempoAire, 191075)
	s.venta(24, Paquetes, 396000)
	s.credito(25, credTA24, "TRANSF")
	s.credito(25, credP24, "TRANSF")
	s.retencion(25, Paquetes, rrP+riP-450)

	// No llegó el crédito: ventas del 23 (lunes), pago el 24 sin movimientos.
	s.venta(23, TiempoAire, 100000)

	// Diferencia dentro de la tolerancia (3 centavos de 5): ventas del 20 (viernes)... pago el 23.
	s.venta(20, TiempoAire, 100000)
	_, _, rr3, ri3, cred3 := Esperado(100000, jep)
	s.credito(23, cred3-3, "TRANSF")
	s.retencion(23, TiempoAire, rr3+ri3)

	r := Conciliar(s.e)

	if d := buscar(t, r, 26, TiempoAire); d.Estado != EstadoOK || d.Diferencia != 0 || d.Escenarios[0] != EscenarioExacto {
		t.Errorf("pago exacto mal: %+v", d)
	}
	if d := buscar(t, r, 26, Paquetes); d.Estado != EstadoOK || d.Credito != d.EsperadoCredito {
		t.Errorf("el crédito mayor debía ir a Paquetes: %+v", d)
	}
	d := buscar(t, r, 30, TiempoAire)
	if d.Estado != EstadoOK || d.Total != 512044 || fechas(d.DiasVenta) != "27/11 28/11 29/11" || d.Escenarios[0] != EscenarioFinSemana {
		t.Errorf("fin de semana mal: estado=%s total=%d días=%s esc=%v", d.Estado, d.Total, fechas(d.DiasVenta), d.Escenarios)
	}
	d = buscar(t, r, 19, TiempoAire)
	if d.Estado != EstadoOK || len(d.Creditos) != 2 || d.Escenarios[len(d.Escenarios)-1] != EscenarioAjuste {
		t.Errorf("crédito de ajuste mal: estado=%s créditos=%d esc=%v", d.Estado, len(d.Creditos), d.Escenarios)
	}
	if d := buscar(t, r, 19, Paquetes); d.Estado != EstadoOK || len(d.Creditos) != 1 {
		t.Errorf("con el ajuste, Paquetes debía quedar con su único crédito: %+v", d)
	}
	if d := buscar(t, r, 25, TiempoAire); d.Estado != EstadoExcepcion || d.Motivo != "Retención pendiente" || d.Diferencia != d.EsperadoRetencion {
		t.Errorf("retención pendiente mal: %s %q dif=%d", d.Estado, d.Motivo, d.Diferencia)
	}
	if d := buscar(t, r, 25, Paquetes); d.Estado != EstadoExcepcion || d.Diferencia != 450 || !strings.Contains(d.Motivo, "retención no coincide") {
		t.Errorf("retención menor mal: %s %q dif=%d", d.Estado, d.Motivo, d.Diferencia)
	}
	if d := buscar(t, r, 24, TiempoAire); d.Estado != EstadoExcepcion || d.Motivo != "No llegó el crédito" {
		t.Errorf("crédito faltante mal: %s %q", d.Estado, d.Motivo)
	}
	if d := buscar(t, r, 23, TiempoAire); d.Estado != EstadoOK || d.Diferencia != 3 {
		t.Errorf("3 centavos con tolerancia de 5 debía cuadrar: %s dif=%d", d.Estado, d.Diferencia)
	}
	if d := buscar(t, r, 16, TiempoAire); d.Estado != EstadoPendiente || d.Motivo != "Faltan las ventas del 13/11, 14/11 y 15/11" {
		t.Errorf("sin ventas cargadas del 13 al 15 debía quedar pendiente: %s %q", d.Estado, d.Motivo)
	}
}

func TestDiasDePagoDelMes(t *testing.T) {
	r := Conciliar(Entrada{Mes: f(15), Parametros: jep, Feriados: feriadosNov})
	// Noviembre 2026: 21 días de lunes a viernes, menos los feriados 2 y 3 = 19 días de pago.
	if len(r.Dias) != 19*len(Productos) {
		t.Fatalf("esperaba 19 días de pago por producto, obtuve %d filas", len(r.Dias))
	}
	if r.Dias[0].FechaPago.Day() != 4 {
		t.Errorf("el primer día de pago de noviembre es el 4, obtuve %d", r.Dias[0].FechaPago.Day())
	}
}

func TestCreditoEnDiaNoHabilQuedaSinAsignar(t *testing.T) {
	s := nuevoEscenario()
	s.credito(28, 1000, "TRANSF") // sábado
	r := Conciliar(s.e)
	if len(r.CreditosSinAsignar) != 1 {
		t.Fatalf("un crédito en sábado debe quedar sin asignar, obtuve %d", len(r.CreditosSinAsignar))
	}
}

func TestReglaPorTexto(t *testing.T) {
	p := jep
	p.ReglaDosCreditos = "texto_extracto"
	esperado := []int64{1000, 500} // al revés de lo habitual: Tiempo aire espera más
	creds := []Credito{{Cent: 1000, Info: "Pago Paquetes"}, {Cent: 500, Info: "Pago TIEMPO AIRE"}}
	out := asignar(creds, func(c Credito) int64 { return c.Cent }, func(c Credito) string { return c.Info }, esperado, true)
	if out[0][0].Cent != 500 || out[1][0].Cent != 1000 {
		t.Fatalf("por texto debía respetar lo que dice el extracto aunque no cuadre: %+v", out)
	}
	out = asignar(creds, func(c Credito) int64 { return c.Cent }, func(c Credito) string { return c.Info }, esperado, false)
	if out[0][0].Cent != 1000 {
		t.Fatalf("por combinación debía ir el que cuadra: %+v", out)
	}
}

func TestDinero(t *testing.T) {
	for c, want := range map[int64]string{0: "USD 0,00", 450: "USD 4,50", 1023423: "USD 10.234,23", -10323: "USD -103,23"} {
		if got := dinero(c); got != want {
			t.Errorf("dinero(%d) = %q, quería %q", c, got, want)
		}
	}
}
