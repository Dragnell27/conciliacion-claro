package cargas

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

var sinTildes = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

// normalizar deja un texto comparable: minúsculas, sin tildes, solo letras a-z y dígitos
// separados por un espacio. Tras quitar tildes la ñ queda como n; signos como º o ª, que
// Unicode considera letras, se descartan: "Nº Documento" queda como "n documento".
func normalizar(s string) string {
	t, _, err := transform.String(sinTildes, strings.ToLower(s))
	if err != nil {
		t = strings.ToLower(s)
	}
	var b strings.Builder
	espacio := false
	for _, r := range t {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if espacio && b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteRune(r)
			espacio = false
		} else {
			espacio = true
		}
	}
	return b.String()
}

var errNumero = errors.New("no es un número")

// ParseCentavos convierte un importe a centavos sin pasar por float. Acepta punto o
// coma decimal, separadores de miles, "$", "USD", negativos con signo o entre paréntesis.
// Con un solo separador se asume decimal: Axis exporta con punto decimal.
func ParseCentavos(s string) (int64, error) {
	t := strings.TrimSpace(strings.NewReplacer("$", "", "USD", "", "usd", "", " ", "", " ", "").Replace(s))
	if t == "" {
		return 0, errNumero
	}
	negativo := false
	if strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")") {
		negativo, t = true, t[1:len(t)-1]
	}
	if strings.HasSuffix(t, "-") {
		negativo, t = true, strings.TrimSuffix(t, "-")
	}
	if strings.HasPrefix(t, "-") {
		negativo, t = !negativo, t[1:]
	}
	puntos, comas := strings.Count(t, "."), strings.Count(t, ",")
	switch {
	case puntos > 0 && comas > 0:
		// El separador que aparece último es el decimal.
		if strings.LastIndex(t, ",") > strings.LastIndex(t, ".") {
			t = strings.ReplaceAll(strings.ReplaceAll(t, ".", ""), ",", ".")
		} else {
			t = strings.ReplaceAll(t, ",", "")
		}
	case comas > 1:
		t = strings.ReplaceAll(t, ",", "")
	case comas == 1:
		t = strings.ReplaceAll(t, ",", ".")
	case puntos > 1:
		t = strings.ReplaceAll(t, ".", "")
	}
	r, ok := new(big.Rat).SetString(t)
	if !ok || strings.ContainsAny(t, "eE/") {
		return 0, errNumero
	}
	r.Mul(r, big.NewRat(100, 1))
	// Redondeo a centavos, mitad hacia arriba (en valor absoluto).
	num, den := new(big.Int).Set(r.Num()), r.Denom()
	q, m := new(big.Int).QuoRem(num, den, new(big.Int))
	if new(big.Int).Mul(m.Abs(m), big.NewInt(2)).Cmp(den) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if !q.IsInt64() {
		return 0, errNumero
	}
	c := q.Int64()
	if negativo {
		c = -c
	}
	return c, nil
}

// centavosATexto da el formato que entiende Postgres para numeric: "-1234.50".
func centavosATexto(c int64) string {
	signo := ""
	if c < 0 {
		signo, c = "-", -c
	}
	return fmt.Sprintf("%s%d.%02d", signo, c/100, c%100)
}

var formatosFecha = []string{
	"02/01/2006 15:04:05", "02/01/2006 15:04", "2/1/2006 15:04:05", "2/1/2006 15:04",
	"02/01/2006", "2/1/2006", "02-01-2006", "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02",
}

var origenExcel = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)

// parseFecha acepta día/mes/año (formato de Ecuador), ISO y el número de serie de Excel.
// Si el valor trae hora, la devuelve aparte. Nunca interpreta mes/día.
func parseFecha(s string) (fecha time.Time, hora *time.Duration, err error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return time.Time{}, nil, errors.New("vacía")
	}
	if f, e := strconv.ParseFloat(t, 64); e == nil {
		if f < 30000 || f > 80000 { // 1982 a 2119: fuera de eso no es una fecha de estos reportes
			return time.Time{}, nil, errors.New("fuera de rango")
		}
		dias := int(f)
		fecha = origenExcel.AddDate(0, 0, dias)
		if frac := f - float64(dias); frac > 0 {
			d := time.Duration(frac*86400+0.5) * time.Second
			hora = &d
		}
		return fecha, hora, nil
	}
	for _, f := range formatosFecha {
		v, e := time.Parse(f, t)
		if e != nil {
			continue
		}
		if v.Year() < 2000 || v.Year() > 2100 {
			return time.Time{}, nil, errors.New("año fuera de rango")
		}
		fecha = time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.UTC)
		if strings.Contains(f, "15") {
			d := time.Duration(v.Hour())*time.Hour + time.Duration(v.Minute())*time.Minute + time.Duration(v.Second())*time.Second
			hora = &d
		}
		return fecha, hora, nil
	}
	return time.Time{}, nil, errors.New("formato no reconocido")
}

// parseHora acepta "15:04:05", "15:04" o la fracción de día de Excel.
func parseHora(s string) (time.Duration, error) {
	t := strings.TrimSpace(s)
	if f, e := strconv.ParseFloat(t, 64); e == nil && f >= 0 && f < 1 {
		return time.Duration(f*86400+0.5) * time.Second, nil
	}
	for _, f := range []string{"15:04:05", "15:04", "3:04:05 PM", "3:04 PM"} {
		if v, e := time.Parse(f, t); e == nil {
			return time.Duration(v.Hour())*time.Hour + time.Duration(v.Minute())*time.Minute + time.Duration(v.Second())*time.Second, nil
		}
	}
	return 0, errors.New("formato no reconocido")
}

func horaATexto(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%02d:%02d:%02d", s/3600, s%3600/60, s%60)
}

// enmascararTelefono conserva los 2 primeros y los 2 últimos dígitos: alcanza para
// reconocer el registro sin guardar el dato personal completo.
func enmascararTelefono(s string) string {
	var d []rune
	for _, r := range s {
		if unicode.IsDigit(r) {
			d = append(d, r)
		}
	}
	if len(d) == 0 {
		return ""
	}
	if len(d) <= 4 {
		return "****"
	}
	return string(d[:2]) + strings.Repeat("*", len(d)-4) + string(d[len(d)-2:])
}
