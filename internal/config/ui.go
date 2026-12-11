package config

import (
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

// Environment variable names for the opt-in approval UI.
const (
	// EnvUIEnabled toggles the /ui subrouter. Default false.
	EnvUIEnabled = "UI_ENABLED"
	// EnvUISessionTTL is the absolute UI session lifetime as a Go duration.
	EnvUISessionTTL = "UI_SESSION_TTL"
	// EnvUIInsecureCookie allows a non-Secure session cookie, loopback only.
	EnvUIInsecureCookie = "UI_INSECURE_COOKIE"
)

// UI session defaults and bounds from spec section 13.3.
const (
	DefaultUISessionTTL = 8 * time.Hour
	MinUISessionTTL     = time.Minute
	MaxUISessionTTL     = 24 * time.Hour
)

// UIType configures the opt-in server-rendered approval UI. It is deliberately
// non-secret: it never holds an API key or a session.
type UIType struct {
	Enabled        bool          `yaml:"enabled"`
	SessionTTL     time.Duration `yaml:"session_ttl"`
	InsecureCookie bool          `yaml:"insecure_cookie"`
}

// String renders the non-secret UI block.
func (c UIType) String() string {
	return fmt.Sprintf("UIType{Enabled:%t, SessionTTL:%s, InsecureCookie:%t}",
		c.Enabled, c.SessionTTL, c.InsecureCookie)
}

// Format covers every verb, including %#v.
func (c UIType) Format(state fmt.State, _ rune) {
	_, _ = io.WriteString(state, c.String())
}

// GoString keeps direct %#v-style callers from falling back to struct fields.
func (c UIType) GoString() string { return c.String() }

// DefaultUIConfig returns the locked UI defaults: disabled, 8h sessions, and a
// Secure cookie.
func DefaultUIConfig() UIType {
	return UIType{SessionTTL: DefaultUISessionTTL}
}

// WithDefaults treats a zero SessionTTL as the 8h default. An explicit empty or
// zero value means the default, never an instant-expiry session.
func (c UIType) WithDefaults() UIType {
	if c.SessionTTL == 0 {
		c.SessionTTL = DefaultUISessionTTL
	}
	return c
}

// Validate checks the session TTL bounds and the loopback-only requirement for
// insecure cookies. apiAddr is the configured api.addr; an insecure cookie needs
// an explicit loopback host because the flag turns off the cookie's only
// transport protection.
func (c UIType) Validate(apiAddr string) error {
	ttl := c.SessionTTL
	if ttl == 0 {
		ttl = DefaultUISessionTTL
	}
	if ttl < MinUISessionTTL || ttl > MaxUISessionTTL {
		return fmt.Errorf("config: ui.session_ttl must be between %s and %s, got %s",
			MinUISessionTTL, MaxUISessionTTL, ttl)
	}
	if !c.InsecureCookie {
		return nil
	}
	if !isExplicitLoopbackAddr(apiAddr) {
		return fmt.Errorf(
			"config: UI_INSECURE_COOKIE requires api.addr to be an explicit loopback host (127.0.0.1, ::1, localhost), got %q",
			apiAddr)
	}
	return nil
}

// isExplicitLoopbackAddr accepts exactly the loopback forms spec section 13.3
// allows. Wildcards, empty hosts, and other loopback IPs are rejected.
func isExplicitLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	return host == "127.0.0.1" || host == "::1"
}

// applyUIBoolEnv parses one boolean UI environment variable. The value is never
// secret, but the error still names only the variable.
func applyUIBoolEnv(name string, target func(*Config, bool)) func(*Config, string) error {
	return func(c *Config, raw string) error {
		value, err := strconv.ParseBool(strings.TrimSpace(raw))
		if err != nil {
			return fmt.Errorf("config: %s must be true or false", name)
		}
		target(c, value)
		return nil
	}
}

// applyUISessionTTLEnv parses UI_SESSION_TTL as a Go duration. Bounds are
// checked by Validate, so an unparseable value aborts Load while an
// out-of-range value reports a field-specific validation error.
func applyUISessionTTLEnv(c *Config, raw string) error {
	ttl, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("config: UI_SESSION_TTL must be a Go duration such as 8h")
	}
	c.UI.SessionTTL = ttl
	return nil
}
