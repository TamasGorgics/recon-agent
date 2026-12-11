// covers: 13.3

package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestUIDefaults(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.UI.Enabled {
		t.Error("UI.Enabled = true, want false by default")
	}
	if got, want := cfg.UI.SessionTTL, DefaultUISessionTTL; got != want {
		t.Errorf("UI.SessionTTL = %s, want default %s", got, want)
	}
	if cfg.UI.InsecureCookie {
		t.Error("UI.InsecureCookie = true, want false by default")
	}
	if err := cfg.UI.Validate(cfg.API.Addr); err != nil {
		t.Errorf("UI.Validate(default) = %v, want nil", err)
	}
}

func TestUIEnvOverrides(t *testing.T) {
	clearEnv(t)
	t.Setenv(EnvAPIAddr, "127.0.0.1:8080")
	t.Setenv(EnvUIEnabled, "true")
	t.Setenv(EnvUISessionTTL, "1h")
	t.Setenv(EnvUIInsecureCookie, "true")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.API.Addr, "127.0.0.1:8080"; got != want {
		t.Errorf("API.Addr = %q, want environment value %q", got, want)
	}
	if !cfg.UI.Enabled {
		t.Error("UI.Enabled = false, want true")
	}
	if got, want := cfg.UI.SessionTTL, time.Hour; got != want {
		t.Errorf("UI.SessionTTL = %s, want %s", got, want)
	}
	if !cfg.UI.InsecureCookie {
		t.Error("UI.InsecureCookie = false, want true")
	}
	if err := cfg.UI.Validate(cfg.API.Addr); err != nil {
		t.Errorf("UI.Validate(loopback insecure) = %v, want nil", err)
	}
}

func TestUIEnvRejectsUnparseableValues(t *testing.T) {
	tests := []struct {
		name  string
		env   string
		value string
	}{
		{"enabled", EnvUIEnabled, "yes please"},
		{"insecure cookie", EnvUIInsecureCookie, "1 maybe"},
		{"session ttl", EnvUISessionTTL, "eight hours"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv(test.env, test.value)
			if _, err := Load(); err == nil {
				t.Fatalf("Load accepted %s=%q", test.env, test.value)
			}
		})
	}
}

func TestUISessionTTLZeroNormalizesToDefault(t *testing.T) {
	clearEnv(t)
	t.Setenv(EnvUISessionTTL, "0")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.UI.SessionTTL, DefaultUISessionTTL; got != want {
		t.Errorf("UI.SessionTTL = %s, want %s", got, want)
	}
	// A programmatically constructed zero TTL is also the default, not an error.
	if err := (UIType{}).Validate(":8080"); err != nil {
		t.Errorf("zero UIType.Validate = %v, want nil", err)
	}
}

func TestUISessionTTLBounds(t *testing.T) {
	tests := []struct {
		name    string
		ttl     time.Duration
		wantErr bool
	}{
		{"below minimum", time.Minute - time.Second, true},
		{"minimum", time.Minute, false},
		{"default", DefaultUISessionTTL, false},
		{"maximum", 24 * time.Hour, false},
		{"above maximum", 24*time.Hour + time.Second, true},
		{"negative", -time.Hour, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := UIType{SessionTTL: test.ttl}.Validate(":8080")
			if gotErr := err != nil; gotErr != test.wantErr {
				t.Fatalf("Validate(%s) = %v, want error %v", test.ttl, err, test.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "ui.session_ttl") {
				t.Errorf("error %q does not name ui.session_ttl", err)
			}
		})
	}
}

func TestUIInsecureCookieRequiresExplicitLoopbackAddr(t *testing.T) {
	tests := []struct {
		name    string
		addr    string
		wantErr bool
	}{
		{"default wildcard", ":8080", true},
		{"empty", "", true},
		{"all interfaces", "0.0.0.0:8080", true},
		{"ipv6 unspecified", "[::]:8080", true},
		{"lan address", "192.168.1.10:8080", true},
		{"other loopback ip", "127.0.0.2:8080", true},
		{"hostname not loopback", "api.example.test:8080", true},
		{"no port", "127.0.0.1", true},
		{"ipv4 loopback", "127.0.0.1:8080", false},
		{"ipv6 loopback", "[::1]:8080", false},
		{"localhost", "localhost:8080", false},
		{"localhost uppercase", "LOCALHOST:8080", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := UIType{InsecureCookie: true}.Validate(test.addr)
			if gotErr := err != nil; gotErr != test.wantErr {
				t.Fatalf("Validate(%q) = %v, want error %v", test.addr, err, test.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "UI_INSECURE_COOKIE") {
				t.Errorf("error %q does not name UI_INSECURE_COOKIE", err)
			}
			// The flag is irrelevant when the cookie stays Secure.
			if err := (UIType{}).Validate(test.addr); err != nil {
				t.Errorf("Validate(%q) without insecure = %v, want nil", test.addr, err)
			}
		})
	}
}

func TestUISecureCookieAcceptsAnyAddr(t *testing.T) {
	for _, addr := range []string{":8080", "0.0.0.0:8080", "192.168.1.10:8080"} {
		if err := (UIType{}).Validate(addr); err != nil {
			t.Errorf("Validate(%q) without insecure = %v, want nil", addr, err)
		}
	}
}

func TestUIFormattingIncludesNonSecretSettings(t *testing.T) {
	cfg := Config{UI: UIType{Enabled: true, SessionTTL: 2 * time.Hour, InsecureCookie: true}}
	out := cfg.String()
	for _, want := range []string{"Enabled:true", "SessionTTL:2h0m0s", "InsecureCookie:true"} {
		if !strings.Contains(out, want) {
			t.Errorf("Config.String() = %q, missing %q", out, want)
		}
	}
}

func TestLoadFileNormalizesUIFromYAML(t *testing.T) {
	clearEnv(t)
	path := t.TempDir() + "/config.yaml"
	data := "ui:\n  enabled: true\n  session_ttl: 0s\n  insecure_cookie: false\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if !cfg.UI.Enabled {
		t.Error("UI.Enabled = false, want YAML true")
	}
	if got, want := cfg.UI.SessionTTL, DefaultUISessionTTL; got != want {
		t.Errorf("UI.SessionTTL = %s, want normalized %s", got, want)
	}
}
