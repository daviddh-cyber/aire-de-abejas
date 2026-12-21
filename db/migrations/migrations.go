// Package migrations mete los archivos .sql de esta carpeta adentro del binario,
// asi la aplicacion puede aplicarlos al arrancar sin depender de archivos sueltos.
// sqlc lee la misma carpeta como esquema (ver sqlc.yaml).
package migrations

import "embed"

// FS tiene las migraciones; se aplican en orden por nombre (0001_..., 0002_...)
//
//go:embed *.sql
var FS embed.FS
