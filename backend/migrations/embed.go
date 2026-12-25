package migrations

import "embed"

// FS exposes the SQL migration files to the migration runner.
//
//go:embed *.sql
var FS embed.FS
