package assessment

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"strings"

	"github.com/jackc/pgx/v5"
)

// LockDispatch serializes a learner's persisted attempt start with Birdie fallback dispatch.
func LockDispatch(ctx context.Context, tx pgx.Tx, actorID string) error {
	_, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", dispatchKey(actorID))
	return err
}

func dispatchKey(actorID string) int64 {
	sum := sha256.Sum256([]byte("littlebird:assessment:" + strings.ToLower(actorID)))
	return int64(binary.BigEndian.Uint64(sum[:8]))
}
