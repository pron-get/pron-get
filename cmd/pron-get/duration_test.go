package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pron-get/pron-get/internal/pornhub"
)

func TestDefaultDuration(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // ignore the real pron-get.conf
	t.Setenv("PRON_GET_MIN_DURATION", "20")
	t.Setenv("PRON_GET_MAX_DURATION", "")
	got, err := defaultDuration(pornhub.Duration{}, nil)
	if err != nil || got != (pornhub.Duration{Min: 20}) {
		t.Fatalf("default = %+v, %v", got, err)
	}
	// -min-duration 0 turns the default off.
	got, err = defaultDuration(pornhub.Duration{}, map[string]bool{"min-duration": true})
	if err != nil || got.Active() {
		t.Fatalf("flag override = %+v, %v", got, err)
	}
	t.Setenv("PRON_GET_MIN_DURATION", "soon")
	if _, err := defaultDuration(pornhub.Duration{}, nil); err == nil {
		t.Fatal("expected an error for a bad value")
	}
}

// Flags win over the environment, which wins over pron-get.conf.
func TestDurationPrecedence(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PRON_GET_MIN_DURATION", "")
	t.Setenv("PRON_GET_MAX_DURATION", "")
	if err := os.MkdirAll(filepath.Join(dir, "pron-get"), 0o700); err != nil {
		t.Fatal(err)
	}
	conf := []byte("min-duration = 20\nmax-duration = 60\n")
	if err := os.WriteFile(filepath.Join(dir, "pron-get", "pron-get.conf"), conf, 0o600); err != nil {
		t.Fatal(err)
	}
	check := func(d pornhub.Duration, set map[string]bool, want pornhub.Duration) {
		t.Helper()
		if got, err := defaultDuration(d, set); err != nil || got != want {
			t.Errorf("got %+v, %v; want %+v", got, err, want)
		}
	}
	check(pornhub.Duration{}, nil, pornhub.Duration{Min: 20, Max: 60})
	t.Setenv("PRON_GET_MIN_DURATION", "30")
	check(pornhub.Duration{}, nil, pornhub.Duration{Min: 30, Max: 60})
	check(pornhub.Duration{}, map[string]bool{"min-duration": true}, pornhub.Duration{Max: 60})
}
