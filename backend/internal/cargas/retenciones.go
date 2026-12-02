package cargas

import "time"

// ContratoRetenciones: planilla con los comprobantes de retención mientras no se lean los PDF.
var ContratoRetenciones = Contrato{
	{Clave: "numero", Nombre: "Número", Obligatoria: true, Alias: []string{"numero", "numero retencion", "no retencion", "n retencion", "comprobante", "numero comprobante"}},
	{Clave: "fecha", Nombre: "Fecha", Obligatoria: true, Alias: []string{"fecha", "fecha credito", "fecha emision"}},
	{Clave: "producto", Nombre: "Producto", Alias: []string{"producto", "tipo"}},
	{Clave: "base", Nombre: "Base", Alias: []string{"base", "base imponible"}},
	{Clave: "valor", Nombre: "Valor", Obligatoria: true, Alias: []string{"valor", "valor retenido", "total retenido", "monto"}},
}

// FilaRetencion es un comprobante leído de un archivo. Importes en centavos.
type FilaRetencion struct {
	Numero   string
	Fecha    time.Time
	Producto string // vacío: se asocia por valor al conciliar
	Base     *int64
	Valor    int64
}

// ProcesarRetenciones lee la planilla. Devuelve los errores por fila: con alguno, no se registra nada.
func ProcesarRetenciones(tabla [][]string) ([]FilaRetencion, []ErrorFila, error) {
	inicio, pos, err := ContratoRetenciones.ubicar(tabla)
	if err != nil {
		return nil, nil, err
	}
	var filas []FilaRetencion
	var errores []ErrorFila
	for i := inicio + 1; i < len(tabla); i++ {
		fila, num := tabla[i], i+1
		if filaVacia(fila) || esTotal(fila) {
			continue
		}
		malo := func(clave, msg string) {
			errores = append(errores, ErrorFila{Fila: num, Columna: ContratoRetenciones.nombre(clave), Mensaje: msg})
		}
		r := FilaRetencion{Numero: celda(fila, pos, "numero")}
		antes := len(errores)
		if r.Numero == "" {
			malo("numero", "Falta el número del comprobante.")
		}
		fecha, _, err := parseFecha(celda(fila, pos, "fecha"))
		if err != nil {
			malo("fecha", "Fecha no válida: usa día/mes/año.")
		}
		r.Fecha = fecha
		if p := celda(fila, pos, "producto"); p != "" {
			var ok bool
			if r.Producto, ok = producto(p); !ok {
				malo("producto", "Producto no reconocido: se espera Tiempo aire o Paquetes, o vacío.")
			}
		}
		if b := celda(fila, pos, "base"); b != "" {
			v, err := ParseCentavos(b)
			if err != nil {
				malo("base", "Base no es un número.")
			}
			r.Base = &v
		}
		v, err := ParseCentavos(celda(fila, pos, "valor"))
		if err != nil || v <= 0 {
			malo("valor", "Valor no es un número mayor que cero.")
		}
		r.Valor = v
		if len(errores) == antes {
			filas = append(filas, r)
		}
	}
	if len(filas) == 0 && len(errores) == 0 {
		return nil, nil, errArchivo("El archivo tiene encabezados pero ninguna retención.")
	}
	return filas, errores, nil
}
