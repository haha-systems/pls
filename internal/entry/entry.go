package entry

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Kind classifies an entry for styling/icons.
type Kind int

const (
	KindFile Kind = iota
	KindDir
	KindSymlink
	KindBrokenSymlink
	KindExecutable
	KindArchive
	KindImage
	KindMedia
	KindCode
	KindSocket
	KindPipe
	KindDevice
)

// Entry is a filesystem listing row.
type Entry struct {
	Name       string
	Path       string // absolute or joined path
	Mode       os.FileMode
	Size       int64
	ModTime    time.Time
	IsDir      bool
	IsSymlink  bool
	LinkTarget string
	Nlink      uint64
	Owner      string
	Group      string
	Kind       Kind
	Hidden     bool
	// Err is set when this path could not be fully stated (shown as a warning row).
	Err error
}

// Options control directory reading.
type Options struct {
	All       bool // include hidden (and . .. when true with dots)
	AlmostAll bool // include hidden except . and ..
	Directory bool // list directory itself, not contents
}

// Read lists a path. If path is a directory and Directory is false, lists contents.
func Read(path string, opts Options) ([]Entry, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	info, err := os.Lstat(abs)
	if err != nil {
		return nil, err
	}

	if opts.Directory || !info.IsDir() {
		e, err := fromInfo(filepath.Dir(abs), info)
		if err != nil {
			return nil, err
		}
		// Prefer the path argument as display name when listing a single target.
		e.Name = filepath.Base(path)
		if path == "." || path == "./" {
			e.Name = "."
		}
		e.Path = abs
		return []Entry{e}, nil
	}

	f, err := os.Open(abs)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	infos, err := f.Readdir(-1)
	if err != nil {
		return nil, err
	}

	out := make([]Entry, 0, len(infos))
	for _, fi := range infos {
		name := fi.Name()
		hidden := strings.HasPrefix(name, ".")
		if hidden && !opts.All && !opts.AlmostAll {
			continue
		}
		if (name == "." || name == "..") && !opts.All {
			continue
		}
		e, err := fromInfo(abs, fi)
		if err != nil {
			out = append(out, Entry{Name: name, Path: filepath.Join(abs, name), Err: err, Hidden: hidden})
			continue
		}
		e.Hidden = hidden
		out = append(out, e)
	}
	return out, nil
}

// ReadTree walks a directory tree up to maxDepth levels below root (0 = unlimited).
// depth 0 is the root's immediate children when listing root contents.
func ReadTree(root string, opts Options, maxDepth int) ([]TreeNode, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	return readTreeLevel(abs, opts, 0, maxDepth)
}

// TreeNode is an entry plus children for tree rendering.
type TreeNode struct {
	Entry    Entry
	Children []TreeNode
}

func readTreeLevel(dir string, opts Options, depth, maxDepth int) ([]TreeNode, error) {
	entries, err := Read(dir, opts)
	if err != nil {
		return nil, err
	}
	nodes := make([]TreeNode, 0, len(entries))
	for _, e := range entries {
		n := TreeNode{Entry: e}
		if e.IsDir && !e.IsSymlink && (maxDepth == 0 || depth+1 < maxDepth) {
			kids, err := readTreeLevel(e.Path, opts, depth+1, maxDepth)
			if err != nil {
				// keep dir, empty children
				n.Entry.Err = err
			} else {
				n.Children = kids
			}
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

func fromInfo(parent string, fi fs.FileInfo) (Entry, error) {
	name := fi.Name()
	path := filepath.Join(parent, name)
	e := Entry{
		Name:    name,
		Path:    path,
		Mode:    fi.Mode(),
		Size:    fi.Size(),
		ModTime: fi.ModTime(),
		IsDir:   fi.IsDir(),
	}

	fillMeta(&e, fi)

	if fi.Mode()&os.ModeSymlink != 0 {
		e.IsSymlink = true
		target, err := os.Readlink(path)
		if err == nil {
			e.LinkTarget = target
		}
		// Resolve for kind / broken detection
		if targetInfo, err := os.Stat(path); err != nil {
			e.Kind = KindBrokenSymlink
		} else {
			e.IsDir = targetInfo.IsDir()
			e.Kind = KindSymlink
		}
	} else {
		e.Kind = classify(e)
	}

	return e, nil
}

func classify(e Entry) Kind {
	m := e.Mode
	switch m.Type() {
	case os.ModeDir:
		return KindDir
	case os.ModeSymlink:
		return KindSymlink
	case os.ModeSocket:
		return KindSocket
	case os.ModeNamedPipe:
		return KindPipe
	case os.ModeDevice:
		return KindDevice
	}
	if m&0o111 != 0 {
		return KindExecutable
	}
	base := strings.ToLower(e.Name)
	switch base {
	case "makefile", "dockerfile", "go.mod", "go.sum", "gemfile", "rakefile", "cargo.toml", "package.json":
		return KindCode
	}
	ext := strings.ToLower(filepath.Ext(e.Name))
	switch ext {
	case ".zip", ".tar", ".gz", ".tgz", ".bz2", ".xz", ".7z", ".rar", ".zst":
		return KindArchive
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico", ".bmp", ".heic":
		return KindImage
	case ".mp3", ".wav", ".flac", ".ogg", ".mp4", ".mkv", ".mov", ".avi", ".webm":
		return KindMedia
	case ".go", ".rs", ".py", ".js", ".ts", ".tsx", ".jsx", ".java", ".c", ".h", ".cpp", ".rb", ".zig",
		".swift", ".kt", ".scala", ".php", ".sh", ".bash", ".zsh", ".fish", ".lua", ".ex", ".exs",
		".toml", ".yaml", ".yml", ".json", ".md", ".css", ".html", ".sql", ".vue", ".svelte",
		".mod", ".sum", ".nix", ".tf", ".hcl":
		return KindCode
	}
	return KindFile
}

// DisplayName returns the name with a trailing slash for directories.
func (e Entry) DisplayName() string {
	if e.IsDir && !e.IsSymlink {
		return e.Name + "/"
	}
	return e.Name
}

// Summary counts dirs/files and totals sizes (non-dir file sizes).
func Summary(entries []Entry) (dirs, files int, total int64) {
	for _, e := range entries {
		if e.IsDir && !e.IsSymlink {
			dirs++
		} else {
			files++
			total += e.Size
		}
	}
	return dirs, files, total
}

// WalkRecursive lists path and, for each directory, recursively lists with a heading.
// maxDepth 0 = unlimited (depth counts directory levels from start).
func WalkRecursive(path string, opts Options, maxDepth int, fn func(dir string, entries []Entry) error) error {
	return walkRec(path, opts, 0, maxDepth, fn)
}

func walkRec(path string, opts Options, depth, maxDepth int, fn func(dir string, entries []Entry) error) error {
	entries, err := Read(path, opts)
	if err != nil {
		return err
	}
	if err := fn(path, entries); err != nil {
		return err
	}
	if maxDepth > 0 && depth+1 >= maxDepth {
		return nil
	}
	for _, e := range entries {
		if e.IsDir && !e.IsSymlink {
			if err := walkRec(e.Path, opts, depth+1, maxDepth, fn); err != nil {
				// continue on permission errors
				fmt.Fprintf(os.Stderr, "pls: %v\n", err)
			}
		}
	}
	return nil
}
