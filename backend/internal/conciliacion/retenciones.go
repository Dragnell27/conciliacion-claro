package conciliacion

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"conciliacion-claro/backend/internal/audit"
)

// ErrNumeroRepetido: ya existe una retención con ese número para el banco.
var ErrNumeroRepetido = errors.New("número de retención repetido")

// RetencionGuardada es un comprobante registrado.
type RetencionGuardada struct {
	ID            string    `json:"id"`
	Numero        string    `json:"numero"`
	Fecha         string    `json:"fecha"`
	Producto      *string   `json:"producto"`
	Base          *int64    `json:"base"`
	Valor         int64     `json:"valor"`
	RegistradoPor string    `json:"registrado_por"`
	RegistradoEn  time.Time `json:"registrado_en"`
}

// NuevaRetencion es lo que se registra a mano o por archivo. Importes en centavos.
type NuevaRetencion struct {
	Numero   string
	Fecha    time.Time
	Producto string // vacío: se asocia por valor al conciliar
	Base     *int64
	Valor    int64
}

// Validar devuelve problemas por campo.
func (n *NuevaRetencion) Validar() map[string]string {
	p := map[string]string{}
	n.Numero = strings.TrimSpace(n.Numero)
	if n.Numero == "" || len(n.Numero) > 60 {
		p["numero"] = "Escribe el número del comprobante."
	}
	if n.Fecha.IsZero() {
		p["fecha"] = "Escribe la fecha del crédito al que corresponde."
	}
	if n.Producto != "" && indiceProducto(n.Producto) < 0 {
		p["producto"] = "Elige Tiempo aire, Paquetes o déjalo vacío."
	}
	if n.Valor <= 0 {
		p["valor"] = "El valor debe ser mayor que cero."
	}
	if n.Base != nil && *n.Base <= 0 {
		p["base"] = "La base debe ser mayor que cero."
	}
	return p
}

// Retenciones lista las del banco en el mes.
func (s Store) Retenciones(ctx context.Context, bancoID string, mes time.Time) ([]RetencionGuardada, error) {
	if !idValido.MatchString(bancoID) {
		return []RetencionGuardada{}, nil
	}
	inicio := time.Date(mes.Year(), mes.Month(), 1, 0, 0, 0, 0, time.UTC)
	rows, err := s.Pool.Query(ctx, `SELECT r.id::text, r.numero, to_char(r.fecha, 'YYYY-MM-DD'), r.producto, (r.base*100)::bigint,
		(r.valor*100)::bigint, u.nombre, r.registrado_en
		FROM retenciones r JOIN usuarios u ON u.id = r.registrado_por
		WHERE r.banco_id = $1::uuid AND r.fecha >= $2 AND r.fecha < $2::date + interval '1 month'
		ORDER BY r.fecha, r.numero`, bancoID, inicio)
	if err != nil {
		return nil, fmt.Errorf("listar retenciones: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[RetencionGuardada])
}

// RegistrarRetenciones guarda una o varias retenciones en una sola transacción: si una falla, no se guarda ninguna.
func (s Store) RegistrarRetenciones(ctx context.Context, bancoID string, rs []NuevaRetencion, usuarioID, ip, origen string) error {
	if !idValido.MatchString(bancoID) {
		return ErrNoEncontrado
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sin efecto tras un commit exitoso
	var numeros []string
	for _, r := range rs {
		var producto, base any
		if r.Producto != "" {
			producto = r.Producto
		}
		if r.Base != nil {
			base = dec(*r.Base)
		}
		_, err := tx.Exec(ctx, `INSERT INTO retenciones (banco_id, numero, fecha, producto, base, valor, registrado_por)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7::uuid)`, bancoID, r.Numero, r.Fecha, producto, base, dec(r.Valor), usuarioID)
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			return fmt.Errorf("%w: %s", ErrNumeroRepetido, r.Numero)
		}
		if errors.As(err, &pe) && pe.Code == "23503" {
			return ErrNoEncontrado
		}
		if err != nil {
			return fmt.Errorf("registrar retención: %w", err)
		}
		numeros = append(numeros, r.Numero)
	}
	if err := audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: "retencion.registrar", Entidad: "banco", EntidadID: bancoID, IP: ip,
		Despues: map[string]any{"origen": origen, "numeros": numeros}}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// EliminarRetencion borra una retención mal registrada y deja constancia de lo que tenía.
func (s Store) EliminarRetencion(ctx context.Context, id, usuarioID, ip string) error {
	if !idValido.MatchString(id) {
		return ErrNoEncontrado
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sin efecto tras un commit exitoso
	var antes map[string]any
	err = tx.QueryRow(ctx, `DELETE FROM retenciones WHERE id = $1::uuid
		RETURNING jsonb_build_object('numero', numero, 'fecha', fecha, 'producto', producto, 'valor', valor, 'banco_id', banco_id)`, id).Scan(&antes)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoEncontrado
	}
	if err != nil {
		return fmt.Errorf("eliminar retención: %w", err)
	}
	if err := audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: "retencion.eliminar", Entidad: "retencion", EntidadID: id, IP: ip, Antes: antes}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Feriado del calendario.
type Feriado struct {
	Fecha  string `json:"fecha"`
	Nombre string `json:"nombre"`
}

// Feriados lista los del año.
func (s Store) Feriados(ctx context.Context, anio int) ([]Feriado, error) {
	rows, err := s.Pool.Query(ctx, `SELECT to_char(fecha, 'YYYY-MM-DD'), nombre FROM feriados
		WHERE extract(year FROM fecha) = $1 ORDER BY fecha`, anio)
	if err != nil {
		return nil, fmt.Errorf("listar feriados: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Feriado])
}

// GuardarFeriado agrega o renombra un feriado.
func (s Store) GuardarFeriado(ctx context.Context, fecha time.Time, nombre, usuarioID, ip string) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sin efecto tras un commit exitoso
	if _, err := tx.Exec(ctx, `INSERT INTO feriados (fecha, nombre) VALUES ($1, $2)
		ON CONFLICT (fecha) DO UPDATE SET nombre = EXCLUDED.nombre`, fecha, nombre); err != nil {
		return fmt.Errorf("guardar feriado: %w", err)
	}
	if err := audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: "feriado.guardar", Entidad: "feriado", EntidadID: fecha.Format("2006-01-02"), IP: ip,
		Despues: map[string]string{"nombre": nombre}}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// EliminarFeriado quita un feriado.
func (s Store) EliminarFeriado(ctx context.Context, fecha time.Time, usuarioID, ip string) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sin efecto tras un commit exitoso
	var nombre string
	err = tx.QueryRow(ctx, `DELETE FROM feriados WHERE fecha = $1 RETURNING nombre`, fecha).Scan(&nombre)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoEncontrado
	}
	if err != nil {
		return fmt.Errorf("eliminar feriado: %w", err)
	}
	if err := audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: "feriado.eliminar", Entidad: "feriado", EntidadID: fecha.Format("2006-01-02"), IP: ip,
		Antes: map[string]string{"nombre": nombre}}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
