// Package bancos administra la parametrización de cada banco o cooperativa (RF-01).
package bancos

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"conciliacion-claro/backend/internal/audit"
)

// Banco es la configuración completa. Los punteros nulos son datos por confirmar con Claro.
type Banco struct {
	ID                string   `json:"id"`
	Nombre            string   `json:"nombre"`
	CodigoAxis        string   `json:"codigo_axis"`
	BancoPagador      *string  `json:"banco_pagador"`
	CuentaReceptora   *string  `json:"cuenta_receptora"`
	TextoExtracto     *string  `json:"texto_extracto"`
	ComisionPct       *float64 `json:"comision_pct"`
	ToleranciaUSD     float64  `json:"tolerancia_usd"`
	ReglaDosCreditos  string   `json:"regla_dos_creditos"`
	EntregaLinea      string   `json:"entrega_linea"`
	Divisor13Digitos  *float64 `json:"divisor_13_digitos"`
	Divisor14Digitos  *float64 `json:"divisor_14_digitos"`
	CorreoLiquidacion *string  `json:"correo_liquidacion"`
	CorreoRetenciones *string  `json:"correo_retenciones"`
	Activo            bool     `json:"activo"`
	IVAPct            float64  `json:"iva_pct"`
	RetRentaPct       float64  `json:"ret_renta_pct"`
	RetIVAPct         float64  `json:"ret_iva_pct"`
	CuentaContable    *string  `json:"cuenta_contable"`
	CentroCosto       *string  `json:"centro_costo"`
	NumeroAnexo       *string  `json:"numero_anexo"`
	CuentaAjuste      *string  `json:"cuenta_ajuste"`
	ToleranciaIOU     float64  `json:"tolerancia_iou"`
}

// Entrada es lo que el cliente envía para crear o actualizar. No incluye el ID ni fechas.
type Entrada struct {
	Nombre            string   `json:"nombre"`
	CodigoAxis        string   `json:"codigo_axis"`
	BancoPagador      *string  `json:"banco_pagador"`
	CuentaReceptora   *string  `json:"cuenta_receptora"`
	TextoExtracto     *string  `json:"texto_extracto"`
	ComisionPct       *float64 `json:"comision_pct"`
	ToleranciaUSD     float64  `json:"tolerancia_usd"`
	ReglaDosCreditos  string   `json:"regla_dos_creditos"`
	EntregaLinea      string   `json:"entrega_linea"`
	Divisor13Digitos  *float64 `json:"divisor_13_digitos"`
	Divisor14Digitos  *float64 `json:"divisor_14_digitos"`
	CorreoLiquidacion *string  `json:"correo_liquidacion"`
	CorreoRetenciones *string  `json:"correo_retenciones"`
	Activo            bool     `json:"activo"`
	IVAPct            *float64 `json:"iva_pct"`
	RetRentaPct       *float64 `json:"ret_renta_pct"`
	RetIVAPct         *float64 `json:"ret_iva_pct"`
	CuentaContable    *string  `json:"cuenta_contable"`
	CentroCosto       *string  `json:"centro_costo"`
	NumeroAnexo       *string  `json:"numero_anexo"`
	CuentaAjuste      *string  `json:"cuenta_ajuste"`
	ToleranciaIOU     float64  `json:"tolerancia_iou"`
}

var (
	codigoAxis = regexp.MustCompile(`^[A-Z0-9_]{2,30}$`)
	idValido   = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

	// ErrNoEncontrado se devuelve cuando el banco no existe o el ID no tiene formato válido.
	ErrNoEncontrado = errors.New("banco no encontrado")
	// ErrCodigoRepetido se devuelve cuando ya existe otro banco con ese código de Axis.
	ErrCodigoRepetido = errors.New("el código de Axis ya existe")
)

// Validar normaliza la entrada (recorta textos, vacío es nulo) y devuelve los problemas por campo.
func (e *Entrada) Validar() map[string]string {
	p := map[string]string{}
	e.Nombre = strings.TrimSpace(e.Nombre)
	e.CodigoAxis = strings.ToUpper(strings.TrimSpace(e.CodigoAxis))
	if e.Nombre == "" || len(e.Nombre) > 120 {
		p["nombre"] = "Escribe el nombre, de hasta 120 caracteres."
	}
	if !codigoAxis.MatchString(e.CodigoAxis) {
		p["codigo_axis"] = "Usa de 2 a 30 letras mayúsculas, números o guion bajo."
	}
	for campo, ptr := range map[string]**string{
		"banco_pagador": &e.BancoPagador, "cuenta_receptora": &e.CuentaReceptora, "texto_extracto": &e.TextoExtracto,
		"correo_liquidacion": &e.CorreoLiquidacion, "correo_retenciones": &e.CorreoRetenciones,
		"cuenta_contable": &e.CuentaContable, "centro_costo": &e.CentroCosto, "numero_anexo": &e.NumeroAnexo, "cuenta_ajuste": &e.CuentaAjuste,
	} {
		*ptr = limpiar(*ptr)
		if *ptr != nil && len(**ptr) > 120 {
			p[campo] = "Máximo 120 caracteres."
		}
	}
	for campo, c := range map[string]*string{"correo_liquidacion": e.CorreoLiquidacion, "correo_retenciones": e.CorreoRetenciones} {
		if c != nil {
			if a, err := mail.ParseAddress(*c); err != nil || a.Address != *c {
				p[campo] = "Escribe un correo válido, por ejemplo nombre@banco.ejemplo."
			}
		}
	}
	if e.ComisionPct != nil && (*e.ComisionPct < 0 || *e.ComisionPct > 100) {
		p["comision_pct"] = "La comisión va de 0 a 100."
	}
	if e.ToleranciaUSD < 0 || e.ToleranciaUSD > 1000 {
		p["tolerancia_usd"] = "La tolerancia va de 0 a 1000 USD."
	}
	if e.ReglaDosCreditos != "menor_tiempo_aire" && e.ReglaDosCreditos != "texto_extracto" {
		p["regla_dos_creditos"] = "Elige una regla de la lista."
	}
	if e.EntregaLinea != "manual" && e.EntregaLinea != "sftp" {
		p["entrega_linea"] = "Elige manual o SFTP."
	}
	for campo, d := range map[string]*float64{"divisor_13_digitos": e.Divisor13Digitos, "divisor_14_digitos": e.Divisor14Digitos} {
		if d != nil && *d <= 0 {
			p[campo] = "El divisor debe ser mayor que cero."
		}
	}
	if e.ToleranciaIOU < 0 || e.ToleranciaIOU > 100 {
		p["tolerancia_iou"] = "La tolerancia del IOU va de 0 a 100 USD."
	}
	// Las tasas son obligatorias: un cero por omisión cambiaría todo el cálculo del esperado.
	for campo, t := range map[string]*float64{"iva_pct": e.IVAPct, "ret_renta_pct": e.RetRentaPct, "ret_iva_pct": e.RetIVAPct} {
		if t == nil || *t < 0 || *t > 100 {
			p[campo] = "Escribe un porcentaje de 0 a 100."
		}
	}
	return p
}

func limpiar(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

// Store accede a la tabla bancos.
type Store struct{ Pool *pgxpool.Pool }

const columnas = `id::text, nombre, codigo_axis, banco_pagador, cuenta_receptora, texto_extracto, comision_pct::float8,
	tolerancia_usd::float8, regla_dos_creditos, entrega_linea, divisor_13_digitos::float8, divisor_14_digitos::float8,
	correo_liquidacion, correo_retenciones, activo, iva_pct::float8, ret_renta_pct::float8, ret_iva_pct::float8,
	cuenta_contable, centro_costo, numero_anexo, cuenta_ajuste, tolerancia_iou::float8`

func escanear(r pgx.Row) (Banco, error) {
	var b Banco
	err := r.Scan(&b.ID, &b.Nombre, &b.CodigoAxis, &b.BancoPagador, &b.CuentaReceptora, &b.TextoExtracto, &b.ComisionPct,
		&b.ToleranciaUSD, &b.ReglaDosCreditos, &b.EntregaLinea, &b.Divisor13Digitos, &b.Divisor14Digitos,
		&b.CorreoLiquidacion, &b.CorreoRetenciones, &b.Activo, &b.IVAPct, &b.RetRentaPct, &b.RetIVAPct,
		&b.CuentaContable, &b.CentroCosto, &b.NumeroAnexo, &b.CuentaAjuste, &b.ToleranciaIOU)
	return b, err
}

// Listar devuelve todos los bancos ordenados por nombre.
func (s Store) Listar(ctx context.Context) ([]Banco, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+columnas+` FROM bancos ORDER BY nombre`)
	if err != nil {
		return nil, fmt.Errorf("listar bancos: %w", err)
	}
	defer rows.Close()
	out := []Banco{}
	for rows.Next() {
		b, err := escanear(rows)
		if err != nil {
			return nil, fmt.Errorf("leer banco: %w", err)
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// Obtener devuelve un banco por ID.
func (s Store) Obtener(ctx context.Context, id string) (Banco, error) {
	return obtener(ctx, s.Pool, id)
}

type lector interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func obtener(ctx context.Context, q lector, id string) (Banco, error) {
	if !idValido.MatchString(id) {
		return Banco{}, ErrNoEncontrado
	}
	b, err := escanear(q.QueryRow(ctx, `SELECT `+columnas+` FROM bancos WHERE id = $1::uuid`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Banco{}, ErrNoEncontrado
	}
	if err != nil {
		return Banco{}, fmt.Errorf("obtener banco: %w", err)
	}
	return b, nil
}

func repetido(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

// Crear inserta el banco y audita en la misma transacción.
func (s Store) Crear(ctx context.Context, e Entrada, usuarioID, ip string) (Banco, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Banco{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // el rollback tras un commit exitoso no hace nada
	b, err := escanear(tx.QueryRow(ctx,
		`INSERT INTO bancos (nombre, codigo_axis, banco_pagador, cuenta_receptora, texto_extracto, comision_pct, tolerancia_usd,
		   regla_dos_creditos, entrega_linea, divisor_13_digitos, divisor_14_digitos, correo_liquidacion, correo_retenciones, activo,
		   iva_pct, ret_renta_pct, ret_iva_pct, cuenta_contable, centro_costo, numero_anexo, cuenta_ajuste, tolerancia_iou)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22) RETURNING `+columnas,
		e.Nombre, e.CodigoAxis, e.BancoPagador, e.CuentaReceptora, e.TextoExtracto, e.ComisionPct, e.ToleranciaUSD,
		e.ReglaDosCreditos, e.EntregaLinea, e.Divisor13Digitos, e.Divisor14Digitos, e.CorreoLiquidacion, e.CorreoRetenciones, e.Activo, e.IVAPct, e.RetRentaPct, e.RetIVAPct,
		e.CuentaContable, e.CentroCosto, e.NumeroAnexo, e.CuentaAjuste, e.ToleranciaIOU))
	if repetido(err) {
		return Banco{}, ErrCodigoRepetido
	}
	if err != nil {
		return Banco{}, fmt.Errorf("crear banco: %w", err)
	}
	if err := audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: "banco.crear", Entidad: "banco", EntidadID: b.ID, Despues: b, IP: ip}); err != nil {
		return Banco{}, err
	}
	return b, tx.Commit(ctx)
}

// Actualizar guarda los cambios y audita el valor anterior y el nuevo en la misma transacción.
func (s Store) Actualizar(ctx context.Context, id string, e Entrada, usuarioID, ip string) (Banco, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Banco{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // el rollback tras un commit exitoso no hace nada
	if !idValido.MatchString(id) {
		return Banco{}, ErrNoEncontrado
	}
	// FOR UPDATE evita que dos ediciones simultáneas auditen el mismo "antes".
	if _, err := tx.Exec(ctx, `SELECT 1 FROM bancos WHERE id = $1::uuid FOR UPDATE`, id); err != nil {
		return Banco{}, fmt.Errorf("bloquear banco: %w", err)
	}
	antes, err := obtener(ctx, tx, id)
	if err != nil {
		return Banco{}, err
	}
	b, err := escanear(tx.QueryRow(ctx,
		`UPDATE bancos SET nombre=$2, codigo_axis=$3, banco_pagador=$4, cuenta_receptora=$5, texto_extracto=$6, comision_pct=$7,
		   tolerancia_usd=$8, regla_dos_creditos=$9, entrega_linea=$10, divisor_13_digitos=$11, divisor_14_digitos=$12,
		   correo_liquidacion=$13, correo_retenciones=$14, activo=$15, iva_pct=$16, ret_renta_pct=$17, ret_iva_pct=$18,
		   cuenta_contable=$19, centro_costo=$20, numero_anexo=$21, cuenta_ajuste=$22, tolerancia_iou=$23, actualizado_en=now()
		 WHERE id = $1::uuid RETURNING `+columnas,
		id, e.Nombre, e.CodigoAxis, e.BancoPagador, e.CuentaReceptora, e.TextoExtracto, e.ComisionPct, e.ToleranciaUSD,
		e.ReglaDosCreditos, e.EntregaLinea, e.Divisor13Digitos, e.Divisor14Digitos, e.CorreoLiquidacion, e.CorreoRetenciones, e.Activo, e.IVAPct, e.RetRentaPct, e.RetIVAPct,
		e.CuentaContable, e.CentroCosto, e.NumeroAnexo, e.CuentaAjuste, e.ToleranciaIOU))
	if repetido(err) {
		return Banco{}, ErrCodigoRepetido
	}
	if err != nil {
		return Banco{}, fmt.Errorf("actualizar banco: %w", err)
	}
	if err := audit.Registrar(ctx, tx, audit.Evento{UsuarioID: &usuarioID, Accion: "banco.actualizar", Entidad: "banco", EntidadID: id, Antes: antes, Despues: b, IP: ip}); err != nil {
		return Banco{}, err
	}
	return b, tx.Commit(ctx)
}
