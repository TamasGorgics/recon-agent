package casefile

import (
	"net/url"
	"strings"
	"testing"
)

const validTraceID = "0123456789abcdef0123456789abcdef"

func TestBuildPhoenixURLDefaults(t *testing.T) {
	got := BuildPhoenixURL("", "", validTraceID)
	want := "http://localhost:6006/projects/default/traces/" + validTraceID
	if got != want {
		t.Fatalf("BuildPhoenixURL defaults = %q, want %q", got, want)
	}
}

func TestBuildPhoenixURLCustomBaseAndProject(t *testing.T) {
	got := BuildPhoenixURL("https://phoenix.example.test/", "recon", validTraceID)
	want := "https://phoenix.example.test/projects/recon/traces/" + validTraceID
	if got != want {
		t.Fatalf("BuildPhoenixURL = %q, want %q", got, want)
	}
	parsed, err := url.Parse(got)
	if err != nil || parsed.Scheme != "https" || parsed.Host != "phoenix.example.test" {
		t.Fatalf("BuildPhoenixURL returned a non-absolute URL %q: %v", got, err)
	}
}

func TestBuildPhoenixURLRejectsInvalidTraceID(t *testing.T) {
	for _, traceID := range []string{
		"",
		"0123456789ABCDEF0123456789ABCDEF",
		"0123456789abcdef0123456789abcde",
		"0123456789abcdef0123456789abcdeg",
		"0123456789abcdef0123456789abcdeff",
		" 0123456789abcdef0123456789abcdef ",
	} {
		if got := BuildPhoenixURL("", "", traceID); got != "" {
			t.Fatalf("BuildPhoenixURL(traceID=%q) = %q, want empty", traceID, got)
		}
	}
}

func TestBuildPhoenixURLRejectsUnsafeBase(t *testing.T) {
	for _, base := range []string{
		"phoenix.example.test",
		"//phoenix.example.test",
		"ftp://phoenix.example.test",
		"http://",
		"http://user:pass@phoenix.example.test",
		"https://phoenix.example.test?x=1",
		"https://phoenix.example.test#fragment",
		"http://phoenix.example.test:badport",
	} {
		if got := BuildPhoenixURL(base, "recon", validTraceID); got != "" {
			t.Fatalf("BuildPhoenixURL(base=%q) = %q, want empty", base, got)
		}
	}
}

func TestBuildPhoenixURLRejectsUnsafeProject(t *testing.T) {
	for _, project := range []string{
		"../admin",
		"re con",
		"recon/../../x",
		"recon?x=1",
		"recon#frag",
		strings.Repeat("a", 65),
	} {
		if got := BuildPhoenixURL("https://phoenix.example.test", project, validTraceID); got != "" {
			t.Fatalf("BuildPhoenixURL(project=%q) = %q, want empty", project, got)
		}
	}
}
