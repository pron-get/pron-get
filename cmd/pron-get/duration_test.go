package main

import (
	"testing"

	"github.com/pron-get/pron-get/internal/pornhub"
)

func TestEnvDuration(t *testing.T) {
	t.Setenv("PRON_GET_MIN_DURATION", "20")
	t.Setenv("PRON_GET_MAX_DURATION", "")
	got, err := envDuration(pornhub.Duration{}, nil)
	if err != nil || got != (pornhub.Duration{Min: 20}) {
		t.Fatalf("default = %+v, %v", got, err)
	}
	// -min-duration 0 turns the default off.
	got, err = envDuration(pornhub.Duration{}, map[string]bool{"min-duration": true})
	if err != nil || got.Active() {
		t.Fatalf("flag override = %+v, %v", got, err)
	}
	t.Setenv("PRON_GET_MIN_DURATION", "soon")
	if _, err := envDuration(pornhub.Duration{}, nil); err == nil {
		t.Fatal("expected an error for a bad value")
	}
}
