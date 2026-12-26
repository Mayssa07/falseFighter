package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/msakhraoui/falseFighter/internal/baseline"
	"github.com/msakhraoui/falseFighter/internal/differ"
	"github.com/msakhraoui/falseFighter/internal/record"
)

func TestFindDeleted(t *testing.T) {
	dir := t.TempDir()
	lab := filepath.Join(dir, "lab")
	other := filepath.Join(dir, "other")
	for _, d := range []string{lab, other} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	kept := filepath.Join(lab, "a.txt")
	if err := os.WriteFile(kept, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	// exists on disk but was not seen by the walk (e.g. unreadable)
	skipped := filepath.Join(lab, "skipped.txt")
	if err := os.WriteFile(skipped, []byte("s"), 0o644); err != nil {
		t.Fatal(err)
	}

	b := baseline.New()
	for _, p := range []string{
		kept,
		skipped,
		filepath.Join(lab, "b.txt"),
		filepath.Join(lab, "sub", "c.txt"),
		filepath.Join(dir, "lab2", "d.txt"), // shares a prefix with lab, not inside it
		filepath.Join(other, "e.txt"),       // outside the scanned roots
	} {
		b.Set(record.Record{Path: p})
	}

	seen := map[string]bool{kept: true}
	got := findDeleted(b, []string{lab + "/"}, seen)

	want := []string{filepath.Join(lab, "b.txt"), filepath.Join(lab, "sub", "c.txt")}
	if len(got) != len(want) {
		t.Fatalf("got %d changes, want %d: %+v", len(got), len(want), got)
	}
	for i, c := range got {
		if c.Type != differ.Deleted || c.Path != want[i] || c.Old == nil || c.New != nil {
			t.Errorf("change %d = %+v, want deleted %s", i, c, want[i])
		}
	}
}

func TestFindDeletedFileRoot(t *testing.T) {
	dir := t.TempDir()
	gone := filepath.Join(dir, "hostname")
	b := baseline.New()
	b.Set(record.Record{Path: gone})

	got := findDeleted(b, []string{gone}, map[string]bool{})
	if len(got) != 1 || got[0].Type != differ.Deleted || got[0].Path != gone {
		t.Fatalf("got %+v, want one deleted %s", got, gone)
	}
}
