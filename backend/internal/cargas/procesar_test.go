package cargas

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// rccSintetico imita el reporte: título, fila vacía, encabezado, datos y una fila de total.
var rccSintetico = [][]string{
	{"Tarjetas facturadas a instituciones bancarias"},
	{},
	{"Fecha", "Hora", "Autorización Banco", "Autorización Claro", "Valor", "Teléfono", "Origen", "Factura", "Producto"},
	{"30/11/2026", "23:58:41", "5081274", "C99001", "5.00", "0991234512", "WEB", "001-001-1", "Tiempo aire"},
	{"30/11/2026", "23:57:09", "5081260", "", "10.00", "0987654384", "APP", "", "Paquetes"},
	{"29/11/2026 08:00:00", "", "5081241", "", "1", "", "", "", "PVIR"},
	{"", "", "", "", "", "", "", "", ""},
	{"TOTAL", "", "", "", "16.00", "", "", "", ""},
}

func TestProcesarRCC(t *testing.T) {
	r, err := ProcesarRCC(rccSintetico)
	if err != nil {
		t.Fatal(err)
	}
	if r.Leidas != 3 || r.TotalErrors != 0 || len(r.RCC) != 3 {
		t.Fatalf("esperaba 3 filas válidas, obtuve leidas=%d errores=%v", r.Leidas, r.Errores)
	}
	if r.Omitidas["totales"] != 1 {
		t.Errorf("la fila TOTAL debe omitirse: %v", r.Omitidas)
	}
	if r.Totales["tiempo_aire"] != 600 || r.Totales["paquetes"] != 1000 {
		t.Errorf("totales por producto mal: %v", r.Totales)
	}
	if r.Desde.Format("02/01") != "29/11" || r.Hasta.Format("02/01") != "30/11" {
		t.Errorf("rango de fechas mal: %v a %v", r.Desde, r.Hasta)
	}
	if r.RCC[0].Fila != 4 || r.RCC[0].Telefono != "09******12" {
		t.Errorf("la fila debe numerarse como en Excel y el teléfono enmascararse: %+v", r.RCC[0])
	}
	if r.RCC[2].Hora == nil || horaATexto(*r.RCC[2].Hora) != "08:00:00" {
		t.Errorf("la hora debe salir de la fecha cuando la columna Hora está vacía: %+v", r.RCC[2])
	}
}

func TestProcesarRCCConErrores(t *testing.T) {
	tabla := [][]string{
		{"Fecha", "Autorización", "Valor", "Producto"},
		{"31/02/2026", "1", "5", "Tiempo aire"},
		{"01/11/2026", "", "abc", "Seguro"},
		{"01/11/2026", "2", "5", "Paquetes"},
	}
	r, err := ProcesarRCC(tabla)
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalErrors != 2 || len(r.RCC) != 1 {
		t.Fatalf("esperaba 2 filas con error y 1 válida, obtuve %d y %d", r.TotalErrors, len(r.RCC))
	}
	columnas := map[string]bool{}
	for _, e := range r.Errores {
		columnas[e.Columna] = true
		if e.Fila != 2 && e.Fila != 3 {
			t.Errorf("fila de error mal numerada: %+v", e)
		}
	}
	for _, c := range []string{"Fecha", "Autorización del banco", "Valor", "Producto"} {
		if !columnas[c] {
			t.Errorf("faltó el error de la columna %s: %v", c, r.Errores)
		}
	}
}

func TestFaltaColumnaObligatoria(t *testing.T) {
	_, err := ProcesarExtracto([][]string{
		{"Cuenta", "Fecha valor", "Nº documento", "Información adicional", "Importe"},
		{"1", "01/11/2026", "9", "COOP JEP", "10"},
	}, "COOP JEP")
	var ea ErrArchivo
	if !errors.As(err, &ea) || !strings.Contains(ea.Msg, `"Asignación"`) {
		t.Fatalf("debía pedir la columna Asignación, obtuve %v", err)
	}
}

func TestProcesarExtractoFiltraPorBanco(t *testing.T) {
	tabla := [][]string{
		{"Movimientos bancarios noviembre 2026"},
		{"Cuenta", "Fecha valor", "Nº documento", "Información adicional", "Regla contable", "Asignación", "Importe"},
		{"0012", "30/11/2026", "777", "TRANSF COOP JEP TIEMPO AIRE", "R1", "A-100", "4843.66"},
		{"0012", "30/11/2026", "778", "Transf. Coop JEP paquetes", "R1", "A-101", "11231.40"},
		{"0012", "30/11/2026", "779", "TRANSF OTRA COOPERATIVA", "R1", "A-102", "999.00"},
		{"0012", "30/11/2026", "780", "COOP JEP COMISION", "R2", "A-103", "-5.00"},
		{"0012", "30/11/2026", "781", "COOP JEP", "R1", "", "100.00"},
	}
	r, err := ProcesarExtracto(tabla, "coop jep")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Extracto) != 2 || r.TotalErrors != 1 {
		t.Fatalf("esperaba 2 créditos válidos y 1 sin asignación, obtuve %d y %d", len(r.Extracto), r.TotalErrors)
	}
	if r.Omitidas["otros movimientos"] != 1 || r.Omitidas["débitos"] != 1 {
		t.Errorf("omitidas mal contadas: %v", r.Omitidas)
	}
	if r.Totales["creditos"] != 484366+1123140 {
		t.Errorf("total de créditos mal: %d", r.Totales["creditos"])
	}
}

func TestExtractoSinTextoConfigurado(t *testing.T) {
	_, err := ProcesarExtracto([][]string{{"x"}}, "  ")
	var ea ErrArchivo
	if !errors.As(err, &ea) || !strings.Contains(ea.Msg, "Bancos") {
		t.Fatalf("debía pedir configurar el texto en Bancos, obtuve %v", err)
	}
}

func TestLeerFormatos(t *testing.T) {
	csv := "Fecha;Autorización;Valor;Producto\r\n30/11/2026;1;5,00;Tiempo aire\r\n"
	tabla, formato, err := Leer([]byte(csv))
	if err != nil || formato != "texto" || len(tabla) != 2 || tabla[1][2] != "5,00" {
		t.Fatalf("CSV con punto y coma mal leído: %v %v %v", tabla, formato, err)
	}

	tsv := "Fecha\tValor\n30/11/2026\t5.00\n"
	if tabla, _, err := Leer([]byte(tsv)); err != nil || tabla[1][1] != "5.00" {
		t.Fatalf("TSV mal leído: %v %v", tabla, err)
	}

	// Windows-1252: "Autorización" con ó = 0xF3.
	w1252 := []byte("Fecha,Autorizaci\xf3n\n30/11/2026,1\n")
	if tabla, _, err := Leer(w1252); err != nil || tabla[0][1] != "Autorización" {
		t.Fatalf("Windows-1252 mal decodificado: %v %v", tabla, err)
	}

	htm := `<html><body><table><tr><th>Fecha</th><th>Valor</th></tr><tr><td>30/11/2026</td><td>5.00</td></tr></table></body></html>`
	if tabla, formato, err := Leer([]byte(htm)); err != nil || formato != "html" || tabla[1][1] != "5.00" {
		t.Fatalf(".xls en HTML mal leído: %v %v %v", tabla, formato, err)
	}

	ole := append([]byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}, make([]byte, 64)...)
	var ea ErrArchivo
	if _, _, err := Leer(ole); !errors.As(err, &ea) || !strings.Contains(ea.Msg, ".xlsx") {
		t.Fatalf("el .xls binario debe rechazarse con instrucciones, obtuve %v", err)
	}

	if _, _, err := Leer([]byte("\x00\x01\x02binario")); !errors.As(err, &ea) {
		t.Fatalf("un binario desconocido debe rechazarse, obtuve %v", err)
	}
}

func TestLeerXLSXConFechaSerial(t *testing.T) {
	f := excelize.NewFile()
	_ = f.SetSheetRow("Sheet1", "A1", &[]any{"Fecha", "Autorización", "Valor", "Producto"})
	_ = f.SetSheetRow("Sheet1", "A2", &[]any{46356.5, "5081274", 5.5, "Paquetes"})
	estilo, _ := f.NewStyle(&excelize.Style{NumFmt: 14}) // m/d/yy: formato US que no debe confundir
	_ = f.SetCellStyle("Sheet1", "A2", "A2", estilo)
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	tabla, formato, err := Leer(buf.Bytes())
	if err != nil || formato != "xlsx" {
		t.Fatalf("xlsx no leído: %v %v", formato, err)
	}
	r, err := ProcesarRCC(tabla)
	if err != nil || len(r.RCC) != 1 {
		t.Fatalf("xlsx no procesado: %v %+v", err, r)
	}
	if got := r.RCC[0].Fecha.Format("2006-01-02"); got != "2026-11-30" || r.RCC[0].ValorCentavos != 550 {
		t.Errorf("fecha o valor del xlsx mal: %s %d", got, r.RCC[0].ValorCentavos)
	}
}

func TestNombreSeguro(t *testing.T) {
	for in, want := range map[string]string{
		"../../etc/passwd":         "passwd",
		`C:\Users\ana\RCC nov.xls`: "RCC nov.xls",
		"rcc\x00\n.xlsx":           "rcc.xlsx",
		"":                         "archivo",
	} {
		if got := nombreSeguro(in); got != want {
			t.Errorf("nombreSeguro(%q) = %q; quería %q", in, got, want)
		}
	}
}
