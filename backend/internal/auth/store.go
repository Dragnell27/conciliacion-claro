package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// DuracionAbsoluta es el máximo de vida de una sesión, aunque se use sin pausa.
	DuracionAbsoluta = 12 * time.Hour
	// InactividadMaxima cierra la sesión si no hay actividad durante este tiempo.
	InactividadMaxima = 30 * time.Minute

	maxIntentos = 5
	bloqueo     = 15 * time.Minute
)

// Usuario es lo que el resto del sistema necesita saber de quien está conectado.
type Usuario struct {
	ID      string `json:"id"`
	Usuario string `json:"usuario"`
	Nombre  string `json:"nombre"`
	Rol     Rol    `json:"rol"`
}

// Cuenta incluye lo necesario para validar un inicio de sesión.
type Cuenta struct {
	Usuario
	HashClave      string
	Activo         bool
	BloqueadoHasta *time.Time
}

// Store es el acceso a usuarios y sesiones. Lo implementa Postgres; en pruebas, un doble en memoria.
type Store interface {
	BuscarCuenta(ctx context.Context, usuario string) (*Cuenta, error)
	RegistrarFallo(ctx context.Context, id string) error
	LimpiarFallos(ctx context.Context, id string) error
	CrearSesion(ctx context.Context, usuarioID, ip, userAgent string) (token string, err error)
	UsuarioDeSesion(ctx context.Context, token string) (*Usuario, error)
	CerrarSesion(ctx context.Context, token string) error
}

// ErrSinSesion indica que el token no existe, expiró o el usuario está inactivo.
var ErrSinSesion = errors.New("sin sesión válida")

// PGStore implementa Store sobre Postgres.
type PGStore struct{ Pool *pgxpool.Pool }

func huella(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// BuscarCuenta devuelve nil, nil si el usuario no existe.
func (s PGStore) BuscarCuenta(ctx context.Context, usuario string) (*Cuenta, error) {
	var c Cuenta
	err := s.Pool.QueryRow(ctx,
		`SELECT id::text, usuario::text, nombre, rol, hash_clave, activo, bloqueado_hasta
		 FROM usuarios WHERE usuario = $1`, usuario).
		Scan(&c.ID, &c.Usuario.Usuario, &c.Nombre, &c.Rol, &c.HashClave, &c.Activo, &c.BloqueadoHasta)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("buscar cuenta: %w", err)
	}
	return &c, nil
}

// RegistrarFallo suma un intento fallido y bloquea la cuenta al llegar al máximo.
func (s PGStore) RegistrarFallo(ctx context.Context, id string) error {
	_, err := s.Pool.Exec(ctx,
		`UPDATE usuarios SET
		   intentos_fallidos = CASE WHEN intentos_fallidos + 1 >= $2 THEN 0 ELSE intentos_fallidos + 1 END,
		   bloqueado_hasta   = CASE WHEN intentos_fallidos + 1 >= $2 THEN now() + $3::interval ELSE bloqueado_hasta END,
		   actualizado_en    = now()
		 WHERE id = $1::uuid`, id, maxIntentos, fmt.Sprintf("%d seconds", int(bloqueo.Seconds())))
	return err
}

// LimpiarFallos reinicia el contador tras un inicio de sesión correcto.
func (s PGStore) LimpiarFallos(ctx context.Context, id string) error {
	_, err := s.Pool.Exec(ctx,
		`UPDATE usuarios SET intentos_fallidos = 0, bloqueado_hasta = NULL, actualizado_en = now() WHERE id = $1::uuid`, id)
	return err
}

// CrearSesion genera un token aleatorio, guarda solo su huella y devuelve el token.
func (s PGStore) CrearSesion(ctx context.Context, usuarioID, ip, userAgent string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generar token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	if len(userAgent) > 300 {
		userAgent = userAgent[:300]
	}
	_, err := s.Pool.Exec(ctx,
		`INSERT INTO sesiones (usuario_id, token_hash, expira_en, ip, user_agent)
		 VALUES ($1::uuid, $2, now() + $3::interval, NULLIF($4, ''), NULLIF($5, ''))`,
		usuarioID, huella(token), fmt.Sprintf("%d seconds", int(DuracionAbsoluta.Seconds())), ip, userAgent)
	if err != nil {
		return "", fmt.Errorf("crear sesión: %w", err)
	}
	return token, nil
}

// UsuarioDeSesion valida el token, renueva el último uso y devuelve el usuario.
func (s PGStore) UsuarioDeSesion(ctx context.Context, token string) (*Usuario, error) {
	var u Usuario
	err := s.Pool.QueryRow(ctx,
		`UPDATE sesiones s SET ultimo_uso = now()
		 FROM usuarios u
		 WHERE s.token_hash = $1 AND u.id = s.usuario_id AND u.activo
		   AND s.expira_en > now() AND s.ultimo_uso > now() - $2::interval
		 RETURNING u.id::text, u.usuario::text, u.nombre, u.rol`,
		huella(token), fmt.Sprintf("%d seconds", int(InactividadMaxima.Seconds()))).
		Scan(&u.ID, &u.Usuario, &u.Nombre, &u.Rol)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSinSesion
	}
	if err != nil {
		return nil, fmt.Errorf("validar sesión: %w", err)
	}
	return &u, nil
}

// CerrarSesion borra la sesión. No falla si ya no existe.
func (s PGStore) CerrarSesion(ctx context.Context, token string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM sesiones WHERE token_hash = $1`, huella(token))
	return err
}
