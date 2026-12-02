// Command muestras genera archivos SINTÉTICOS de JEP para noviembre de 2026 mientras Claro
// entrega las muestras reales: un RCC con ~66 mil ventas, un extracto bancario coherente con
// esas ventas y un RCC pequeño con errores. No contienen datos reales.
//
// Reglas aplicadas (docs/CONTEXTO.md, sección 4): cada día se paga el siguiente día hábil, viernes
// a domingo se pagan el lunes, los feriados se agrupan hasta el siguiente hábil, el crédito es la
// venta menos retención de renta (2,75 % de la base) y de IVA (20 % del IVA 15 %), y un día trae
// un crédito de ajuste. Todo esto es una suposición razonable hasta tener el papel de trabajo.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

var feriados = map[string]bool{"2026-11-02": true, "2026-11-03": true}

func habil(d time.Time) bool {
	wd := d.Weekday()
	return wd != time.Saturday && wd != time.Sunday && !feriados[d.Format("2006-01-02")]
}

// diaDePago devuelve el siguiente día hábil después de la venta.
func diaDePago(venta time.Time) time.Time {
	d := venta.AddDate(0, 0, 1)
	for !habil(d) {
		d = d.AddDate(0, 0, 1)
	}
	return d
}

func base(total int64) int64 { return (total*100 + 57) / 115 } // total / 1,15 redondeado

func monto2(c int64) string { return fmt.Sprintf("%d.%02d", c/100, c%100) }

// credito aplica las retenciones sobre el total vendido (en centavos).
func credito(total int64) int64 {
	base := base(total)
	iva := total - base
	retRenta := (base*275 + 5000) / 10000
	retIVA := (iva*20 + 50) / 100
	return total - retRenta - retIVA
}

func main() {
	dir := flag.String("dir", "data/muestras", "carpeta de salida")
	codigo := flag.String("codigo", "COOPJEP", "código de Axis del banco")
	textoBanco := flag.String("texto", "COOP JEP", "texto del banco en la información adicional del extracto")
	semilla := flag.Uint64("semilla", 2026, "semilla de los datos aleatorios (cambiarla da otro banco)")
	flag.Parse()
	if err := os.MkdirAll(*dir, 0o700); err != nil {
		log.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(*semilla, 11))
	inicio := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)

	// Ventas
	rcc := excelize.NewFile()
	sw, err := rcc.NewStreamWriter("Sheet1")
	if err != nil {
		log.Fatal(err)
	}
	fila := 1
	escribir := func(v ...any) {
		celda, _ := excelize.CoordinatesToCellName(1, fila)
		if err := sw.SetRow(celda, v); err != nil {
			log.Fatal(err)
		}
		fila++
	}
	escribir("Tarjetas facturadas a instituciones bancarias")
	escribir("Institución: " + *codigo + "   Desde: 30/10/2026   Hasta: 01/12/2026")
	escribir()
	escribir("Fecha", "Hora", "Autorización Banco", "Autorización Claro", "Valor", "Teléfono", "Origen", "Factura", "Producto")

	type clave struct {
		pago     string
		producto string
	}
	porPago := map[clave]int64{}
	porDia := map[clave]int64{} // venta por día y producto, para el mayor de SAP
	autorizacion := 5_000_000
	var totalVentas int64
	// Desde el 30 de octubre: esas ventas se pagan el 4 de noviembre, tras los feriados del 2 y 3.
	for d := -2; d < 30; d++ {
		dia := inicio.AddDate(0, 0, d)
		pago := diaDePago(dia).Format("2006-01-02")
		for _, p := range []struct {
			nombre  string
			ventas  int
			valores []int64
		}{
			{"Tiempo aire", 1250 + rng.IntN(150), []int64{100, 200, 300, 500, 1000}},
			{"Paquetes", 850 + rng.IntN(120), []int64{300, 500, 1000, 1500, 2000}},
		} {
			for i := 0; i < p.ventas; i++ {
				autorizacion++
				v := p.valores[rng.IntN(len(p.valores))]
				seg := rng.IntN(86400)
				escribir(dia.Format("02/01/2006"), fmt.Sprintf("%02d:%02d:%02d", seg/3600, seg%3600/60, seg%60),
					fmt.Sprint(autorizacion), fmt.Sprintf("C%07d", autorizacion-4_000_000),
					fmt.Sprintf("%d.%02d", v/100, v%100), fmt.Sprintf("09%08d", rng.IntN(100_000_000)),
					[]string{"WEB", "APP", "VENTANILLA"}[rng.IntN(3)], fmt.Sprintf("001-002-%09d", autorizacion), p.nombre)
				porPago[clave{pago, p.nombre}] += v
				porDia[clave{dia.Format("2006-01-02"), p.nombre}] += v
				totalVentas += v
			}
		}
	}
	escribir()
	escribir("TOTAL", "", "", "", fmt.Sprintf("%d.%02d", totalVentas/100, totalVentas%100))
	if err := sw.Flush(); err != nil {
		log.Fatal(err)
	}
	guardar(rcc, filepath.Join(*dir, "RCC_"+*codigo+"_20261030_20261201.xlsx"))

	// Extracto del banco receptor: solo créditos con fecha valor en noviembre.
	ext := excelize.NewFile()
	_ = ext.SetSheetRow("Sheet1", "A1", &[]any{"Movimientos bancarios 2026 - noviembre"})
	_ = ext.SetSheetRow("Sheet1", "A3", &[]any{"Cuenta", "Fecha valor", "Nº documento", "Información adicional", "Regla contable", "Asignación", "Importe"})
	var claves []clave
	for k := range porPago {
		if k.pago < "2026-12-01" {
			claves = append(claves, k)
		}
	}
	sort.Slice(claves, func(i, j int) bool {
		if claves[i].pago != claves[j].pago {
			return claves[i].pago < claves[j].pago
		}
		return claves[i].producto > claves[j].producto // Tiempo aire antes que Paquetes
	})
	f, doc, asig := 4, 880_000, 2_000_120_000
	mov := func(fecha time.Time, info, regla string, importe int64) {
		doc++
		asig++
		celda := fmt.Sprintf("A%d", f)
		_ = ext.SetSheetRow("Sheet1", celda, &[]any{"0012345678", fecha.Format("02/01/2006"), fmt.Sprint(doc), info, regla,
			fmt.Sprint(asig), fmt.Sprintf("%d.%02d", importe/100, importe%100)})
		f++
	}
	// Retenciones: una por crédito, con dos casos para la bandeja de excepciones.
	retenciones := "Número;Fecha;Producto;Base;Valor\r\n"
	numRet := 0
	for _, k := range claves {
		fecha, _ := time.Parse("2006-01-02", k.pago)
		texto := "TRANSFERENCIA " + *textoBanco + " TIEMPO AIRE"
		if k.producto == "Paquetes" {
			texto = "TRANSFERENCIA " + *textoBanco + " PAQUETES"
		}
		monto := credito(porPago[k])
		retenido := porPago[k] - monto
		switch {
		case k.pago == "2026-11-25" && k.producto == "Tiempo aire":
			// Falta el PDF de esta retención: queda "Retención pendiente".
		case k.pago == "2026-11-24" && k.producto == "Paquetes":
			numRet++
			retenciones += fmt.Sprintf("001-001-%09d;%s;Paquetes;%s;%s\r\n", numRet, fecha.Format("02/01/2006"), monto2(base(porPago[k])), monto2(retenido-450))
		default:
			numRet++
			producto := k.producto
			if numRet%3 == 0 {
				producto = "" // sin producto: el sistema la asocia por valor
			}
			retenciones += fmt.Sprintf("001-001-%09d;%s;%s;%s;%s\r\n", numRet, fecha.Format("02/01/2006"), producto, monto2(base(porPago[k])), monto2(retenido))
		}
		if k.pago == "2026-11-19" && k.producto == "Tiempo aire" {
			// Crédito de ajuste: el banco paga de menos y el mismo día transfiere la diferencia.
			mov(fecha, texto, "40", monto-841)
			mov(fecha, texto+" AJUSTE", "40", 841)
		} else {
			mov(fecha, texto, "40", monto)
		}
		// Movimientos de otros clientes y débitos que el cargador debe ignorar.
		mov(fecha, "TRANSFERENCIA COOPERATIVA OTRA LTDA", "40", int64(100_000+rng.IntN(500_000)))
		if rng.IntN(3) == 0 {
			mov(fecha, "COMISION SERVICIO BANCARIO", "50", -int64(150+rng.IntN(300)))
		}
	}
	guardar(ext, filepath.Join(*dir, "EXTRACTO_BANCO_GUAYAQUIL_202611.xlsx"))

	// Mayor de SAP: una CxC por día de venta y producto, más cobros que el cargador debe omitir.
	mayor := excelize.NewFile()
	_ = mayor.SetSheetRow("Sheet1", "A1", &[]any{"Mayor de deudores " + *codigo})
	_ = mayor.SetSheetRow("Sheet1", "A3", &[]any{"Nº documento", "Fecha de documento", "Asignación", "Referencia", "Texto", "Importe en moneda local"})
	var dias []clave
	for k := range porDia {
		dias = append(dias, k)
	}
	sort.Slice(dias, func(i, j int) bool {
		if dias[i].pago != dias[j].pago {
			return dias[i].pago < dias[j].pago
		}
		return dias[i].producto > dias[j].producto
	})
	fm, docSAP := 4, 1_400_000_000
	for _, k := range dias {
		docSAP++
		fecha, _ := time.Parse("2006-01-02", k.pago)
		_ = mayor.SetSheetRow("Sheet1", fmt.Sprintf("A%d", fm), &[]any{fmt.Sprint(docSAP), fecha.Format("02/01/2006"), *codigo,
			"RCC " + fecha.Format("02/01"), "CxC " + *textoBanco + " " + strings.ToUpper(k.producto) + " " + fecha.Format("02/01/2006"), monto2(porDia[k])})
		fm++
		if fecha.Day() == 15 {
			docSAP++
			_ = mayor.SetSheetRow("Sheet1", fmt.Sprintf("A%d", fm), &[]any{fmt.Sprint(docSAP), fecha.Format("02/01/2006"), *codigo, "COBRO",
				"Compensación parcial", "-" + monto2(porDia[k]/2)})
			fm++
		}
	}
	guardar(mayor, filepath.Join(*dir, "MAYOR_SAP_"+*codigo+"_202611.xlsx"))
	if err := os.WriteFile(filepath.Join(*dir, "RETENCIONES_JEP_202611.csv"), []byte(retenciones), 0o600); err != nil {
		log.Fatal(err)
	}

	// RCC pequeño con errores, para ver cómo se reportan.
	conErrores := "Fecha;Hora;Autorización Banco;Valor;Teléfono;Producto\r\n" +
		"30/11/2026;10:00:00;9000001;5.00;0991111111;Tiempo aire\r\n" +
		"31/11/2026;10:01:00;9000002;5.00;0992222222;Tiempo aire\r\n" +
		"30/11/2026;10:02:00;;abc;0993333333;Paquetes\r\n" +
		"30/11/2026;10:03:00;9000004;10.00;0994444444;Seguro de vida\r\n"
	if err := os.WriteFile(filepath.Join(*dir, "RCC_con_errores.csv"), []byte(conErrores), 0o600); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Archivos sintéticos en %s:\n", *dir)
	fmt.Printf("  RCC_%s_20261030_20261201.xlsx  %d ventas\n", *codigo, fila-7)
	fmt.Printf("  EXTRACTO_BANCO_GUAYAQUIL_202611.xlsx  %d movimientos\n", f-4)
	fmt.Printf("  RETENCIONES_JEP_202611.csv  %d retenciones (falta la de Tiempo aire del 25/11; la de Paquetes del 24/11 tiene 4,50 menos)\n", numRet)
	fmt.Printf("  MAYOR_SAP_%s_202611.xlsx  %d partidas (incluye cobros que se omiten)\n", *codigo, fm-4)
	fmt.Println("  RCC_con_errores.csv")
	fmt.Printf("Antes de cargar el extracto, configura en Bancos el texto %q para %s.\n", *textoBanco, *codigo)
}

func guardar(f *excelize.File, ruta string) {
	if err := f.SaveAs(ruta); err != nil {
		log.Fatal(err)
	}
	_ = f.Close()
}
