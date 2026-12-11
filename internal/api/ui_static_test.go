// covers: 13.3
package api

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

const uiHTMXExpectedSHA256 = "e209dda5c8235479f3166defc7750e1dbcd5a5c1808b7792fc2e6733768fb447"

func TestUIStaticHTMXAsset(t *testing.T) {
	h := newUIHarness(t, nil)
	resp := h.do(http.MethodGet, uiHTMXPath, "", "", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := resp.Header.Get("Content-Type"); got != "text/javascript; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
	if got := resp.Header.Get("Cache-Control"); got != "public, max-age=3600" {
		t.Fatalf("Cache-Control = %q", got)
	}
	body := []byte(bodyOf(t, resp))
	if len(body) == 0 {
		t.Fatal("htmx asset is empty")
	}
	embedded, err := uiStaticFS.ReadFile(uiHTMXAssetPath)
	if err != nil {
		t.Fatalf("read embedded asset: %v", err)
	}
	if string(body) != string(embedded) {
		t.Fatal("served asset differs from the embedded bytes")
	}
}

func TestUIStaticHTMXProvenance(t *testing.T) {
	asset, err := uiStaticFS.ReadFile(uiHTMXAssetPath)
	if err != nil {
		t.Fatalf("read asset: %v", err)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(asset)); got != uiHTMXExpectedSHA256 {
		t.Fatalf("htmx SHA-256 = %s, want %s", got, uiHTMXExpectedSHA256)
	}
	license, err := uiStaticFS.ReadFile(uiHTMXLicense)
	if err != nil {
		t.Fatalf("read license: %v", err)
	}
	if !strings.Contains(string(license), "Zero-Clause BSD") {
		t.Fatalf("license text is not the htmx Zero-Clause BSD license:\n%s", license)
	}
	vendored, err := uiStaticFS.ReadFile(uiHTMXVendored)
	if err != nil {
		t.Fatalf("read VENDORED.md: %v", err)
	}
	for _, want := range []string{
		"https://unpkg.com/htmx.org@2.0.4/dist/htmx.min.js",
		"2.0.4",
		"Zero-Clause BSD",
		uiHTMXExpectedSHA256,
		"2026-12-07",
	} {
		if !strings.Contains(string(vendored), want) {
			t.Errorf("VENDORED.md missing %q", want)
		}
	}
}

func TestUIQueueUsesSelfHostedHTMX(t *testing.T) {
	h := newUIHarness(t, nil)
	cookie, _ := loginCookie(t, h, testApproverKey)
	h.store.pending = []PendingProposal{
		queueItem(testDecisionProposalID, testCaseID, testClockTime.Add(-time.Hour)),
	}
	resp := h.do(http.MethodGet, "/ui/queue", "", "", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body := bodyOf(t, resp)
	if !strings.Contains(body, `src="/ui/static/htmx.min.js"`) {
		t.Fatalf("queue does not reference the embedded asset:\n%s", body)
	}
	if strings.Contains(body, `src="http`) {
		t.Fatal("queue references an external script")
	}
	if !strings.Contains(resp.Header.Get("Content-Security-Policy"), "script-src 'self'") {
		t.Fatal("queue CSP does not restrict scripts to self")
	}
}

func TestUIStaticMissingAssetIsHTML404(t *testing.T) {
	h := newUIHarness(t, nil)
	resp := h.do(http.MethodGet, "/ui/static/other.js", "", "", nil, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	_ = bodyOf(t, resp)
}
