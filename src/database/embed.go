// Package database embeds the SQL migration files so the API, the migrate command and integration
// tests apply exactly the same schema.
package database

import "embed"

// Migrations holds every *.sql file in migrations/. Only *.up.sql files are applied automatically.
//
//go:embed migrations/*.sql
var Migrations embed.FS
