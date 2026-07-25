package sort

import (
	"testing"
	"time"

	"github.com/xiy/pls/internal/entry"
)

func TestSortByName(t *testing.T) {
	ents := []entry.Entry{
		{Name: "zeta"},
		{Name: "Alpha"},
		{Name: "beta"},
	}
	Entries(ents, Options{Key: ByName})
	if ents[0].Name != "Alpha" || ents[1].Name != "beta" || ents[2].Name != "zeta" {
		t.Fatalf("unexpected order: %v %v %v", ents[0].Name, ents[1].Name, ents[2].Name)
	}
}

func TestDirsFirst(t *testing.T) {
	ents := []entry.Entry{
		{Name: "a.txt", IsDir: false},
		{Name: "zdir", IsDir: true},
		{Name: "b.txt", IsDir: false},
	}
	Entries(ents, Options{Key: ByName, DirsFirst: true})
	if !ents[0].IsDir || ents[0].Name != "zdir" {
		t.Fatalf("expected dir first, got %q", ents[0].Name)
	}
}

func TestSortBySize(t *testing.T) {
	ents := []entry.Entry{
		{Name: "big", Size: 100},
		{Name: "small", Size: 1},
	}
	Entries(ents, Options{Key: BySize})
	if ents[0].Name != "small" {
		t.Fatalf("want small first, got %s", ents[0].Name)
	}
	Entries(ents, Options{Key: BySize, Reverse: true})
	if ents[0].Name != "big" {
		t.Fatalf("want big first when reverse, got %s", ents[0].Name)
	}
}

func TestSortByTime(t *testing.T) {
	now := time.Now()
	ents := []entry.Entry{
		{Name: "new", ModTime: now},
		{Name: "old", ModTime: now.Add(-time.Hour)},
	}
	Entries(ents, Options{Key: ByTime})
	if ents[0].Name != "old" {
		t.Fatalf("want old first, got %s", ents[0].Name)
	}
}
