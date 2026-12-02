package cierre

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"
	"github.com/xuri/excelize/v2"
)

// Los formatos de salida son una propuesta: se ajustan al formato actual de Claro cuando
// Contabilidad entregue sus plantillas (requisito no funcional del documento de alcance).

func monto(c int64) float64 { return float64(c) / 100 }

// fecha "2026-11-30" → "30/11/2026"
func fechaLocal(iso string) string {
	if len(iso) < 10 {
		return iso
	}
	return iso[8:10] + "/" + iso[5:7] + "/" + iso[0:4]
}

// seguro evita que un texto de origen externo se interprete como fórmula si alguien
// copia la celda a otra planilla o la exporta a CSV.
func seguro(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

type hoja struct {
	f      *excelize.File
	nombre string
	fila   int
	monto  int
	titulo int
	negr   int
}

func nuevaHoja(nombre string) (*hoja, error) {
	f := excelize.NewFile()
	if err := f.SetSheetName("Sheet1", nombre); err != nil {
		return nil, err
	}
	monto, err := f.NewStyle(&excelize.Style{NumFmt: 4}) // #,##0.00
	if err != nil {
		return nil, err
	}
	titulo, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 14}})
	if err != nil {
		return nil, err
	}
	negr, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"EFF3F1"}}})
	if err != nil {
		return nil, err
	}
	_ = f.SetColWidth(nombre, "A", "A", 14)
	_ = f.SetColWidth(nombre, "B", "B", 24)
	_ = f.SetColWidth(nombre, "C", "C", 48)
	_ = f.SetColWidth(nombre, "D", "D", 16)
	return &hoja{f: f, nombre: nombre, fila: 1, monto: monto, titulo: titulo, negr: negr}, nil
}

// escribir pone una fila; los valores int64 se tratan como centavos y se escriben como número.
func (h *hoja) escribir(estilo int, valores ...any) {
	for i, v := range valores {
		celda, _ := excelize.CoordinatesToCellName(i+1, h.fila)
		switch x := v.(type) {
		case int64:
			_ = h.f.SetCellFloat(h.nombre, celda, monto(x), 2, 64)
			_ = h.f.SetCellStyle(h.nombre, celda, celda, h.monto)
		case string:
			_ = h.f.SetCellStr(h.nombre, celda, seguro(x))
		}
		if estilo != 0 {
			_ = h.f.SetCellStyle(h.nombre, celda, celda, estilo)
		}
	}
	h.fila++
}

func (h *hoja) bytes() ([]byte, error) {
	var buf bytes.Buffer
	if err := h.f.Write(&buf); err != nil {
		return nil, fmt.Errorf("generar Excel: %w", err)
	}
	_ = h.f.Close()
	return buf.Bytes(), nil
}

// ExcelIOU genera el layout de compensación para Contabilidad.
func ExcelIOU(i IOU) ([]byte, error) {
	h, err := nuevaHoja("IOU")
	if err != nil {
		return nil, err
	}
	h.escribir(h.titulo, "Layout IOU: compensación de cuentas por cobrar")
	h.escribir(0, "Fecha de envío", fechaLocal(i.FechaEnvio))
	h.escribir(0, "Texto", i.Texto)
	h.fila++
	seccion := func(titulo, colRef string, lineas []LineaIOU, total int64) {
		h.escribir(h.negr, titulo, colRef, "Detalle", "Importe")
		for _, l := range lineas {
			h.escribir(0, fechaLocal(l.Fecha), l.Referencia, l.Detalle, l.Cent)
		}
		h.escribir(h.negr, "Total "+strings.ToLower(titulo), "", "", total)
		h.fila++
	}
	seccion("Créditos", "Asignación", i.Creditos, i.TotalCreditos)
	seccion("Retenciones", "Número", i.Retenciones, i.TotalRetencion)
	seccion("CxC a dar de baja", "Documento SAP", i.CxC, i.TotalCxC)
	seccion("Ajustes", "Cuenta", i.Ajustes, i.TotalAjustes)
	h.escribir(h.negr, "Control", "", "CxC − créditos − retenciones − ajustes (debe ser cero)", i.TotalCxC-i.TotalCreditos-i.TotalRetencion-i.TotalAjustes)
	return h.bytes()
}

// ExcelFI genera el formulario FI de solicitud de pago.
func ExcelFI(fi FI) ([]byte, error) {
	h, err := nuevaHoja("FI")
	if err != nil {
		return nil, err
	}
	h.escribir(h.titulo, "Formulario FI: solicitud de pago de comisión")
	h.fila++
	for _, par := range [][2]any{
		{"Proveedor", fi.Banco},
		{"Mes", fi.Mes},
		{"Fecha de factura", fechaLocal(fi.FacturaFecha)},
		{"Número de factura", fi.FacturaNumero},
		{"Subtotal", fi.Subtotal},
		{"IVA", fi.IVA},
		{"Total", fi.Total},
		{"Cuenta contable", fi.CuentaContable},
		{"Centro de costo", fi.CentroCosto},
		{"Código de provisión SAP", fi.CodigoProvision},
		{"Monto de la provisión", fi.MontoProvision},
		{"Número de anexo", fi.NumeroAnexo},
	} {
		h.escribir(0, par[0], par[1])
	}
	h.fila++
	h.escribir(0, "Orden de firma en DocuSign: formulario FI, factura y liquidación.")
	return h.bytes()
}

// PDFLiquidacion genera la liquidación de comisiones que se envía al banco.
func PDFLiquidacion(l Liquidacion) ([]byte, error) {
	p := fpdf.New("P", "mm", "A4", "")
	tr := p.UnicodeTranslatorFromDescriptor("cp1252") // tildes y ñ con las fuentes estándar
	p.SetTitle(tr("Liquidación de comisiones "+l.Banco+" "+l.Mes), true)
	p.SetAutoPageBreak(true, 15)
	p.AddPage()
	p.SetFont("Helvetica", "B", 15)
	p.CellFormat(0, 9, tr("Liquidación de comisiones"), "", 1, "L", false, 0, "")
	p.SetFont("Helvetica", "", 10)
	p.CellFormat(0, 6, tr(fmt.Sprintf("%s, ventas de %s", l.Banco, mesDeISO(l.Mes))), "", 1, "L", false, 0, "")
	p.CellFormat(0, 6, tr("Generada el "+fechaLocal(l.Generada)), "", 1, "L", false, 0, "")
	p.Ln(4)

	ancho := []float64{50, 60, 60}
	p.SetFont("Helvetica", "B", 10)
	p.SetFillColor(239, 243, 241)
	for i, t := range []string{"Fecha", "Recarga (con IVA)", "Venta neta (sin IVA)"} {
		alin := "R"
		if i == 0 {
			alin = "L"
		}
		p.CellFormat(ancho[i], 7, tr(t), "B", 0, alin, true, 0, "")
	}
	p.Ln(-1)
	p.SetFont("Helvetica", "", 10)
	for _, d := range l.Dias {
		p.CellFormat(ancho[0], 6, fechaLocal(d.Fecha), "", 0, "L", false, 0, "")
		p.CellFormat(ancho[1], 6, dinero(d.Recarga), "", 0, "R", false, 0, "")
		p.CellFormat(ancho[2], 6, dinero(d.Neta), "", 1, "R", false, 0, "")
	}
	p.SetFont("Helvetica", "B", 10)
	p.CellFormat(ancho[0], 7, tr("Total del mes"), "T", 0, "L", false, 0, "")
	p.CellFormat(ancho[1], 7, dinero(l.Recarga), "T", 0, "R", false, 0, "")
	p.CellFormat(ancho[2], 7, dinero(l.Subtotal), "T", 1, "R", false, 0, "")
	p.Ln(6)

	resumen := func(etiqueta string, c int64, negrita bool) {
		estilo := ""
		if negrita {
			estilo = "B"
		}
		p.SetFont("Helvetica", estilo, 11)
		p.CellFormat(110, 7, tr(etiqueta), "", 0, "R", false, 0, "")
		p.CellFormat(60, 7, "USD "+dinero(c), "", 1, "R", false, 0, "")
	}
	resumen("Subtotal de ventas netas", l.Subtotal, false)
	resumen(fmt.Sprintf("Comisión (%s %%)", strings.Replace(fmt.Sprint(l.ComisionPct), ".", ",", 1)), l.Comision, false)
	resumen(fmt.Sprintf("IVA (%s %%)", strings.Replace(fmt.Sprint(l.IVAPct), ".", ",", 1)), l.IVA, false)
	resumen("Total a facturar", l.Total, true)
	p.Ln(8)
	p.SetFont("Helvetica", "", 9)
	p.MultiCell(0, 5, tr("La factura debe emitirse por el subtotal de comisión, su IVA y el total indicados, dentro de un día hábil desde la recepción de esta liquidación."), "", "L", false)

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, fmt.Errorf("generar PDF: %w", err)
	}
	return buf.Bytes(), nil
}

func mesDeISO(m string) string {
	meses := []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
	var a, n int
	if _, err := fmt.Sscanf(m, "%d-%d", &a, &n); err != nil || n < 1 || n > 12 {
		return m
	}
	return fmt.Sprintf("%s de %d", meses[n-1], a)
}
