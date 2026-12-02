package cargas

import (
	"strings"
	"time"
)

const maxErroresGuardados = 500

// ErrorFila es un problema de una fila concreta del archivo (numeración de Excel, desde 1).
type ErrorFila struct {
	Fila    int    `json:"fila"`
	Columna string `json:"columna"`
	Mensaje string `json:"mensaje"`
}

// FilaRCC es una venta normalizada del RCC.
type FilaRCC struct {
	Fila              int
	Fecha             time.Time
	Hora              *time.Duration
	AutorizacionBanco string
	AutorizacionClaro string
	ValorCentavos     int64
	Telefono          string // enmascarado
	Origen            string
	Factura           string
	Producto          string // tiempo_aire o paquetes
}

// FilaExtracto es un crédito del extracto bancario, ya filtrado por el texto del banco.
type FilaExtracto struct {
	Fila            int
	Cuenta          string
	FechaValor      time.Time
	NumDocumento    string
	InfoAdicional   string
	ReglaContable   string
	Asignacion      string
	ImporteCentavos int64
}

// Resultado resume la lectura. Con errores, el lote no se puede confirmar.
type Resultado struct {
	Leidas      int              // filas de datos (sin encabezado, vacías ni totales)
	Errores     []ErrorFila      // hasta maxErroresGuardados
	TotalErrors int              // cantidad real de filas con error
	Omitidas    map[string]int   // motivo → filas que no se toman y no son error
	Totales     map[string]int64 // centavos por concepto, para cuadrar contra el reporte
	Desde       *time.Time
	Hasta       *time.Time
	RCC         []FilaRCC
	Extracto    []FilaExtracto
	Mayor       []FilaMayor
}

func (r *Resultado) error(fila int, columna, msg string) {
	if len(r.Errores) < maxErroresGuardados {
		r.Errores = append(r.Errores, ErrorFila{Fila: fila, Columna: columna, Mensaje: msg})
	}
}

func (r *Resultado) rango(f time.Time) {
	if r.Desde == nil || f.Before(*r.Desde) {
		r.Desde = &f
	}
	if r.Hasta == nil || f.After(*r.Hasta) {
		r.Hasta = &f
	}
}

// producto lleva el texto del reporte a los dos productos de la conciliación.
func producto(s string) (string, bool) {
	n := normalizar(s)
	switch {
	case strings.Contains(n, "paquete"):
		return "paquetes", true
	case strings.Contains(n, "tiempo aire"), strings.Contains(n, "pvir"), strings.Contains(n, "recarga"):
		return "tiempo_aire", true
	}
	return "", false
}

// ProcesarRCC valida y normaliza el reporte de ventas: separa fecha y hora, pasa importes a
// centavos, enmascara teléfonos y clasifica el producto. Omite filas vacías y de totales.
func ProcesarRCC(tabla [][]string) (*Resultado, error) {
	inicio, pos, err := ContratoRCC.ubicar(tabla)
	if err != nil {
		return nil, err
	}
	r := &Resultado{Omitidas: map[string]int{}, Totales: map[string]int64{}}
	for i := inicio + 1; i < len(tabla); i++ {
		fila, num := tabla[i], i+1
		if filaVacia(fila) {
			continue
		}
		if esTotal(fila) {
			r.Omitidas["totales"]++
			continue
		}
		r.Leidas++
		conError := false
		marcar := func(clave, msg string) {
			r.error(num, ContratoRCC.nombre(clave), msg)
			conError = true
		}

		f := FilaRCC{Fila: num}
		fecha, hora, err := parseFecha(celda(fila, pos, "fecha"))
		if err != nil {
			marcar("fecha", "Fecha no válida: usa día/mes/año.")
		}
		f.Fecha, f.Hora = fecha, hora
		if h := celda(fila, pos, "hora"); h != "" {
			d, err := parseHora(h)
			if err != nil {
				marcar("hora", "Hora no válida.")
			} else {
				f.Hora = &d
			}
		}
		f.AutorizacionBanco = celda(fila, pos, "autorizacion_banco")
		if f.AutorizacionBanco == "" {
			marcar("autorizacion_banco", "Falta la autorización.")
		}
		f.AutorizacionClaro = celda(fila, pos, "autorizacion_claro")
		v, err := ParseCentavos(celda(fila, pos, "valor"))
		if err != nil {
			marcar("valor", "Valor no es un número.")
		}
		f.ValorCentavos = v
		p, ok := producto(celda(fila, pos, "producto"))
		if !ok {
			marcar("producto", "Producto no reconocido: se espera Tiempo aire o Paquetes.")
		}
		f.Producto = p
		f.Telefono = enmascararTelefono(celda(fila, pos, "telefono"))
		f.Origen = celda(fila, pos, "origen")
		f.Factura = celda(fila, pos, "factura")

		if conError {
			r.TotalErrors++
			continue
		}
		r.rango(f.Fecha)
		r.Totales[f.Producto] += f.ValorCentavos
		r.RCC = append(r.RCC, f)
	}
	if r.Leidas == 0 {
		return nil, errArchivo("El archivo tiene encabezados pero ninguna fila de datos.")
	}
	return r, nil
}

// ProcesarExtracto toma solo los créditos cuya información adicional contiene el texto del
// banco (por ejemplo el nombre de la cooperativa). El resto del extracto se cuenta como omitido.
func ProcesarExtracto(tabla [][]string, textoBanco string) (*Resultado, error) {
	buscar := normalizar(textoBanco)
	if buscar == "" {
		return nil, errArchivo("Configura en Bancos el texto para buscar en el extracto antes de cargarlo.")
	}
	inicio, pos, err := ContratoExtracto.ubicar(tabla)
	if err != nil {
		return nil, err
	}
	r := &Resultado{Omitidas: map[string]int{}, Totales: map[string]int64{}}
	for i := inicio + 1; i < len(tabla); i++ {
		fila, num := tabla[i], i+1
		if filaVacia(fila) {
			continue
		}
		if esTotal(fila) {
			r.Omitidas["totales"]++
			continue
		}
		info := celda(fila, pos, "info_adicional")
		if !strings.Contains(normalizar(info), buscar) {
			r.Omitidas["otros movimientos"]++
			continue
		}
		importe, errImp := ParseCentavos(celda(fila, pos, "importe"))
		if errImp == nil && importe <= 0 {
			r.Omitidas["débitos"]++
			continue
		}
		r.Leidas++
		conError := false
		marcar := func(clave, msg string) {
			r.error(num, ContratoExtracto.nombre(clave), msg)
			conError = true
		}

		f := FilaExtracto{Fila: num, InfoAdicional: info, ImporteCentavos: importe}
		if errImp != nil {
			marcar("importe", "Importe no es un número.")
		}
		fecha, _, err := parseFecha(celda(fila, pos, "fecha_valor"))
		if err != nil {
			marcar("fecha_valor", "Fecha no válida: usa día/mes/año.")
		}
		f.FechaValor = fecha
		f.Asignacion = celda(fila, pos, "asignacion")
		if f.Asignacion == "" {
			marcar("asignacion", "Falta el número de asignación: sin él no se puede dar de baja en SAP.")
		}
		f.Cuenta = celda(fila, pos, "cuenta")
		f.NumDocumento = celda(fila, pos, "num_documento")
		f.ReglaContable = celda(fila, pos, "regla_contable")

		if conError {
			r.TotalErrors++
			continue
		}
		r.rango(f.FechaValor)
		r.Totales["creditos"] += f.ImporteCentavos
		r.Extracto = append(r.Extracto, f)
	}
	if r.Leidas == 0 {
		return nil, errArchivo("El extracto no tiene créditos con el texto %q en la información adicional. Revisa el archivo o el texto configurado en Bancos.", textoBanco)
	}
	return r, nil
}

// FilaMayor es una partida del mayor de cuentas por cobrar.
type FilaMayor struct {
	Fila         int
	NumDocumento string
	Fecha        time.Time
	Asignacion   string
	Referencia   string
	Texto        string
	Cent         int64
}

// ProcesarMayor toma las partidas de cuentas por cobrar (importe positivo). Los cobros y
// compensaciones (importe negativo o cero) se cuentan como omitidos: el IOU da de baja las CxC.
func ProcesarMayor(tabla [][]string) (*Resultado, error) {
	inicio, pos, err := ContratoMayor.ubicar(tabla)
	if err != nil {
		return nil, err
	}
	r := &Resultado{Omitidas: map[string]int{}, Totales: map[string]int64{}}
	for i := inicio + 1; i < len(tabla); i++ {
		fila, num := tabla[i], i+1
		if filaVacia(fila) {
			continue
		}
		if esTotal(fila) {
			r.Omitidas["totales"]++
			continue
		}
		importe, errImp := ParseCentavos(celda(fila, pos, "importe"))
		if errImp == nil && importe <= 0 {
			r.Omitidas["cobros o compensaciones"]++
			continue
		}
		r.Leidas++
		conError := false
		marcar := func(clave, msg string) {
			r.error(num, ContratoMayor.nombre(clave), msg)
			conError = true
		}
		f := FilaMayor{Fila: num, Cent: importe, NumDocumento: celda(fila, pos, "num_documento"),
			Asignacion: celda(fila, pos, "asignacion"), Referencia: celda(fila, pos, "referencia"), Texto: celda(fila, pos, "texto")}
		if errImp != nil {
			marcar("importe", "Importe no es un número.")
		}
		if f.NumDocumento == "" {
			marcar("num_documento", "Falta el número de documento de SAP.")
		}
		fecha, _, err := parseFecha(celda(fila, pos, "fecha"))
		if err != nil {
			marcar("fecha", "Fecha no válida: usa día/mes/año.")
		}
		f.Fecha = fecha
		if conError {
			r.TotalErrors++
			continue
		}
		r.rango(f.Fecha)
		r.Totales["cxc"] += f.Cent
		r.Mayor = append(r.Mayor, f)
	}
	if r.Leidas == 0 {
		return nil, errArchivo("El mayor no tiene cuentas por cobrar (partidas con importe positivo).")
	}
	return r, nil
}
