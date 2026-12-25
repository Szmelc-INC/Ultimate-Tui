# Example configs

Run any of these live:

```sh
make build
./bin/ultui run examples/<name>.json
```

…or print a single frame with no TTY (great for diffing and screenshots):

```sh
./bin/ultui render examples/<name>.json 120x36
make render EXAMPLE=examples/<name>.json SIZE=120x36
```

| config | what it demonstrates | try it at |
|--------|----------------------|-----------|
| **tour.json** | the first-run tour (`ultui demo` runs an embedded copy): what panes are, what to press, an empty pane showing its own "how to fill me" guidance | `80x24` |
| **starter.json** | what `ultui new my.json` writes: a text pane, a `command` pane and a `shell` — the smallest useful thing to start editing | `100x30` |
| **hello.json** | the smallest possible TUI — one `text` pane | `80x20` |
| **dashboard.json** | nested `row` / `column` / `row` splits, `command` panes with live `ps` / `df` | `100x28` |
| **responsive.json** | the sizing model side by side: `25%` fraction, `30` fixed cells, `*` flex; borderless header + footer strips. Reflows to any size — run it at three. | `70x20`, `120x30`, `200x50` |
| **keys.json** | config-driven interactivity: custom `keybindings` (`mod+`-prefixed → focus), Enter to lock a pane then scroll it (`j`/`k`, `pgdn`, `g`), focus ring with the highlighted border, F1 help popup, F3 global settings + theme/style picker | `120x30` |
| **sysmon.json** | dense real-world composition — CPU / memory / disk / net / processes in one grid, each a shell snapshot taken at launch. ANSI colour from `ip -c` passes straight through. | `130x34` |
| **pretty.json** | pretty-print: truecolor `figlet | lolcat` banner, 256-colour and truecolor ramps, `bat` syntax highlighting, `cowsay`, plus unicode box-drawing / blocks / braille in a plain `text` pane | `120x36` |
| **devdash.json** | a dev cockpit for this repo: `git status` + `git log --graph` (colour), `go test ./...`, an `eza`/`tree` source tree, and a TODO/FIXME grep | `130x40` |
| **multiplex.json** | the multiplexer: `htop`, an interactive `$SHELL`, and `cmatrix` each in a live `shell` pane. Arrows/click to focus, `Enter` to lock into a pane and drive the child, `Esc` to release. **Use `ultui run`** — under `ultui render` the panes look empty because htop/cmatrix paint on a timer and the headless drain stops after ~250 ms; that is not a bug. | run it |
| **guide.json** | the `markdown` widget: an inline glamour-rendered cheatsheet next to `README.md` loaded from a `file` (relative to the working dir — run from the repo root). Lock a pane (`Enter`) and scroll with `j`/`k`; the title shows a `NN%` marker. | `120x36` |
| **widgets.json** | the bubbles/huh-backed widgets side by side: `list` (a browsable, filterable menu), `input` (a single-line editable field), `form` (a `text` + `select` + `confirm` field group via **huh**). Lock a pane (`Enter`) to type/navigate; submitting the form shows the collected values. | `120x36` |
| **compiled/** | the `go:embed` static build — `go build -o baked ./examples/compiled`, then `./baked` needs no config file | — |

## Notes / current limits

- **`command` panes run once, at launch.** There is no live refresh yet — re-run
  to update. Streaming and periodic reload are on the roadmap. Use a **`shell`**
  pane for anything that redraws itself (`watch`, `htop`, `top -d1`).
- **`shell` panes are real terminals.** They only receive the keyboard while the
  pane is **locked** (press `Enter`); `Esc` releases, `Esc Esc` sends a literal
  `Esc` to the child. `mod+…` and `F1`/`F2` always reach ultui even locked;
  `F3` does not — it only opens from NAV, so a locked shell keeps its own F3
  (`vim`'s save-and-open-new, `htop`'s help, whatever the child binds it to).
  `Ctrl+C` while locked kills *that pane's* process (with a `[Y/n]` confirm),
  not ultui; in NAV it raises the quit confirm. Mouse is not forwarded into
  the child yet. Apps that block waiting for a terminal-query reply may
  misbehave; `htop`/`vim`/`less`/`cmatrix`/`btop` are fine.
- **`F3` opens global settings**, including the theme & style picker. Colour
  palette (`auto`, `tokyo-night`, `gruvbox`, `slate`, `midnight`) × styleset
  (`rounded`, `double`, `heavy`, `ascii`). `Enter` on the picker saves the
  choice to `~/.config/ultui/config.json` immediately; `mod+s` on the F3 panel
  itself saves the modifier key / status-bar toggle (takes effect next run).
  Preview a theme/style combo headlessly with
  `ultui render <cfg> theme=NAME style=NAME`.
- **`input`/`list`/`form` need the pane locked (`Enter`) to type or navigate
  within them** — like every other widget, arrows/Enter are only handed to
  the focused widget once locked; unlocked they still move pane focus.
  `list`'s own `q`/`ctrl+c` quit keybindings are disabled so a keypress
  inside the pane can't kill the whole program.
- **ANSI colour survives** in `command` output; force it on (`--color=always`,
  `CLICOLOR_FORCE=1`, `lolcat -f`) since the child's stdout is a pipe, not a tty.
  Very long coloured lines can wrap mid-escape and look slightly ragged.
- **ANSI escapes cannot be written into a `text` pane's `content`** — JSON has no
  `\e`/`\033`. Use unicode for static pretty-print, or a `command` pane
  (`printf '\\033[..'`) for colour.
- **ASCII-art / figlet panes need to be at least as wide as the art** or lines
  wrap. Keep banner text short.
- Nerd-font glyphs (`eza --icons`, the ` `/` ` in titles) need a Nerd Font in
  your terminal.
