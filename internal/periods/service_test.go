package periods

import (
	"slices"
	"testing"

	"github.com/TamasGorgics/recon-agent/internal/config"
)

// covers: FIN-56, FIN-57
func TestNewServiceNormalizesSuspenseCodes(t *testing.T) {
	svc := NewService(nil, nil, config.LedgerConfig{
		PeriodCloseSuspenseAccounts: []string{" suspense ", "", "\t", "suspense_eur"},
	})
	if got, want := svc.Config.PeriodCloseSuspenseAccounts, []string{"suspense", "suspense_eur"}; !slices.Equal(got, want) {
		t.Fatalf("normalized suspense accounts = %v, want %v", got, want)
	}

	empty := NewService(nil, nil, config.LedgerConfig{PeriodCloseSuspenseAccounts: []string{}})
	if got := empty.Config.PeriodCloseSuspenseAccounts; len(got) != 0 {
		t.Fatalf("explicit empty suspense accounts = %v, want empty", got)
	}
}
