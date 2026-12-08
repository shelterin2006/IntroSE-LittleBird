// Package fg07 makes the provisional migration available only to the explicit development bootstrap.
package fg07

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS
