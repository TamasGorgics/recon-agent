package periods

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

// periodLockKey is the fixed transaction-scoped advisory lock key shared by
// period close/reopen and ledger posting. It is an arbitrary constant
// ("reconpd" in ASCII) distinct from the audit chain key: close and posting
// must serialize on the same lock, and the audit chain must not be coupled to
// it.
const periodLockKey int64 = 0x7265636f6e7064

// lockQueryer is the write surface needed to take the advisory lock. pgx.Tx
// satisfies it; a pool call runs in an implicit transaction and therefore does
// not hold the lock across later statements.
type lockQueryer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// acquirePeriodLock takes the fixed period advisory lock for the caller's
// transaction. The lock is released on commit or rollback, so every caller
// must pass its transaction to make the lock span its period reads/writes
// (ledger.Post passes the posting transaction through Resolve).
func acquirePeriodLock(ctx context.Context, q lockQueryer) error {
	if q == nil {
		return errors.New("periods: acquire period lock requires a queryer")
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, periodLockKey); err != nil {
		return fmt.Errorf("periods: acquire period lock: %w", err)
	}
	return nil
}
