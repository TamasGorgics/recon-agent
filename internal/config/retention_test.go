// covers: FIN-60, FIN-61, FIN-62

package config

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRetentionDefaults(t *testing.T) {
	clearEnv(t)
	want := RetentionConfig{
		LedgerYears:         7,
		AuditYears:          7,
		CasesDays:           90,
		ToolCallsDays:       30,
		LLMCallsDays:        30,
		ExternalRecordsDays: 90,
		BatchSize:           500,
	}
	if got := DefaultRetentionConfig(); got != want {
		t.Errorf("DefaultRetentionConfig() = %+v, want %+v", got, want)
	}
	if got := defaults().Retention; got != want {
		t.Errorf("defaults().Retention = %+v, want %+v", got, want)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.Retention; got != want {
		t.Errorf("Load().Retention = %+v, want %+v", got, want)
	}
	if err := cfg.Retention.Validate(); err != nil {
		t.Errorf("default Retention.Validate() = %v, want nil", err)
	}
}

func TestRetentionYAMLOverride(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "retention.yaml")
	data := `database:
  url: postgres://recon:recon@localhost:5432/recon?sslmode=disable
retention:
  cases_days: 30
  batch_size: 250
`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	want := DefaultRetentionConfig()
	want.CasesDays = 30
	want.BatchSize = 250
	if got := cfg.Retention; got != want {
		t.Errorf("Retention = %+v, want %+v (partial YAML must keep defaults for omitted keys)", got, want)
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}

	full := filepath.Join(t.TempDir(), "retention-full.yaml")
	fullData := `database:
  url: postgres://recon:recon@localhost:5432/recon?sslmode=disable
retention:
  ledger_years: 10
  audit_years: 12
  cases_days: 45
  tool_calls_days: 14
  llm_calls_days: 21
  external_records_days: 60
  batch_size: 100
`
	if err := os.WriteFile(full, []byte(fullData), 0o600); err != nil {
		t.Fatalf("write full config: %v", err)
	}
	cfg, err = LoadFile(full)
	if err != nil {
		t.Fatalf("LoadFile full: %v", err)
	}
	want = RetentionConfig{
		LedgerYears:         10,
		AuditYears:          12,
		CasesDays:           45,
		ToolCallsDays:       14,
		LLMCallsDays:        21,
		ExternalRecordsDays: 60,
		BatchSize:           100,
	}
	if got := cfg.Retention; got != want {
		t.Errorf("Retention full = %+v, want %+v", got, want)
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate() full = %v, want nil", err)
	}
}

func TestRetentionYAMLUnknownKeyRejected(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "retention-unknown.yaml")
	data := `database:
  url: postgres://recon:recon@localhost:5432/recon?sslmode=disable
retention:
  cases_days: 30
  bogus_key: 1
`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	_, err := LoadFile(path)
	if err == nil {
		t.Fatal("LoadFile accepted an unknown retention key")
	}
	if !strings.Contains(err.Error(), "bogus_key") {
		t.Errorf("LoadFile error = %v, want it to mention bogus_key", err)
	}
}

func TestRetentionValidate(t *testing.T) {
	base := DefaultRetentionConfig()
	if err := base.Validate(); err != nil {
		t.Fatalf("default Validate() = %v, want nil", err)
	}

	tests := []struct {
		name   string
		mutate func(*RetentionConfig)
		key    string
	}{
		{"zero ledger years", func(c *RetentionConfig) { c.LedgerYears = 0 }, "retention.ledger_years"},
		{"negative audit years", func(c *RetentionConfig) { c.AuditYears = -1 }, "retention.audit_years"},
		{"zero cases days", func(c *RetentionConfig) { c.CasesDays = 0 }, "retention.cases_days"},
		{"negative tool calls days", func(c *RetentionConfig) { c.ToolCallsDays = -5 }, "retention.tool_calls_days"},
		{"zero llm calls days", func(c *RetentionConfig) { c.LLMCallsDays = 0 }, "retention.llm_calls_days"},
		{"negative external records days", func(c *RetentionConfig) { c.ExternalRecordsDays = -1 }, "retention.external_records_days"},
		{"zero batch size", func(c *RetentionConfig) { c.BatchSize = 0 }, "retention.batch_size"},
		{"negative batch size", func(c *RetentionConfig) { c.BatchSize = -1 }, "retention.batch_size"},
		{"batch size above max", func(c *RetentionConfig) { c.BatchSize = MaxRetentionBatchSize + 1 }, "retention.batch_size"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := base
			tt.mutate(&cfg)
			err := cfg.Validate()
			if err == nil {
				t.Fatalf("Validate() = nil, want error mentioning %s", tt.key)
			}
			if !strings.Contains(err.Error(), tt.key) {
				t.Errorf("Validate() error = %v, want it to mention %s", err, tt.key)
			}
		})
	}

	for _, batchSize := range []int{MinRetentionBatchSize, MaxRetentionBatchSize} {
		cfg := base
		cfg.BatchSize = batchSize
		if err := cfg.Validate(); err != nil {
			t.Errorf("Validate() with batch_size %d = %v, want nil", batchSize, err)
		}
	}
}

func TestRetentionExplicitZeroRejectedNotDefaulted(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "retention-zero.yaml")
	data := `database:
  url: postgres://recon:recon@localhost:5432/recon?sslmode=disable
retention:
  cases_days: 0
`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if cfg.Retention.CasesDays != 0 {
		t.Fatalf("Retention.CasesDays = %d, want explicit 0 preserved (not defaulted)", cfg.Retention.CasesDays)
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate accepted retention.cases_days: 0")
	} else if !strings.Contains(err.Error(), "retention.cases_days") {
		t.Errorf("Validate() error = %v, want it to mention retention.cases_days", err)
	}
}

func TestRetentionHash(t *testing.T) {
	base := DefaultRetentionConfig()
	got := base.Hash()
	if len(got) != 64 {
		t.Fatalf("Hash() length = %d (%q), want 64 hex chars", len(got), got)
	}
	if _, err := hex.DecodeString(got); err != nil {
		t.Fatalf("Hash() = %q, not hex: %v", got, err)
	}
	sum := sha256.Sum256([]byte(`{"ledger_years":7,"audit_years":7,"cases_days":90,"tool_calls_days":30,"llm_calls_days":30,"external_records_days":90,"batch_size":500}`))
	if want := hex.EncodeToString(sum[:]); got != want {
		t.Errorf("Hash() = %q, want %q", got, want)
	}
	if again := base.Hash(); again != got {
		t.Errorf("Hash() is not stable: %q then %q", got, again)
	}

	mutations := []func(*RetentionConfig){
		func(c *RetentionConfig) { c.LedgerYears++ },
		func(c *RetentionConfig) { c.AuditYears++ },
		func(c *RetentionConfig) { c.CasesDays++ },
		func(c *RetentionConfig) { c.ToolCallsDays++ },
		func(c *RetentionConfig) { c.LLMCallsDays++ },
		func(c *RetentionConfig) { c.ExternalRecordsDays++ },
		func(c *RetentionConfig) { c.BatchSize++ },
	}
	for i, mutate := range mutations {
		changed := base
		mutate(&changed)
		if changed.Hash() == got {
			t.Errorf("mutation %d did not change Hash()", i)
		}
	}
}

func TestConfigStringIncludesRetention(t *testing.T) {
	cfg := defaults()
	cfg.Database.URL = "postgres://user:secret@localhost:5432/recon"
	cfg.LLM.APIKey = "super-secret-key"
	text := cfg.String()
	want := "Retention:{LedgerYears:7 AuditYears:7 CasesDays:90 ToolCallsDays:30 LLMCallsDays:30 ExternalRecordsDays:90 BatchSize:500}"
	if !strings.Contains(text, want) {
		t.Fatalf("Config.String = %q, want it to include %q", text, want)
	}
	if strings.Contains(text, "secret") {
		t.Fatalf("Config.String leaked a secret: %q", text)
	}
}

func TestRetentionIsYAMLOnly(t *testing.T) {
	clearEnv(t)
	t.Setenv("RETENTION_CASES_DAYS", "1")
	t.Setenv("RETENTION_BATCH_SIZE", "1")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.Retention, DefaultRetentionConfig(); got != want {
		t.Errorf("Retention = %+v, want YAML/default %+v (no env bindings)", got, want)
	}
}
