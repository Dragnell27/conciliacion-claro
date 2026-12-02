// Package cierre administra el cierre del mes: los documentos de cada etapa (conciliación
// aprobada, layout IOU, liquidación y formulario FI) y sus aprobaciones por rol.
package cierre

import (
	"errors"

	"conciliacion-claro/backend/internal/auth"
)

// Etapa del cierre, en orden.
type Etapa string

const (
	EtapaConciliacion Etapa = "conciliacion"
	EtapaIOU          Etapa = "iou"
	EtapaLiquidacion  Etapa = "liquidacion"
	EtapaFI           Etapa = "fi"
)

// Etapas en el orden en que se cierran.
var Etapas = []Etapa{EtapaConciliacion, EtapaIOU, EtapaLiquidacion, EtapaFI}

// Requeridos son los roles que deben aprobar cada etapa dentro de Cuadre. La firma externa
// (DocuSign) es aparte. La matriz definitiva está por confirmar con Claro: el documento de
// alcance se contradice sobre los firmantes (docs/CONTEXTO.md, sección 5).
var Requeridos = map[Etapa][]auth.Rol{
	EtapaConciliacion: {auth.RolJefaTesoreria},
	EtapaIOU:          {auth.RolJefaTesoreria},
	EtapaLiquidacion:  {auth.RolJefaTesoreria, auth.RolGerente},
	EtapaFI:           {auth.RolGerente},
}

// Previas son las etapas que deben estar aprobadas antes de preparar una.
var Previas = map[Etapa][]Etapa{
	EtapaConciliacion: {},
	EtapaIOU:          {EtapaConciliacion},
	EtapaLiquidacion:  {EtapaConciliacion},
	EtapaFI:           {EtapaLiquidacion},
}

// orden devuelve la posición de la etapa; sirve para anular en cascada las posteriores.
func orden(e Etapa) int {
	for i, x := range Etapas {
		if x == e {
			return i
		}
	}
	return -1
}

func etapaValida(e Etapa) bool { return orden(e) >= 0 }

// requiere indica si el rol debe aprobar la etapa.
func requiere(e Etapa, r auth.Rol) bool {
	for _, x := range Requeridos[e] {
		if x == r {
			return true
		}
	}
	return false
}

var (
	// ErrNoEncontrado: documento o banco inexistente.
	ErrNoEncontrado = errors.New("no encontrado")
	// ErrPropio: nadie aprueba lo que preparó (segregación de funciones).
	ErrPropio = errors.New("no puedes aprobar un documento que preparaste")
	// ErrRolNoAprueba: el rol no figura entre los que aprueban esta etapa.
	ErrRolNoAprueba = errors.New("tu rol no aprueba esta etapa")
	// ErrYaAprobado: ese rol ya aprobó el documento.
	ErrYaAprobado = errors.New("tu rol ya aprobó este documento")
	// ErrEstado: el documento no está en un estado que permita la acción.
	ErrEstado = errors.New("el documento no está en revisión")
	// ErrAlterado: el contenido no coincide con su huella.
	ErrAlterado = errors.New("el contenido del documento no coincide con su huella")
)

// ErrRequisito explica, en lenguaje de la persona, por qué todavía no se puede preparar una etapa.
type ErrRequisito struct{ Msg string }

func (e ErrRequisito) Error() string { return e.Msg }
