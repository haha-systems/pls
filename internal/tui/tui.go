package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/xiy/pls/internal/entry"
	"github.com/xiy/pls/internal/format"
	"github.com/xiy/pls/internal/gitstatus"
	entsort "github.com/xiy/pls/internal/sort"
	"github.com/xiy/pls/internal/style"
)

// Config seeds the interactive browser.
type Config struct {
	StartPath string
	All       bool
	AlmostAll bool
	HumanSize bool
	TimeStyle format.TimeStyle
	Sort      entsort.Options
	ShowGit   bool
	Theme     style.Theme
}

// Result is what the TUI returns to the CLI.
type Result struct {
	Selected string // absolute path if user picked a file
	Quit     bool
}

// Run starts the interactive browser. On file select, returns selected path.
func Run(cfg Config) (Result, error) {
	if cfg.StartPath == "" {
		cfg.StartPath = "."
	}
	abs, err := filepath.Abs(cfg.StartPath)
	if err != nil {
		return Result{}, err
	}
	m := newModel(abs, cfg)
	p := tea.NewProgram(m, tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		return Result{}, err
	}
	fm, ok := final.(model)
	if !ok {
		return Result{Quit: true}, nil
	}
	return Result{Selected: fm.selected, Quit: fm.selected == ""}, nil
}

type model struct {
	cfg      Config
	path     string
	entries  []entry.Entry
	cursor   int
	width    int
	height   int
	err      error
	git      *gitstatus.Repo
	selected string
	filter   textinput.Model
	filtering bool
	status   string
}

func newModel(path string, cfg Config) model {
	ti := textinput.New()
	ti.Placeholder = "filter…"
	ti.CharLimit = 128
	ti.Prompt = " / "
	return model{
		cfg:    cfg,
		path:   path,
		filter: ti,
	}.load(path)
}

func (m model) load(path string) model {
	m.path = path
	m.cursor = 0
	m.err = nil
	m.status = ""
	opts := entry.Options{All: m.cfg.All, AlmostAll: m.cfg.AlmostAll}
	ents, err := entry.Read(path, opts)
	if err != nil {
		m.err = err
		m.entries = nil
		return m
	}
	entsort.Entries(ents, m.cfg.Sort)
	m.entries = ents
	if m.cfg.ShowGit {
		m.git = gitstatus.Detect(path)
	}
	return m
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if m.filtering {
			switch msg.String() {
			case "esc":
				m.filtering = false
				m.filter.Blur()
				m.filter.SetValue("")
				return m, nil
			case "enter":
				m.filtering = false
				m.filter.Blur()
				return m, nil
			}
			var cmd tea.Cmd
			m.filter, cmd = m.filter.Update(msg)
			m.cursor = 0
			return m, cmd
		}

		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc", "ctrl+c"))):
			return m, tea.Quit
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k"))):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j"))):
			if m.cursor < len(m.visible())-1 {
				m.cursor++
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("h", "backspace"))):
			parent := filepath.Dir(m.path)
			if parent != m.path {
				m = m.load(parent)
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter", "l"))):
			vis := m.visible()
			if len(vis) == 0 {
				return m, nil
			}
			e := vis[m.cursor]
			if e.IsDir {
				m = m.load(e.Path)
			} else {
				m.selected = e.Path
				return m, tea.Quit
			}
		case msg.String() == "/":
			m.filtering = true
			m.filter.Focus()
			return m, textinput.Blink
		case msg.String() == ".":
			// toggle hidden
			m.cfg.All = !m.cfg.All
			m = m.load(m.path)
		}
	}
	return m, nil
}

func (m model) visible() []entry.Entry {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	if q == "" {
		return m.entries
	}
	var out []entry.Entry
	for _, e := range m.entries {
		if strings.Contains(strings.ToLower(e.Name), q) {
			out = append(out, e)
		}
	}
	return out
}

func (m model) View() string {
	th := m.cfg.Theme
	var b strings.Builder

	// Header
	display := m.path
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(m.path, home) {
		display = "~" + m.path[len(home):]
	}
	dirs, files, total := entry.Summary(m.entries)
	meta := fmt.Sprintf("%d dirs · %d files · %s", dirs, files, format.Size(total, m.cfg.HumanSize))
	header := th.Header.Render("pls") + "  " + th.Dir.Render(display) + "  " + th.Muted.Render(meta)
	b.WriteString(header)
	b.WriteString("\n")
	b.WriteString(th.Muted.Render(strings.Repeat("─", max(10, m.width))))
	b.WriteString("\n")

	if m.err != nil {
		b.WriteString(th.Broken.Render("error: " + m.err.Error()))
		b.WriteString("\n")
	}

	vis := m.visible()
	// viewport: leave room for header + footer
	listHeight := m.height - 5
	if listHeight < 3 {
		listHeight = 3
	}
	start := 0
	if m.cursor >= listHeight {
		start = m.cursor - listHeight + 1
	}
	end := start + listHeight
	if end > len(vis) {
		end = len(vis)
	}

	now := time.Now()
	for i := start; i < end; i++ {
		e := vis[i]
		cursor := "  "
		lineStyle := lipgloss.NewStyle()
		if i == m.cursor {
			cursor = th.Header.Render("▸ ")
			lineStyle = lipgloss.NewStyle().Background(lipgloss.AdaptiveColor{Light: "#EDE9FE", Dark: "#2E1065"})
		} else {
			cursor = "  "
		}

		icon := th.Icon(e)
		if icon != "" {
			icon += " "
		}
		name := th.KindStyle(e.Kind).Render(e.DisplayName())
		size := th.Muted.Render(padLeft(format.Size(e.Size, m.cfg.HumanSize), 6))
		tm := th.Muted.Render(padRight(format.Time(e.ModTime, now, m.cfg.TimeStyle), 16))
		git := ""
		if m.cfg.ShowGit && m.git != nil {
			if st := m.git.StatusOf(e.Path); st != gitstatus.None {
				git = " " + th.GitStyle(st).Render(st.String())
			}
		}
		row := fmt.Sprintf("%s%s%s  %s  %s%s", cursor, icon, name, size, tm, git)
		if i == m.cursor {
			// strip styles for background width — soft highlight via prefix only
			_ = lineStyle
			row = cursor + icon + name + "  " + size + "  " + tm + git
		}
		b.WriteString(row)
		b.WriteString("\n")
	}

	if len(vis) == 0 {
		b.WriteString(th.Muted.Render("  (empty)"))
		b.WriteString("\n")
	}

	// Footer
	b.WriteString(th.Muted.Render(strings.Repeat("─", max(10, m.width))))
	b.WriteString("\n")
	if m.filtering {
		b.WriteString(m.filter.View())
	} else {
		help := "j/k navigate · enter open · h parent · / filter · . hidden · q quit"
		b.WriteString(th.Muted.Render(help))
	}
	return b.String()
}

func padLeft(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return strings.Repeat(" ", n-len(s)) + s
}

func padRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
