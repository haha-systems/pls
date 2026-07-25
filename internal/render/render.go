package render

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
	"github.com/xiy/pls/internal/entry"
	"github.com/xiy/pls/internal/format"
	"github.com/xiy/pls/internal/gitstatus"
	"github.com/xiy/pls/internal/style"
)

// Config controls one-shot rendering.
type Config struct {
	Long       bool
	OneColumn  bool
	Tree       bool
	HumanSize  bool
	TimeStyle  format.TimeStyle
	Theme      style.Theme
	Git        *gitstatus.Repo
	ShowGit    bool
	Hyperlink  bool
	Now        time.Time
	Width      int // terminal width for grid; 0 = 80
	Header     bool
	Recursive  bool
	Level      int // tree/recurse max depth; 0 unlimited
}

// Write prints entries for a single directory heading.
func Write(w io.Writer, dir string, entries []entry.Entry, cfg Config) error {
	if cfg.Now.IsZero() {
		cfg.Now = time.Now()
	}
	if cfg.Width <= 0 {
		cfg.Width = 80
	}

	if cfg.Header {
		if err := writeHeader(w, dir, entries, cfg); err != nil {
			return err
		}
	}

	if cfg.Long || cfg.OneColumn || !style.StdoutIsTTY() {
		return writeList(w, entries, cfg)
	}
	return writeGrid(w, entries, cfg)
}

// WriteTree renders a tree listing.
func WriteTree(w io.Writer, root string, nodes []entry.TreeNode, cfg Config) error {
	if cfg.Now.IsZero() {
		cfg.Now = time.Now()
	}
	if cfg.Header {
		// flatten count
		var flat []entry.Entry
		var walk func([]entry.TreeNode)
		walk = func(ns []entry.TreeNode) {
			for _, n := range ns {
				flat = append(flat, n.Entry)
				walk(n.Children)
			}
		}
		walk(nodes)
		if err := writeHeader(w, root, flat, cfg); err != nil {
			return err
		}
	}
	return writeTreeNodes(w, nodes, "", true, cfg)
}

func writeHeader(w io.Writer, dir string, entries []entry.Entry, cfg Config) error {
	dirs, files, total := entry.Summary(entries)
	display := dir
	if home, err := os.UserHomeDir(); err == nil {
		if strings.HasPrefix(dir, home) {
			display = "~" + dir[len(home):]
		}
	}
	meta := fmt.Sprintf("%d dirs · %d files · %s", dirs, files, format.Size(total, cfg.HumanSize))
	line := cfg.Theme.Header.Render(display) + "  " + cfg.Theme.Muted.Render(meta)
	_, err := fmt.Fprintln(w, line)
	return err
}

func writeList(w io.Writer, entries []entry.Entry, cfg Config) error {
	// measure columns for long format
	var maxOwner, maxGroup, maxSize, maxTime, maxNlink int
	if cfg.Long {
		for _, e := range entries {
			if len(e.Owner) > maxOwner {
				maxOwner = len(e.Owner)
			}
			if len(e.Group) > maxGroup {
				maxGroup = len(e.Group)
			}
			sz := format.Size(e.Size, cfg.HumanSize)
			if len(sz) > maxSize {
				maxSize = len(sz)
			}
			ts := format.Time(e.ModTime, cfg.Now, cfg.TimeStyle)
			if runewidth.StringWidth(ts) > maxTime {
				maxTime = runewidth.StringWidth(ts)
			}
			n := fmt.Sprintf("%d", e.Nlink)
			if len(n) > maxNlink {
				maxNlink = len(n)
			}
		}
	}

	for _, e := range entries {
		line := formatRow(e, cfg, maxOwner, maxGroup, maxSize, maxTime, maxNlink, "")
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}

func formatRow(e entry.Entry, cfg Config, maxOwner, maxGroup, maxSize, maxTime, maxNlink int, treePrefix string) string {
	th := cfg.Theme
	var b strings.Builder

	if treePrefix != "" {
		b.WriteString(th.Tree.Render(treePrefix))
	}

	icon := th.Icon(e)
	if icon != "" {
		b.WriteString(icon)
		b.WriteString(" ")
	}

	if cfg.Long {
		b.WriteString(th.Muted.Render(format.Mode(e.Mode)))
		b.WriteString(" ")
		b.WriteString(th.Muted.Render(padLeft(fmt.Sprintf("%d", e.Nlink), maxNlink)))
		b.WriteString(" ")
		b.WriteString(th.Muted.Render(padRight(e.Owner, maxOwner)))
		b.WriteString(" ")
		b.WriteString(th.Muted.Render(padRight(e.Group, maxGroup)))
		b.WriteString(" ")
		b.WriteString(th.Muted.Render(padLeft(format.Size(e.Size, cfg.HumanSize), maxSize)))
		b.WriteString(" ")
		b.WriteString(th.Muted.Render(padRight(format.Time(e.ModTime, cfg.Now, cfg.TimeStyle), maxTime)))
		b.WriteString(" ")
	}

	name := e.DisplayName()
	styled := th.KindStyle(e.Kind).Render(name)
	if cfg.Hyperlink && e.Path != "" {
		styled = hyperlink(fileURI(e.Path), styled)
	}
	b.WriteString(styled)

	if e.IsSymlink && e.LinkTarget != "" {
		b.WriteString(th.Muted.Render(" → "))
		b.WriteString(th.Symlink.Render(e.LinkTarget))
	}

	if cfg.ShowGit && cfg.Git != nil {
		st := cfg.Git.StatusOf(e.Path)
		if st != gitstatus.None {
			b.WriteString("  ")
			b.WriteString(th.GitStyle(st).Render(st.String()))
		}
	}

	return b.String()
}

func writeGrid(w io.Writer, entries []entry.Entry, cfg Config) error {
	if len(entries) == 0 {
		return nil
	}
	// Build display cells
	type cell struct {
		text  string
		width int
	}
	cells := make([]cell, len(entries))
	maxW := 0
	for i, e := range entries {
		icon := cfg.Theme.Icon(e)
		name := e.DisplayName()
		// git letter adds width
		gitExtra := 0
		var gitStr string
		if cfg.ShowGit && cfg.Git != nil {
			if st := cfg.Git.StatusOf(e.Path); st != gitstatus.None {
				gitStr = " " + st.String()
				gitExtra = runewidth.StringWidth(gitStr)
			}
		}
		styledName := cfg.Theme.KindStyle(e.Kind).Render(name)
		if cfg.Hyperlink && e.Path != "" {
			styledName = hyperlink(fileURI(e.Path), styledName)
		}
		text := styledName
		if icon != "" {
			text = icon + " " + styledName
		}
		if gitStr != "" {
			st := cfg.Git.StatusOf(e.Path)
			text += cfg.Theme.GitStyle(st).Render(gitStr)
		}
		width := runewidth.StringWidth(icon)
		if icon != "" {
			width += 1
		}
		width += runewidth.StringWidth(name) + gitExtra
		cells[i] = cell{text: text, width: width}
		if width > maxW {
			maxW = width
		}
	}

	colWidth := maxW + 2
	if colWidth < 1 {
		colWidth = 1
	}
	cols := cfg.Width / colWidth
	if cols < 1 || cfg.OneColumn {
		cols = 1
	}
	rows := (len(cells) + cols - 1) / cols

	// column-major like ls
	for r := 0; r < rows; r++ {
		var line strings.Builder
		for c := 0; c < cols; c++ {
			idx := c*rows + r
			if idx >= len(cells) {
				continue
			}
			cell := cells[idx]
			line.WriteString(cell.text)
			pad := colWidth - cell.width
			if c < cols-1 && pad > 0 {
				line.WriteString(strings.Repeat(" ", pad))
			}
		}
		if _, err := fmt.Fprintln(w, line.String()); err != nil {
			return err
		}
	}
	return nil
}

func writeTreeNodes(w io.Writer, nodes []entry.TreeNode, prefix string, cfgRoot bool, cfg Config) error {
	for i, n := range nodes {
		last := i == len(nodes)-1
		branch := "├── "
		nextPrefix := prefix + "│   "
		if last {
			branch = "└── "
			nextPrefix = prefix + "    "
		}
		// measure not needed for simple tree long-ish
		line := formatRow(n.Entry, cfg, 0, 0, 0, 0, 0, prefix+branch)
		// When long is false, formatRow only has icon+name — good.
		// Fix padding: for tree non-long, don't pad empty long fields — formatRow already handles.
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
		if len(n.Children) > 0 {
			if err := writeTreeNodes(w, n.Children, nextPrefix, false, cfg); err != nil {
				return err
			}
		}
	}
	return nil
}

func padLeft(s string, n int) string {
	w := runewidth.StringWidth(s)
	if w >= n {
		return s
	}
	return strings.Repeat(" ", n-w) + s
}

func padRight(s string, n int) string {
	w := runewidth.StringWidth(s)
	if w >= n {
		return s
	}
	return s + strings.Repeat(" ", n-w)
}

// TerminalWidth returns stdout width or a sensible default.
func TerminalWidth() int {
	if !style.StdoutIsTTY() {
		return 80
	}
	if cols := os.Getenv("COLUMNS"); cols != "" {
		var n int
		if _, err := fmt.Sscanf(cols, "%d", &n); err == nil && n > 0 {
			return n
		}
	}
	return termWidth()
}

// CleanPath for headers.
func CleanPath(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return abs
}
