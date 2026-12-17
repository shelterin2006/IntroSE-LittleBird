// Package database embeds the SQL migration files so the API, the migrate command and integration
// tests apply exactly the same schema.
package database

import "embed"

// Migrations holds every *.sql file in migrations/. Only *.up.sql files are applied automatically.
//
//go:embed migrations/*.sql
var Migrations embed.FS

// TeachingLessons holds the reviewed Sprint 5 teaching lesson JSON packages (TASK-79).
//
//go:embed seeds/teaching_lessons/*.json
var TeachingLessons embed.FS

// ContentTranslations holds reviewed EN/VI translations for seeded lessons, teachings, and explanations (TASK-95).
//
//go:embed seeds/content_translations.json
var ContentTranslations []byte
