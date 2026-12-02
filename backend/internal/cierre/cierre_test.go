package cierre

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"conciliacion-claro/backend/internal/auth"
)

func TestDependientes(t *testing.T) {
	// Anular la conciliación arrastra todo; anular el IOU no arrastra nada; anular la liquidación arrastra el FI.
	casos := map[Etapa][]Etapa{
		EtapaConciliacion: {EtapaIOU, EtapaLiquidacion, EtapaFI},
		EtapaIOU:          nil,
		EtapaLiquidacion:  {EtapaFI},
		EtapaFI:           nil,
	}
	for e, want := range casos {
		got := dependientes(e)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("dependientes(%s) = %v, quería %v", e, got, want)
		}
	}
}

func TestQuienAprueba(t *testing.T) {
	if !requiere(EtapaLiquidacion, auth.RolGerente) || !requiere(EtapaLiquidacion, auth.RolJefaTesoreria) {
		t.Error("la liquidación la aprueban jefa y gerente")
	}
	if requiere(EtapaConciliacion, auth.RolAnalista) || requiere(EtapaFI, auth.RolAdministrador) {
		t.Error("ni la analista ni el administrador aprueban etapas")
	}
	// Cada etapa que tiene aprobadores también exige el permiso de aprobar en la matriz de roles.
	for e, roles := range Requeridos {
		for _, r := range roles {
			if !r.Puede(auth.AprobarCierre) {
				t.Errorf("%s aprueba %s pero su rol no tiene el permiso cierre.aprobar", r, e)
			}
		}
	}
}

func leerCeldas(t *testing.T, datos []byte, hoja string) [][]string {
	t.Helper()
	f, err := excelize.OpenReader(bytes.NewReader(datos))
	if err != nil {
		t.Fatalf("el Excel generado no se abre: %v", err)
	}
	defer f.Close()
	filas, err := f.GetRows(hoja)
	if err != nil {
		t.Fatal(err)
	}
	return filas
}

func TestExcelIOU(t *testing.T) {
	iou := IOU{Texto: "Cooperativa JEP – Paquetes – noviembre de 2026", FechaEnvio: "2026-12-02", CuentaAjuste: "4105",
		Creditos:      []LineaIOU{{Fecha: "2026-11-05", Referencia: "2000120001", Detalle: "=HYPERLINK(\"http://malo\")", Cent: 995125}},
		Retenciones:   []LineaIOU{{Fecha: "2026-11-05", Referencia: "001-001-1", Cent: 52325}},
		CxC:           []LineaIOU{{Fecha: "2026-11-04", Referencia: "1400000001", Cent: 1047900}},
		Ajustes:       []LineaIOU{{Referencia: "4105", Cent: 450}},
		TotalCreditos: 995125, TotalRetencion: 52325, TotalCxC: 1047900, TotalAjustes: 450}
	datos, err := ExcelIOU(iou)
	if err != nil {
		t.Fatal(err)
	}
	filas := leerCeldas(t, datos, "IOU")
	texto := ""
	for _, f := range filas {
		texto += strings.Join(f, "|") + "\n"
	}
	if !strings.Contains(texto, "Cooperativa JEP – Paquetes – noviembre de 2026") || !strings.Contains(texto, "02/12/2026") {
		t.Errorf("faltan el texto o la fecha de envío:\n%s", texto)
	}
	if !strings.Contains(texto, "'=HYPERLINK") {
		t.Errorf("un texto que empieza por = debe quedar neutralizado:\n%s", texto)
	}
	ultima := filas[len(filas)-1]
	if v := ultima[len(ultima)-1]; ultima[0] != "Control" || (v != "0" && v != "0.00") {
		t.Errorf("el control debe dar cero: %v", ultima)
	}
}

func TestExcelFI(t *testing.T) {
	datos, err := ExcelFI(FI{Banco: "Cooperativa JEP", FacturaNumero: "001-002-000123", FacturaFecha: "2026-12-03", Subtotal: 2250000,
		IVA: 337500, Total: 2587500, CuentaContable: "5105", CentroCosto: "CC-10", CodigoProvision: "P-77", MontoProvision: 3000000, NumeroAnexo: "1101"})
	if err != nil {
		t.Fatal(err)
	}
	texto := ""
	for _, f := range leerCeldas(t, datos, "FI") {
		texto += strings.Join(f, "|") + "\n"
	}
	for _, want := range []string{"001-002-000123", "03/12/2026", "1101", "P-77", "CC-10"} {
		if !strings.Contains(texto, want) {
			t.Errorf("falta %q en el FI:\n%s", want, texto)
		}
	}
}

func TestPDFLiquidacion(t *testing.T) {
	datos, err := PDFLiquidacion(Liquidacion{Banco: "Cooperativa JEP", Mes: "2026-11", Generada: "2026-12-02", ComisionPct: 7, IVAPct: 15,
		Dias:    []DiaLiquidacion{{Fecha: "2026-11-01", Recarga: 1150000, Neta: 1000000}},
		Recarga: 1150000, Subtotal: 1000000, Comision: 70000, IVA: 10500, Total: 80500})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(datos, []byte("%PDF-")) || len(datos) < 1000 {
		t.Fatalf("el PDF no parece válido (%d bytes)", len(datos))
	}
}

func TestFormatos(t *testing.T) {
	if mesDeISO("2026-11") != "noviembre de 2026" || fechaLocal("2026-11-30") != "30/11/2026" {
		t.Error("formato de fechas mal")
	}
	for c, want := range map[int64]string{0: "0,00", 450: "4,50", 1023423: "10.234,23", -10323: "-103,23"} {
		if got := dinero(c); got != want {
			t.Errorf("dinero(%d) = %q, quería %q", c, got, want)
		}
	}
	if redondear(70000*1500, 10000) != 10500 {
		t.Error("IVA de la comisión mal redondeado")
	}
}
