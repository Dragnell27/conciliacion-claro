package cargas

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"conciliacion-claro/backend/internal/audit"
)

var (
	// ErrNoEncontrado: el lote no existe o el ID no tiene formato válido.
	ErrNoEncontrado = errors.New("lote no encontrado")
	// ErrEstado: la acción no aplica al estado actual del lote.
	ErrEstado = errors.New("el lote no está en un estado que permita esta acción")

	idValido = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

// ErrDuplicado indica que ese mismo archivo ya está cargado (y no descartado).
type ErrDuplicado struct {
	LoteID    string
	CargadoEn time.Time
}

func (e ErrDuplicado) Error() string { return "archivo ya cargado" }

// Lote es el resumen de una carga.
type Lote struct {
	ID            string           `json:"id"`
	BancoID       string           `json:"banco_id"`
	Banco         string           `json:"banco"`
	Fuente        string           `json:"fuente"`
	NombreArchivo string           `json:"nombre_archivo"`
	Formato       string           `json:"formato"`
	TamanoBytes   int64            `json:"tamano_bytes"`
	FilasLeidas   int              `json:"filas_leidas"`
	FilasValidas  int              `json:"filas_validas"`
	FilasError    int              `json:"filas_error"`
	Omitidas      map[string]int   `json:"omitidas"`
	Totales       map[string]int64 `json:"totales_centavos"`
	FechaDesde    *string          `json:"fecha_desde"`
	FechaHasta    *string          `json:"fecha_hasta"`
	Estado        string           `json:"estado"`
	CargadoPor    string           `json:"cargado_por"`
	CargadoEn     time.Time        `json:"cargado_en"`
}

// Store guarda los lotes en Postgres y el archivo original en Dir.
type Store struct {
	Pool *pgxpool.Pool
	Dir  string
}

// BancoParaCarga es lo que la carga necesita saber del banco.
type BancoParaCarga struct {
	ID            string
	Activo        bool
	TextoExtracto *string
}

// Banco devuelve los datos del banco necesarios para cargar, o ErrNoEncontrado.
func (s Store) Banco(ctx context.Context, id string) (BancoParaCarga, error) {
	var b BancoParaCarga
	if !idValido.MatchString(id) {
		return b, ErrNoEncontrado
	}
	err := s.Pool.QueryRow(ctx, `SELECT id::text, activo, texto_extracto FROM bancos WHERE id = $1::uuid`, id).
		Scan(&b.ID, &b.Activo, &b.TextoExtracto)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, ErrNoEncontrado
	}
	return b, err
}

// Guardar registra el lote en borrador. Las filas solo se guardan si no hubo errores:
// un lote con errores no se puede confirmar y se corrige subiendo el archivo otra vez.
func (s Store) Guardar(ctx context.Context, bancoID, fuente, nombre, formato string, datos []byte, r *Resultado, usuarioID, ip string) (string, error) {
	huella := sha256.Sum256(datos)
	var previo ErrDuplicado
	err := s.Pool.QueryRow(ctx,
		`SELECT id::text, cargado_en FROM lotes WHERE banco_id = $1::uuid AND fuente = $2 AND sha256 = $3 AND estado <> 'descartado'`,
		bancoID, fuente, huella[:]).Scan(&previo.LoteID, &previo.CargadoEn)
	if err == nil {
		return "", previo
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("buscar duplicado: %w", err)
	}

	omitidas, _ := json.Marshal(r.Omitidas)
	totales, _ := json.Marshal(r.Totales)
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sin efecto tras un commit exitoso

	validas := len(r.RCC) + len(r.Extracto) + len(r.Mayor)
	var id string
	err = tx.QueryRow(ctx,
		`INSERT INTO lotes (banco_id, fuente, nombre_archivo, formato, sha256, tamano_bytes, filas_leidas, filas_validas,
		   filas_error, omitidas, totales, fecha_desde, fecha_hasta, cargado_por)
		 VALUES ($1::uuid,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14::uuid) RETURNING id::text`,
		bancoID, fuente, recortar(nombre, 200), formato, huella[:], len(datos), r.Leidas, validas, r.TotalErrors,
		omitidas, totales, r.Desde, r.Hasta, usuarioID).Scan(&id)
	if repetido(err) {
		// Otra subida del mismo archivo ganó la carrera entre la consulta y el INSERT.
		var otro ErrDuplicado
		if e := s.Pool.QueryRow(ctx, `SELECT id::text, cargado_en FROM lotes WHERE banco_id = $1::uuid AND fuente = $2 AND sha256 = $3
			AND estado <> 'descartado'`, bancoID, fuente, huella[:]).Scan(&otro.LoteID, &otro.CargadoEn); e == nil {
			return "", otro
		}
	}
	if err != nil {
		return "", fmt.Errorf("crear lote: %w", err)
	}

	if r.TotalErrors == 0 {
		if err := copiarFilas(ctx, tx, id, r); err != nil {
			return "", err
		}
	}
	if len(r.Errores) > 0 {
		filas := make([][]any, len(r.Errores))
		for i, e := range r.Errores {
			filas[i] = []any{id, e.Fila, e.Columna, e.Mensaje}
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"lote_errores"}, []string{"lote_id", "fila", "columna", "mensaje"}, pgx.CopyFromRows(filas)); err != nil {
			return "", fmt.Errorf("guardar errores: %w", err)
		}
	}
	if err := audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: "lote.cargar", Entidad: "lote", EntidadID: id, IP: ip,
		Despues: map[string]any{"banco_id": bancoID, "fuente": fuente, "archivo": nombre, "sha256": fmt.Sprintf("%x", huella), "filas_validas": validas, "filas_error": r.TotalErrors}}); err != nil {
		return "", err
	}

	// El original se conserva con un nombre interno: el nombre que eligió la persona nunca se usa como ruta.
	ruta := s.ruta(id)
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return "", fmt.Errorf("crear carpeta de cargas: %w", err)
	}
	if err := os.WriteFile(ruta, datos, 0o600); err != nil {
		return "", fmt.Errorf("guardar archivo original: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		_ = os.Remove(ruta)
		return "", fmt.Errorf("confirmar lote: %w", err)
	}
	return id, nil
}

func (s Store) ruta(id string) string { return filepath.Join(s.Dir, id+".original") }

func copiarFilas(ctx context.Context, tx pgx.Tx, id string, r *Resultado) error {
	if len(r.RCC) > 0 {
		filas := make([][]any, len(r.RCC))
		for i, f := range r.RCC {
			var hora any
			if f.Hora != nil {
				hora = horaATexto(*f.Hora)
			}
			filas[i] = []any{id, f.Fila, f.Fecha, hora, f.AutorizacionBanco, nulo(f.AutorizacionClaro), centavosATexto(f.ValorCentavos),
				nulo(f.Telefono), nulo(f.Origen), nulo(f.Factura), f.Producto}
		}
		_, err := tx.CopyFrom(ctx, pgx.Identifier{"rcc_filas"},
			[]string{"lote_id", "fila", "fecha", "hora", "autorizacion_banco", "autorizacion_claro", "valor", "telefono", "origen", "factura", "producto"},
			pgx.CopyFromRows(filas))
		if err != nil {
			return fmt.Errorf("guardar ventas: %w", err)
		}
	}
	if len(r.Extracto) > 0 {
		filas := make([][]any, len(r.Extracto))
		for i, f := range r.Extracto {
			filas[i] = []any{id, f.Fila, nulo(f.Cuenta), f.FechaValor, nulo(f.NumDocumento), f.InfoAdicional, nulo(f.ReglaContable), f.Asignacion, centavosATexto(f.ImporteCentavos)}
		}
		_, err := tx.CopyFrom(ctx, pgx.Identifier{"extracto_filas"},
			[]string{"lote_id", "fila", "cuenta", "fecha_valor", "num_documento", "info_adicional", "regla_contable", "asignacion", "importe"},
			pgx.CopyFromRows(filas))
		if err != nil {
			return fmt.Errorf("guardar créditos: %w", err)
		}
	}
	if len(r.Mayor) > 0 {
		filas := make([][]any, len(r.Mayor))
		for i, f := range r.Mayor {
			filas[i] = []any{id, f.Fila, f.NumDocumento, f.Fecha, nulo(f.Asignacion), nulo(f.Referencia), nulo(f.Texto), centavosATexto(f.Cent)}
		}
		_, err := tx.CopyFrom(ctx, pgx.Identifier{"mayor_filas"},
			[]string{"lote_id", "fila", "num_documento", "fecha", "asignacion", "referencia", "texto", "importe"},
			pgx.CopyFromRows(filas))
		if err != nil {
			return fmt.Errorf("guardar mayor: %w", err)
		}
	}
	return nil
}

func nulo(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func recortar(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

const columnasLote = `l.id::text, l.banco_id::text, b.nombre, l.fuente, l.nombre_archivo, l.formato, l.tamano_bytes, l.filas_leidas,
	l.filas_validas, l.filas_error, l.omitidas, l.totales, to_char(l.fecha_desde, 'YYYY-MM-DD'), to_char(l.fecha_hasta, 'YYYY-MM-DD'),
	l.estado, u.nombre, l.cargado_en`

func escanearLote(r pgx.Row) (Lote, error) {
	var l Lote
	err := r.Scan(&l.ID, &l.BancoID, &l.Banco, &l.Fuente, &l.NombreArchivo, &l.Formato, &l.TamanoBytes, &l.FilasLeidas,
		&l.FilasValidas, &l.FilasError, &l.Omitidas, &l.Totales, &l.FechaDesde, &l.FechaHasta, &l.Estado, &l.CargadoPor, &l.CargadoEn)
	return l, err
}

// Listar devuelve los 50 lotes más recientes del banco (y de la fuente, si se indica).
func (s Store) Listar(ctx context.Context, bancoID, fuente string) ([]Lote, error) {
	if !idValido.MatchString(bancoID) {
		return []Lote{}, nil
	}
	rows, err := s.Pool.Query(ctx, `SELECT `+columnasLote+`
		FROM lotes l JOIN bancos b ON b.id = l.banco_id JOIN usuarios u ON u.id = l.cargado_por
		WHERE l.banco_id = $1::uuid AND ($2 = '' OR l.fuente = $2)
		ORDER BY l.cargado_en DESC LIMIT 50`, bancoID, fuente)
	if err != nil {
		return nil, fmt.Errorf("listar lotes: %w", err)
	}
	defer rows.Close()
	out := []Lote{}
	for rows.Next() {
		l, err := escanearLote(rows)
		if err != nil {
			return nil, fmt.Errorf("leer lote: %w", err)
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// Detalle amplía el lote con una muestra de filas, los errores y los lotes confirmados que se superponen.
type Detalle struct {
	Lote
	Muestra      []map[string]any `json:"muestra"`
	Errores      []ErrorFila      `json:"errores"`
	Superpuestos []Lote           `json:"superpuestos"`
}

const filasMuestra = 20

// Obtener devuelve el detalle del lote.
func (s Store) Obtener(ctx context.Context, id string) (Detalle, error) {
	if !idValido.MatchString(id) {
		return Detalle{}, ErrNoEncontrado
	}
	l, err := escanearLote(s.Pool.QueryRow(ctx, `SELECT `+columnasLote+`
		FROM lotes l JOIN bancos b ON b.id = l.banco_id JOIN usuarios u ON u.id = l.cargado_por WHERE l.id = $1::uuid`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Detalle{}, ErrNoEncontrado
	}
	if err != nil {
		return Detalle{}, fmt.Errorf("obtener lote: %w", err)
	}
	d := Detalle{Lote: l, Muestra: []map[string]any{}, Errores: []ErrorFila{}, Superpuestos: []Lote{}}

	consulta := `SELECT fila, to_char(fecha, 'YYYY-MM-DD') AS fecha, to_char(hora, 'HH24:MI:SS') AS hora, autorizacion_banco,
		valor::text AS valor, telefono, producto FROM rcc_filas WHERE lote_id = $1::uuid ORDER BY fila LIMIT $2`
	if l.Fuente == "extracto" {
		consulta = `SELECT fila, to_char(fecha_valor, 'YYYY-MM-DD') AS fecha_valor, num_documento, info_adicional, asignacion,
			importe::text AS importe FROM extracto_filas WHERE lote_id = $1::uuid ORDER BY fila LIMIT $2`
	}
	if l.Fuente == "mayor" {
		consulta = `SELECT fila, num_documento, to_char(fecha, 'YYYY-MM-DD') AS fecha, asignacion, texto, importe::text AS importe
			FROM mayor_filas WHERE lote_id = $1::uuid ORDER BY fila LIMIT $2`
	}
	rows, err := s.Pool.Query(ctx, consulta, id, filasMuestra)
	if err != nil {
		return Detalle{}, fmt.Errorf("muestra del lote: %w", err)
	}
	if d.Muestra, err = pgx.CollectRows(rows, pgx.RowToMap); err != nil {
		return Detalle{}, fmt.Errorf("leer muestra: %w", err)
	}

	rows, err = s.Pool.Query(ctx, `SELECT fila, columna, mensaje FROM lote_errores WHERE lote_id = $1::uuid ORDER BY fila, columna`, id)
	if err != nil {
		return Detalle{}, fmt.Errorf("errores del lote: %w", err)
	}
	if d.Errores, err = pgx.CollectRows(rows, pgx.RowToStructByPos[ErrorFila]); err != nil {
		return Detalle{}, fmt.Errorf("leer errores: %w", err)
	}

	if l.FechaDesde != nil && l.FechaHasta != nil {
		rows, err = s.Pool.Query(ctx, `SELECT `+columnasLote+`
			FROM lotes l JOIN bancos b ON b.id = l.banco_id JOIN usuarios u ON u.id = l.cargado_por
			WHERE l.banco_id = $1::uuid AND l.fuente = $2 AND l.estado = 'confirmado' AND l.id <> $3::uuid
			  AND daterange(l.fecha_desde, l.fecha_hasta, '[]') && daterange($4::date, $5::date, '[]')
			ORDER BY l.fecha_desde`, l.BancoID, l.Fuente, id, *l.FechaDesde, *l.FechaHasta)
		if err != nil {
			return Detalle{}, fmt.Errorf("lotes superpuestos: %w", err)
		}
		if d.Superpuestos, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Lote, error) { return escanearLote(r) }); err != nil {
			return Detalle{}, fmt.Errorf("leer superpuestos: %w", err)
		}
	}
	return d, nil
}

// Confirmar deja el lote listo para conciliar. Solo un borrador sin errores se confirma.
func (s Store) Confirmar(ctx context.Context, id, usuarioID, ip string) error {
	return s.resolver(ctx, id, usuarioID, ip, "confirmado", "lote.confirmar",
		`estado = 'borrador' AND filas_error = 0`)
}

// Descartar anula un borrador y borra sus filas y el archivo original (minimización de datos).
func (s Store) Descartar(ctx context.Context, id, usuarioID, ip string) error {
	if err := s.resolver(ctx, id, usuarioID, ip, "descartado", "lote.descartar", `estado = 'borrador'`); err != nil {
		return err
	}
	if err := os.Remove(s.ruta(id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("borrar archivo original: %w", err)
	}
	return nil
}

func (s Store) resolver(ctx context.Context, id, usuarioID, ip, nuevo, accion, condicion string) error {
	if !idValido.MatchString(id) {
		return ErrNoEncontrado
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sin efecto tras un commit exitoso
	var antes string
	err = tx.QueryRow(ctx, `SELECT estado FROM lotes WHERE id = $1::uuid FOR UPDATE`, id).Scan(&antes)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoEncontrado
	}
	if err != nil {
		return fmt.Errorf("bloquear lote: %w", err)
	}
	tag, err := tx.Exec(ctx, `UPDATE lotes SET estado = $2, resuelto_por = $3::uuid, resuelto_en = now()
		WHERE id = $1::uuid AND `+condicion, id, nuevo, usuarioID)
	if err != nil {
		return fmt.Errorf("actualizar lote: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrEstado
	}
	if nuevo == "descartado" {
		for _, t := range []string{"rcc_filas", "extracto_filas", "mayor_filas", "lote_errores"} {
			if _, err := tx.Exec(ctx, `DELETE FROM `+t+` WHERE lote_id = $1::uuid`, id); err != nil {
				return fmt.Errorf("borrar filas: %w", err)
			}
		}
	}
	if err := audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: accion, Entidad: "lote", EntidadID: id, IP: ip,
		Antes: map[string]string{"estado": antes}, Despues: map[string]string{"estado": nuevo}}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func repetido(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}
