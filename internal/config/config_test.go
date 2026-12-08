package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pron-get/pron-get/internal/pornhub"
)

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pron-get.conf")
	if c, err := Load(path); err != nil || c != (Config{}) {
		t.Fatalf("missing file = %+v, %v", c, err)
	}
	write := func(s string) {
		if err := os.WriteFile(path, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("# defaults\n\nmin-duration = 20  # minutes\nmax-duration=60\n")
	c, err := Load(path)
	if want := (pornhub.Duration{Min: 20, Max: 60}); err != nil || c.Duration != want {
		t.Fatalf("Load = %+v, %v", c, err)
	}
	for _, bad := range []string{"min-duration 20", "colour = red", "min-duration = -1", "max-duration = long"} {
		write(bad)
		if _, err := Load(path); err == nil {
			t.Errorf("%q: expected an error", bad)
		}
	}
}
