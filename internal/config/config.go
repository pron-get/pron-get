// Package config reads pron-get.conf: defaults for command-line options.
//
// One "key = value" per line; "#" starts a comment. The keys are min-duration
// and max-duration, in minutes (0 = no bound).
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pron-get/pron-get/internal/pornhub"
	"github.com/pron-get/pron-get/internal/sources"
)

// DefaultPath is pron-get.conf, next to sources.list.
func DefaultPath() string {
	return filepath.Join(filepath.Dir(sources.DefaultPath()), "pron-get.conf")
}

// Config holds what the file sets; the rest is zero.
type Config struct {
	Duration pornhub.Duration
}

// Load reads the file at path. A missing file is an empty Config.
func Load(path string) (Config, error) {
	var c Config
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line, _, _ := strings.Cut(sc.Text(), "#")
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return c, fmt.Errorf("%s: line %d: want key = value", path, n)
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		var dst *int
		switch k {
		case "min-duration":
			dst = &c.Duration.Min
		case "max-duration":
			dst = &c.Duration.Max
		default:
			return c, fmt.Errorf("%s: line %d: unknown option %q", path, n, k)
		}
		if *dst, err = strconv.Atoi(v); err != nil || *dst < 0 {
			return c, fmt.Errorf("%s: line %d: bad %s %q", path, n, k, v)
		}
	}
	return c, sc.Err()
}
