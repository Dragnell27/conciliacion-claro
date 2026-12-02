package cargas

import (
	"fmt"
	"strings"
)

// Columna describe una columna esperada en el archivo de una fuente. Los alias se comparan
// normalizados (sin tildes, mayúsculas ni signos), así "Nº Documento" coincide con "no documento".
type Columna struct {
	Clave       string
	Nombre      string // cómo se muestra al usuario
	Alias       []string
	Obligatoria bool
}

// Contrato es la lista de columnas de una fuente. Mientras no lleguen muestras reales de Claro,
// los alias son una propuesta y se ajustan aquí, en un solo lugar (ver docs/alcance-fases.md).
type Contrato []Columna

// ContratoRCC: reporte SCO "Tarjetas facturadas a instituciones bancarias" de Axis.
var ContratoRCC = Contrato{
	{Clave: "fecha", Nombre: "Fecha", Obligatoria: true, Alias: []string{"fecha", "fecha venta", "fecha transaccion", "fecha y hora"}},
	{Clave: "hora", Nombre: "Hora", Alias: []string{"hora", "hora venta", "hora transaccion"}},
	{Clave: "autorizacion_banco", Nombre: "Autorización del banco", Obligatoria: true, Alias: []string{"autorizacion banco", "autorizacion", "aut banco", "numero autorizacion", "no autorizacion", "n autorizacion"}},
	{Clave: "autorizacion_claro", Nombre: "Autorización de Claro", Alias: []string{"autorizacion claro", "aut claro"}},
	{Clave: "valor", Nombre: "Valor", Obligatoria: true, Alias: []string{"valor", "monto", "importe", "valor venta"}},
	{Clave: "telefono", Nombre: "Teléfono", Alias: []string{"telefono", "numero telefono", "celular", "linea", "msisdn"}},
	{Clave: "origen", Nombre: "Origen", Alias: []string{"origen", "canal"}},
	{Clave: "factura", Nombre: "Factura", Alias: []string{"factura", "numero factura", "no factura", "n factura"}},
	{Clave: "producto", Nombre: "Producto", Obligatoria: true, Alias: []string{"producto", "tipo producto", "tipo"}},
}

// ContratoExtracto: estado de cuenta del banco receptor (carpeta "Movimientos bancarios").
var ContratoExtracto = Contrato{
	{Clave: "cuenta", Nombre: "Cuenta", Alias: []string{"cuenta", "numero cuenta", "no cuenta"}},
	{Clave: "fecha_valor", Nombre: "Fecha valor", Obligatoria: true, Alias: []string{"fecha valor", "fecha", "fecha contable"}},
	{Clave: "num_documento", Nombre: "Nº documento", Alias: []string{"n documento", "no documento", "numero documento", "documento", "n doc"}},
	{Clave: "info_adicional", Nombre: "Información adicional", Obligatoria: true, Alias: []string{"informacion adicional", "info adicional", "detalle", "concepto", "descripcion"}},
	{Clave: "regla_contable", Nombre: "Regla contable", Alias: []string{"regla contable"}},
	{Clave: "asignacion", Nombre: "Asignación", Obligatoria: true, Alias: []string{"asignacion", "numero asignacion", "no asignacion"}},
	{Clave: "importe", Nombre: "Importe", Obligatoria: true, Alias: []string{"importe", "monto", "valor", "credito"}},
}

const filasBuscarEncabezado = 25

// ubicar busca, entre las primeras filas, la que contiene todos los encabezados obligatorios.
// Los reportes suelen traer títulos, fechas de corte o filas vacías antes del encabezado.
// Devuelve el índice de esa fila y la posición de cada columna encontrada.
func (c Contrato) ubicar(tabla [][]string) (int, map[string]int, error) {
	mejorFila, mejor := -1, map[string]int{}
	for i := 0; i < len(tabla) && i < filasBuscarEncabezado; i++ {
		pos := c.mapear(tabla[i])
		if len(pos) > len(mejor) {
			mejorFila, mejor = i, pos
		}
		if c.completo(pos) {
			return i, pos, nil
		}
	}
	var faltan []string
	for _, col := range c {
		if _, ok := mejor[col.Clave]; col.Obligatoria && !ok {
			faltan = append(faltan, fmt.Sprintf("%q", col.Nombre))
		}
	}
	if mejorFila < 0 || len(mejor) == 0 {
		return 0, nil, errArchivo("No se encontró la fila de encabezados. Revisa que el archivo sea el reporte correcto.")
	}
	if len(faltan) == 1 {
		return 0, nil, errArchivo("Falta la columna %s. Descarga el reporte con esa columna y súbelo otra vez.", faltan[0])
	}
	return 0, nil, errArchivo("Faltan las columnas %s. Descarga el reporte con esas columnas y súbelo otra vez.", strings.Join(faltan, ", "))
}

func (c Contrato) mapear(fila []string) map[string]int {
	pos := map[string]int{}
	usadas := map[int]bool{}
	// Primero coincidencias exactas por alias, en el orden del contrato: así "fecha valor"
	// no se confunde con "fecha" ni "autorizacion claro" con "autorizacion".
	for _, col := range c {
		for _, alias := range col.Alias {
			for j, celda := range fila {
				if !usadas[j] && normalizar(celda) == alias {
					pos[col.Clave], usadas[j] = j, true
					break
				}
			}
			if _, ok := pos[col.Clave]; ok {
				break
			}
		}
	}
	return pos
}

func (c Contrato) completo(pos map[string]int) bool {
	for _, col := range c {
		if _, ok := pos[col.Clave]; col.Obligatoria && !ok {
			return false
		}
	}
	return true
}

func (c Contrato) nombre(clave string) string {
	for _, col := range c {
		if col.Clave == clave {
			return col.Nombre
		}
	}
	return clave
}

// celda devuelve el valor recortado de la columna, o "" si la fila es más corta o la columna no está.
func celda(fila []string, pos map[string]int, clave string) string {
	i, ok := pos[clave]
	if !ok || i >= len(fila) {
		return ""
	}
	return strings.TrimSpace(fila[i])
}

func filaVacia(fila []string) bool {
	for _, v := range fila {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}

// esTotal reconoce las filas de subtotales y totales que traen los reportes al final o por grupo.
func esTotal(fila []string) bool {
	for _, v := range fila {
		n := normalizar(v)
		if n == "" {
			continue
		}
		return strings.HasPrefix(n, "total") || strings.HasPrefix(n, "subtotal") || n == "suma"
	}
	return false
}

// ContratoMayor: mayor de cuentas por cobrar del deudor exportado de SAP (por ejemplo, FBL5N).
// Por confirmar con las muestras: los nombres de columna de SAP dependen de la configuración.
var ContratoMayor = Contrato{
	{Clave: "num_documento", Nombre: "Nº documento", Obligatoria: true, Alias: []string{"n documento", "no documento", "numero documento", "documento", "doc"}},
	{Clave: "fecha", Nombre: "Fecha de documento", Obligatoria: true, Alias: []string{"fecha de documento", "fecha documento", "fecha doc", "fecha"}},
	{Clave: "asignacion", Nombre: "Asignación", Alias: []string{"asignacion"}},
	{Clave: "referencia", Nombre: "Referencia", Alias: []string{"referencia", "ref"}},
	{Clave: "texto", Nombre: "Texto", Alias: []string{"texto", "texto posicion", "descripcion"}},
	{Clave: "importe", Nombre: "Importe", Obligatoria: true, Alias: []string{"importe en moneda local", "importe en ml", "importe ml", "importe", "monto"}},
}
