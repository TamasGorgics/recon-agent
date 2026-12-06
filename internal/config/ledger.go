package config

import "strings"

// LedgerConfig holds the account policy used by the ledger service (FIN-13).
//
// AdjustmentAccounts lists the account codes an adjustment transaction may
// target. FIN-13 names fees expense, FX gain/loss, rounding, and suspense
// accounts; operators may add the clearing or receivable accounts their
// correction flows touch. An empty list rejects every adjustment, which is the
// safe default when the chart of accounts is unknown.
//
// CustomerFundsAccounts lists account codes that require tier T2 approval. The
// ledger service returns ErrCustomerFundsT2 for any transaction touching one;
// the policy engine (M4) is responsible for the approval decision.
//
// PeriodCloseSuspenseAccounts lists the account codes that count as suspense
// coverage when closing a period (FIN-57). It is deliberately narrower than
// AdjustmentAccounts: fee, FX, and rounding accounts must never stand in for
// suspense. An explicit empty list disables suspense coverage.
type LedgerConfig struct {
	AdjustmentAccounts          []string `yaml:"adjustment_accounts"`
	CustomerFundsAccounts       []string `yaml:"customer_funds_accounts"`
	PeriodCloseSuspenseAccounts []string `yaml:"period_close_suspense_accounts"`
}

// DefaultAdjustmentAccounts is the account-code allowlist used when the YAML
// configuration does not override ledger.adjustment_accounts. The names match
// the account classes FIN-13 names.
var DefaultAdjustmentAccounts = []string{
	"fees_expense",
	"fx_gain_loss",
	"rounding",
	"suspense",
}

// DefaultPeriodCloseSuspenseAccounts is the suspense account-code list used
// when the YAML configuration does not override
// ledger.period_close_suspense_accounts. The default matches the suspense
// account class FIN-13 names, not the whole adjustment allowlist.
var DefaultPeriodCloseSuspenseAccounts = []string{"suspense"}

// DefaultLedgerConfig returns the ledger policy defaults. It returns fresh
// slices so callers cannot mutate the package defaults.
func DefaultLedgerConfig() LedgerConfig {
	return LedgerConfig{
		AdjustmentAccounts:          append([]string(nil), DefaultAdjustmentAccounts...),
		PeriodCloseSuspenseAccounts: append([]string(nil), DefaultPeriodCloseSuspenseAccounts...),
	}
}

// Normalized trims whitespace from the period-close suspense account codes and
// drops blank entries. An explicitly empty list stays empty (suspense coverage
// disabled), and the adjustment/customer-funds lists are left untouched so
// their existing exact-match behavior does not change.
func (c LedgerConfig) Normalized() LedgerConfig {
	c.PeriodCloseSuspenseAccounts = normalizeAccountCodes(c.PeriodCloseSuspenseAccounts)
	return c
}

func normalizeAccountCodes(codes []string) []string {
	if codes == nil {
		return nil
	}
	normalized := make([]string, 0, len(codes))
	for _, code := range codes {
		code = strings.TrimSpace(code)
		if code == "" {
			continue
		}
		normalized = append(normalized, code)
	}
	return normalized
}

// AllowsAdjustment reports whether an adjustment transaction may target the
// account with this code.
func (c LedgerConfig) AllowsAdjustment(code string) bool {
	return containsCode(c.AdjustmentAccounts, code)
}

// IsCustomerFunds reports whether the account with this code holds customer
// funds and therefore requires tier T2 approval.
func (c LedgerConfig) IsCustomerFunds(code string) bool {
	return containsCode(c.CustomerFundsAccounts, code)
}

func containsCode(codes []string, code string) bool {
	for _, candidate := range codes {
		if candidate == code {
			return true
		}
	}
	return false
}
