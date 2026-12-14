package questdev

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type statement struct {
	sql    string
	args   []any
	values []any
	tag    string
	err    error
}

// scriptedStore replaces the PostgreSQL boundary. Integration tests verify the
// SQL and constraints; these test the decisions made from returned rows or tags.
type scriptedStore struct {
	t          *testing.T
	statements []statement
}

func newScriptedStore(t *testing.T, statements ...statement) *scriptedStore {
	t.Helper()
	store := &scriptedStore{t: t, statements: statements}
	t.Cleanup(func() {
		if len(store.statements) != 0 {
			t.Errorf("%d expected store calls remained, next %q", len(store.statements), store.statements[0].sql)
		}
	})
	return store
}

func (s *scriptedStore) next(sql string, args []any) statement {
	s.t.Helper()
	if len(s.statements) == 0 {
		s.t.Fatalf("unexpected store call %q with %v", sql, args)
	}
	expected := s.statements[0]
	s.statements = s.statements[1:]
	if !strings.Contains(sql, expected.sql) || !reflect.DeepEqual(args, expected.args) {
		s.t.Fatalf("want store call containing %q with %v, got %q with %v", expected.sql, expected.args, sql, args)
	}
	return expected
}

func (s *scriptedStore) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	s.t.Helper()
	expected := s.next(sql, args)
	return testRow(func(dest ...any) error {
		if expected.err != nil {
			return expected.err
		}
		if len(dest) != len(expected.values) {
			s.t.Fatalf("want Scan to receive %d destinations, got %d", len(expected.values), len(dest))
		}
		for i, value := range expected.values {
			reflect.ValueOf(dest[i]).Elem().Set(reflect.ValueOf(value))
		}
		return nil
	})
}

func (s *scriptedStore) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	s.t.Helper()
	expected := s.next(sql, args)
	return pgconn.NewCommandTag(expected.tag), expected.err
}

type testRow func(dest ...any) error

func (r testRow) Scan(dest ...any) error { return r(dest...) }

const (
	unitOwner      = "00000000-0000-4000-8000-000000000011"
	unitAttempt    = "00000000-0000-4000-8000-000000000022"
	unitOldAttempt = "00000000-0000-4000-8000-000000000033"
	unitQuest      = "evening-dispatch"
	unitCheckpoint = "dispatch-briefing"
)

var unitBinding = Binding{
	ContractVersion: ContractVersion,
	QuestID:         unitQuest,
	CheckpointID:    unitCheckpoint,
	AttemptID:       unitAttempt,
}

func ownerLock(revision int64) statement {
	return statement{sql: "SELECT revision FROM fg07_dev.learner_revisions", args: []any{unitOwner}, values: []any{revision}}
}

func revisionWrite() statement {
	return statement{sql: "SET revision = revision + 1", args: []any{unitOwner}, tag: "UPDATE 1"}
}

func bindingRead(ownerMatches bool) statement {
	return statement{
		sql: "JOIN public.lesson_attempts a ON a.id = b.attempt_id", args: []any{unitAttempt, unitOwner},
		values: []any{unitQuest, unitCheckpoint, ownerMatches},
	}
}
