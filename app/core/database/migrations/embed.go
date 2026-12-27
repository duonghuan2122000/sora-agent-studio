// Package migrations nhúng các file .sql versioned để migration runner đọc.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
