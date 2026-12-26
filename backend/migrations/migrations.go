// Package migrations embeds the database schema files.
package migrations

import "embed"

// Files holds the migrations. They only go forward: a released file is never edited, a new one is added.
//
//go:embed *.sql
var Files embed.FS
