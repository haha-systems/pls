package gitstatus

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
)

// Status is a simplified git status letter for display.
type Status byte

const (
	None      Status = 0
	Modified  Status = 'M'
	Added     Status = 'A'
	Deleted   Status = 'D'
	Renamed   Status = 'R'
	Copied    Status = 'C'
	Unmerged  Status = 'U'
	Untracked Status = '?'
	Ignored   Status = '!'
)

func (s Status) String() string {
	if s == None {
		return ""
	}
	return string(s)
}

// Map is path (absolute or clean relative to repo root) → status.
type Map map[string]Status

// Repo holds git status for a working tree.
type Repo struct {
	Root string
	ByPath Map
}

// Detect returns repo status for any path inside a work tree, or nil if not a repo / no git.
func Detect(path string) *Repo {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil
	}
	// Resolve to a directory for -C
	dir := abs
	if fi, err := osStat(abs); err == nil && !fi.IsDir() {
		dir = filepath.Dir(abs)
	}

	root, err := gitOutput(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil
	}
	root = strings.TrimSpace(root)
	if root == "" {
		return nil
	}

	out, err := gitOutputBytes(root, "status", "--porcelain=v1", "-z", "--untracked-files=normal")
	if err != nil {
		return &Repo{Root: root, ByPath: Map{}}
	}

	return &Repo{Root: root, ByPath: parsePorcelainZ(root, out)}
}

// StatusOf returns the status for an absolute path.
func (r *Repo) StatusOf(absPath string) Status {
	if r == nil || r.ByPath == nil {
		return None
	}
	absPath = filepath.Clean(absPath)
	if s, ok := r.ByPath[absPath]; ok {
		return s
	}
	// Try relative form
	rel, err := filepath.Rel(r.Root, absPath)
	if err == nil {
		if s, ok := r.ByPath[filepath.Join(r.Root, rel)]; ok {
			return s
		}
		if s, ok := r.ByPath[rel]; ok {
			return s
		}
	}
	// Directory: if any child is dirty, mark modified lightly
	prefix := absPath + string(filepath.Separator)
	for p, s := range r.ByPath {
		if strings.HasPrefix(p, prefix) || strings.HasPrefix(filepath.Join(r.Root, p)+string(filepath.Separator), prefix) {
			if s != None && s != Ignored {
				return Modified
			}
		}
	}
	return None
}

func parsePorcelainZ(root string, data []byte) Map {
	m := Map{}
	// format: XY SP path NUL  or  XY SP path NUL path2 NUL for renames
	i := 0
	for i < len(data) {
		if i+3 > len(data) {
			break
		}
		x := data[i]
		y := data[i+1]
		// skip "XY "
		i += 3
		pathBytes, next := readZ(data, i)
		i = next
		path := string(pathBytes)
		// rename/copy may have second path
		if (x == 'R' || x == 'C' || y == 'R' || y == 'C') && i < len(data) {
			// first path is destination in -z? porcelain -z: for rename, from\0to\0
			// Actually: XY SPACE path NUL [path2 NUL]
			// For renames path is the original and path2 is new, or vice versa depending on version.
			path2, next2 := readZ(data, i)
			i = next2
			// prefer the current name (path2 for rename)
			if len(path2) > 0 {
				path = string(path2)
			}
		}
		st := pickStatus(x, y)
		if st == None {
			continue
		}
		// normalize path
		path = strings.TrimSuffix(path, "/")
		abs := path
		if !filepath.IsAbs(path) {
			abs = filepath.Join(root, path)
		}
		abs = filepath.Clean(abs)
		// keep "worst" / first interesting
		if prev, ok := m[abs]; !ok || moreInteresting(st, prev) {
			m[abs] = st
		}
	}
	return m
}

func readZ(data []byte, i int) ([]byte, int) {
	j := bytes.IndexByte(data[i:], 0)
	if j < 0 {
		return data[i:], len(data)
	}
	return data[i : i+j], i + j + 1
}

func pickStatus(x, y byte) Status {
	// untracked / ignored
	if x == '?' && y == '?' {
		return Untracked
	}
	if x == '!' && y == '!' {
		return Ignored
	}
	// prefer unmerged
	if x == 'U' || y == 'U' || (x == 'A' && y == 'A') || (x == 'D' && y == 'D') {
		return Unmerged
	}
	// worktree takes precedence for display when both set, else index
	for _, c := range []byte{y, x} {
		switch c {
		case 'M':
			return Modified
		case 'A':
			return Added
		case 'D':
			return Deleted
		case 'R':
			return Renamed
		case 'C':
			return Copied
		case 'U':
			return Unmerged
		}
	}
	return None
}

func moreInteresting(a, b Status) bool {
	rank := func(s Status) int {
		switch s {
		case Unmerged:
			return 6
		case Deleted:
			return 5
		case Modified:
			return 4
		case Added:
			return 3
		case Renamed, Copied:
			return 2
		case Untracked:
			return 1
		case Ignored:
			return 0
		default:
			return -1
		}
	}
	return rank(a) > rank(b)
}

func gitOutput(dir string, args ...string) (string, error) {
	b, err := gitOutputBytes(dir, args...)
	return string(b), err
}

func gitOutputBytes(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return stdout.Bytes(), nil
}

// osStat is a seam for tests.
var osStat = func(name string) (interface{ IsDir() bool }, error) {
	return osStatImpl(name)
}
