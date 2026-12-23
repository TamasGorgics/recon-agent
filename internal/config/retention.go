package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// Retention policy defaults (M6-06, FIN-61). LedgerYears and AuditYears are
// declared policy horizons only: the retention job never deletes or updates
// ledger or audit rows. The day values are per-table personal-data TTLs.
const (
	DefaultRetentionLedgerYears         = 7
	DefaultRetentionAuditYears          = 7
	DefaultRetentionCasesDays           = 90
	DefaultRetentionToolCallsDays       = 30
	DefaultRetentionLLMCallsDays        = 30
	DefaultRetentionExternalRecordsDays = 90
	DefaultRetentionBatchSize           = 500

	// MinRetentionBatchSize and MaxRetentionBatchSize bound batch_size.
	MinRetentionBatchSize = 1
	MaxRetentionBatchSize = 10_000
)

// RetentionConfig is the YAML-only retention block. It has no environment
// bindings and no secret values, so .env.example does not change. Every
// horizon and TTL must be positive and batch_size must be within
// [MinRetentionBatchSize, MaxRetentionBatchSize]; an explicit zero is an error
// and is never defaulted.
type RetentionConfig struct {
	LedgerYears         int `yaml:"ledger_years" json:"ledger_years"`
	AuditYears          int `yaml:"audit_years" json:"audit_years"`
	CasesDays           int `yaml:"cases_days" json:"cases_days"`
	ToolCallsDays       int `yaml:"tool_calls_days" json:"tool_calls_days"`
	LLMCallsDays        int `yaml:"llm_calls_days" json:"llm_calls_days"`
	ExternalRecordsDays int `yaml:"external_records_days" json:"external_records_days"`
	BatchSize           int `yaml:"batch_size" json:"batch_size"`
}

// DefaultRetentionConfig returns the documented default retention policy.
func DefaultRetentionConfig() RetentionConfig {
	return RetentionConfig{
		LedgerYears:         DefaultRetentionLedgerYears,
		AuditYears:          DefaultRetentionAuditYears,
		CasesDays:           DefaultRetentionCasesDays,
		ToolCallsDays:       DefaultRetentionToolCallsDays,
		LLMCallsDays:        DefaultRetentionLLMCallsDays,
		ExternalRecordsDays: DefaultRetentionExternalRecordsDays,
		BatchSize:           DefaultRetentionBatchSize,
	}
}

// Validate rejects any non-positive horizon or TTL and a batch_size outside
// [MinRetentionBatchSize, MaxRetentionBatchSize]. It never fills defaults, so
// an explicit zero from YAML or programmatic construction is an error.
func (c RetentionConfig) Validate() error {
	positive := []struct {
		key   string
		value int
	}{
		{"ledger_years", c.LedgerYears},
		{"audit_years", c.AuditYears},
		{"cases_days", c.CasesDays},
		{"tool_calls_days", c.ToolCallsDays},
		{"llm_calls_days", c.LLMCallsDays},
		{"external_records_days", c.ExternalRecordsDays},
	}
	for _, field := range positive {
		if field.value <= 0 {
			return fmt.Errorf("config: retention.%s must be positive, got %d", field.key, field.value)
		}
	}
	if c.BatchSize < MinRetentionBatchSize || c.BatchSize > MaxRetentionBatchSize {
		return fmt.Errorf("config: retention.batch_size must be between %d and %d, got %d",
			MinRetentionBatchSize, MaxRetentionBatchSize, c.BatchSize)
	}
	return nil
}

// Hash returns the SHA-256 hex digest of the canonical compact JSON form of
// the config values. The output is deterministic and carries no secrets; the
// retention JSON output and tombstones record it to identify the policy used.
// Callers pass a loaded (and validated) config; Hash hashes the receiver
// as-is.
func (c RetentionConfig) Hash() string {
	// RetentionConfig contains only integers, so json.Marshal cannot fail.
	canonical, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:])
}
