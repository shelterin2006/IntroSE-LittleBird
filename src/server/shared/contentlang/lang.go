package contentlang

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	HeaderName     = "X-Content-Lang"
	EntityLesson   = "lesson"
	EntityTeaching = "teaching"
	EntityQuestion = "question"
)

// Translation holds optional localized overrides for an entity.
// Empty strings mean "keep the canonical field value".
type Translation struct {
	Title string
	Body  string
}

// Reader looks up translations for a batch of entity IDs in a single language.
type Reader interface {
	Lookup(ctx context.Context, entityType, lang string, ids []string) (map[string]Translation, error)
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Parse normalizes a language tag to "en", "vi", or "" (unsupported/unspecified).
func Parse(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "en" || strings.HasPrefix(s, "en-") || strings.HasPrefix(s, "en_") {
		return "en"
	}
	if s == "vi" || strings.HasPrefix(s, "vi-") || strings.HasPrefix(s, "vi_") {
		return "vi"
	}
	return ""
}

// FromRequest extracts the requested content language from ?lang= (preferred) or X-Content-Lang.
func FromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	if lang := Parse(r.URL.Query().Get("lang")); lang != "" {
		return lang
	}
	return Parse(r.Header.Get(HeaderName))
}

// Store reads bilingual content overrides from PostgreSQL content_translations.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore wraps a pgxpool.Pool for content translation lookups.
func NewStore(pool *pgxpool.Pool) *Store {
	if pool == nil {
		return nil
	}
	return &Store{pool: pool}
}

// Lookup returns a map[entityID]Translation for valid UUID ids in the given language.
// Returns an empty map without error when the store is nil, lang is empty, or ids has no UUIDs.
func (s *Store) Lookup(ctx context.Context, entityType, lang string, ids []string) (map[string]Translation, error) {
	lang = Parse(lang)
	if s == nil || s.pool == nil || lang == "" || len(ids) == 0 {
		return nil, nil
	}
	valid := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !seen[id] && uuidRe.MatchString(id) {
			seen[id] = true
			valid = append(valid, id)
		}
	}
	if len(valid) == 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT entity_id::text, COALESCE(title, ''), COALESCE(body, '')
		FROM content_translations
		WHERE entity_type = $1 AND lang = $2 AND entity_id = ANY($3::uuid[])`,
		entityType, lang, valid,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]Translation, len(valid))
	for rows.Next() {
		var id, title, body string
		if err := rows.Scan(&id, &title, &body); err != nil {
			return nil, err
		}
		out[id] = Translation{Title: title, Body: body}
	}
	return out, rows.Err()
}
