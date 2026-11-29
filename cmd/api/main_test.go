package main

import (
	"context"
	"strings"
	"testing"

	"github.com/TamasGorgics/recon-agent/internal/casefile"
	"github.com/TamasGorgics/recon-agent/internal/config"
)

// TestPhoenixConfigFromEnv proves the API process reads the Phoenix UI base and
// project with the documented defaults and feeds them to the same casefile
// builder the case-file HTML/PDF renderer uses.
func TestPhoenixConfigFromEnv(t *testing.T) {
	t.Setenv(envPhoenixUIURL, "")
	t.Setenv(envPhoenixProject, "")

	cfg := phoenixConfigFromEnv()
	if cfg.BaseURL != casefile.DefaultPhoenixBaseURL || cfg.Project != casefile.DefaultPhoenixProject {
		t.Fatalf("default Phoenix config = %+v, want %q/%q",
			cfg, casefile.DefaultPhoenixBaseURL, casefile.DefaultPhoenixProject)
	}

	t.Setenv(envPhoenixUIURL, " https://phoenix.example.test/ ")
	t.Setenv(envPhoenixProject, " recon ")
	cfg = phoenixConfigFromEnv()
	if cfg.BaseURL != "https://phoenix.example.test/" || cfg.Project != "recon" {
		t.Fatalf("Phoenix config = %+v, want the trimmed environment values", cfg)
	}

	const traceID = "0123456789abcdef0123456789abcdef"
	want := "https://phoenix.example.test/projects/recon/traces/" + traceID
	if got := casefile.BuildPhoenixURL(cfg.BaseURL, cfg.Project, traceID); got != want {
		t.Fatalf("casefile Phoenix link = %q, want %q", got, want)
	}
}

// TestRunStartupErrorRedactsDSNAndAPIKey proves the process returns a startup
// error that is safe to print to stderr: neither the malformed DSN password nor
// the configured API key may appear.
func TestRunStartupErrorRedactsDSNAndAPIKey(t *testing.T) {
	const (
		dbSecret = "startup-secret-password-fragment"
		apiKey   = "startup-api-key-0123456789-abcdef"
	)
	t.Setenv(config.EnvConfigFile, "")
	t.Setenv(config.EnvDatabaseAppURL,
		"postgres://recon_app:"+dbSecret+"@localhost:notaport/recon")
	t.Setenv(config.EnvAPIKeys, `[{"id":"ops","role":"admin","key":"`+apiKey+`"}]`)
	t.Setenv(config.EnvLogLevel, "info")

	err := run(context.Background())
	if err == nil {
		t.Fatal("run accepted a malformed database DSN")
	}
	text := err.Error()
	for _, secret := range []string{dbSecret, apiKey, "postgres://", "password="} {
		if strings.Contains(text, secret) {
			t.Fatalf("startup error leaked %q: %v", secret, err)
		}
	}
}
