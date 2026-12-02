package cierre

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"conciliacion-claro/backend/internal/audit"
	"conciliacion-claro/backend/internal/auth"
	"conciliacion-claro/backend/internal/conciliacion"
)

func cent(f float64) int64 { return int64(math.Round(f * 100)) }

var nombreProducto = map[string]string{conciliacion.TiempoAire: "Tiempo aire", conciliacion.Paquetes: "Paquetes"}

func mesTexto(m time.Time) string {
	meses := []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
	return fmt.Sprintf("%s de %d", meses[m.Month()-1], m.Year())
}

// banco reúne los datos del banco que usa el cierre.
type banco struct {
	Nombre         string
	ComisionPct    *float64
	IVAPct         float64
	ToleranciaIOU  float64
	CuentaContable *string
	CentroCosto    *string
	NumeroAnexo    *string
	CuentaAjuste   *string
}

func leerBanco(ctx context.Context, tx pgx.Tx, id string) (banco, error) {
	var b banco
	if !idValido.MatchString(id) {
		return b, ErrNoEncontrado
	}
	err := tx.QueryRow(ctx, `SELECT nombre, comision_pct::float8, iva_pct::float8, tolerancia_iou::float8, cuenta_contable, centro_costo,
		numero_anexo, cuenta_ajuste FROM bancos WHERE id = $1::uuid`, id).
		Scan(&b.Nombre, &b.ComisionPct, &b.IVAPct, &b.ToleranciaIOU, &b.CuentaContable, &b.CentroCosto, &b.NumeroAnexo, &b.CuentaAjuste)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, ErrNoEncontrado
	}
	return b, err
}

func (s Store) enTx(ctx context.Context, f func(tx pgx.Tx) (string, error)) (string, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sin efecto tras un commit exitoso
	id, err := f(tx)
	if err != nil {
		return "", err
	}
	return id, tx.Commit(ctx)
}

// ---------- Conciliación del mes ----------

// PrepararConciliacion propone para aprobación la última conciliación del mes. Exige que no
// queden filas pendientes ni excepciones abiertas: lo que se aprueba está explicado completo.
func (s Store) PrepararConciliacion(ctx context.Context, bancoID string, mes time.Time, u auth.Usuario, ip string) (string, error) {
	return s.enTx(ctx, func(tx pgx.Tx) (string, error) {
		if _, err := leerBanco(ctx, tx, bancoID); err != nil {
			return "", err
		}
		var concID string
		var ejecutada time.Time
		err := tx.QueryRow(ctx, `SELECT id::text, ejecutada_en FROM conciliaciones WHERE banco_id = $1::uuid AND mes = $2
			ORDER BY ejecutada_en DESC LIMIT 1`, bancoID, inicioMes(mes)).Scan(&concID, &ejecutada)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrRequisito{Msg: "Este mes todavía no se ha conciliado."}
		}
		if err != nil {
			return "", fmt.Errorf("leer conciliación: %w", err)
		}
		var pendientes, abiertas int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM conciliacion_dias WHERE conciliacion_id = $1::uuid AND estado = 'pendiente'`, concID).Scan(&pendientes); err != nil {
			return "", err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM excepciones WHERE banco_id = $1::uuid AND estado = 'abierta'
			AND fecha_pago >= $2 AND fecha_pago < $2::date + interval '1 month'`, bancoID, inicioMes(mes)).Scan(&abiertas); err != nil {
			return "", err
		}
		if pendientes > 0 {
			return "", ErrRequisito{Msg: fmt.Sprintf("Hay %d filas pendientes en la conciliación: carga los datos que faltan y concilia otra vez.", pendientes)}
		}
		if abiertas > 0 {
			return "", ErrRequisito{Msg: fmt.Sprintf("Hay %d excepciones abiertas: resuélvelas antes de pedir la aprobación.", abiertas)}
		}

		type fila struct {
			FechaPago  string `json:"fecha_pago"`
			Producto   string `json:"producto"`
			Total      int64  `json:"total"`
			Credito    int64  `json:"credito"`
			Retencion  int64  `json:"retencion"`
			Diferencia int64  `json:"diferencia"`
			Estado     string `json:"estado"`
		}
		rows, err := tx.Query(ctx, `SELECT to_char(fecha_pago, 'YYYY-MM-DD'), producto, (total*100)::bigint, (credito*100)::bigint,
			(retencion*100)::bigint, (diferencia*100)::bigint, estado FROM conciliacion_dias WHERE conciliacion_id = $1::uuid
			ORDER BY fecha_pago, producto DESC`, concID)
		if err != nil {
			return "", err
		}
		filas, err := pgx.CollectRows(rows, pgx.RowToStructByPos[fila])
		if err != nil {
			return "", err
		}
		var total, credito, retencion, aceptado int64
		for _, f := range filas {
			total += f.Total
			credito += f.Credito
			retencion += f.Retencion
			if f.Estado == conciliacion.EstadoExcepcion {
				aceptado += f.Diferencia
			}
		}
		contenido := map[string]any{"conciliacion_id": concID, "ejecutada_en": ejecutada, "ventas": total, "creditos": credito,
			"retenciones": retencion, "diferencias_aceptadas": aceptado, "filas": filas}
		return guardar(ctx, tx, bancoID, mes, EtapaConciliacion, nil, &concID, contenido, nil, nil, u.ID, ip)
	})
}

// conciliacionAprobada devuelve el id de la conciliación aprobada del mes.
func conciliacionAprobada(ctx context.Context, tx pgx.Tx, bancoID string, mes time.Time) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `SELECT conciliacion_id::text FROM documentos WHERE banco_id = $1::uuid AND mes = $2
		AND etapa = 'conciliacion' AND estado = 'aprobado'`, bancoID, inicioMes(mes)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrRequisito{Msg: "Primero hay que aprobar la conciliación del mes."}
	}
	return id, err
}

// ---------- Layout IOU ----------

// LineaIOU es un renglón del layout.
type LineaIOU struct {
	Fecha      string `json:"fecha"`
	Referencia string `json:"referencia"` // asignación, número de retención o documento de SAP
	Detalle    string `json:"detalle"`
	Cent       int64  `json:"centavos"`
}

// IOU es el contenido del layout de compensación de un producto.
type IOU struct {
	Banco          string     `json:"banco"`
	Producto       string     `json:"producto"`
	Mes            string     `json:"mes"`
	Texto          string     `json:"texto"`
	FechaEnvio     string     `json:"fecha_envio"`
	Creditos       []LineaIOU `json:"creditos"`
	Retenciones    []LineaIOU `json:"retenciones"`
	CxC            []LineaIOU `json:"cxc"`
	Ajustes        []LineaIOU `json:"ajustes"`
	CuentaAjuste   string     `json:"cuenta_ajuste"`
	TotalCreditos  int64      `json:"total_creditos"`
	TotalRetencion int64      `json:"total_retenciones"`
	TotalCxC       int64      `json:"total_cxc"`
	TotalAjustes   int64      `json:"total_ajustes"`
	SinProducto    int        `json:"partidas_sin_producto"`
}

// PrepararIOU arma el layout de un producto desde la conciliación aprobada y el mayor de SAP.
// Cada centavo debe quedar explicado: CxC = créditos + retenciones + ajustes, y los ajustes solo
// pueden ser diferencias aceptadas en la bandeja o un residuo dentro de la tolerancia del IOU.
func (s Store) PrepararIOU(ctx context.Context, bancoID string, mes time.Time, producto string, hoy time.Time, u auth.Usuario, ip string) (string, error) {
	if _, ok := nombreProducto[producto]; !ok {
		return "", ErrRequisito{Msg: "Elige Tiempo aire o Paquetes."}
	}
	return s.enTx(ctx, func(tx pgx.Tx) (string, error) {
		b, err := leerBanco(ctx, tx, bancoID)
		if err != nil {
			return "", err
		}
		if b.CuentaAjuste == nil {
			return "", ErrRequisito{Msg: "Configura en Bancos la cuenta de ajuste del IOU."}
		}
		if err := exigirPrevias(ctx, tx, bancoID, mes, EtapaIOU); err != nil {
			return "", err
		}
		concID, err := conciliacionAprobada(ctx, tx, bancoID, mes)
		if err != nil {
			return "", err
		}
		iou := IOU{Banco: b.Nombre, Producto: producto, Mes: inicioMes(mes).Format("2006-01"), FechaEnvio: hoy.Format("2006-01-02"),
			Texto:        fmt.Sprintf("%s – %s – %s", b.Nombre, nombreProducto[producto], mesTexto(mes)),
			CuentaAjuste: *b.CuentaAjuste, Creditos: []LineaIOU{}, Retenciones: []LineaIOU{}, CxC: []LineaIOU{}, Ajustes: []LineaIOU{}}

		rows, err := tx.Query(ctx, `SELECT to_char(fecha_pago, 'YYYY-MM-DD'), creditos, retenciones, (diferencia*100)::bigint, estado,
			(SELECT min(x) FROM unnest(dias_venta) x), (SELECT max(x) FROM unnest(dias_venta) x)
			FROM conciliacion_dias WHERE conciliacion_id = $1::uuid AND producto = $2 ORDER BY fecha_pago`, concID, producto)
		if err != nil {
			return "", err
		}
		var desde, hasta time.Time
		var aceptado int64
		var aceptadas []string
		for rows.Next() {
			var pago, estado string
			var creds []conciliacion.Credito
			var rets []conciliacion.Retencion
			var dif int64
			var d1, d2 time.Time
			if err := rows.Scan(&pago, &creds, &rets, &dif, &estado, &d1, &d2); err != nil {
				return "", err
			}
			if desde.IsZero() || d1.Before(desde) {
				desde = d1
			}
			if d2.After(hasta) {
				hasta = d2
			}
			for _, c := range creds {
				iou.Creditos = append(iou.Creditos, LineaIOU{Fecha: c.Fecha.Format("2006-01-02"), Referencia: c.Asignacion, Detalle: c.Info, Cent: c.Cent})
				iou.TotalCreditos += c.Cent
			}
			for _, r := range rets {
				iou.Retenciones = append(iou.Retenciones, LineaIOU{Fecha: r.Fecha.Format("2006-01-02"), Referencia: r.Numero, Detalle: "Retención", Cent: r.Cent})
				iou.TotalRetencion += r.Cent
			}
			if estado == conciliacion.EstadoExcepcion {
				aceptado += dif
				aceptadas = append(aceptadas, pago[8:10]+"/"+pago[5:7])
			}
		}
		if err := rows.Err(); err != nil {
			return "", err
		}
		if desde.IsZero() {
			return "", ErrRequisito{Msg: "La conciliación aprobada no tiene filas de este producto."}
		}

		// CxC del mayor de SAP (lotes confirmados) de los días de venta cubiertos, por producto según su texto.
		rows, err = tx.Query(ctx, `SELECT DISTINCT ON (m.num_documento) m.num_documento, to_char(m.fecha, 'YYYY-MM-DD'),
			coalesce(m.asignacion, ''), coalesce(m.texto, ''), (m.importe*100)::bigint
			FROM mayor_filas m JOIN lotes l ON l.id = m.lote_id
			WHERE l.banco_id = $1::uuid AND l.estado = 'confirmado' AND m.fecha BETWEEN $2 AND $3 AND m.importe > 0
			ORDER BY m.num_documento, l.cargado_en DESC`, bancoID, desde, hasta)
		if err != nil {
			return "", err
		}
		clave := map[string]string{conciliacion.TiempoAire: "tiempo aire", conciliacion.Paquetes: "paquete"}
		for rows.Next() {
			var doc, fecha, asig, texto string
			var c int64
			if err := rows.Scan(&doc, &fecha, &asig, &texto, &c); err != nil {
				return "", err
			}
			t := strings.ToLower(texto)
			switch {
			case strings.Contains(t, clave[producto]):
				iou.CxC = append(iou.CxC, LineaIOU{Fecha: fecha, Referencia: doc, Detalle: strings.TrimSpace(asig + " " + texto), Cent: c})
				iou.TotalCxC += c
			case !strings.Contains(t, "tiempo aire") && !strings.Contains(t, "paquete"):
				iou.SinProducto++
			}
		}
		if err := rows.Err(); err != nil {
			return "", err
		}
		if len(iou.CxC) == 0 {
			return "", ErrRequisito{Msg: fmt.Sprintf("No hay CxC de %s en el mayor de SAP confirmado entre el %s y el %s. Carga el mayor en Cargas.",
				nombreProducto[producto], desde.Format("02/01/2006"), hasta.Format("02/01/2006"))}
		}

		diferencia := iou.TotalCxC - iou.TotalCreditos - iou.TotalRetencion
		if aceptado != 0 {
			iou.Ajustes = append(iou.Ajustes, LineaIOU{Referencia: iou.CuentaAjuste, Cent: aceptado,
				Detalle: "Diferencias aceptadas en la bandeja de excepciones (" + strings.Join(aceptadas, ", ") + ")"})
		}
		residuo := diferencia - aceptado
		tol := cent(b.ToleranciaIOU)
		if residuo > tol || residuo < -tol {
			return "", ErrRequisito{Msg: fmt.Sprintf("Las CxC no cuadran con lo cobrado: quedan USD %s sin explicar y la tolerancia del IOU es USD %s. "+
				"Revisa el mayor de SAP o las excepciones.", dinero(residuo), dinero(tol))}
		}
		if residuo != 0 {
			iou.Ajustes = append(iou.Ajustes, LineaIOU{Referencia: iou.CuentaAjuste, Cent: residuo, Detalle: "Redondeo dentro de la tolerancia"})
		}
		for _, a := range iou.Ajustes {
			iou.TotalAjustes += a.Cent
		}

		archivo, err := ExcelIOU(iou)
		if err != nil {
			return "", err
		}
		formato := "xlsx"
		return guardar(ctx, tx, bancoID, mes, EtapaIOU, &producto, &concID, iou, archivo, &formato, u.ID, ip)
	})
}

func dinero(c int64) string {
	signo := ""
	if c < 0 {
		signo, c = "-", -c
	}
	ent := fmt.Sprint(c / 100)
	var b strings.Builder
	for i, r := range ent {
		if i > 0 && (len(ent)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	return fmt.Sprintf("%s%s,%02d", signo, b.String(), c%100)
}

// ---------- Liquidación ----------

// DiaLiquidacion es la venta de un día: recarga con IVA y neta sin IVA.
type DiaLiquidacion struct {
	Fecha   string `json:"fecha"`
	Recarga int64  `json:"recarga"`
	Neta    int64  `json:"neta"`
}

// Liquidacion es el contenido de la liquidación de comisiones del mes.
type Liquidacion struct {
	Banco       string           `json:"banco"`
	Mes         string           `json:"mes"`
	Dias        []DiaLiquidacion `json:"dias"`
	Recarga     int64            `json:"recarga"`
	Subtotal    int64            `json:"subtotal"` // ventas netas del mes
	ComisionPct float64          `json:"comision_pct"`
	Comision    int64            `json:"comision"`
	IVAPct      float64          `json:"iva_pct"`
	IVA         int64            `json:"iva"`
	Total       int64            `json:"total"`
	Generada    string           `json:"generada"`
}

// PrepararLiquidacion calcula la comisión del banco sobre las ventas netas (sin IVA) del mes,
// por día de venta, y genera el PDF que se envía al banco.
func (s Store) PrepararLiquidacion(ctx context.Context, bancoID string, mes time.Time, hoy time.Time, u auth.Usuario, ip string) (string, error) {
	return s.enTx(ctx, func(tx pgx.Tx) (string, error) {
		b, err := leerBanco(ctx, tx, bancoID)
		if err != nil {
			return "", err
		}
		if b.ComisionPct == nil {
			return "", ErrRequisito{Msg: "Configura en Bancos la comisión del banco."}
		}
		if err := exigirPrevias(ctx, tx, bancoID, mes, EtapaLiquidacion); err != nil {
			return "", err
		}
		concID, err := conciliacionAprobada(ctx, tx, bancoID, mes)
		if err != nil {
			return "", err
		}
		rows, err := tx.Query(ctx, `SELECT to_char(fecha, 'YYYY-MM-DD'), (sum(valor)*100)::bigint FROM (
				SELECT DISTINCT ON (r.autorizacion_banco) r.fecha, r.valor
				FROM rcc_filas r JOIN lotes l ON l.id = r.lote_id
				WHERE l.banco_id = $1::uuid AND l.estado = 'confirmado' AND r.fecha >= $2 AND r.fecha < $2::date + interval '1 month'
				ORDER BY r.autorizacion_banco, l.cargado_en DESC) v
			GROUP BY fecha ORDER BY fecha`, bancoID, inicioMes(mes))
		if err != nil {
			return "", err
		}
		p := conciliacion.Parametros{IVA: cent(b.IVAPct)}
		liq := Liquidacion{Banco: b.Nombre, Mes: inicioMes(mes).Format("2006-01"), ComisionPct: *b.ComisionPct, IVAPct: b.IVAPct,
			Generada: hoy.Format("2006-01-02"), Dias: []DiaLiquidacion{}}
		for rows.Next() {
			var d DiaLiquidacion
			if err := rows.Scan(&d.Fecha, &d.Recarga); err != nil {
				return "", err
			}
			d.Neta, _, _, _, _ = conciliacion.Esperado(d.Recarga, p)
			liq.Dias = append(liq.Dias, d)
			liq.Recarga += d.Recarga
			liq.Subtotal += d.Neta
		}
		if err := rows.Err(); err != nil {
			return "", err
		}
		if len(liq.Dias) == 0 {
			return "", ErrRequisito{Msg: "No hay ventas confirmadas del mes."}
		}
		liq.Comision = redondear(liq.Subtotal*cent(liq.ComisionPct), 10000)
		liq.IVA = redondear(liq.Comision*cent(liq.IVAPct), 10000)
		liq.Total = liq.Comision + liq.IVA

		archivo, err := PDFLiquidacion(liq)
		if err != nil {
			return "", err
		}
		formato := "pdf"
		return guardar(ctx, tx, bancoID, mes, EtapaLiquidacion, nil, &concID, liq, archivo, &formato, u.ID, ip)
	})
}

func redondear(a, b int64) int64 { return (2*a + b) / (2 * b) }

// ---------- Factura y formulario FI ----------

// Factura registrada por la analista.
type Factura struct {
	ID       string `json:"id"`
	Numero   string `json:"numero"`
	Fecha    string `json:"fecha"`
	Subtotal int64  `json:"subtotal"`
	IVA      int64  `json:"iva"`
	Total    int64  `json:"total"`
}

// Validacion de la factura contra la liquidación aprobada.
type Validacion struct {
	Valida      bool     `json:"valida"`
	Diferencias []string `json:"diferencias"`
	Liquidacion bool     `json:"hay_liquidacion_aprobada"`
}

// RegistrarFactura guarda (o reemplaza, si todavía no hay FI) la factura del banco para el mes.
func (s Store) RegistrarFactura(ctx context.Context, bancoID string, mes time.Time, f Factura, u auth.Usuario, ip string) error {
	_, err := s.enTx(ctx, func(tx pgx.Tx) (string, error) {
		if _, err := leerBanco(ctx, tx, bancoID); err != nil {
			return "", err
		}
		if id, _, err := vigente(ctx, tx, bancoID, mes, EtapaFI, nil); err != nil || id != "" {
			if err != nil {
				return "", err
			}
			return "", ErrRequisito{Msg: "Ya hay un formulario FI con esta factura. Anúlalo para cambiar la factura."}
		}
		fecha, err := time.Parse("2006-01-02", f.Fecha)
		if err != nil {
			return "", ErrRequisito{Msg: "Escribe la fecha de la factura."}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM facturas WHERE banco_id = $1::uuid AND mes = $2`, bancoID, inicioMes(mes)); err != nil {
			return "", err
		}
		_, err = tx.Exec(ctx, `INSERT INTO facturas (banco_id, mes, numero, fecha, subtotal, iva, total, registrada_por)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8::uuid)`, bancoID, inicioMes(mes), f.Numero, fecha,
			dec(f.Subtotal), dec(f.IVA), dec(f.Total), u.ID)
		if esUnico(err) {
			return "", ErrRequisito{Msg: "Ese número de factura ya está registrado en otro mes."}
		}
		if err != nil {
			return "", fmt.Errorf("registrar factura: %w", err)
		}
		return "", audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &u.ID, Accion: "factura.registrar", Entidad: "banco", EntidadID: bancoID, IP: ip,
			Despues: map[string]any{"mes": inicioMes(mes).Format("2006-01"), "numero": f.Numero, "subtotal": f.Subtotal, "iva": f.IVA, "total": f.Total}})
	})
	return err
}

func dec(c int64) string {
	signo := ""
	if c < 0 {
		signo, c = "-", -c
	}
	return fmt.Sprintf("%s%d.%02d", signo, c/100, c%100)
}

// facturaYValidacion lee la factura del mes y la compara con la liquidación aprobada.
func facturaYValidacion(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, bancoID string, mes time.Time) (*Factura, Validacion, error) {
	v := Validacion{Diferencias: []string{}}
	var f Factura
	err := q.QueryRow(ctx, `SELECT id::text, numero, to_char(fecha, 'YYYY-MM-DD'), (subtotal*100)::bigint, (iva*100)::bigint, (total*100)::bigint
		FROM facturas WHERE banco_id = $1::uuid AND mes = $2`, bancoID, inicioMes(mes)).Scan(&f.ID, &f.Numero, &f.Fecha, &f.Subtotal, &f.IVA, &f.Total)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, v, nil
	}
	if err != nil {
		return nil, v, err
	}
	var cont []byte
	err = q.QueryRow(ctx, `SELECT contenido FROM documentos WHERE banco_id = $1::uuid AND mes = $2 AND etapa = 'liquidacion' AND estado = 'aprobado'`,
		bancoID, inicioMes(mes)).Scan(&cont)
	if errors.Is(err, pgx.ErrNoRows) {
		return &f, v, nil
	}
	if err != nil {
		return nil, v, err
	}
	var liq Liquidacion
	if err := json.Unmarshal(cont, &liq); err != nil {
		return nil, v, err
	}
	v.Liquidacion = true
	comparar := func(nombre string, factura, esperado int64) {
		if factura != esperado {
			v.Diferencias = append(v.Diferencias, fmt.Sprintf("%s: la factura dice USD %s y la liquidación USD %s", nombre, dinero(factura), dinero(esperado)))
		}
	}
	comparar("Subtotal (comisión)", f.Subtotal, liq.Comision)
	comparar("IVA", f.IVA, liq.IVA)
	comparar("Total", f.Total, liq.Total)
	if f.Subtotal+f.IVA != f.Total {
		v.Diferencias = append(v.Diferencias, "La factura no suma: subtotal más IVA no da el total")
	}
	v.Valida = len(v.Diferencias) == 0
	return &f, v, nil
}

// FI es el contenido del formulario de pago.
type FI struct {
	Banco           string `json:"banco"`
	Mes             string `json:"mes"`
	FacturaNumero   string `json:"factura_numero"`
	FacturaFecha    string `json:"factura_fecha"`
	Subtotal        int64  `json:"subtotal"`
	IVA             int64  `json:"iva"`
	Total           int64  `json:"total"`
	CuentaContable  string `json:"cuenta_contable"`
	CentroCosto     string `json:"centro_costo"`
	CodigoProvision string `json:"codigo_provision"`
	MontoProvision  int64  `json:"monto_provision"`
	NumeroAnexo     string `json:"numero_anexo"`
	Generado        string `json:"generado"`
}

// PrepararFI genera el formulario FI. Exige liquidación aprobada, factura válida, datos contables
// del banco y una provisión de SAP que cubra el subtotal.
func (s Store) PrepararFI(ctx context.Context, bancoID string, mes time.Time, codigoProvision string, montoProvision int64, hoy time.Time, u auth.Usuario, ip string) (string, error) {
	return s.enTx(ctx, func(tx pgx.Tx) (string, error) {
		b, err := leerBanco(ctx, tx, bancoID)
		if err != nil {
			return "", err
		}
		if b.CuentaContable == nil || b.CentroCosto == nil || b.NumeroAnexo == nil {
			return "", ErrRequisito{Msg: "Configura en Bancos la cuenta contable, el centro de costo y el número de anexo."}
		}
		if err := exigirPrevias(ctx, tx, bancoID, mes, EtapaFI); err != nil {
			return "", err
		}
		f, v, err := facturaYValidacion(ctx, tx, bancoID, mes)
		if err != nil {
			return "", err
		}
		if f == nil {
			return "", ErrRequisito{Msg: "Registra la factura del banco."}
		}
		if !v.Valida {
			return "", ErrRequisito{Msg: "La factura no coincide con la liquidación: " + strings.Join(v.Diferencias, "; ") + "."}
		}
		codigoProvision = strings.TrimSpace(codigoProvision)
		if codigoProvision == "" {
			return "", ErrRequisito{Msg: "Escribe el código de provisión de SAP."}
		}
		if f.Subtotal > montoProvision {
			return "", ErrRequisito{Msg: fmt.Sprintf("La provisión (USD %s) no cubre el subtotal de la factura (USD %s).", dinero(montoProvision), dinero(f.Subtotal))}
		}
		fi := FI{Banco: b.Nombre, Mes: inicioMes(mes).Format("2006-01"), FacturaNumero: f.Numero, FacturaFecha: f.Fecha,
			Subtotal: f.Subtotal, IVA: f.IVA, Total: f.Total, CuentaContable: *b.CuentaContable, CentroCosto: *b.CentroCosto,
			CodigoProvision: codigoProvision, MontoProvision: montoProvision, NumeroAnexo: *b.NumeroAnexo, Generado: hoy.Format("2006-01-02")}
		archivo, err := ExcelFI(fi)
		if err != nil {
			return "", err
		}
		formato := "xlsx"
		return guardar(ctx, tx, bancoID, mes, EtapaFI, nil, nil, fi, archivo, &formato, u.ID, ip)
	})
}
