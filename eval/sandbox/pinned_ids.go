package sandbox

import (
	"crypto/sha1" //nolint:gosec // UUIDv5 is defined over SHA-1.
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

// deterministicEvalID derives a UUIDv5-style identifier over
// evalScopeNamespace, the dataset seed, and an ordered natural key. It is the
// single pinned-world derivation used by the eval sandbox: the scope id keeps
// its original (seed, "scope", source, currency) tuple, and every other
// model-visible id adds a domain prefix plus its natural key.
func deterministicEvalID(seed int64, parts ...string) string {
	hash := sha1.New() //nolint:gosec // UUIDv5 is defined over SHA-1.
	_, _ = hash.Write(evalScopeNamespace[:])
	_, _ = hash.Write([]byte("|seed="))
	_, _ = hash.Write([]byte(strconv.FormatInt(seed, 10)))
	for _, part := range parts {
		_, _ = hash.Write([]byte("|"))
		_, _ = hash.Write([]byte(part))
	}
	sum := hash.Sum(nil)
	var id [16]byte
	copy(id[:], sum[:16])
	id[6] = (id[6] & 0x0f) | 0x50
	id[8] = (id[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(id[:])
	return strings.Join([]string{
		encoded[0:8], encoded[8:12], encoded[12:16], encoded[16:20], encoded[20:32],
	}, "-")
}

// pinnedWorld derives every pinned id for one eval sandbox clone from its
// dataset seed and each row's natural key. It is never used outside
// eval/sandbox (and the eval runner's proposal-id seam).
type pinnedWorld struct {
	seed int64
}

func newPinnedWorld(seed int64) *pinnedWorld {
	return &pinnedWorld{seed: seed}
}

// matchRunID pins the single matcher run for a scope.
func (p *pinnedWorld) matchRunID(scopeID string) string {
	return deterministicEvalID(p.seed, "match_run", scopeID)
}

// breakID pins a break by its canonical signature (unique per world).
func (p *pinnedWorld) breakID(signature string) string {
	return deterministicEvalID(p.seed, "break", signature)
}

// caseID pins the eval case created for one truth scenario (Q-51/Q-54 creates
// exactly one case per scenario).
func (p *pinnedWorld) caseID(scenarioID string) string {
	return deterministicEvalID(p.seed, "case", scenarioID)
}

// entryID pins a ledger entry by transaction id and zero-based line index.
func (p *pinnedWorld) entryID(txnID string, lineIndex int) string {
	return deterministicEvalID(p.seed, "ledger_entry", txnID, strconv.Itoa(lineIndex))
}

// BatchID implements ingest.IDGenerator: a settlement batch is keyed by its
// source and file content hash.
func (p *pinnedWorld) BatchID(source, fileHash string) string {
	return deterministicEvalID(p.seed, "settlement_batch", source, fileHash)
}

// ExternalRecordID implements ingest.IDGenerator: an external record is keyed
// by its unique (source, source_record_id) pair.
func (p *pinnedWorld) ExternalRecordID(source, sourceRecordID string) string {
	return deterministicEvalID(p.seed, "external_record", source, sourceRecordID)
}

// StatementBalanceID implements ingest.IDGenerator: a statement balance is
// keyed by its batch and business date. The batch id is already pinned, so the
// key stays stable before scope ids are rewritten.
func (p *pinnedWorld) StatementBalanceID(batchID string, asOfDate time.Time) string {
	return deterministicEvalID(p.seed, "statement_balance", batchID,
		asOfDate.UTC().Format("2006-01-02"))
}

// PinnedProposalID returns the deterministic proposal UUID for scenarioID in a
// pinned-world sandbox. eval/runner passes it through the optional proposal-id
// seam so proposal ids in durable transcripts are reproducible.
func PinnedProposalID(seed int64, scenarioID string) string {
	return deterministicEvalID(seed, "proposal", scenarioID)
}
