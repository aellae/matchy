// Package migrations puts the SQL files inside the server binary, so a deployed
// server always carries the schema it expects.
package migrations

import "embed"

// FS holds every migration, in order of its number.
//
//go:embed *.sql
var FS embed.FS
