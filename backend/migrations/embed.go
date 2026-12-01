// Package migrations incrusta los archivos SQL para aplicarlos al arrancar.
package migrations

import "embed"

// FS contiene los archivos NNNNNN_nombre.{up,down}.sql.
//
//go:embed *.sql
var FS embed.FS
