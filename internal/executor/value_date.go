package executor

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TamasGorgics/recon-agent/internal/agent/proposal"
	"github.com/TamasGorgics/recon-agent/internal/valuedate"
)

// valueDate chooses the adjustment/write-off value date:
//  1. the earliest external_records.value_date referenced by the case breaks;
//  2. otherwise the earliest ledger_txns.value_date among the proposal's cited
//     ledger_txn: evidence refs;
//  3. otherwise the clock's UTC date.
//
// The break's ledger_txn_ids are deliberately not used: they describe the
// matched ledger side, not the evidence the proposal cited. The adjustment
// therefore stays in the break period; ledger.Post owns the closed-period
// redirect (FIN-56). The selection logic is shared with the period-close
// proposal check through internal/valuedate.
//
// A malformed cited ledger reference is a deterministic error; database errors
// are returned as-is so the caller's revalidationFailureFor keeps them
// infrastructure and leaves the proposal approved.
func (s *Service) valueDate(ctx context.Context, tx pgx.Tx, resolved proposal.State, rawEvidence []byte) (time.Time, error) {
	externalRefs := make([]string, 0)
	for _, item := range resolved.Breaks {
		externalRefs = append(externalRefs, item.ExternalRefs...)
	}
	valueDate, err := valuedate.Resolve(ctx, tx, externalRefs, rawEvidence, s.clock.Now())
	if err != nil {
		return time.Time{}, fmt.Errorf("executor: %w", err)
	}
	return valueDate, nil
}

// citedLedgerTxnIDs is kept as the executor-local name for the shared
// implementation; classify_test.go pins its canonical-UUID behavior.
func citedLedgerTxnIDs(evidence []string) ([]string, error) {
	return valuedate.CitedLedgerTxnIDs(evidence)
}

// splitExternalRef is kept as the executor-local name for the shared
// implementation used by the link/duplicate matcher.
func splitExternalRef(ref string) (string, string, error) {
	return valuedate.SplitExternalRef(ref)
}
