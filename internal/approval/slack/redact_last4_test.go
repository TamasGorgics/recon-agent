// covers: FIN-60, FIN-61, FIN-62

package slack

import (
	"strings"
	"testing"
)

// TestApprovalRequestMasksIBANToLastFour drives the shared case-file redactor
// through the Slack message builder: IBANs drop to last-four, PANs keep the
// pinned full-PAN marker, and UUID evidence refs stay intact.
func TestApprovalRequestMasksIBANToLastFour(t *testing.T) {
	const (
		iban = "NL91ABNA0417164300"
		ref  = "ledger_txn:11111111-1111-4111-8111-111111111111"
	)
	data := testMessageData()
	data.Rationale = "pay iban " + iban + " card 4111 1111 1111 1111"
	data.Evidence = []string{ref, "ext:psp_a:" + iban}

	message, err := BuildMessage(data, testBuildOptions())
	if err != nil {
		t.Fatalf("BuildMessage: %v", err)
	}
	rendered := renderBlockText(message.Blocks) + "\n" + message.Text
	if strings.Contains(rendered, iban) {
		t.Fatalf("Slack payload leaked the full IBAN:\n%s", rendered)
	}
	for _, forbidden := range []string{"4111 1111 1111 1111", "4111111111111111", "****1111"} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("Slack payload leaked or downgraded the PAN (%q):\n%s", forbidden, rendered)
		}
	}
	for _, want := range []string{"****4300", "[REDACTED-PAN]", ref} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("Slack payload missing %q:\n%s", want, rendered)
		}
	}
}

// TestApprovalRequestMasksAdjacentIBANAndPAN exercises the shared case-file
// redactor through Slack for an IBAN immediately followed by a PAN; the
// over-masked hybrid marker is allowed, but no raw PAN or IBAN may leak.
func TestApprovalRequestMasksAdjacentIBANAndPAN(t *testing.T) {
	const (
		iban = "DE89370400440532013000"
		pan  = "4111 1111 1111 1111"
		ref  = "ledger_txn:11111111-1111-4111-8111-111111111111"
	)
	data := testMessageData()
	data.Rationale = "pay iban " + iban + " " + pan + " now"
	data.Evidence = []string{ref}
	message, err := BuildMessage(data, testBuildOptions())
	if err != nil {
		t.Fatalf("BuildMessage: %v", err)
	}
	rendered := renderBlockText(message.Blocks) + "\n" + message.Text
	for _, forbidden := range []string{iban, pan, "4111111111111111", "DE89"} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("Slack payload leaked %q:\n%s", forbidden, rendered)
		}
	}
	for _, want := range []string{ref, "****"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("Slack payload missing %q:\n%s", want, rendered)
		}
	}
	if !strings.Contains(rendered, "[REDACTED-PAN]") && !strings.Contains(rendered, "****4242") && !strings.Contains(rendered, "****1111") {
		t.Fatalf("Slack payload has no masked PAN marker:\n%s", rendered)
	}
}

// TestApprovalRequestMasksTypicalIBANsToLastFour covers IBANs whose contiguous
// digit runs exceed the case-file full-PAN scanner threshold: MaskIBANs runs
// first, so Slack renders the whole IBAN as ****last4 with no leaked prefix or
// suffix and the pinned full-PAN marker is still used for the card number.
func TestApprovalRequestMasksTypicalIBANsToLastFour(t *testing.T) {
	const ref = "ledger_txn:11111111-1111-4111-8111-111111111111"
	tests := []struct {
		name      string
		iban      string
		want      string
		forbidden []string
	}{
		{"DE", "DE89370400440532013000", "****3000", []string{"DE89", "DE[REDACTED-PAN]", "370400440532013000"}},
		{"FR", "FR1420041010050500013M02606", "****2606", []string{"FR14", "FR[REDACTED-PAN]", "M02606", "20041010050500013"}},
		{"GB", "GB82WEST12345698765432", "****5432", []string{"GB82WEST", "GB82WEST[REDACTED-PAN]", "12345698765432"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := testMessageData()
			data.Rationale = "pay iban " + test.iban + " card 4111 1111 1111 1111"
			data.Evidence = []string{ref, "ext:psp_a:" + test.iban}

			message, err := BuildMessage(data, testBuildOptions())
			if err != nil {
				t.Fatalf("BuildMessage: %v", err)
			}
			rendered := renderBlockText(message.Blocks) + "\n" + message.Text
			for _, forbidden := range append([]string{test.iban}, test.forbidden...) {
				if strings.Contains(rendered, forbidden) {
					t.Fatalf("Slack payload leaked or partially redacted IBAN fragment %q:\n%s", forbidden, rendered)
				}
			}
			for _, want := range []string{test.want, "[REDACTED-PAN]", ref} {
				if !strings.Contains(rendered, want) {
					t.Fatalf("Slack payload missing %q:\n%s", want, rendered)
				}
			}
		})
	}
}
