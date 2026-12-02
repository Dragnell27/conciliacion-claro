package cierre

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"conciliacion-claro/backend/internal/audit"
	"conciliacion-claro/backend/internal/auth"
)

var idValido = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Store guarda documentos y aprobaciones.
type Store struct{ Pool *pgxpool.Pool }

func inicioMes(m time.Time) time.Time { return time.Date(m.Year(), m.Month(), 1, 0, 0, 0, 0, time.UTC) }

// Aprobacion registrada sobre un documento.
type Aprobacion struct {
	Rol        string    `json:"rol"`
	Usuario    string    `json:"usuario"`
	AprobadoEn time.Time `json:"aprobado_en"`
}

// Documento de una etapa, sin el archivo.
type Documento struct {
	ID              string          `json:"id"`
	Etapa           Etapa           `json:"etapa"`
	Producto        *string         `json:"producto"`
	Contenido       json.RawMessage `json:"contenido"`
	Formato         *string         `json:"formato"`
	SHA256          string          `json:"sha256"`
	Estado          string          `json:"estado"`
	PreparadoPor    string          `json:"preparado_por"`
	PreparadoPorID  string          `json:"preparado_por_id"`
	PreparadoEn     time.Time       `json:"preparado_en"`
	MotivoAnulacion *string         `json:"motivo_anulacion"`
	AnuladoPor      *string         `json:"anulado_por"`
	AnuladoEn       *time.Time      `json:"anulado_en"`
	Aprobaciones    []Aprobacion    `json:"aprobaciones"`
	Faltan          []auth.Rol      `json:"faltan"`
}

// huellaSQL calcula la huella en Postgres sobre la forma canónica del jsonb más el archivo:
// la misma expresión sirve para guardar y para verificar, sin depender del orden de claves de Go.
const huellaSQL = `sha256(convert_to(%s::text, 'UTF8') || coalesce(%s, ''::bytea))`

// guardar crea un documento en revisión dentro de la transacción. La huella cubre el contenido
// y, si hay archivo, también el archivo.
func guardar(ctx context.Context, tx pgx.Tx, bancoID string, mes time.Time, etapa Etapa, producto *string, conciliacionID *string,
	contenido any, archivo []byte, formato *string, usuarioID, ip string) (string, error) {
	cont, err := json.Marshal(contenido)
	if err != nil {
		return "", fmt.Errorf("serializar contenido: %w", err)
	}
	var id string
	var huella []byte
	err = tx.QueryRow(ctx, `INSERT INTO documentos (banco_id, mes, etapa, producto, conciliacion_id, contenido, archivo, formato, sha256, preparado_por)
		VALUES ($1::uuid, $2, $3, $4, $5::uuid, $6::jsonb, $7::bytea, $8, `+fmt.Sprintf(huellaSQL, "$6::jsonb", "$7::bytea")+`, $9::uuid)
		RETURNING id::text, sha256`,
		bancoID, inicioMes(mes), string(etapa), producto, conciliacionID, cont, archivo, formato, usuarioID).Scan(&id, &huella)
	if err != nil {
		if esUnico(err) {
			return "", ErrRequisito{Msg: "Ya hay un documento vigente de esta etapa. Anúlalo antes de prepararlo otra vez."}
		}
		return "", fmt.Errorf("guardar documento: %w", err)
	}
	if err := audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: "cierre.preparar", Entidad: "documento", EntidadID: id, IP: ip,
		Despues: map[string]any{"etapa": etapa, "producto": producto, "mes": inicioMes(mes).Format("2006-01"), "sha256": fmt.Sprintf("%x", huella)}}); err != nil {
		return "", err
	}
	return id, nil
}

// vigente devuelve el estado del documento vigente de la etapa, o "" si no hay.
func vigente(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, bancoID string, mes time.Time, etapa Etapa, producto *string) (string, string, error) {
	var id, estado string
	err := q.QueryRow(ctx, `SELECT id::text, estado FROM documentos WHERE banco_id = $1::uuid AND mes = $2 AND etapa = $3
		AND coalesce(producto, '') = coalesce($4, '') AND estado <> 'anulado'`, bancoID, inicioMes(mes), string(etapa), producto).Scan(&id, &estado)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", nil
	}
	return id, estado, err
}

// exigirPrevias comprueba que las etapas anteriores estén aprobadas.
func exigirPrevias(ctx context.Context, tx pgx.Tx, bancoID string, mes time.Time, etapa Etapa) error {
	for _, p := range Previas[etapa] {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM documentos WHERE banco_id = $1::uuid AND mes = $2 AND etapa = $3 AND estado = 'aprobado'`,
			bancoID, inicioMes(mes), string(p)).Scan(&n); err != nil {
			return fmt.Errorf("revisar etapas previas: %w", err)
		}
		if n == 0 {
			return ErrRequisito{Msg: fmt.Sprintf("Primero hay que aprobar la etapa \"%s\".", NombreEtapa(p))}
		}
	}
	return nil
}

// NombreEtapa para mensajes.
func NombreEtapa(e Etapa) string {
	switch e {
	case EtapaConciliacion:
		return "Conciliación del mes"
	case EtapaIOU:
		return "Compensación contable (IOU)"
	case EtapaLiquidacion:
		return "Liquidación al banco"
	case EtapaFI:
		return "Formulario FI"
	}
	return string(e)
}

// Aprobar registra la aprobación del rol del usuario. Nadie aprueba lo que preparó, cada rol
// aprueba una vez y la huella del contenido se verifica antes de aprobar.
func (s Store) Aprobar(ctx context.Context, docID string, u auth.Usuario, ip string) error {
	if !idValido.MatchString(docID) {
		return ErrNoEncontrado
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sin efecto tras un commit exitoso
	var etapa Etapa
	var estado, preparadoPor string
	var huella []byte
	var integro bool
	err = tx.QueryRow(ctx, `SELECT etapa, estado, preparado_por::text, sha256, sha256 = `+fmt.Sprintf(huellaSQL, "contenido", "archivo")+`
		FROM documentos WHERE id = $1::uuid FOR UPDATE`, docID).Scan(&etapa, &estado, &preparadoPor, &huella, &integro)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoEncontrado
	}
	if err != nil {
		return fmt.Errorf("leer documento: %w", err)
	}
	switch {
	case estado != "en_revision":
		return ErrEstado
	case !requiere(etapa, u.Rol):
		return ErrRolNoAprueba
	case preparadoPor == u.ID:
		return ErrPropio
	}
	if !integro {
		return ErrAlterado
	}
	tag, err := tx.Exec(ctx, `INSERT INTO aprobaciones (documento_id, rol, usuario_id, sha256) VALUES ($1::uuid, $2, $3::uuid, $4)
		ON CONFLICT DO NOTHING`, docID, string(u.Rol), u.ID, huella)
	if err != nil {
		return fmt.Errorf("aprobar: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrYaAprobado
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM aprobaciones WHERE documento_id = $1::uuid`, docID).Scan(&n); err != nil {
		return err
	}
	completo := n >= len(Requeridos[etapa])
	if completo {
		if _, err := tx.Exec(ctx, `UPDATE documentos SET estado = 'aprobado' WHERE id = $1::uuid`, docID); err != nil {
			return err
		}
	}
	if err := audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &u.ID, Accion: "cierre.aprobar", Entidad: "documento", EntidadID: docID, IP: ip,
		Despues: map[string]any{"rol": u.Rol, "etapa_aprobada": completo, "sha256": fmt.Sprintf("%x", huella)}}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func esUnico(err error) bool {
	type pgErr interface{ SQLState() string }
	var pe pgErr
	return errors.As(err, &pe) && pe.SQLState() == "23505"
}
