package conciliacion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"conciliacion-claro/backend/internal/audit"
)

var (
	// ErrNoEncontrado: el banco, la excepción o la conciliación no existen.
	ErrNoEncontrado = errors.New("no encontrado")
	// ErrSinConciliar: todavía no se ejecutó la conciliación de ese mes.
	ErrSinConciliar = errors.New("sin conciliar")
	// ErrEstado: la excepción ya está resuelta.
	ErrEstado = errors.New("estado no válido")
	// ErrBloqueada: la conciliación del mes ya se propuso para aprobación o se aprobó.
	ErrBloqueada = errors.New("conciliación en revisión o aprobada")

	idValido = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

// Store lee entradas, guarda ejecuciones y administra excepciones.
type Store struct{ Pool *pgxpool.Pool }

func cent(f float64) int64 { return int64(math.Round(f * 100)) }

func pct(f float64) int64 { return int64(math.Round(f * 100)) }

// Ejecutar concilia el mes de pagos para el banco, guarda la foto y sincroniza la bandeja.
func (s Store) Ejecutar(ctx context.Context, bancoID string, mes time.Time, usuarioID, ip string) (string, error) {
	if !idValido.MatchString(bancoID) {
		return "", ErrNoEncontrado
	}
	inicio := time.Date(mes.Year(), mes.Month(), 1, 0, 0, 0, 0, time.UTC)
	fin := inicio.AddDate(0, 1, -1)

	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sin efecto tras un commit exitoso

	// Un solo cálculo por banco a la vez: evita dos ejecuciones simultáneas que se pisen en la bandeja.
	var e Entrada
	var tol float64
	var iva, rr, ri float64
	err = tx.QueryRow(ctx, `SELECT tolerancia_usd::float8, regla_dos_creditos, iva_pct::float8, ret_renta_pct::float8, ret_iva_pct::float8
		FROM bancos WHERE id = $1::uuid FOR UPDATE`, bancoID).Scan(&tol, &e.Parametros.ReglaDosCreditos, &iva, &rr, &ri)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNoEncontrado
	}
	if err != nil {
		return "", fmt.Errorf("leer banco: %w", err)
	}
	// Con la conciliación del mes en revisión o aprobada no se vuelve a conciliar: cambiaría
	// números que alguien ya está aprobando. Primero hay que anular ese documento en Cierre.
	var bloqueada bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM documentos WHERE banco_id = $1::uuid AND mes = $2
		AND etapa = 'conciliacion' AND estado <> 'anulado')`, bancoID, inicio).Scan(&bloqueada); err != nil {
		return "", fmt.Errorf("revisar cierre: %w", err)
	}
	if bloqueada {
		return "", ErrBloqueada
	}
	e.Mes = inicio
	e.Parametros.ToleranciaCent, e.Parametros.IVA, e.Parametros.RetRenta, e.Parametros.RetIVA = cent(tol), pct(iva), pct(rr), pct(ri)

	if e.Feriados, err = feriados(ctx, tx); err != nil {
		return "", err
	}
	lotes, err := s.entradas(ctx, tx, bancoID, inicio, fin, &e)
	if err != nil {
		return "", err
	}
	res := Conciliar(e)

	parametros, _ := json.Marshal(map[string]any{"tolerancia_usd": tol, "regla_dos_creditos": e.Parametros.ReglaDosCreditos,
		"iva_pct": iva, "ret_renta_pct": rr, "ret_iva_pct": ri})
	lotesJSON, _ := json.Marshal(lotes)
	sinAsignar, _ := json.Marshal(map[string]any{"creditos": vacioSiNil(res.CreditosSinAsignar), "retenciones": vacioSiNil(res.RetencionesSinAsignar)})
	var id string
	if err := tx.QueryRow(ctx, `INSERT INTO conciliaciones (banco_id, mes, parametros, lotes, sin_asignar, ejecutada_por)
		VALUES ($1::uuid, $2, $3, $4, $5, $6::uuid) RETURNING id::text`, bancoID, inicio, parametros, lotesJSON, sinAsignar, usuarioID).Scan(&id); err != nil {
		return "", fmt.Errorf("crear conciliación: %w", err)
	}

	filas := make([][]any, len(res.Dias))
	for i, d := range res.Dias {
		creditos, _ := json.Marshal(d.Creditos)
		retenciones, _ := json.Marshal(d.Retenciones)
		var motivo any
		if d.Motivo != "" {
			motivo = d.Motivo
		}
		filas[i] = []any{id, d.FechaPago, d.Producto, d.DiasVenta, d.Ventas, dec(d.Total), dec(d.Base), dec(d.IVA), dec(d.RetRenta),
			dec(d.RetIVA), dec(d.EsperadoCredito), dec(d.EsperadoRetencion), dec(d.Credito), dec(d.Retencion), dec(d.Diferencia),
			creditos, retenciones, d.Escenarios, d.Estado, motivo}
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"conciliacion_dias"}, []string{"conciliacion_id", "fecha_pago", "producto", "dias_venta",
		"ventas", "total", "base", "iva", "ret_renta", "ret_iva", "esperado_credito", "esperado_retencion", "credito", "retencion",
		"diferencia", "creditos", "retenciones", "escenarios", "estado", "motivo"}, pgx.CopyFromRows(filas)); err != nil {
		return "", fmt.Errorf("guardar días: %w", err)
	}

	resumen, err := sincronizarExcepciones(ctx, tx, bancoID, res.Dias)
	if err != nil {
		return "", err
	}
	if err := audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: "conciliacion.ejecutar", Entidad: "conciliacion", EntidadID: id, IP: ip,
		Despues: map[string]any{"banco_id": bancoID, "mes": inicio.Format("2006-01"), "lotes": lotes, "excepciones": resumen}}); err != nil {
		return "", err
	}
	return id, tx.Commit(ctx)
}

func vacioSiNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func dec(c int64) string {
	signo := ""
	if c < 0 {
		signo, c = "-", -c
	}
	return fmt.Sprintf("%s%d.%02d", signo, c/100, c%100)
}

func feriados(ctx context.Context, tx pgx.Tx) (map[string]bool, error) {
	rows, err := tx.Query(ctx, `SELECT to_char(fecha, 'YYYY-MM-DD') FROM feriados`)
	if err != nil {
		return nil, fmt.Errorf("leer feriados: %w", err)
	}
	fechas, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("leer feriados: %w", err)
	}
	out := map[string]bool{}
	for _, f := range fechas {
		out[f] = true
	}
	return out, nil
}

// entradas carga ventas, créditos, retenciones y coberturas de los lotes confirmados.
// Si dos lotes confirmados traen la misma autorización (o asignación), se toma una sola vez.
func (s Store) entradas(ctx context.Context, tx pgx.Tx, bancoID string, inicio, fin time.Time, e *Entrada) (map[string][]string, error) {
	lotes := map[string][]string{"rcc": {}, "extracto": {}}
	rows, err := tx.Query(ctx, `SELECT id::text, fuente, fecha_desde, fecha_hasta FROM lotes
		WHERE banco_id = $1::uuid AND estado = 'confirmado' AND fecha_desde IS NOT NULL ORDER BY cargado_en`, bancoID)
	if err != nil {
		return nil, fmt.Errorf("leer lotes: %w", err)
	}
	for rows.Next() {
		var id, fuente string
		var r Rango
		if err := rows.Scan(&id, &fuente, &r.Desde, &r.Hasta); err != nil {
			return nil, fmt.Errorf("leer lote: %w", err)
		}
		lotes[fuente] = append(lotes[fuente], id)
		if fuente == "rcc" {
			e.CoberturaVentas = append(e.CoberturaVentas, r)
		} else {
			e.CoberturaCreditos = append(e.CoberturaCreditos, r)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Ventas desde dos semanas antes del mes: cubre fines de semana largos y feriados que se pagan en el mes.
	rows, err = tx.Query(ctx, `SELECT fecha, producto, count(*)::int, (sum(valor) * 100)::bigint FROM (
			SELECT DISTINCT ON (r.autorizacion_banco) r.fecha, r.producto, r.valor
			FROM rcc_filas r JOIN lotes l ON l.id = r.lote_id
			WHERE l.banco_id = $1::uuid AND l.estado = 'confirmado' AND r.fecha BETWEEN $2::date - 15 AND $3::date
			ORDER BY r.autorizacion_banco, l.cargado_en DESC
		) v GROUP BY fecha, producto`, bancoID, inicio, fin)
	if err != nil {
		return nil, fmt.Errorf("leer ventas: %w", err)
	}
	e.Ventas, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (VentaDia, error) {
		var v VentaDia
		return v, r.Scan(&v.Fecha, &v.Producto, &v.Cantidad, &v.Cent)
	})
	if err != nil {
		return nil, fmt.Errorf("leer ventas: %w", err)
	}

	rows, err = tx.Query(ctx, `SELECT DISTINCT ON (x.asignacion) l.id::text, x.fila, x.fecha_valor, x.asignacion, x.info_adicional, (x.importe * 100)::bigint
		FROM extracto_filas x JOIN lotes l ON l.id = x.lote_id
		WHERE l.banco_id = $1::uuid AND l.estado = 'confirmado' AND x.fecha_valor BETWEEN $2 AND $3
		ORDER BY x.asignacion, l.cargado_en DESC`, bancoID, inicio, fin)
	if err != nil {
		return nil, fmt.Errorf("leer créditos: %w", err)
	}
	e.Creditos, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Credito, error) {
		var c Credito
		return c, r.Scan(&c.LoteID, &c.Fila, &c.Fecha, &c.Asignacion, &c.Info, &c.Cent)
	})
	if err != nil {
		return nil, fmt.Errorf("leer créditos: %w", err)
	}

	rows, err = tx.Query(ctx, `SELECT id::text, numero, fecha, coalesce(producto, ''), (valor * 100)::bigint
		FROM retenciones WHERE banco_id = $1::uuid AND fecha BETWEEN $2 AND $3`, bancoID, inicio, fin)
	if err != nil {
		return nil, fmt.Errorf("leer retenciones: %w", err)
	}
	e.Retenciones, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Retencion, error) {
		var x Retencion
		return x, r.Scan(&x.ID, &x.Numero, &x.Fecha, &x.Producto, &x.Cent)
	})
	if err != nil {
		return nil, fmt.Errorf("leer retenciones: %w", err)
	}
	return lotes, nil
}

// sincronizarExcepciones mantiene la bandeja al día con la nueva foto:
//   - excepción nueva: se abre con un comentario del sistema;
//   - excepción que sigue: si cambió la diferencia se actualiza y, si estaba resuelta, se reabre;
//   - excepción abierta que ahora cuadra: se cierra sola con un comentario que lo explica.
func sincronizarExcepciones(ctx context.Context, tx pgx.Tx, bancoID string, dias []Dia) (map[string]int, error) {
	resumen := map[string]int{"abiertas": 0, "actualizadas": 0, "reabiertas": 0, "cerradas": 0}
	comentar := func(id, texto string) error {
		_, err := tx.Exec(ctx, `INSERT INTO excepcion_comentarios (excepcion_id, texto) VALUES ($1::uuid, $2)`, id, texto)
		return err
	}
	for _, d := range dias {
		var id, estado, motivo string
		var difAnterior float64
		err := tx.QueryRow(ctx, `SELECT id::text, estado, motivo, diferencia::float8 FROM excepciones
			WHERE banco_id = $1::uuid AND fecha_pago = $2 AND producto = $3 FOR UPDATE`, bancoID, d.FechaPago, d.Producto).
			Scan(&id, &estado, &motivo, &difAnterior)
		existe := err == nil
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("leer excepción: %w", err)
		}
		cambio := existe && (cent(difAnterior) != d.Diferencia || motivo != d.Motivo)

		switch {
		case d.Estado == EstadoExcepcion && !existe:
			if err := tx.QueryRow(ctx, `INSERT INTO excepciones (banco_id, fecha_pago, producto, motivo, diferencia)
				VALUES ($1::uuid, $2, $3, $4, $5) RETURNING id::text`, bancoID, d.FechaPago, d.Producto, d.Motivo, dec(d.Diferencia)).Scan(&id); err != nil {
				return nil, fmt.Errorf("abrir excepción: %w", err)
			}
			if err := comentar(id, "Se abrió al conciliar. "+d.Motivo+". "+d.Resumen()+"."); err != nil {
				return nil, err
			}
			resumen["abiertas"]++
		case d.Estado == EstadoExcepcion && cambio:
			reabrir := estado == "resuelta"
			if _, err := tx.Exec(ctx, `UPDATE excepciones SET motivo = $2, diferencia = $3,
				estado = 'abierta', resuelta_por = CASE WHEN $4 THEN NULL ELSE resuelta_por END,
				resuelta_en = CASE WHEN $4 THEN NULL ELSE resuelta_en END WHERE id = $1::uuid`, id, d.Motivo, dec(d.Diferencia), reabrir); err != nil {
				return nil, fmt.Errorf("actualizar excepción: %w", err)
			}
			texto := "Cambió al conciliar otra vez. "
			if reabrir {
				texto = "Se reabrió: la diferencia cambió después de resolverla. "
				resumen["reabiertas"]++
			} else {
				resumen["actualizadas"]++
			}
			if err := comentar(id, texto+d.Motivo+". "+d.Resumen()+"."); err != nil {
				return nil, err
			}
		case d.Estado == EstadoOK && existe && estado == "abierta":
			if _, err := tx.Exec(ctx, `UPDATE excepciones SET estado = 'resuelta', diferencia = $2, resuelta_en = now() WHERE id = $1::uuid`,
				id, dec(d.Diferencia)); err != nil {
				return nil, fmt.Errorf("cerrar excepción: %w", err)
			}
			if err := comentar(id, "Se cerró sola al conciliar: la diferencia quedó dentro de la tolerancia. "+d.Resumen()+"."); err != nil {
				return nil, err
			}
			resumen["cerradas"]++
		}
	}
	return resumen, nil
}

// Foto es la última ejecución de un mes.
type Foto struct {
	ID           string          `json:"id"`
	Mes          string          `json:"mes"`
	EjecutadaEn  time.Time       `json:"ejecutada_en"`
	EjecutadaPor string          `json:"ejecutada_por"`
	Parametros   json.RawMessage `json:"parametros"`
	SinAsignar   json.RawMessage `json:"sin_asignar"`
	Dias         []DiaGuardado   `json:"dias"`
}

// DiaGuardado es una fila de la foto, con importes en centavos.
type DiaGuardado struct {
	FechaPago         string          `json:"fecha_pago"`
	Producto          string          `json:"producto"`
	DiasVenta         []string        `json:"dias_venta"`
	Ventas            int             `json:"ventas"`
	Total             int64           `json:"total"`
	Base              int64           `json:"base"`
	IVA               int64           `json:"iva"`
	RetRenta          int64           `json:"ret_renta"`
	RetIVA            int64           `json:"ret_iva"`
	EsperadoCredito   int64           `json:"esperado_credito"`
	EsperadoRetencion int64           `json:"esperado_retencion"`
	Credito           int64           `json:"credito"`
	Retencion         int64           `json:"retencion"`
	Diferencia        int64           `json:"diferencia"`
	Creditos          json.RawMessage `json:"creditos"`
	Retenciones       json.RawMessage `json:"retenciones"`
	Escenarios        []string        `json:"escenarios"`
	Estado            string          `json:"estado"`
	Motivo            *string         `json:"motivo"`
}

const columnasDia = `to_char(d.fecha_pago, 'YYYY-MM-DD'), d.producto, array(SELECT to_char(x, 'YYYY-MM-DD') FROM unnest(d.dias_venta) x),
	d.ventas, (d.total*100)::bigint, (d.base*100)::bigint, (d.iva*100)::bigint, (d.ret_renta*100)::bigint, (d.ret_iva*100)::bigint,
	(d.esperado_credito*100)::bigint, (d.esperado_retencion*100)::bigint, (d.credito*100)::bigint, (d.retencion*100)::bigint,
	(d.diferencia*100)::bigint, d.creditos, d.retenciones, d.escenarios, d.estado, d.motivo`

func escanearDia(r pgx.CollectableRow) (DiaGuardado, error) {
	var d DiaGuardado
	return d, r.Scan(&d.FechaPago, &d.Producto, &d.DiasVenta, &d.Ventas, &d.Total, &d.Base, &d.IVA, &d.RetRenta, &d.RetIVA,
		&d.EsperadoCredito, &d.EsperadoRetencion, &d.Credito, &d.Retencion, &d.Diferencia, &d.Creditos, &d.Retenciones,
		&d.Escenarios, &d.Estado, &d.Motivo)
}

// Ultima devuelve la foto más reciente del mes, o ErrSinConciliar.
func (s Store) Ultima(ctx context.Context, bancoID string, mes time.Time) (Foto, error) {
	if !idValido.MatchString(bancoID) {
		return Foto{}, ErrNoEncontrado
	}
	inicio := time.Date(mes.Year(), mes.Month(), 1, 0, 0, 0, 0, time.UTC)
	var f Foto
	err := s.Pool.QueryRow(ctx, `SELECT c.id::text, to_char(c.mes, 'YYYY-MM'), c.ejecutada_en, u.nombre, c.parametros, c.sin_asignar
		FROM conciliaciones c JOIN usuarios u ON u.id = c.ejecutada_por
		WHERE c.banco_id = $1::uuid AND c.mes = $2 ORDER BY c.ejecutada_en DESC LIMIT 1`, bancoID, inicio).
		Scan(&f.ID, &f.Mes, &f.EjecutadaEn, &f.EjecutadaPor, &f.Parametros, &f.SinAsignar)
	if errors.Is(err, pgx.ErrNoRows) {
		return Foto{}, ErrSinConciliar
	}
	if err != nil {
		return Foto{}, fmt.Errorf("leer conciliación: %w", err)
	}
	rows, err := s.Pool.Query(ctx, `SELECT `+columnasDia+` FROM conciliacion_dias d WHERE d.conciliacion_id = $1::uuid
		ORDER BY d.fecha_pago, d.producto DESC`, f.ID)
	if err != nil {
		return Foto{}, fmt.Errorf("leer días: %w", err)
	}
	if f.Dias, err = pgx.CollectRows(rows, escanearDia); err != nil {
		return Foto{}, fmt.Errorf("leer días: %w", err)
	}
	return f, nil
}
