// Package migrations embeds the SQL migration files so the migrate command
// and integration tests can run without depending on the working directory.
package migrations

import "embed"

// FS contains every *.sql migration file in this directory.
//
//go:embed *.sql
var FS embed.FS
