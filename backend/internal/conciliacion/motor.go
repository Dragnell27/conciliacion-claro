// Package conciliacion contiene las reglas de negocio de la conciliación diaria de Claro
// (docs/CONTEXTO.md, sección 4). El motor es puro: recibe ventas, créditos y retenciones y
// devuelve un resultado por día de pago y producto, sin tocar la base de datos.
package conciliacion

import (
	"fmt"
	"math/bits"
	"sort"
	"strings"
	"time"
)

const (
	TiempoAire = "tiempo_aire"
	Paquetes   = "paquetes"

	EstadoOK        = "ok"
	EstadoExcepcion = "excepcion"
	EstadoPendiente = "pendiente"

	EscenarioExacto    = "Pago exacto"
	EscenarioFinSemana = "Fin de semana"
	EscenarioFeriado   = "Feriado"
	EscenarioAjuste    = "Crédito de ajuste"
	maxCreditosPorDia  = 12 // tope para probar todas las combinaciones (2^12 = 4096)
)

// Productos en el orden en que se muestran.
var Productos = []string{TiempoAire, Paquetes}

// Parametros del banco. Los porcentajes van en centésimas de punto: 15 % = 1500.
type Parametros struct {
	IVA              int64 // 1500
	RetRenta         int64 // 275
	RetIVA           int64 // 2000
	ToleranciaCent   int64
	ReglaDosCreditos string // menor_tiempo_aire o texto_extracto
}

// VentaDia es el total vendido de un producto en un día (de los lotes de RCC confirmados).
type VentaDia struct {
	Fecha    time.Time
	Producto string
	Cantidad int
	Cent     int64
}

// Credito es un movimiento del extracto.
type Credito struct {
	LoteID     string    `json:"lote_id"`
	Fila       int       `json:"fila"`
	Fecha      time.Time `json:"fecha"`
	Asignacion string    `json:"asignacion"`
	Info       string    `json:"info"`
	Cent       int64     `json:"centavos"`
}

// Retencion es un comprobante de retención.
type Retencion struct {
	ID       string    `json:"id"`
	Numero   string    `json:"numero"`
	Fecha    time.Time `json:"fecha"`
	Producto string    `json:"producto,omitempty"` // vacío: se asocia por valor
	Cent     int64     `json:"centavos"`
}

// Rango de fechas cubierto por un lote, ambos extremos incluidos.
type Rango struct{ Desde, Hasta time.Time }

// Entrada reúne todo lo que el motor necesita para un banco y un mes de pagos.
type Entrada struct {
	Mes               time.Time // cualquier día del mes; se usan los días de pago de ese mes
	Parametros        Parametros
	Feriados          map[string]bool // AAAA-MM-DD
	Ventas            []VentaDia
	CoberturaVentas   []Rango
	Creditos          []Credito
	CoberturaCreditos []Rango
	Retenciones       []Retencion
}

// Dia es el resultado de un día de pago y un producto.
type Dia struct {
	FechaPago         time.Time   `json:"fecha_pago"`
	Producto          string      `json:"producto"`
	DiasVenta         []time.Time `json:"dias_venta"`
	Ventas            int         `json:"ventas"`
	Total             int64       `json:"total"`
	Base              int64       `json:"base"`
	IVA               int64       `json:"iva"`
	RetRenta          int64       `json:"ret_renta"`
	RetIVA            int64       `json:"ret_iva"`
	EsperadoCredito   int64       `json:"esperado_credito"`
	EsperadoRetencion int64       `json:"esperado_retencion"`
	Credito           int64       `json:"credito"`
	Retencion         int64       `json:"retencion"`
	Diferencia        int64       `json:"diferencia"` // total − crédito − retención
	Creditos          []Credito   `json:"creditos"`
	Retenciones       []Retencion `json:"retenciones"`
	Escenarios        []string    `json:"escenarios"`
	Estado            string      `json:"estado"`
	Motivo            string      `json:"motivo"`
}

// Resultado de conciliar un mes.
type Resultado struct {
	Dias                  []Dia
	CreditosSinAsignar    []Credito   // créditos con fecha que no es día de pago
	RetencionesSinAsignar []Retencion // retenciones sin día de pago que les corresponda
}

func clave(t time.Time) string { return t.Format("2006-01-02") }

// Habil indica si el día es laborable: ni sábado, ni domingo, ni feriado.
func Habil(d time.Time, feriados map[string]bool) bool {
	wd := d.Weekday()
	return wd != time.Saturday && wd != time.Sunday && !feriados[clave(d)]
}

// DiasDeVenta devuelve los días cuyas ventas se pagan en fechaPago: el hábil anterior más los
// no hábiles intermedios. Así viernes, sábado y domingo se pagan el lunes, y un feriado se agrupa
// hasta el siguiente hábil.
func DiasDeVenta(fechaPago time.Time, feriados map[string]bool) []time.Time {
	var dias []time.Time
	d := fechaPago.AddDate(0, 0, -1)
	for i := 0; i < 15; i++ { // ningún tramo sin hábiles dura dos semanas
		dias = append(dias, d)
		if Habil(d, feriados) {
			break
		}
		d = d.AddDate(0, 0, -1)
	}
	sort.Slice(dias, func(i, j int) bool { return dias[i].Before(dias[j]) })
	return dias
}

// redondear divide redondeando a la mitad hacia arriba (para valores no negativos).
func redondear(a, b int64) int64 { return (2*a + b) / (2 * b) }

// Esperado calcula, desde el total vendido con IVA incluido, la base, el IVA, las retenciones y
// el crédito que debería llegar. Se calcula sobre el total del día de pago, no fila a fila.
func Esperado(total int64, p Parametros) (base, iva, retRenta, retIVA, credito int64) {
	if total <= 0 {
		return 0, 0, 0, 0, total
	}
	base = redondear(total*10000, 10000+p.IVA)
	iva = total - base
	retRenta = redondear(base*p.RetRenta, 10000)
	retIVA = redondear(iva*p.RetIVA, 10000)
	return base, iva, retRenta, retIVA, total - retRenta - retIVA
}

// Conciliar ejecuta las reglas para cada día de pago del mes y cada producto.
func Conciliar(e Entrada) Resultado {
	ventas := map[string]map[string]VentaDia{} // fecha → producto → venta
	for _, v := range e.Ventas {
		k := clave(v.Fecha)
		if ventas[k] == nil {
			ventas[k] = map[string]VentaDia{}
		}
		acum := ventas[k][v.Producto]
		acum.Cantidad += v.Cantidad
		acum.Cent += v.Cent
		ventas[k][v.Producto] = acum
	}
	creditos := map[string][]Credito{}
	for _, c := range e.Creditos {
		creditos[clave(c.Fecha)] = append(creditos[clave(c.Fecha)], c)
	}
	retenciones := map[string][]Retencion{}
	for _, r := range e.Retenciones {
		retenciones[clave(r.Fecha)] = append(retenciones[clave(r.Fecha)], r)
	}

	var res Resultado
	usadosCred, usadasRet := map[string]bool{}, map[string]bool{}
	inicio := time.Date(e.Mes.Year(), e.Mes.Month(), 1, 0, 0, 0, 0, time.UTC)
	for pago := inicio; pago.Month() == inicio.Month(); pago = pago.AddDate(0, 0, 1) {
		if !Habil(pago, e.Feriados) {
			continue
		}
		k := clave(pago)
		usadosCred[k], usadasRet[k] = true, true
		res.Dias = append(res.Dias, conciliarDia(e, pago, ventas, creditos[k], retenciones[k])...)
	}
	for k, cs := range creditos {
		if !usadosCred[k] && mismoMes(cs[0].Fecha, inicio) {
			res.CreditosSinAsignar = append(res.CreditosSinAsignar, cs...)
		}
	}
	for k, rs := range retenciones {
		if !usadasRet[k] && mismoMes(rs[0].Fecha, inicio) {
			res.RetencionesSinAsignar = append(res.RetencionesSinAsignar, rs...)
		}
	}
	return res
}

func mismoMes(a, b time.Time) bool { return a.Year() == b.Year() && a.Month() == b.Month() }

func conciliarDia(e Entrada, pago time.Time, ventas map[string]map[string]VentaDia, creds []Credito, rets []Retencion) []Dia {
	p := e.Parametros
	diasVenta := DiasDeVenta(pago, e.Feriados)
	var escenarios []string
	finSemana, feriado := false, false
	for _, d := range diasVenta {
		switch {
		case e.Feriados[clave(d)]:
			feriado = true
		case !Habil(d, e.Feriados):
			finSemana = true
		}
	}
	if finSemana {
		escenarios = append(escenarios, EscenarioFinSemana)
	}
	if feriado {
		escenarios = append(escenarios, EscenarioFeriado)
	}

	var faltanVentas []string
	for _, d := range diasVenta {
		if !cubierto(d, e.CoberturaVentas) {
			faltanVentas = append(faltanVentas, d.Format("02/01"))
		}
	}
	creditoCargado := cubierto(pago, e.CoberturaCreditos)

	dias := make([]Dia, len(Productos))
	esperadoCred := make([]int64, len(Productos))
	esperadoRet := make([]int64, len(Productos))
	for i, prod := range Productos {
		d := Dia{FechaPago: pago, Producto: prod, DiasVenta: diasVenta, Creditos: []Credito{}, Retenciones: []Retencion{}}
		for _, dv := range diasVenta {
			v := ventas[clave(dv)][prod]
			d.Ventas += v.Cantidad
			d.Total += v.Cent
		}
		d.Base, d.IVA, d.RetRenta, d.RetIVA, d.EsperadoCredito = Esperado(d.Total, p)
		d.EsperadoRetencion = d.RetRenta + d.RetIVA
		esperadoCred[i], esperadoRet[i] = d.EsperadoCredito, d.EsperadoRetencion
		dias[i] = d
	}

	// Créditos: por texto del extracto si la regla lo pide y se puede; si no, la combinación que
	// mejor cuadra con lo esperado. Con dos créditos equivale a "el menor es Tiempo aire".
	for i, prod := range asignar(creds, func(c Credito) int64 { return c.Cent }, func(c Credito) string { return c.Info }, esperadoCred, p.ReglaDosCreditos == "texto_extracto") {
		dias[i].Creditos = prod
	}
	// Retenciones: primero las que traen producto; las demás, por la combinación que mejor cuadra.
	var sinProducto []Retencion
	for _, r := range rets {
		if i := indiceProducto(r.Producto); i >= 0 {
			dias[i].Retenciones = append(dias[i].Retenciones, r)
		} else {
			sinProducto = append(sinProducto, r)
		}
	}
	faltante := make([]int64, len(Productos))
	for i := range dias {
		faltante[i] = esperadoRet[i] - sumaRet(dias[i].Retenciones)
	}
	for i, rs := range asignar(sinProducto, func(r Retencion) int64 { return r.Cent }, func(Retencion) string { return "" }, faltante, false) {
		dias[i].Retenciones = append(dias[i].Retenciones, rs...)
	}

	for i := range dias {
		d := &dias[i]
		for _, c := range d.Creditos {
			d.Credito += c.Cent
		}
		d.Retencion = sumaRet(d.Retenciones)
		d.Diferencia = d.Total - d.Credito - d.Retencion
		d.Escenarios = append([]string{}, escenarios...)
		if len(d.Creditos) > 1 {
			d.Escenarios = append(d.Escenarios, EscenarioAjuste)
		}
		clasificar(d, p.ToleranciaCent, faltanVentas, creditoCargado)
		if d.Estado == EstadoOK && len(d.Escenarios) == 0 {
			d.Escenarios = []string{EscenarioExacto}
		}
	}
	return dias
}

func clasificar(d *Dia, tol int64, faltanVentas []string, creditoCargado bool) {
	dentro := func(x int64) bool { return x >= -tol && x <= tol }
	switch {
	case len(faltanVentas) > 0:
		d.Estado, d.Motivo = EstadoPendiente, "Faltan las ventas del "+unir(faltanVentas)
	case d.Total == 0 && d.Credito == 0 && d.Retencion == 0:
		d.Estado, d.Motivo = EstadoOK, "Sin ventas en estos días"
	case d.Credito == 0 && !creditoCargado:
		d.Estado, d.Motivo = EstadoPendiente, "El extracto de este día todavía no está cargado"
	case dentro(d.Diferencia):
		d.Estado = EstadoOK
	case d.Credito == 0:
		d.Estado, d.Motivo = EstadoExcepcion, "No llegó el crédito"
	case !dentro(d.Credito - d.EsperadoCredito):
		d.Estado, d.Motivo = EstadoExcepcion, "El crédito no coincide con lo esperado"
	case d.Retencion == 0:
		d.Estado, d.Motivo = EstadoExcepcion, "Retención pendiente"
	default:
		d.Estado, d.Motivo = EstadoExcepcion, "La retención no coincide con lo esperado"
	}
}

func unir(s []string) string {
	if len(s) <= 1 {
		return strings.Join(s, "")
	}
	return strings.Join(s[:len(s)-1], ", ") + " y " + s[len(s)-1]
}

func cubierto(d time.Time, rangos []Rango) bool {
	for _, r := range rangos {
		if !d.Before(r.Desde) && !d.After(r.Hasta) {
			return true
		}
	}
	return false
}

func indiceProducto(p string) int {
	for i, x := range Productos {
		if x == p {
			return i
		}
	}
	return -1
}

func sumaRet(rs []Retencion) int64 {
	var s int64
	for _, r := range rs {
		s += r.Cent
	}
	return s
}

// asignar reparte movimientos entre los productos. Con porTexto, se usa la información
// adicional ("paquete" o "tiempo aire") cuando todos se pueden clasificar así. Si no, se prueba
// cada combinación y se elige la de menor diferencia total con lo esperado; ante empate, la que
// deja el movimiento más chico en Tiempo aire (regla observada en JEP).
func asignar[T any](items []T, monto func(T) int64, texto func(T) string, esperado []int64, porTexto bool) [][]T {
	out := make([][]T, len(Productos))
	if len(items) == 0 {
		return out
	}
	if porTexto {
		todos := true
		for _, it := range items {
			n := strings.ToLower(texto(it))
			switch {
			case strings.Contains(n, "paquete"):
				out[1] = append(out[1], it)
			case strings.Contains(n, "tiempo aire"):
				out[0] = append(out[0], it)
			default:
				todos = false
			}
		}
		if todos {
			return out
		}
		out = make([][]T, len(Productos))
	}
	if len(items) > maxCreditosPorDia {
		// Caso anómalo: se ordena y se reparte de menor a mayor sin buscar la combinación óptima.
		sort.Slice(items, func(i, j int) bool { return monto(items[i]) < monto(items[j]) })
		out[0], out[1] = items[:len(items)/2], items[len(items)/2:]
		return out
	}
	menor := 0
	for i := range items {
		if monto(items[i]) < monto(items[menor]) {
			menor = i
		}
	}
	// Puntaje de una combinación (bit en 1: va a Tiempo aire). Se compara en orden:
	// diferencia total, luego si el movimiento más chico quedó fuera de Tiempo aire, luego cuántos van ahí.
	puntaje := func(m uint) [3]int64 {
		var ta, pq int64
		for i := range items {
			if m&(1<<i) != 0 {
				ta += monto(items[i])
			} else {
				pq += monto(items[i])
			}
		}
		var menorFuera int64
		if m&(1<<menor) == 0 {
			menorFuera = 1
		}
		return [3]int64{abs(ta-esperado[0]) + abs(pq-esperado[1]), menorFuera, int64(bits.OnesCount(m))}
	}
	mejor, mejorP := uint(0), puntaje(0)
	for m := uint(1); m < 1<<len(items); m++ {
		if p := puntaje(m); p[0] < mejorP[0] || p[0] == mejorP[0] && (p[1] < mejorP[1] || p[1] == mejorP[1] && p[2] < mejorP[2]) {
			mejor, mejorP = m, p
		}
	}
	for i, it := range items {
		if mejor&(1<<i) != 0 {
			out[0] = append(out[0], it)
		} else {
			out[1] = append(out[1], it)
		}
	}
	return out
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// Resumen en texto para mensajes del sistema en la bandeja.
func (d Dia) Resumen() string {
	return fmt.Sprintf("%s del %s: esperado %s, crédito %s, retención %s, diferencia %s",
		nombreProducto(d.Producto), d.FechaPago.Format("02/01/2006"), dinero(d.Total), dinero(d.Credito), dinero(d.Retencion), dinero(d.Diferencia))
}

func nombreProducto(p string) string {
	if p == Paquetes {
		return "Paquetes"
	}
	return "Tiempo aire"
}

func dinero(c int64) string {
	signo := ""
	if c < 0 {
		signo, c = "-", -c
	}
	entero := fmt.Sprint(c / 100)
	var b strings.Builder
	for i, r := range entero {
		if i > 0 && (len(entero)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	return fmt.Sprintf("USD %s%s,%02d", signo, b.String(), c%100)
}
