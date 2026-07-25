package style

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
	"github.com/xiy/pls/internal/entry"
	"github.com/xiy/pls/internal/gitstatus"
)

// AutoFlag is auto|always|never.
type AutoFlag int

const (
	Auto AutoFlag = iota
	Always
	Never
)

// ParseAutoFlag maps flag strings.
func ParseAutoFlag(s string) (AutoFlag, error) {
	switch strings.ToLower(s) {
	case "auto", "":
		return Auto, nil
	case "always", "on", "true", "1", "yes":
		return Always, nil
	case "never", "off", "false", "0", "no":
		return Never, nil
	default:
		return Auto, errFlag(s)
	}
}

type flagErr string

func (e flagErr) Error() string {
	return "want auto|always|never, got \"" + string(e) + "\""
}

func errFlag(s string) error { return flagErr(s) }

func (f AutoFlag) Enabled(tty bool) bool {
	switch f {
	case Always:
		return true
	case Never:
		return false
	default:
		return tty
	}
}

// Theme holds lipgloss styles for the listing.
type Theme struct {
	Color  bool
	Icons  bool
	Header lipgloss.Style
	Muted  lipgloss.Style
	// per-kind
	Dir      lipgloss.Style
	File     lipgloss.Style
	Symlink  lipgloss.Style
	Broken   lipgloss.Style
	Exec     lipgloss.Style
	Archive  lipgloss.Style
	Image    lipgloss.Style
	Media    lipgloss.Style
	Code     lipgloss.Style
	Special  lipgloss.Style
	GitM     lipgloss.Style
	GitA     lipgloss.Style
	GitD     lipgloss.Style
	GitU     lipgloss.Style
	GitQ     lipgloss.Style
	GitIgn   lipgloss.Style
	GitOther lipgloss.Style
	Tree     lipgloss.Style
}

// New builds a theme. When color is false, styles are plain.
func New(color, icons bool) Theme {
	t := Theme{Color: color, Icons: icons}
	if !color {
		t.Header = lipgloss.NewStyle()
		t.Muted = lipgloss.NewStyle()
		t.Dir = lipgloss.NewStyle()
		t.File = lipgloss.NewStyle()
		t.Symlink = lipgloss.NewStyle()
		t.Broken = lipgloss.NewStyle()
		t.Exec = lipgloss.NewStyle()
		t.Archive = lipgloss.NewStyle()
		t.Image = lipgloss.NewStyle()
		t.Media = lipgloss.NewStyle()
		t.Code = lipgloss.NewStyle()
		t.Special = lipgloss.NewStyle()
		t.GitM = lipgloss.NewStyle()
		t.GitA = lipgloss.NewStyle()
		t.GitD = lipgloss.NewStyle()
		t.GitU = lipgloss.NewStyle()
		t.GitQ = lipgloss.NewStyle()
		t.GitIgn = lipgloss.NewStyle()
		t.GitOther = lipgloss.NewStyle()
		t.Tree = lipgloss.NewStyle()
		return t
	}

	// Soft Charm-ish adaptive palette
	accent := lipgloss.AdaptiveColor{Light: "#7C3AED", Dark: "#C4B5FD"}
	muted := lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#9CA3AF"}
	blue := lipgloss.AdaptiveColor{Light: "#2563EB", Dark: "#7DD3FC"}
	cyan := lipgloss.AdaptiveColor{Light: "#0891B2", Dark: "#67E8F9"}
	green := lipgloss.AdaptiveColor{Light: "#059669", Dark: "#6EE7B7"}
	yellow := lipgloss.AdaptiveColor{Light: "#D97706", Dark: "#FCD34D"}
	magenta := lipgloss.AdaptiveColor{Light: "#C026D3", Dark: "#F0ABFC"}
	pink := lipgloss.AdaptiveColor{Light: "#DB2777", Dark: "#FDA4AF"}
	red := lipgloss.AdaptiveColor{Light: "#DC2626", Dark: "#FCA5A5"}
	violet := lipgloss.AdaptiveColor{Light: "#7C3AED", Dark: "#A78BFA"}
	fg := lipgloss.AdaptiveColor{Light: "#1F2937", Dark: "#E5E7EB"}

	t.Header = lipgloss.NewStyle().Foreground(accent).Bold(true)
	t.Muted = lipgloss.NewStyle().Foreground(muted)
	t.Dir = lipgloss.NewStyle().Foreground(blue).Bold(true)
	t.File = lipgloss.NewStyle().Foreground(fg)
	t.Symlink = lipgloss.NewStyle().Foreground(cyan)
	t.Broken = lipgloss.NewStyle().Foreground(red).Bold(true)
	t.Exec = lipgloss.NewStyle().Foreground(green).Bold(true)
	t.Archive = lipgloss.NewStyle().Foreground(yellow)
	t.Image = lipgloss.NewStyle().Foreground(magenta)
	t.Media = lipgloss.NewStyle().Foreground(pink)
	t.Code = lipgloss.NewStyle().Foreground(violet)
	t.Special = lipgloss.NewStyle().Foreground(yellow).Bold(true)
	t.GitM = lipgloss.NewStyle().Foreground(yellow).Bold(true)
	t.GitA = lipgloss.NewStyle().Foreground(green).Bold(true)
	t.GitD = lipgloss.NewStyle().Foreground(red).Bold(true)
	t.GitU = lipgloss.NewStyle().Foreground(red).Bold(true)
	t.GitQ = lipgloss.NewStyle().Foreground(muted)
	t.GitIgn = lipgloss.NewStyle().Foreground(muted).Faint(true)
	t.GitOther = lipgloss.NewStyle().Foreground(cyan)
	t.Tree = lipgloss.NewStyle().Foreground(muted)
	return t
}

// KindStyle returns the style for an entry kind.
func (t Theme) KindStyle(k entry.Kind) lipgloss.Style {
	switch k {
	case entry.KindDir:
		return t.Dir
	case entry.KindSymlink:
		return t.Symlink
	case entry.KindBrokenSymlink:
		return t.Broken
	case entry.KindExecutable:
		return t.Exec
	case entry.KindArchive:
		return t.Archive
	case entry.KindImage:
		return t.Image
	case entry.KindMedia:
		return t.Media
	case entry.KindCode:
		return t.Code
	case entry.KindSocket, entry.KindPipe, entry.KindDevice:
		return t.Special
	default:
		return t.File
	}
}

// Icon returns a glyph for the entry.
func (t Theme) Icon(e entry.Entry) string {
	if !t.Icons {
		return ""
	}
	// Prefer Nerd Font; emoji-ish fallbacks are still readable.
	switch e.Kind {
	case entry.KindDir:
		return "󰉋"
	case entry.KindSymlink:
		return "󰌹"
	case entry.KindBrokenSymlink:
		return "󰌻"
	case entry.KindExecutable:
		return "󰆍"
	case entry.KindArchive:
		return "󰗄"
	case entry.KindImage:
		return "󰈟"
	case entry.KindMedia:
		return "󰎈"
	case entry.KindCode:
		return "󰈮"
	case entry.KindSocket:
		return "󰐧"
	case entry.KindPipe:
		return "󰟥"
	case entry.KindDevice:
		return "󰋊"
	default:
		return "󰈔"
	}
}

// GitStyle colours a git status letter.
func (t Theme) GitStyle(s gitstatus.Status) lipgloss.Style {
	switch s {
	case gitstatus.Modified:
		return t.GitM
	case gitstatus.Added:
		return t.GitA
	case gitstatus.Deleted:
		return t.GitD
	case gitstatus.Unmerged:
		return t.GitU
	case gitstatus.Untracked:
		return t.GitQ
	case gitstatus.Ignored:
		return t.GitIgn
	case gitstatus.Renamed, gitstatus.Copied:
		return t.GitOther
	default:
		return t.Muted
	}
}

// StdoutIsTTY reports whether fd is a terminal.
func StdoutIsTTY() bool {
	return isatty.IsTerminal(os.Stdout.Fd()) || isatty.IsCygwinTerminal(os.Stdout.Fd())
}

// UseNerdFont is a soft heuristic; always true when icons forced — fonts are user-side.
func UseNerdFont() bool {
	// Could check TERM_PROGRAM; for now assume yes when icons enabled.
	return true
}
