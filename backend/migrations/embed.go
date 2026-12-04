// Package migrations menyematkan file SQL ke dalam binary agar skema bisa dimigrasi saat startup.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
