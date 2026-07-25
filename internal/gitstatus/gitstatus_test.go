package gitstatus

import (
	"path/filepath"
	"testing"
)

func TestParsePorcelainZ(t *testing.T) {
	root := "/repo"
	// M  file.go\0 ?? new.txt\0
	data := []byte("M  file.go\x00?? new.txt\x00 A added.go\x00")
	m := parsePorcelainZ(root, data)

	if m[filepath.Join(root, "file.go")] != Modified {
		t.Errorf("file.go status = %v, want M", m[filepath.Join(root, "file.go")])
	}
	if m[filepath.Join(root, "new.txt")] != Untracked {
		t.Errorf("new.txt status = %v, want ?", m[filepath.Join(root, "new.txt")])
	}
	if m[filepath.Join(root, "added.go")] != Added {
		t.Errorf("added.go status = %v, want A", m[filepath.Join(root, "added.go")])
	}
}
