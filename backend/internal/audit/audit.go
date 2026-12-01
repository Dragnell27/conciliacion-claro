// Package audit escribe eventos en la tabla de auditoría, que solo admite agregar.
package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Ejecutor lo cumplen el pool y una transacción, para auditar dentro de la misma transacción del cambio.
type Ejecutor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

var _ Ejecutor = pgx.Tx(nil)

// Evento describe qué pasó, sobre qué y con qué valores antes y después.
type Evento struct {
	UsuarioID *string
	Accion    string
	Entidad   string
	EntidadID string
	Antes     any
	Despues   any
	IP        string
}

// Registrar guarda el evento. Si falla, el llamador debe tratar la operación como fallida.
func Registrar(ctx context.Context, db Ejecutor, e Evento) error {
	antes, err := aJSON(e.Antes)
	if err != nil {
		return err
	}
	despues, err := aJSON(e.Despues)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx,
		`INSERT INTO auditoria (usuario_id, accion, entidad, entidad_id, antes, despues, ip)
		 VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, NULLIF($7, ''))`,
		e.UsuarioID, e.Accion, e.Entidad, e.EntidadID, antes, despues, e.IP)
	if err != nil {
		return fmt.Errorf("registrar auditoría: %w", err)
	}
	return nil
}

func aJSON(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("serializar auditoría: %w", err)
	}
	return b, nil
}
