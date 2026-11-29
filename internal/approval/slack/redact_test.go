package slack

import (
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/approval"
)

// panVariants are the separator shapes the shared case-file redactor must
// recognise before Slack's sanitize step removes tabs/newlines. A miss here
// would let Slack turn a separated PAN into a compact one.
var panVariants = []struct {
	name string
	pan  string
}{
	{"spaces", "4111 1111 1111 1111"},
	{"hyphens", "4111-1111-1111-1111"},
	{"dots", "4111.1111.1111.1111"},
	{"tabs", "4111\t1111\t1111\t1111"},
	{"newlines", "4111\n1111\n1111\n1111"},
	{"carriage returns", "4111\r1111\r1111\r1111"},
	{"double spaces", "4111  1111  1111  1111"},
	{"nbspan", "4111\u00a01111\u00a01111\u00a01111"},
	{"underscores", "4111_1111_1111_1111"},
	{"slashes", "4111/1111/1111/1111"},
	{"mixed repeats", "4111 .\t1111__1111//1111"},
}

func hostileFreeText(pan string) string {
	return "card " + pan + " on file\n" +
		"customer memo: do not print\n" +
		"<script>alert(1)</script>"
}

// TestApprovalRequestRedactsSeparatorVariantPANs drives every separator shape
// through the real request builder and inspects the rendered payload.
func TestApprovalRequestRedactsSeparatorVariantPANs(t *testing.T) {
	for _, variant := range panVariants {
		t.Run(variant.name, func(t *testing.T) {
			data := testMessageData()
			data.Rationale = hostileFreeText(variant.pan)
			message, err := BuildMessage(data, testBuildOptions())
			if err != nil {
				t.Fatalf("BuildMessage: %v", err)
			}
			assertNoPANOrMemo(t, renderBlockText(message.Blocks)+"\n"+message.Text, variant.name)
			assertEscapedScript(t, renderBlockText(message.Blocks))
		})
	}
}

// TestApprovalUpdateRedactsSeparatorVariantPANs proves the in-place update
// path (which appends decided/withdrawn free text after reusing the request
// blocks) has the same redaction boundary.
func TestApprovalUpdateRedactsSeparatorVariantPANs(t *testing.T) {
	for _, variant := range panVariants {
		t.Run(variant.name, func(t *testing.T) {
			data := testMessageData()
			data.Rationale = hostileFreeText(variant.pan)
			message, err := buildDecidedMessage(data, testBuildOptions(), decidedNotice{
				Decision:  approval.DecisionApproved,
				Approver:  "Approver",
				DecidedAt: time.Date(2026, 11, 19, 12, 30, 0, 0, time.UTC),
				Reason:    hostileFreeText(variant.pan),
			})
			if err != nil {
				t.Fatalf("buildDecidedMessage: %v", err)
			}
			rendered := renderBlockText(message.Blocks) + "\n" + message.Text
			assertNoPANOrMemo(t, rendered, variant.name)
			assertEscapedScript(t, rendered)
		})
	}
}

// TestApprovalMessagesPreserveUUIDEvidenceRefs pins the identifier boundary:
// a UUID-shaped ledger evidence ref must survive byte-for-byte in free text.
func TestApprovalMessagesPreserveUUIDEvidenceRefs(t *testing.T) {
	const ref = "ledger_txn:11111111-1111-1111-a111-aaaaaaaaaaaa"
	data := testMessageData()
	data.Evidence = []string{ref}

	request, err := BuildMessage(data, testBuildOptions())
	if err != nil {
		t.Fatalf("BuildMessage: %v", err)
	}
	if rendered := renderBlockText(request.Blocks); !strings.Contains(rendered, ref) {
		t.Fatalf("request payload corrupted evidence ref %q:\n%s", ref, rendered)
	}

	update, err := buildDecidedMessage(data, testBuildOptions(), decidedNotice{
		Decision:  approval.DecisionApproved,
		Approver:  "Approver",
		DecidedAt: time.Date(2026, 11, 19, 12, 30, 0, 0, time.UTC),
		Reason:    ref,
	})
	if err != nil {
		t.Fatalf("buildDecidedMessage: %v", err)
	}
	if rendered := renderBlockText(update.Blocks); !strings.Contains(rendered, ref) {
		t.Fatalf("update payload corrupted evidence ref %q:\n%s", ref, rendered)
	}
}

// TestApprovalMessagesRedactOverlappingIdentifierPANs pins the BLOCKER 1
// overlap class at the Slack boundary: a UUID-shaped suffix or prefix that
// shares a hex-contiguous boundary with a PAN must not survive in either the
// request or the in-place update payload.
func TestApprovalMessagesRedactOverlappingIdentifierPANs(t *testing.T) {
	cases := []struct {
		name string
		pan  string
	}{
		{"13 digit pan", "4444444444444-1111-1111-a111-aaaaaaaaaaaa"},
		{"14 digit pan", "44444444444444-1111-1111-a111-aaaaaaaaaaaa"},
		{"15 digit pan", "444444444444444-1111-1111-a111-aaaaaaaaaaaa"},
		{"16 digit pan", "4111111111111111-1111-1111-a111-aaaaaaaaaaaa"},
		{"19 digit pan", "4111111111111111111-1111-1111-a111-aaaaaaaaaaaa"},
		{"20 digit pan", "41111111111111111111-1111-1111-a111-aaaaaaaaaaaa"},
		{"uuid prefix completing pan", "aaaaaaaa-aaaa-aaaa-aaaa-4111111111111111"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			data := testMessageData()
			data.Rationale = hostileFreeText(test.pan)
			data.Evidence = []string{"ext:psp_a:" + test.pan}

			request, err := BuildMessage(data, testBuildOptions())
			if err != nil {
				t.Fatalf("BuildMessage: %v", err)
			}
			assertNoOverlapPAN(t, renderBlockText(request.Blocks)+"\n"+request.Text)

			update, err := buildDecidedMessage(data, testBuildOptions(), decidedNotice{
				Decision:  approval.DecisionApproved,
				Approver:  "Approver",
				DecidedAt: time.Date(2026, 11, 19, 12, 30, 0, 0, time.UTC),
				Reason:    hostileFreeText(test.pan),
			})
			if err != nil {
				t.Fatalf("buildDecidedMessage: %v", err)
			}
			assertNoOverlapPAN(t, renderBlockText(update.Blocks)+"\n"+update.Text)
		})
	}
}

func assertNoOverlapPAN(t *testing.T, rendered string) {
	t.Helper()
	for _, raw := range []string{
		"4444444444444",
		"4111111111111111",
	} {
		if strings.Contains(rendered, raw) {
			t.Fatalf("Slack payload leaked raw PAN %q:\n%s", raw, rendered)
		}
	}
	if !strings.Contains(rendered, "[REDACTED-PAN]") {
		t.Fatalf("Slack payload did not mask the PAN:\n%s", rendered)
	}
	if !strings.Contains(rendered, "[REDACTED-MEMO]") {
		t.Fatalf("Slack payload did not drop the memo line:\n%s", rendered)
	}
}

func assertNoPANOrMemo(t *testing.T, rendered, field string) {
	t.Helper()
	for _, forbidden := range []string{
		"4111",
		"4111111111111111",
		"customer memo",
		"do not print",
	} {
		if strings.Contains(strings.ToLower(rendered), forbidden) {
			t.Fatalf("%s leaked %q into the Slack payload:\n%s", field, forbidden, rendered)
		}
	}
	if !strings.Contains(rendered, "[REDACTED-PAN]") {
		t.Fatalf("%s did not mask the PAN:\n%s", field, rendered)
	}
	if !strings.Contains(rendered, "[REDACTED-MEMO]") {
		t.Fatalf("%s did not drop the memo line:\n%s", field, rendered)
	}
}

func assertEscapedScript(t *testing.T, rendered string) {
	t.Helper()
	if strings.Contains(rendered, "<script>") {
		t.Fatalf("payload contains an unescaped <script> tag:\n%s", rendered)
	}
	if !strings.Contains(rendered, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Fatalf("payload is missing the escaped script text:\n%s", rendered)
	}
}
