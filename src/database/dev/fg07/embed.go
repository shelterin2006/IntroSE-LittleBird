// Package fg07 makes the Quest schema migrations available to the API and local bootstrap.
package fg07

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS
