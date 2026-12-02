package cierre

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"conciliacion-claro/backend/internal/audit"
	"conciliacion-claro/backend/internal/auth"
)

// EtapaEstado reúne los documentos de una etapa (el vigente primero y luego los anulados).
type EtapaEstado struct {
	Etapa      Etapa       `json:"etapa"`
	Nombre     string      `json:"nombre"`
	Requeridos []auth.Rol  `json:"requeridos"`
	Previas    []Etapa     `json:"previas"`
	Documentos []Documento `json:"documentos"`
}

// Resumen del cierre de un mes.
type Resumen struct {
	Etapas     []EtapaEstado `json:"etapas"`
	Factura    *Factura      `json:"factura"`
	Validacion Validacion    `json:"validacion"`
}

// Estado devuelve cómo va el cierre del mes.
func (s Store) Estado(ctx context.Context, bancoID string, mes time.Time) (Resumen, error) {
	if !idValido.MatchString(bancoID) {
		return Resumen{}, ErrNoEncontrado
	}
	rows, err := s.Pool.Query(ctx, `SELECT d.id::text, d.etapa, d.producto, d.contenido, d.formato, encode(d.sha256, 'hex'), d.estado,
		u.nombre, u.id::text, d.preparado_en, d.motivo_anulacion, an.nombre, d.anulado_en
		FROM documentos d JOIN usuarios u ON u.id = d.preparado_por LEFT JOIN usuarios an ON an.id = d.anulado_por
		WHERE d.banco_id = $1::uuid AND d.mes = $2
		ORDER BY d.estado = 'anulado', d.preparado_en DESC`, bancoID, inicioMes(mes))
	if err != nil {
		return Resumen{}, fmt.Errorf("leer documentos: %w", err)
	}
	docs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Documento, error) {
		var d Documento
		return d, r.Scan(&d.ID, &d.Etapa, &d.Producto, &d.Contenido, &d.Formato, &d.SHA256, &d.Estado, &d.PreparadoPor, &d.PreparadoPorID,
			&d.PreparadoEn, &d.MotivoAnulacion, &d.AnuladoPor, &d.AnuladoEn)
	})
	if err != nil {
		return Resumen{}, fmt.Errorf("leer documentos: %w", err)
	}
	porEtapa := map[Etapa][]Documento{}
	for _, d := range docs {
		rows, err := s.Pool.Query(ctx, `SELECT a.rol, u.nombre, a.aprobado_en FROM aprobaciones a JOIN usuarios u ON u.id = a.usuario_id
			WHERE a.documento_id = $1::uuid ORDER BY a.aprobado_en`, d.ID)
		if err != nil {
			return Resumen{}, err
		}
		if d.Aprobaciones, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Aprobacion]); err != nil {
			return Resumen{}, err
		}
		d.Faltan = []auth.Rol{}
		for _, r := range Requeridos[d.Etapa] {
			hecho := false
			for _, a := range d.Aprobaciones {
				hecho = hecho || a.Rol == string(r)
			}
			if !hecho && d.Estado == "en_revision" {
				d.Faltan = append(d.Faltan, r)
			}
		}
		porEtapa[d.Etapa] = append(porEtapa[d.Etapa], d)
	}
	res := Resumen{}
	for _, e := range Etapas {
		ds := porEtapa[e]
		if ds == nil {
			ds = []Documento{}
		}
		res.Etapas = append(res.Etapas, EtapaEstado{Etapa: e, Nombre: NombreEtapa(e), Requeridos: Requeridos[e], Previas: Previas[e], Documentos: ds})
	}
	res.Factura, res.Validacion, err = facturaYValidacion(ctx, s.Pool, bancoID, mes)
	return res, err
}

// dependientes devuelve las etapas que dependen, directa o indirectamente, de e.
func dependientes(e Etapa) []Etapa {
	var out []Etapa
	for _, x := range Etapas {
		for _, p := range Previas[x] {
			if p == e {
				out = append(out, x)
				out = append(out, dependientes(x)...)
			}
		}
	}
	return out
}

// Anular deja sin efecto un documento (en revisión o aprobado) y, en cascada, los de las etapas
// que dependen de él. El motivo es obligatorio y queda en la auditoría.
func (s Store) Anular(ctx context.Context, docID, motivo string, u auth.Usuario, ip string) error {
	if !idValido.MatchString(docID) {
		return ErrNoEncontrado
	}
	_, err := s.enTx(ctx, func(tx pgx.Tx) (string, error) {
		var bancoID string
		var mes time.Time
		var etapa Etapa
		var estado string
		err := tx.QueryRow(ctx, `SELECT banco_id::text, mes, etapa, estado FROM documentos WHERE id = $1::uuid FOR UPDATE`, docID).
			Scan(&bancoID, &mes, &etapa, &estado)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNoEncontrado
		}
		if err != nil {
			return "", err
		}
		if estado == "anulado" {
			return "", ErrEstado
		}
		if _, err := tx.Exec(ctx, `UPDATE documentos SET estado = 'anulado', anulado_por = $2::uuid, anulado_en = now(), motivo_anulacion = $3
			WHERE id = $1::uuid`, docID, u.ID, motivo); err != nil {
			return "", err
		}
		cascada := []string{}
		for _, dep := range dependientes(etapa) {
			rows, err := tx.Query(ctx, `UPDATE documentos SET estado = 'anulado', anulado_por = $4::uuid, anulado_en = now(), motivo_anulacion = $5
				WHERE banco_id = $1::uuid AND mes = $2 AND etapa = $3 AND estado <> 'anulado' RETURNING id::text`,
				bancoID, mes, string(dep), u.ID, fmt.Sprintf("Se anuló porque se anuló la etapa \"%s\": %s", NombreEtapa(etapa), motivo))
			if err != nil {
				return "", err
			}
			ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				return "", err
			}
			cascada = append(cascada, ids...)
		}
		return "", audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &u.ID, Accion: "cierre.anular", Entidad: "documento", EntidadID: docID, IP: ip,
			Antes: map[string]string{"estado": estado}, Despues: map[string]any{"estado": "anulado", "motivo": motivo, "anulados_en_cascada": cascada}})
	})
	return err
}

// Archivo devuelve el archivo generado de un documento.
func (s Store) Archivo(ctx context.Context, docID string) (nombre, formato string, datos []byte, err error) {
	if !idValido.MatchString(docID) {
		return "", "", nil, ErrNoEncontrado
	}
	var etapa Etapa
	var producto *string
	var banco string
	var mes time.Time
	err = s.Pool.QueryRow(ctx, `SELECT d.etapa, d.producto, b.codigo_axis, d.mes, d.formato, d.archivo FROM documentos d
		JOIN bancos b ON b.id = d.banco_id WHERE d.id = $1::uuid AND d.archivo IS NOT NULL`, docID).
		Scan(&etapa, &producto, &banco, &mes, &formato, &datos)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", nil, ErrNoEncontrado
	}
	if err != nil {
		return "", "", nil, err
	}
	nombre = fmt.Sprintf("%s_%s_%s", map[Etapa]string{EtapaIOU: "IOU", EtapaLiquidacion: "LIQUIDACION", EtapaFI: "FI"}[etapa], banco, mes.Format("200601"))
	if producto != nil {
		nombre += "_" + map[string]string{"tiempo_aire": "TIEMPO_AIRE", "paquetes": "PAQUETES"}[*producto]
	}
	return nombre + "." + formato, formato, datos, nil
}
