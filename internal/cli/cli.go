package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/xiy/pls/internal/entry"
	"github.com/xiy/pls/internal/format"
	"github.com/xiy/pls/internal/gitstatus"
	"github.com/xiy/pls/internal/render"
	entsort "github.com/xiy/pls/internal/sort"
	"github.com/xiy/pls/internal/style"
	"github.com/xiy/pls/internal/tui"
)

// Version is set via ldflags.
var Version = "0.1.0"

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(2)
	}
}

var (
	flagAll         bool
	flagAlmostAll   bool
	flagLong        bool
	flagOne         bool
	flagRecursive   bool
	flagTree        bool
	flagLevel       int
	flagDirectory   bool
	flagReverse     bool
	flagSortSize    bool
	flagSortTime    bool
	flagSortExt     bool
	flagSort        string
	flagDirsFirst   bool
	flagBytes       bool
	flagTimeStyle   string
	flagIcons       string
	flagColor       string
	flagGit         string
	flagHyperlink   string
	flagInteractive bool
	flagNoHeader    bool
)

var rootCmd = &cobra.Command{
	Use:   "pls [path...]",
	Short: "A cute, colourful ls",
	Long: `pls is a friendlier ls: human sizes, relative times, icons, git status,
tree view, and an optional interactive browser (-i).`,
	Version: Version,
	Args:    cobra.ArbitraryArgs,
	RunE:    run,
}

func init() {
	f := rootCmd.Flags()
	f.BoolVarP(&flagAll, "all", "a", false, "show hidden files")
	f.BoolVarP(&flagAlmostAll, "almost-all", "A", false, "show hidden files except . and ..")
	f.BoolVarP(&flagLong, "long", "l", false, "long listing format")
	f.BoolVarP(&flagOne, "one", "1", false, "one entry per line")
	f.BoolVarP(&flagRecursive, "recursive", "R", false, "list subdirectories recursively")
	f.BoolVarP(&flagTree, "tree", "T", false, "tree view")
	f.IntVar(&flagLevel, "level", 0, "max depth for tree/recurse (0 = unlimited)")
	f.BoolVarP(&flagDirectory, "directory", "d", false, "list directories themselves, not contents")
	f.BoolVarP(&flagReverse, "reverse", "r", false, "reverse sort order")
	f.BoolVarP(&flagSortSize, "sort-size", "S", false, "sort by size")
	f.BoolVarP(&flagSortTime, "sort-time", "t", false, "sort by modification time")
	f.BoolVarP(&flagSortExt, "sort-ext", "X", false, "sort by extension")
	f.StringVar(&flagSort, "sort", "name", "sort key: name|size|time|ext|none")
	f.BoolVar(&flagDirsFirst, "dirs-first", true, "list directories before files")
	f.BoolVar(&flagDirsFirst, "group-directories-first", true, "alias for --dirs-first")
	f.BoolVar(&flagBytes, "bytes", false, "show raw byte sizes")
	f.StringVar(&flagTimeStyle, "time-style", "relative", "time style: relative|absolute|iso")
	f.StringVar(&flagIcons, "icons", "auto", "icons: auto|always|never")
	f.StringVar(&flagColor, "color", "auto", "color: auto|always|never")
	f.StringVar(&flagGit, "git", "auto", "git status: auto|always|never")
	f.StringVar(&flagHyperlink, "hyperlink", "auto", "OSC-8 hyperlinks: auto|always|never")
	f.BoolVarP(&flagInteractive, "interactive", "i", false, "interactive browser (Bubble Tea)")
	f.BoolVar(&flagNoHeader, "no-header", false, "hide the summary header")
	rootCmd.SilenceUsage = true
}

func run(cmd *cobra.Command, args []string) error {
	tty := style.StdoutIsTTY()

	colorFlag, err := style.ParseAutoFlag(flagColor)
	if err != nil {
		return fmt.Errorf("--color: %w", err)
	}
	iconsFlag, err := style.ParseAutoFlag(flagIcons)
	if err != nil {
		return fmt.Errorf("--icons: %w", err)
	}
	gitFlag, err := style.ParseAutoFlag(flagGit)
	if err != nil {
		return fmt.Errorf("--git: %w", err)
	}
	linkFlag, err := style.ParseAutoFlag(flagHyperlink)
	if err != nil {
		return fmt.Errorf("--hyperlink: %w", err)
	}

	timeStyle, err := format.ParseTimeStyle(flagTimeStyle)
	if err != nil {
		return err
	}

	sortKey, err := entsort.ParseKey(flagSort)
	if err != nil {
		return err
	}
	if flagSortSize {
		sortKey = entsort.BySize
	}
	if flagSortTime {
		sortKey = entsort.ByTime
	}
	if flagSortExt {
		sortKey = entsort.ByExt
	}
	sortOpts := entsort.Options{
		Key:       sortKey,
		Reverse:   flagReverse,
		DirsFirst: flagDirsFirst,
	}

	useColor := colorFlag.Enabled(tty)
	useIcons := iconsFlag.Enabled(tty)
	useLink := linkFlag.Enabled(tty)
	th := style.New(useColor, useIcons)

	if len(args) == 0 {
		args = []string{"."}
	}

	// Interactive mode: single starting path
	if flagInteractive {
		start := args[0]
		showGit := gitFlag.Enabled(tty)
		if gitFlag == style.Auto {
			showGit = tty && gitstatus.Detect(start) != nil
		} else {
			showGit = gitFlag.Enabled(true)
		}
		res, err := tui.Run(tui.Config{
			StartPath: start,
			All:       flagAll,
			AlmostAll: flagAlmostAll,
			HumanSize: !flagBytes,
			TimeStyle: timeStyle,
			Sort:      sortOpts,
			ShowGit:   showGit,
			Theme:     th,
		})
		if err != nil {
			return err
		}
		if res.Selected != "" {
			fmt.Println(res.Selected)
		}
		return nil
	}

	var hadErr bool
	multi := len(args) > 1 || flagRecursive

	for i, path := range args {
		if i > 0 {
			fmt.Println()
		}

		showGit := false
		switch gitFlag {
		case style.Always:
			showGit = true
		case style.Never:
			showGit = false
		default:
			showGit = tty
		}
		var repo *gitstatus.Repo
		if showGit {
			repo = gitstatus.Detect(path)
			if gitFlag == style.Auto && repo == nil {
				showGit = false
			}
		}

		cfg := render.Config{
			Long:      flagLong,
			OneColumn: flagOne || !tty,
			Tree:      flagTree,
			HumanSize: !flagBytes,
			TimeStyle: timeStyle,
			Theme:     th,
			Git:       repo,
			ShowGit:   showGit && repo != nil,
			Hyperlink: useLink,
			Width:     render.TerminalWidth(),
			Header:    !flagNoHeader && tty,
			Recursive: flagRecursive,
			Level:     flagLevel,
		}

		readOpts := entry.Options{
			All:       flagAll,
			AlmostAll: flagAlmostAll,
			Directory: flagDirectory,
		}

		if flagTree {
			nodes, err := entry.ReadTree(path, readOpts, flagLevel)
			if err != nil {
				fmt.Fprintf(os.Stderr, "pls: %s: %v\n", path, err)
				hadErr = true
				continue
			}
			entsort.TreeNodes(nodes, sortOpts)
			abs := render.CleanPath(path)
			if multi {
				cfg.Header = true
			}
			if err := render.WriteTree(os.Stdout, abs, nodes, cfg); err != nil {
				return err
			}
			continue
		}

		if flagRecursive && !flagDirectory {
			first := true
			err := entry.WalkRecursive(path, readOpts, flagLevel, func(dir string, entries []entry.Entry) error {
				entsort.Entries(entries, sortOpts)
				if !first {
					fmt.Println()
				}
				first = false
				// force header for recursive sections
				c := cfg
				c.Header = true
				// label like ls
				if abs, err := filepath.Abs(dir); err == nil {
					dir = abs
				}
				fmt.Println(th.Header.Render(dir) + th.Muted.Render(":"))
				c.Header = false
				return render.Write(os.Stdout, dir, entries, c)
			})
			if err != nil {
				fmt.Fprintf(os.Stderr, "pls: %s: %v\n", path, err)
				hadErr = true
			}
			continue
		}

		entries, err := entry.Read(path, readOpts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "pls: %s: %v\n", path, err)
			hadErr = true
			continue
		}
		entsort.Entries(entries, sortOpts)

		if multi {
			abs := render.CleanPath(path)
			fmt.Println(th.Header.Render(abs) + th.Muted.Render(":"))
			cfg.Header = false
		}

		if err := render.Write(os.Stdout, render.CleanPath(path), entries, cfg); err != nil {
			return err
		}
	}

	if hadErr {
		os.Exit(1)
	}
	return nil
}
