package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreLifecycle(t *testing.T) {
	root := t.TempDir()
	s := Store{Root: root}
	dir, err := s.Prepare("abc123def")
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "v.mp4"), []byte("1234"), 0o600)
	if err := s.Save(Package{Name: "abc123def", Title: "T", File: "v.mp4", InstalledAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(root, "half00install"), 0o700) // no manifest: skipped

	ps, err := s.List()
	if err != nil || len(ps) != 1 || ps[0].Title != "T" {
		t.Fatalf("List = %+v, %v", ps, err)
	}
	if n := s.DirSize("abc123def"); n < 4 {
		t.Errorf("DirSize = %d", n)
	}
	if err := s.Remove("abc123def"); err != nil {
		t.Fatal(err)
	}
	if s.Installed("abc123def") {
		t.Error("still installed")
	}
}

func TestRemoveRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	victim := filepath.Join(filepath.Dir(root), "victim-"+filepath.Base(root))
	os.MkdirAll(victim, 0o700)
	defer os.RemoveAll(victim)
	s := Store{Root: root}
	for _, name := range []string{"../" + filepath.Base(victim), "", ".", "..", "/etc", "a/b/c/d/e"} {
		if err := s.Remove(name); !errors.Is(err, ErrBadName) {
			t.Errorf("Remove(%q) = %v", name, err)
		}
	}
	if _, err := os.Stat(victim); err != nil {
		t.Fatal("victim directory was removed")
	}
}

func TestSlug(t *testing.T) {
	cases := map[string]string{
		"Hello, World!":          "hello-world",
		"  --émoji 👀 test-- ":    "moji-test",
		"":                       "video",
		"A\"quoted\" / path\\..": "a-quoted-path",
	}
	for in, want := range cases {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRemovedMarks(t *testing.T) {
	s := Store{Root: t.TempDir()}
	if err := s.SetRemoved(true, "abc123def", "zzz999zzz"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRemoved(false, "zzz999zzz"); err != nil {
		t.Fatal(err)
	}
	r := s.Removed()
	if !r["abc123def"] || r["zzz999zzz"] || len(r) != 1 {
		t.Errorf("Removed = %v", r)
	}
	if err := s.SetRemoved(true, "../x"); !errors.Is(err, ErrBadName) {
		t.Errorf("bad name: %v", err)
	}
}

func TestParseSize(t *testing.T) {
	for in, want := range map[string]int64{"300G": 300 << 30, "1.5T": 3 << 39, "500m": 500 << 20, "10KiB": 10 << 10, "42": 42} {
		if got, err := ParseSize(in); err != nil || got != want {
			t.Errorf("ParseSize(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "abc", "-5G"} {
		if _, err := ParseSize(in); err == nil {
			t.Errorf("ParseSize(%q) should fail", in)
		}
	}
}

func TestPrunePlan(t *testing.T) {
	s := Store{Root: t.TempDir()}
	now := time.Now()
	for i, n := range []string{"oldest0001", "middle0001", "newest0001"} {
		dir, _ := s.Prepare(n)
		os.WriteFile(filepath.Join(dir, "v.mp4"), make([]byte, 100), 0o600)
		s.Save(Package{Name: n, File: "v.mp4", InstalledAt: now.Add(time.Duration(i) * time.Hour)})
	}
	one := s.DirSize("oldest0001") // all three are the same size
	names, freed, total, err := s.PrunePlan(3*one-1, nil)
	if err != nil || total != 3*one || freed != one || len(names) != 1 || names[0] != "oldest0001" {
		t.Fatalf("PrunePlan = %v %d %d %v", names, freed, total, err)
	}
	names, _, _, _ = s.PrunePlan(one, map[string]bool{"oldest0001": true})
	if len(names) != 2 || names[0] != "middle0001" || names[1] != "newest0001" {
		t.Fatalf("keep not honoured: %v", names)
	}
	if names, _, _, _ = s.PrunePlan(1<<30, nil); len(names) != 0 {
		t.Fatalf("under cap should prune nothing: %v", names)
	}
}
