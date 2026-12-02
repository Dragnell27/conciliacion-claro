package conciliacion

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"conciliacion-claro/backend/internal/audit"
)

// Excepcion es una diferencia que requiere revisión humana.
type Excepcion struct {
	ID          string     `json:"id"`
	BancoID     string     `json:"banco_id"`
	Banco       string     `json:"banco"`
	FechaPago   string     `json:"fecha_pago"`
	Producto    string     `json:"producto"`
	Motivo      string     `json:"motivo"`
	Diferencia  int64      `json:"diferencia"`
	Estado      string     `json:"estado"`
	Responsable *string    `json:"responsable"`
	CreadaEn    time.Time  `json:"creada_en"`
	ResueltaPor *string    `json:"resuelta_por"`
	ResueltaEn  *time.Time `json:"resuelta_en"`
}

// Comentario del historial. Autor nulo: lo escribió el sistema.
type Comentario struct {
	Autor    *string   `json:"autor"`
	Texto    string    `json:"texto"`
	CreadoEn time.Time `json:"creado_en"`
}

// DetalleExcepcion incluye el desglose del día en la última conciliación y el historial.
type DetalleExcepcion struct {
	Excepcion
	Dia         *DiaGuardado `json:"dia"`
	Comentarios []Comentario `json:"comentarios"`
}

const columnasExc = `e.id::text, e.banco_id::text, b.nombre, to_char(e.fecha_pago, 'YYYY-MM-DD'), e.producto, e.motivo,
	(e.diferencia*100)::bigint, e.estado, r.nombre, e.creada_en, rp.nombre, e.resuelta_en`

const desdeExc = ` FROM excepciones e JOIN bancos b ON b.id = e.banco_id
	LEFT JOIN usuarios r ON r.id = e.responsable LEFT JOIN usuarios rp ON rp.id = e.resuelta_por`

func escanearExc(r pgx.Row) (Excepcion, error) {
	var x Excepcion
	err := r.Scan(&x.ID, &x.BancoID, &x.Banco, &x.FechaPago, &x.Producto, &x.Motivo, &x.Diferencia, &x.Estado,
		&x.Responsable, &x.CreadaEn, &x.ResueltaPor, &x.ResueltaEn)
	return x, err
}

// Excepciones lista las del banco. estado: abierta, resuelta o vacío para todas.
func (s Store) Excepciones(ctx context.Context, bancoID, estado string) ([]Excepcion, error) {
	if !idValido.MatchString(bancoID) {
		return []Excepcion{}, nil
	}
	rows, err := s.Pool.Query(ctx, `SELECT `+columnasExc+desdeExc+`
		WHERE e.banco_id = $1::uuid AND ($2 = '' OR e.estado = $2) ORDER BY e.estado, e.fecha_pago, e.producto DESC LIMIT 500`, bancoID, estado)
	if err != nil {
		return nil, fmt.Errorf("listar excepciones: %w", err)
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Excepcion, error) { return escanearExc(r) })
}

// Excepcion devuelve una excepción con su desglose e historial.
func (s Store) Excepcion(ctx context.Context, id string) (DetalleExcepcion, error) {
	if !idValido.MatchString(id) {
		return DetalleExcepcion{}, ErrNoEncontrado
	}
	x, err := escanearExc(s.Pool.QueryRow(ctx, `SELECT `+columnasExc+desdeExc+` WHERE e.id = $1::uuid`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return DetalleExcepcion{}, ErrNoEncontrado
	}
	if err != nil {
		return DetalleExcepcion{}, fmt.Errorf("leer excepción: %w", err)
	}
	d := DetalleExcepcion{Excepcion: x, Comentarios: []Comentario{}}

	rows, err := s.Pool.Query(ctx, `SELECT `+columnasDia+` FROM conciliacion_dias d
		JOIN conciliaciones c ON c.id = d.conciliacion_id
		WHERE c.banco_id = $1::uuid AND d.fecha_pago = $2::date AND d.producto = $3
		ORDER BY c.ejecutada_en DESC LIMIT 1`, x.BancoID, x.FechaPago, x.Producto)
	if err != nil {
		return d, fmt.Errorf("leer día: %w", err)
	}
	dias, err := pgx.CollectRows(rows, escanearDia)
	if err != nil {
		return d, fmt.Errorf("leer día: %w", err)
	}
	if len(dias) == 1 {
		d.Dia = &dias[0]
	}

	rows, err = s.Pool.Query(ctx, `SELECT u.nombre, c.texto, c.creado_en FROM excepcion_comentarios c
		LEFT JOIN usuarios u ON u.id = c.usuario_id WHERE c.excepcion_id = $1::uuid ORDER BY c.creado_en, c.id`, id)
	if err != nil {
		return d, fmt.Errorf("leer comentarios: %w", err)
	}
	d.Comentarios, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Comentario])
	if err != nil {
		return d, fmt.Errorf("leer comentarios: %w", err)
	}
	return d, nil
}

// Comentar agrega un comentario de la persona al historial.
func (s Store) Comentar(ctx context.Context, id, usuarioID, texto, ip string) error {
	return s.enExcepcion(ctx, id, func(tx pgx.Tx, estado string) error {
		if _, err := tx.Exec(ctx, `INSERT INTO excepcion_comentarios (excepcion_id, usuario_id, texto) VALUES ($1::uuid, $2::uuid, $3)`, id, usuarioID, texto); err != nil {
			return fmt.Errorf("comentar: %w", err)
		}
		return audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: "excepcion.comentar", Entidad: "excepcion", EntidadID: id, IP: ip,
			Despues: map[string]string{"texto": texto}})
	})
}

// Tomar asigna la excepción a quien la pide.
func (s Store) Tomar(ctx context.Context, id, usuarioID, ip string) error {
	return s.enExcepcion(ctx, id, func(tx pgx.Tx, estado string) error {
		if estado != "abierta" {
			return ErrEstado
		}
		if _, err := tx.Exec(ctx, `UPDATE excepciones SET responsable = $2::uuid WHERE id = $1::uuid`, id, usuarioID); err != nil {
			return fmt.Errorf("asignar: %w", err)
		}
		return audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: "excepcion.tomar", Entidad: "excepcion", EntidadID: id, IP: ip})
	})
}

// Resolver cierra la excepción. El comentario es obligatorio: queda constancia de qué se hizo.
// Si la diferencia cambia en una conciliación posterior, se reabre sola.
func (s Store) Resolver(ctx context.Context, id, usuarioID, comentario, ip string) error {
	return s.enExcepcion(ctx, id, func(tx pgx.Tx, estado string) error {
		if estado != "abierta" {
			return ErrEstado
		}
		if _, err := tx.Exec(ctx, `UPDATE excepciones SET estado = 'resuelta', resuelta_por = $2::uuid, resuelta_en = now() WHERE id = $1::uuid`, id, usuarioID); err != nil {
			return fmt.Errorf("resolver: %w", err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO excepcion_comentarios (excepcion_id, usuario_id, texto) VALUES ($1::uuid, $2::uuid, $3)`,
			id, usuarioID, "Resuelta: "+comentario); err != nil {
			return fmt.Errorf("comentar: %w", err)
		}
		return audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: "excepcion.resolver", Entidad: "excepcion", EntidadID: id, IP: ip,
			Antes: map[string]string{"estado": estado}, Despues: map[string]string{"estado": "resuelta", "comentario": comentario}})
	})
}

func (s Store) enExcepcion(ctx context.Context, id string, f func(tx pgx.Tx, estado string) error) error {
	if !idValido.MatchString(id) {
		return ErrNoEncontrado
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sin efecto tras un commit exitoso
	var estado string
	err = tx.QueryRow(ctx, `SELECT estado FROM excepciones WHERE id = $1::uuid FOR UPDATE`, id).Scan(&estado)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoEncontrado
	}
	if err != nil {
		return fmt.Errorf("leer excepción: %w", err)
	}
	if err := f(tx, estado); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
