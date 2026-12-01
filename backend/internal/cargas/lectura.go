package cargas

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
	"golang.org/x/net/html"
	"golang.org/x/text/encoding/charmap"
)

// ErrArchivo es un problema del archivo que la persona puede corregir. Su mensaje se muestra tal cual.
type ErrArchivo struct{ Msg string }

func (e ErrArchivo) Error() string { return e.Msg }

func errArchivo(format string, a ...any) error { return ErrArchivo{Msg: fmt.Sprintf(format, a...)} }

const (
	maxDescomprimido = 200 << 20 // tope al descomprimir un .xlsx (defensa contra zip bomb)
	maxFilas         = 500_000
)

var (
	firmaZip  = []byte("PK\x03\x04")
	firmaOLE2 = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}
)

// Leer detecta el formato real por su contenido (nunca por la extensión) y devuelve las celdas.
// Formatos: .xlsx, CSV o TXT con separador coma, punto y coma o tabulador, y la tabla HTML que
// muchos sistemas guardan con extensión .xls. El .xls binario antiguo se rechaza con instrucciones.
func Leer(datos []byte) (tabla [][]string, formato string, err error) {
	switch {
	case bytes.HasPrefix(datos, firmaZip):
		t, err := leerXLSX(datos)
		return t, "xlsx", err
	case bytes.HasPrefix(datos, firmaOLE2):
		return nil, "xls", errArchivo("Este archivo es del formato antiguo de Excel (.xls binario). Ábrelo en Excel y guárdalo como .xlsx, luego súbelo otra vez.")
	}
	texto := aUTF8(datos)
	if pareceHTML(texto) {
		t, err := leerTablaHTML(texto)
		return t, "html", err
	}
	if strings.IndexByte(texto, 0) >= 0 {
		return nil, "", errArchivo("El archivo no es una hoja de cálculo ni un texto delimitado.")
	}
	t, err := leerDelimitado(texto)
	return t, "texto", err
}

func leerXLSX(datos []byte) ([][]string, error) {
	// Antes de abrir, se suma el tamaño descomprimido declarado de cada entrada.
	zr, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return nil, errArchivo("El archivo .xlsx está dañado.")
	}
	var total uint64
	for _, f := range zr.File {
		total += f.UncompressedSize64
		if total > maxDescomprimido {
			return nil, errArchivo("El archivo es demasiado grande al descomprimirse.")
		}
	}
	f, err := excelize.OpenReader(bytes.NewReader(datos), excelize.Options{
		UnzipSizeLimit:    maxDescomprimido,
		UnzipXMLSizeLimit: 64 << 20,
		// Valores crudos: las fechas llegan como número de serie y los importes sin formato
		// de miles, así no se interpreta mal un día/mes según la configuración regional.
		RawCellValue: true,
	})
	if err != nil {
		return nil, errArchivo("No se pudo leer el .xlsx: está dañado o protegido con contraseña.")
	}
	defer f.Close()
	for _, hoja := range f.GetSheetList() {
		if visible, _ := f.GetSheetVisible(hoja); !visible {
			continue
		}
		filas, err := f.GetRows(hoja, excelize.Options{RawCellValue: true})
		if err != nil {
			return nil, errArchivo("No se pudo leer la hoja %q.", hoja)
		}
		if len(filas) > 0 {
			return limitar(filas)
		}
	}
	return nil, errArchivo("El archivo no tiene datos en ninguna hoja visible.")
}

// aUTF8 quita el BOM y, si el texto no es UTF-8 válido, lo decodifica como Windows-1252,
// la codificación habitual de los reportes exportados en Windows.
func aUTF8(datos []byte) string {
	datos = bytes.TrimPrefix(datos, []byte{0xEF, 0xBB, 0xBF})
	if utf8.Valid(datos) {
		return string(datos)
	}
	s, err := charmap.Windows1252.NewDecoder().Bytes(datos)
	if err != nil {
		return string(datos)
	}
	return string(s)
}

func pareceHTML(s string) bool {
	inicio := strings.ToLower(strings.TrimSpace(s[:min(len(s), 2048)]))
	return strings.HasPrefix(inicio, "<") && strings.Contains(inicio, "<table") ||
		strings.HasPrefix(inicio, "<!doctype html") || strings.HasPrefix(inicio, "<html")
}

func leerTablaHTML(s string) ([][]string, error) {
	z := html.NewTokenizer(strings.NewReader(s))
	var tabla [][]string
	var fila []string
	var celda *strings.Builder
	for {
		switch z.Next() {
		case html.ErrorToken:
			if !errors.Is(z.Err(), io.EOF) {
				return nil, errArchivo("La tabla del archivo está mal formada.")
			}
			if len(tabla) == 0 {
				return nil, errArchivo("El archivo no contiene una tabla con datos.")
			}
			return limitar(tabla)
		case html.StartTagToken:
			nombre, _ := z.TagName()
			switch string(nombre) {
			case "tr":
				fila = nil
			case "td", "th":
				celda = &strings.Builder{}
			case "br":
				if celda != nil {
					celda.WriteByte(' ')
				}
			}
		case html.TextToken:
			if celda != nil {
				celda.Write(z.Text())
			}
		case html.EndTagToken:
			nombre, _ := z.TagName()
			switch string(nombre) {
			case "td", "th":
				if celda != nil {
					fila = append(fila, strings.TrimSpace(celda.String()))
					celda = nil
				}
			case "tr":
				tabla = append(tabla, fila)
				if len(tabla) > maxFilas {
					return nil, errArchivo("El archivo supera las %d filas permitidas.", maxFilas)
				}
			}
		}
	}
}

// leerDelimitado elige el separador con más apariciones en la primera línea con contenido.
func leerDelimitado(s string) ([][]string, error) {
	primera := ""
	for _, l := range strings.SplitN(s, "\n", 30) {
		if strings.TrimSpace(l) != "" {
			primera = l
			break
		}
	}
	sep, max := ',', strings.Count(primera, ",")
	for _, c := range []rune{';', '\t', '|'} {
		if n := strings.Count(primera, string(c)); n > max {
			sep, max = c, n
		}
	}
	if max == 0 {
		return nil, errArchivo("No se reconoce el formato: sube un .xlsx o un archivo separado por comas, punto y coma o tabulador.")
	}
	r := csv.NewReader(strings.NewReader(s))
	r.Comma, r.LazyQuotes, r.FieldsPerRecord = sep, true, -1
	tabla, err := r.ReadAll()
	if err != nil {
		var pe *csv.ParseError
		if errors.As(err, &pe) {
			return nil, errArchivo("El archivo tiene un formato inválido cerca de la línea %d.", pe.Line)
		}
		return nil, errArchivo("No se pudo leer el archivo de texto.")
	}
	return limitar(tabla)
}

func limitar(t [][]string) ([][]string, error) {
	if len(t) > maxFilas {
		return nil, errArchivo("El archivo supera las %d filas permitidas.", maxFilas)
	}
	return t, nil
}
