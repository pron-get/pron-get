package pornhub

import (
	"fmt"
	"strconv"
	"strings"
)

// Duration keeps listing results by length. Min and Max are whole minutes;
// 0 means no bound.
type Duration struct {
	Min, Max int
}

// Active reports whether the filter excludes anything.
func (d Duration) Active() bool { return d.Min > 0 || d.Max > 0 }

// Validate rejects negative bounds and a minimum above the maximum.
func (d Duration) Validate() error {
	if d.Min < 0 || d.Max < 0 {
		return fmt.Errorf("durations can't be negative")
	}
	if d.Max > 0 && d.Min > d.Max {
		return fmt.Errorf("min-duration %d is longer than max-duration %d", d.Min, d.Max)
	}
	return nil
}

// Match reports whether r is within the bounds. A result with no readable
// duration only matches an inactive filter.
func (d Duration) Match(r Result) bool {
	if !d.Active() {
		return true
	}
	secs, ok := clockSeconds(r.Duration)
	return ok && secs >= d.Min*60 && (d.Max == 0 || secs <= d.Max*60)
}

// Filter returns the results that match.
func (d Duration) Filter(rs []Result) []Result {
	var out []Result
	for _, r := range rs {
		if d.Match(r) {
			out = append(out, r)
		}
	}
	return out
}

// clockSeconds reads "1:02:03" or "12:34".
func clockSeconds(s string) (int, bool) {
	total := 0
	for _, part := range strings.Split(s, ":") {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return 0, false
		}
		total = total*60 + n
	}
	return total, true
}
