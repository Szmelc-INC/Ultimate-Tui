// Command ultui is the runtime for the ULTIMATE TUI framework: point it at a
// config file and it renders that TUI.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"

	"github.com/Szmelc-INC/ultimate-tui/internal/config"
	"github.com/Szmelc-INC/ultimate-tui/internal/engine"
	"github.com/Szmelc-INC/ultimate-tui/internal/widget"
)

// version is a var so that release builds can stamp the tag: -ldflags "-X main.version=…".
var version = "0.4.1"

// tourConfig is the built-in first-run tour (`ultui demo`), starterConfig the
// template `ultui new` writes. Both are embedded so they work no matter where
// (or whether) the examples directory was installed.
//
//go:embed examples/tour.json
var tourConfig []byte

//go:embed examples/starter.json
var starterConfig []byte

// commandNames is every subcommand, for "did you mean" on a typo.
var commandNames = []string{"run", "demo", "new", "validate", "render", "config", "version", "help"}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "run":
		os.Exit(cmdRun(os.Args[2:]))
	case "demo", "tour":
		os.Exit(cmdDemo(os.Args[2:]))
	case "new", "init":
		os.Exit(cmdNew(os.Args[2:]))
	case "validate":
		os.Exit(cmdValidate(os.Args[2:]))
	case "render":
		os.Exit(cmdRender(os.Args[2:]))
	case "config":
		os.Exit(cmdConfig(os.Args[2:]))
	case "version", "-v", "--version":
		fmt.Println(version)
	case "help", "-h", "--help":
		usage()
	default:
		// Forgiving shortcut: `ultui my.json` means `ultui run my.json`.
		if strings.HasSuffix(strings.ToLower(os.Args[1]), ".json") {
			os.Exit(cmdRun(os.Args[1:]))
		}
		fmt.Fprintf(os.Stderr, "ultui: unknown command %q", os.Args[1])
		if near := nearestCommand(os.Args[1]); near != "" {
			fmt.Fprintf(os.Stderr, " — did you mean %q?", near)
		}
		fmt.Fprintln(os.Stderr, "\n  ultui help   lists every command")
		os.Exit(2)
	}
}

func cmdRun(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ultui run <config.json>")
		fmt.Fprintln(os.Stderr, "  no config yet?  ultui demo   (guided tour)  ·  ultui new my.json   (starter)")
		return 2
	}
	cfg, err := loadConfig(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "ultui:", err)
		return 1
	}
	opts, err := runnerOptions()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ultui:", err)
		return 1
	}
	// Let the editor overlay (F2 → Edit config, or a pane's context menu) write
	// the edited config back to the file it was loaded from.
	cfgPath := args[0]
	opts.SaveConfig = func(c *config.Config) error { return config.Save(cfgPath, c) }
	opts.ConfigPath = cfgPath
	opts.GlobalConfigPath = config.GlobalPath()
	if err := engine.RunWithOptions(cfg, opts); err != nil {
		fmt.Fprintln(os.Stderr, "ultui:", err)
		return 1
	}
	return 0
}

// runnerOptions loads the global runner config and folds it over the engine
// defaults. A missing file is fine; a malformed one — or an unknown theme /
// style name — is an error, consistent with the strict-JSON config rule.
func runnerOptions() (engine.Options, error) {
	gc, err := config.LoadGlobal()
	if err != nil {
		return engine.Options{}, err
	}
	opts := engine.OptionsFromGlobal(gc)
	if !engine.ValidThemeName(opts.Theme) {
		return engine.Options{}, fmt.Errorf("unknown theme %q (known: %v)", opts.Theme, engine.ThemeNames())
	}
	if !engine.ValidStyleName(opts.Style) {
		return engine.Options{}, fmt.Errorf("unknown style %q (known: %v)", opts.Style, engine.StyleNames())
	}
	// Let the theme/style picker (opened from the F2 control panel or F3)
	// persist a choice back to the global config, and the F3 panel persist
	// mod/statusbar (and whatever it saw for theme/style/keybindings).
	opts.SaveTheme = config.SaveGlobalThemeStyle
	opts.SaveGlobal = config.SaveGlobal
	return opts, nil
}

func cmdConfig(args []string) int {
	if len(args) != 0 {
		fmt.Fprintln(os.Stderr, "usage: ultui config")
		return 2
	}
	path := config.GlobalPath()
	fmt.Println("global config:", path)
	gc, err := config.LoadGlobal()
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid:", err)
		return 1
	}
	if gc == nil {
		fmt.Println("status: not present — using built-in defaults")
	} else {
		fmt.Println("status: loaded")
	}
	opts := engine.OptionsFromGlobal(gc)
	fmt.Printf("effective: mod=%q statusbar=%v theme=%q style=%q\n",
		opts.Mod, opts.StatusBar, orDefault(opts.Theme, "auto"), orDefault(opts.Style, "rounded"))
	fmt.Println("themes:", strings.Join(engine.ThemeNames(), " "))
	fmt.Println("styles:", strings.Join(engine.StyleNames(), " "))
	if !engine.ValidThemeName(opts.Theme) {
		fmt.Fprintf(os.Stderr, "warning: theme %q is not a known name\n", opts.Theme)
	}
	if !engine.ValidStyleName(opts.Style) {
		fmt.Fprintf(os.Stderr, "warning: style %q is not a known name\n", opts.Style)
	}
	return 0
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func cmdValidate(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ultui validate <config.json>")
		return 2
	}
	cfg, err := loadConfig(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid:", err)
		return 1
	}
	// Building the model catches widget-level errors that pure schema
	// validation cannot (unknown type, missing command, ...).
	m, err := engine.New(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid:", err)
		return 1
	}
	fmt.Printf("ok: %q — %d pane(s)\n", cfg.Name, m.PaneCount())
	return 0
}

func cmdRender(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: ultui render <config.json> [WIDTHxHEIGHT] [theme=NAME] [style=NAME]")
		return 2
	}
	w, h := 100, 30
	var themeOv, styleOv string
	for _, a := range args[1:] {
		switch {
		case strings.HasPrefix(a, "theme="):
			themeOv = strings.TrimPrefix(a, "theme=")
		case strings.HasPrefix(a, "style="):
			styleOv = strings.TrimPrefix(a, "style=")
		default:
			if x, y, ok := parseWH(a); ok {
				w, h = x, y
			} else {
				fmt.Fprintf(os.Stderr, "ultui: bad arg %q (want WxH, theme=NAME or style=NAME)\n", a)
				return 2
			}
		}
	}
	cfg, err := loadConfig(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "ultui:", err)
		return 1
	}
	opts, err := runnerOptions()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ultui:", err)
		return 1
	}
	// Optional per-invocation overrides — handy for eyeballing a theme/style
	// headlessly without editing the global config.
	if themeOv != "" {
		if !engine.ValidThemeName(themeOv) {
			fmt.Fprintf(os.Stderr, "ultui: unknown theme %q (known: %v)\n", themeOv, engine.ThemeNames())
			return 2
		}
		opts.Theme = themeOv
	}
	if styleOv != "" {
		if !engine.ValidStyleName(styleOv) {
			fmt.Fprintf(os.Stderr, "ultui: unknown style %q (known: %v)\n", styleOv, engine.StyleNames())
			return 2
		}
		opts.Style = styleOv
	}
	frame, err := engine.SnapshotWithOptions(cfg, w, h, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ultui:", err)
		return 1
	}
	fmt.Println(frame)
	return 0
}

func parseWH(s string) (int, int, bool) {
	a, b, ok := strings.Cut(strings.ToLower(s), "x")
	if !ok {
		return 0, 0, false
	}
	w, err1 := strconv.Atoi(a)
	h, err2 := strconv.Atoi(b)
	if err1 != nil || err2 != nil || w < 1 || h < 1 {
		return 0, 0, false
	}
	return w, h, true
}

func usage() {
	fmt.Fprintf(os.Stderr, `ultui %s — config-driven TUI runtime

new here?
  ultui demo                           a guided 3-pane tour (nothing to set up)
  ultui new my.json                    write a starter config, then: ultui run my.json

usage:
  ultui run <config.json>              render and run a TUI
  ultui demo                           run the built-in tour
  ultui new <config.json>              write a starter config (never overwrites)
  ultui validate <config.json>         parse and type-check a config
  ultui render <config.json> [WxH] [theme=N] [style=N]   print one headless frame
  ultui config                         show the global runner config + effective settings
  ultui version
  ultui help

inside a TUI:
  arrows move focus · Enter lock into a pane · Esc release
  :  command palette · F1 or ?  every key · Ctrl+C  quit (asks first)

global config: %s
widget types:  %v
`, version, config.GlobalPath(), widget.Kinds())
}

// loadConfig is config.Load with errors a newcomer can act on: a missing
// path says so and points at demo/new instead of a bare ENOENT.
func loadConfig(path string) (*config.Config, error) {
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		return nil, fmt.Errorf("%s is a directory — pass a config file, e.g. %s/hello.json", path, strings.TrimRight(path, "/"))
	}
	cfg, err := config.Load(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("config file not found: %s\n  check the path, or start from scratch:\n    guided tour:     ultui demo\n    starter config:  ultui new %s", path, path)
	case errors.Is(err, fs.ErrPermission):
		return nil, fmt.Errorf("cannot read %s: permission denied (check the file's permissions)", path)
	}
	return cfg, err
}

// cmdDemo runs the embedded tour. It has no file behind it, so the editor's
// save is disabled (edits live until quit).
func cmdDemo(args []string) int {
	if len(args) != 0 {
		fmt.Fprintln(os.Stderr, "usage: ultui demo")
		return 2
	}
	cfg, err := config.Parse(tourConfig)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ultui: built-in tour is broken:", err)
		return 1
	}
	opts, err := runnerOptions()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ultui:", err)
		return 1
	}
	opts.ConfigPath = "(built-in tour)"
	opts.SaveConfig = func(*config.Config) error {
		return errors.New("the built-in tour has no file — quit and run `ultui new my.json` for an editable copy")
	}
	opts.GlobalConfigPath = config.GlobalPath()
	if err := engine.RunWithOptions(cfg, opts); err != nil {
		fmt.Fprintln(os.Stderr, "ultui:", err)
		return 1
	}
	return 0
}

// cmdNew writes the starter config to path. It never overwrites a file.
func cmdNew(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ultui new <config.json>")
		return 2
	}
	path := args[0]
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		fmt.Fprintf(os.Stderr, "ultui: %s already exists — not touching it. Pick another name, or open it: ultui run %s\n", path, path)
		return 1
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ultui:", err)
		return 1
	}
	_, werr := f.Write(starterConfig)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		fmt.Fprintln(os.Stderr, "ultui:", werr)
		return 1
	}
	fmt.Printf("wrote %s — a text pane, a command pane and a shell.\n\nnext:\n  ultui run %s        open it\n  ultui validate %s   check it after editing\n", path, path, path)
	return 0
}

// nearestCommand suggests a subcommand for a typo: a unique prefix match, or
// the one within edit distance 2.
func nearestCommand(s string) string {
	s = strings.ToLower(s)
	var pre []string
	for _, c := range commandNames {
		if strings.HasPrefix(c, s) {
			pre = append(pre, c)
		}
	}
	if len(pre) == 1 {
		return pre[0]
	}
	return config.Closest(s, commandNames)
}
