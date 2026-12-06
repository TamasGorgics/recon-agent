// Package valuedate resolves the executor value date shared by the proposal
// executor and the period-close proposal check.
//
// The date is the earliest external_records.value_date among the proposal
// case's breaks; otherwise the earliest ledger_txns.value_date among the
// proposal's cited ledger_txn: evidence refs; otherwise the injected clock's
// UTC date. Keeping this in one package makes the close check and the executor
// use identical rules (spec risk R3).
package valuedate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Queryer is the read-only database surface used by Resolve. Both pgx.Tx and
// *pgxpool.Pool satisfy it.
type Queryer interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Resolve returns midnight UTC on the selected business date. externalRefs are
// the canonical ext:<source>:<record id> refs from the case's breaks;
// rawEvidence is the stored proposal evidence JSON array; fallback is the
// injected clock's current time.
func Resolve(ctx context.Context, q Queryer, externalRefs []string, rawEvidence []byte, fallback time.Time) (time.Time, error) {
	if q == nil {
		return time.Time{}, errors.New("valuedate: Resolve requires a queryer")
	}
	evidence, err := DecodeEvidence(rawEvidence)
	if err != nil {
		return time.Time{}, fmt.Errorf("valuedate: value date evidence: %w", err)
	}
	ledgerTxnIDs, err := CitedLedgerTxnIDs(evidence)
	if err != nil {
		return time.Time{}, err
	}

	var (
		sources   []string
		recordIDs []string
	)
	for _, ref := range externalRefs {
		source, recordID, err := SplitExternalRef(ref)
		if err != nil {
			return time.Time{}, fmt.Errorf("valuedate: break external ref: %w", err)
		}
		sources = append(sources, source)
		recordIDs = append(recordIDs, recordID)
	}

	if len(sources) > 0 {
		var valueDate *time.Time
		if err := q.QueryRow(ctx,
			`SELECT min(value_date)
			   FROM external_records
			  WHERE (source, source_record_id) IN (
			        SELECT * FROM unnest($1::text[], $2::text[]))`,
			sources, recordIDs).Scan(&valueDate); err != nil {
			return time.Time{}, fmt.Errorf("valuedate: load break external value date: %w", err)
		}
		if valueDate != nil {
			return DateOnly(*valueDate), nil
		}
	}

	if len(ledgerTxnIDs) > 0 {
		var valueDate *time.Time
		if err := q.QueryRow(ctx,
			`SELECT min(value_date) FROM ledger_txns WHERE id = ANY($1::uuid[])`,
			ledgerTxnIDs).Scan(&valueDate); err != nil {
			return time.Time{}, fmt.Errorf("valuedate: load cited ledger value date: %w", err)
		}
		if valueDate != nil {
			return DateOnly(*valueDate), nil
		}
	}

	return DateOnly(fallback.UTC()), nil
}

// DecodeEvidence reads the stored evidence JSON array. It is deliberately
// strict and matches the executor's stored-evidence contract.
func DecodeEvidence(raw []byte) ([]string, error) {
	var evidence []string
	if err := json.Unmarshal(raw, &evidence); err != nil {
		return nil, fmt.Errorf("decode proposal evidence: %w", err)
	}
	if evidence == nil {
		evidence = []string{}
	}
	return evidence, nil
}

// CitedLedgerTxnIDs extracts the canonical ledger_txn:<uuid> evidence refs,
// deduplicated. Non-ledger evidence is ignored; a malformed ledger ref is a
// deterministic error.
func CitedLedgerTxnIDs(evidence []string) ([]string, error) {
	ids := make([]string, 0, len(evidence))
	seen := make(map[string]struct{}, len(evidence))
	for _, ref := range evidence {
		id, ok := strings.CutPrefix(ref, "ledger_txn:")
		if !ok {
			continue
		}
		if !uuidPattern.MatchString(id) {
			return nil, fmt.Errorf("cited ledger ref %q is not a canonical lowercase UUID", ref)
		}
		if _, duplicate := seen[id]; duplicate {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

// SplitExternalRef splits the canonical ext:<source>:<record id> form. The
// record id may itself contain colons, so only the source prefix is cut.
func SplitExternalRef(ref string) (source, recordID string, err error) {
	rest, ok := strings.CutPrefix(ref, "ext:")
	if !ok {
		return "", "", fmt.Errorf("%q is not an ext: reference", ref)
	}
	source, recordID, ok = strings.Cut(rest, ":")
	if !ok || source == "" || recordID == "" {
		return "", "", fmt.Errorf("%q is not a canonical ext: reference", ref)
	}
	return source, recordID, nil
}

// DateOnly normalizes a timestamp or date to midnight UTC on its business
// date.
func DateOnly(value time.Time) time.Time {
	utc := value.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}
