package pornhub

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDurationMatch(t *testing.T) {
	d := Duration{Min: 10, Max: 20}
	for in, want := range map[string]bool{
		"9:59": false, "10:00": true, "20:00": true, "20:01": false,
		"1:00:00": false, "": false,
	} {
		if got := d.Match(Result{Duration: in}); got != want {
			t.Errorf("Match(%q) = %v, want %v", in, got, want)
		}
	}
	if !(Duration{}).Match(Result{}) {
		t.Error("an inactive filter must match everything")
	}
}

// A page with no match must not end the listing, and a filter that never
// matches must stop at maxFilterPages.
func TestListDurationFilter(t *testing.T) {
	pages := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages++
		n := 1
		fmt.Sscan(r.URL.Query().Get("page"), &n)
		length := "5:00"
		if n == 3 {
			length = "25:00"
		}
		fmt.Fprintf(w, `<ul><li data-video-vkey="abc%d"><a href="/view_video.php?viewkey=abc%d" title="t%d">t</a><var class="duration">%s</var></li></ul><li class="page_next">`, n, n, n, length)
	}))
	defer srv.Close()
	c := &Client{HTTP: srv.Client(), Base: srv.URL}

	rs, err := c.List(context.Background(), "/video/search?search=x", 1, Duration{Min: 20}, nil)
	if err != nil || len(rs) != 1 || rs[0].ID != "abc3" {
		t.Fatalf("List = %+v, %v", rs, err)
	}

	pages = 0
	rs, err = c.List(context.Background(), "/video/search?search=x", 1, Duration{Min: 90}, nil)
	if err != nil || len(rs) != 0 || pages != maxFilterPages {
		t.Fatalf("List = %+v, %v after %d pages", rs, err, pages)
	}
}
