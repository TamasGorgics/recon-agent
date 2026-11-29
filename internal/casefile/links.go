package casefile

import (
	"net/url"
	"regexp"
	"strings"
)

// DefaultPhoenixBaseURL is the local Phoenix UI used when PHOENIX_UI_URL is
// unset. It is only used for building links; no request is ever made to it.
const DefaultPhoenixBaseURL = "http://localhost:6006"

// DefaultPhoenixProject is the project used when PHOENIX_PROJECT is unset.
const DefaultPhoenixProject = "default"

var (
	phoenixTracePattern   = regexp.MustCompile(`^[0-9a-f]{32}$`)
	phoenixProjectPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
)

// BuildPhoenixURL returns the Phoenix trace URL for a valid 32 lowercase hex
// trace id, or "" when the id, base URL, or project is invalid. It never
// returns an error: a missing/unsafe link is an omitted link.
func BuildPhoenixURL(base, project, traceID string) string {
	if !phoenixTracePattern.MatchString(traceID) {
		return ""
	}

	base = strings.TrimSpace(base)
	if base == "" {
		base = DefaultPhoenixBaseURL
	}
	parsed, err := url.Parse(base)
	if err != nil {
		return ""
	}
	if !strings.EqualFold(parsed.Scheme, "http") && !strings.EqualFold(parsed.Scheme, "https") {
		return ""
	}
	if parsed.Host == "" || parsed.User != nil {
		return ""
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return ""
	}

	project = strings.TrimSpace(project)
	if project == "" {
		project = DefaultPhoenixProject
	}
	if !phoenixProjectPattern.MatchString(project) {
		return ""
	}

	base = strings.TrimRight(base, "/")
	if base == "" {
		return ""
	}
	return base + "/projects/" + project + "/traces/" + traceID
}
