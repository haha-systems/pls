package sort

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/xiy/pls/internal/entry"
)

// Key is the primary sort key.
type Key int

const (
	ByName Key = iota
	BySize
	ByTime
	ByExt
	ByNone
)

// ParseKey maps --sort flag values.
func ParseKey(s string) (Key, error) {
	switch strings.ToLower(s) {
	case "", "name":
		return ByName, nil
	case "size":
		return BySize, nil
	case "time", "mtime", "modified":
		return ByTime, nil
	case "ext", "extension":
		return ByExt, nil
	case "none":
		return ByNone, nil
	default:
		return ByName, errUnknown(s)
	}
}

type unknownKey string

func (e unknownKey) Error() string {
	return "unknown sort key \"" + string(e) + "\" (want name|size|time|ext|none)"
}

func errUnknown(s string) error { return unknownKey(s) }

// Options control sorting.
type Options struct {
	Key       Key
	Reverse   bool
	DirsFirst bool
}

// Entries sorts a slice of entries in place.
func Entries(entries []entry.Entry, opts Options) {
	if opts.Key == ByNone && !opts.DirsFirst {
		if opts.Reverse {
			for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
				entries[i], entries[j] = entries[j], entries[i]
			}
		}
		return
	}

	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if opts.DirsFirst {
			aDir := a.IsDir && !a.IsSymlink
			bDir := b.IsDir && !b.IsSymlink
			if aDir != bDir {
				// Directories always lead; reverse only affects within-group order.
				return aDir
			}
		}
		cmp := compare(a, b, opts.Key)
		if opts.Reverse {
			return cmp > 0
		}
		return cmp < 0
	})
}

// TreeNodes sorts a tree (and each level of children) in place.
func TreeNodes(nodes []entry.TreeNode, opts Options) {
	if len(nodes) == 0 {
		return
	}
	// Sort this level via Entry order.
	ents := make([]entry.Entry, len(nodes))
	for i, n := range nodes {
		ents[i] = n.Entry
	}
	Entries(ents, opts)
	// Reorder nodes to match; rebuild by name+path map
	byPath := make(map[string]entry.TreeNode, len(nodes))
	for _, n := range nodes {
		byPath[n.Entry.Path] = n
	}
	for i, e := range ents {
		n := byPath[e.Path]
		n.Entry = e
		TreeNodes(n.Children, opts)
		nodes[i] = n
	}
}

func compare(a, b entry.Entry, key Key) int {
	switch key {
	case BySize:
		if a.Size != b.Size {
			if a.Size < b.Size {
				return -1
			}
			return 1
		}
	case ByTime:
		if !a.ModTime.Equal(b.ModTime) {
			if a.ModTime.Before(b.ModTime) {
				return -1
			}
			return 1
		}
	case ByExt:
		ae := strings.ToLower(filepath.Ext(a.Name))
		be := strings.ToLower(filepath.Ext(b.Name))
		if ae != be {
			return strings.Compare(ae, be)
		}
	case ByNone:
		return 0
	}
	// name (case-insensitive, natural-ish)
	return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
}
