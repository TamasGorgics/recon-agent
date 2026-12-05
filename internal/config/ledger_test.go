package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDefaultLedgerConfig(t *testing.T) {
	cfg := defaults()
	if len(cfg.Ledger.AdjustmentAccounts) != len(DefaultAdjustmentAccounts) {
		t.Fatalf("default adjustment accounts = %v, want %v", cfg.Ledger.AdjustmentAccounts, DefaultAdjustmentAccounts)
	}
	for _, code := range DefaultAdjustmentAccounts {
		if !cfg.Ledger.AllowsAdjustment(code) {
			t.Errorf("default ledger config does not allow adjustment account %q", code)
		}
	}
	if cfg.Ledger.AllowsAdjustment("clearing_usd") {
		t.Error("default ledger config allows a generic clearing account")
	}
	if len(cfg.Ledger.CustomerFundsAccounts) != 0 {
		t.Errorf("default customer-funds accounts = %v, want empty", cfg.Ledger.CustomerFundsAccounts)
	}

	// The returned slice is a copy; mutating it must not change the package
	// default.
	cfg.Ledger.AdjustmentAccounts[0] = "mutated"
	if DefaultAdjustmentAccounts[0] == "mutated" {
		t.Fatal("DefaultLedgerConfig shares its backing array with DefaultAdjustmentAccounts")
	}
}

func TestLedgerConfigMembership(t *testing.T) {
	cfg := LedgerConfig{
		AdjustmentAccounts:    []string{"suspense", "rounding"},
		CustomerFundsAccounts: []string{"customer_funds_usd"},
	}
	if !cfg.AllowsAdjustment("suspense") || !cfg.AllowsAdjustment("rounding") {
		t.Error("allowlist does not contain a configured account")
	}
	if cfg.AllowsAdjustment("suspense ") || cfg.AllowsAdjustment("Suspense") {
		t.Error("allowlist matching must be exact")
	}
	if !cfg.IsCustomerFunds("customer_funds_usd") {
		t.Error("customer-funds list does not contain a configured account")
	}
	if cfg.IsCustomerFunds("clearing_usd") {
		t.Error("customer-funds list matched an unrelated account")
	}
}

// covers: FIN-56, FIN-57
func TestPeriodCloseSuspenseAccountsDefault(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.Ledger.PeriodCloseSuspenseAccounts, []string{"suspense"}; !slices.Equal(got, want) {
		t.Fatalf("default period-close suspense accounts = %v, want %v", got, want)
	}

	// The default is a fresh slice; mutating one config must not change the
	// package default or a later config.
	cfg.Ledger.PeriodCloseSuspenseAccounts[0] = "mutated"
	if DefaultPeriodCloseSuspenseAccounts[0] == "mutated" {
		t.Fatal("DefaultLedgerConfig shares its backing array with DefaultPeriodCloseSuspenseAccounts")
	}
	next := DefaultLedgerConfig()
	if got := next.PeriodCloseSuspenseAccounts[0]; got != "suspense" {
		t.Fatalf("next default suspense account = %q, want suspense", got)
	}

	// The new list does not affect customer-funds membership.
	if cfg.Ledger.IsCustomerFunds("suspense") {
		t.Error("period-close suspense accounts made suspense a customer-funds account")
	}
}

// covers: FIN-56, FIN-57
func TestPeriodCloseSuspenseAccountsYAMLOverrideAndTrim(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "config.yaml")
	body := "ledger:\n" +
		"  period_close_suspense_accounts: [\" suspense \", \"\", \"   \", \"suspense_eur\"]\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if got, want := cfg.Ledger.PeriodCloseSuspenseAccounts, []string{"suspense", "suspense_eur"}; !slices.Equal(got, want) {
		t.Fatalf("period-close suspense accounts = %v, want %v", got, want)
	}
}

// covers: FIN-56, FIN-57
func TestPeriodCloseSuspenseAccountsEmptyDisables(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("ledger:\n  period_close_suspense_accounts: []\n"), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if got := cfg.Ledger.PeriodCloseSuspenseAccounts; len(got) != 0 {
		t.Fatalf("period-close suspense accounts = %v, want an explicitly empty list", got)
	}
}

// covers: FIN-56, FIN-57
func TestLedgerConfigNormalizedLeavesOtherListsAlone(t *testing.T) {
	cfg := LedgerConfig{
		AdjustmentAccounts:          []string{" fees_expense ", ""},
		CustomerFundsAccounts:       []string{" customer_funds_usd "},
		PeriodCloseSuspenseAccounts: []string{" suspense ", "\t", "suspense_eur"},
	}
	got := cfg.Normalized()
	if want := []string{"suspense", "suspense_eur"}; !slices.Equal(got.PeriodCloseSuspenseAccounts, want) {
		t.Fatalf("normalized suspense accounts = %v, want %v", got.PeriodCloseSuspenseAccounts, want)
	}
	if !slices.Equal(got.AdjustmentAccounts, cfg.AdjustmentAccounts) {
		t.Errorf("Normalized changed adjustment accounts: %v", got.AdjustmentAccounts)
	}
	if !slices.Equal(got.CustomerFundsAccounts, cfg.CustomerFundsAccounts) {
		t.Errorf("Normalized changed customer-funds accounts: %v", got.CustomerFundsAccounts)
	}
}

func TestLoadFileLedgerSection(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "config.yaml")
	body := "ledger:\n" +
		"  adjustment_accounts: [suspense]\n" +
		"  customer_funds_accounts: [customer_funds_usd]\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if got := cfg.Ledger.AdjustmentAccounts; len(got) != 1 || got[0] != "suspense" {
		t.Fatalf("adjustment accounts = %v, want [suspense]", got)
	}
	if got := cfg.Ledger.CustomerFundsAccounts; len(got) != 1 || got[0] != "customer_funds_usd" {
		t.Fatalf("customer-funds accounts = %v, want [customer_funds_usd]", got)
	}
}
