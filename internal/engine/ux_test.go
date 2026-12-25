package engine_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/silverx/ultimate-tui/internal/engine"
)

// Headless tests for the discoverability layer: help overlay, command
// palette, status-bar hints and empty-pane guidance.

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func press(t *testing.T, m *engine.Model, keys ...tea.KeyMsg) *engine.Model {
	t.Helper()
	for _, k := range keys {
		u, _ := m.Update(k)
		m = u.(*engine.Model)
	}
	return m
}

func typeText(t *testing.T, m *engine.Model, s string) *engine.Model {
	t.Helper()
	for _, r := range s {
		if r == ' ' {
			m = press(t, m, tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
			continue
		}
		m = press(t, m, runes(string(r)))
	}
	return m
}

func plain(m *engine.Model) string { return ansi.Strip(m.View()) }

func assertFrameSize(t *testing.T, view string, w, h int) {
	t.Helper()
	lines := strings.Split(view, "\n")
	if len(lines) != h {
		t.Fatalf("frame height = %d, want %d", len(lines), h)
	}
	for i, ln := range lines {
		if lw := lipgloss.Width(ln); lw != w {
			t.Fatalf("line %d width = %d, want %d", i, lw, w)
		}
	}
}

func TestHelpFitsAndKeepsItsFooterAt80x24(t *testing.T) {
	m := newModel(t, twoPane, 80, 24)
	m = press(t, m, tea.KeyMsg{Type: tea.KeyF1})
	v := m.View()
	assertFrameSize(t, v, 80, 24)
	s := ansi.Strip(v)
	for _, want := range []string{"ULTIMATE TUI — keys", "Esc close", "of "} {
		if !strings.Contains(s, want) {
			t.Fatalf("help at 80x24 lacks %q:\n%s", want, s)
		}
	}
	// The panel's bottom border must be on screen (it used to be cut off).
	if !strings.Contains(s, "╰") {
		t.Fatalf("help panel bottom border missing:\n%s", s)
	}
}

func TestHelpScrollsToTheMouseSection(t *testing.T) {
	m := newModel(t, twoPane, 80, 24)
	m = press(t, m, tea.KeyMsg{Type: tea.KeyF1})
	if strings.Contains(plain(m), "drag a pane onto another") {
		t.Fatal("mouse section should start below the fold at 80x24")
	}
	for i := 0; i < 6; i++ {
		m = press(t, m, tea.KeyMsg{Type: tea.KeyPgDown})
	}
	if !strings.Contains(plain(m), "drag a pane onto another") {
		t.Fatalf("PgDn did not reach the mouse section:\n%s", plain(m))
	}
	// Wheel scrolls back up without closing the overlay.
	for i := 0; i < 30; i++ {
		u, _ := m.Update(tea.MouseMsg{X: 40, Y: 12, Button: tea.MouseButtonWheelUp, Action: tea.MouseActionPress})
		m = u.(*engine.Model)
	}
	s := plain(m)
	if !strings.Contains(s, "ULTIMATE TUI — keys") || !strings.Contains(s, "Getting around") {
		t.Fatalf("wheel up did not return to the top:\n%s", s)
	}
}

func TestHelpSearchFiltersAndEscClearsThenCloses(t *testing.T) {
	m := newModel(t, twoPane, 80, 24)
	m = press(t, m, tea.KeyMsg{Type: tea.KeyF1}, runes("/"))
	m = typeText(t, m, "swap")
	s := plain(m)
	if !strings.Contains(s, "swap places with the pane on the left") {
		t.Fatalf("search for swap lost the swap rows:\n%s", s)
	}
	if strings.Contains(s, "move focus to the pane in that direction") {
		t.Fatalf("search did not filter unrelated rows:\n%s", s)
	}
	// "q" typed in search mode is text, not "close".
	m = press(t, m, runes("q"))
	if !strings.Contains(plain(m), "ULTIMATE TUI — keys") {
		t.Fatal("q in search mode closed the help")
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	s = plain(m)
	if !strings.Contains(s, "move focus to the pane in that direction") {
		t.Fatalf("Esc did not clear the filter:\n%s", s)
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if strings.Contains(plain(m), "ULTIMATE TUI — keys") {
		t.Fatal("second Esc did not close the help")
	}
}

func TestHelpDescribesZoomAsContentAndListsResize(t *testing.T) {
	m := newModel(t, twoPane, 100, 60)
	m = press(t, m, tea.KeyMsg{Type: tea.KeyF1})
	s := plain(m)
	for _, want := range []string{"alt+left", "grow the pane toward its left edge", "alt+shift+left", "alt+s", "bigger text in this pane", "alt+right-drag"} {
		if !strings.Contains(s, want) {
			t.Fatalf("help lacks %q:\n%s", want, s)
		}
	}
}

func TestHelpShowsConfigKeysWithReadableDescriptions(t *testing.T) {
	src := `{"name":"k","keybindings":{"mod+n":"focus-next"},"layout":{"pane":{"type":"text","title":"A","content":"a"}}}`
	m := newModel(t, src, 100, 60)
	m = press(t, m, tea.KeyMsg{Type: tea.KeyF1})
	s := plain(m)
	if !strings.Contains(s, "This TUI's own keys") || !strings.Contains(s, "alt+n") || !strings.Contains(s, "move focus to the next pane  (focus-next)") {
		t.Fatalf("config keybinding not shown readably:\n%s", s)
	}
}

func TestQuestionMarkOpensHelpOnlyInNav(t *testing.T) {
	m := newModel(t, twoPane, 80, 24)
	m = press(t, m, runes("?"))
	if !strings.Contains(plain(m), "ULTIMATE TUI — keys") {
		t.Fatal("? did not open help in NAV")
	}
	m = press(t, m, runes("?"))
	if strings.Contains(plain(m), "ULTIMATE TUI — keys") {
		t.Fatal("? did not close help")
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter}, runes("?"))
	if strings.Contains(plain(m), "ULTIMATE TUI — keys") {
		t.Fatal("? opened help while a pane was locked — it belongs to the pane")
	}
}

func TestPaletteFuzzyMatchRanksAndRuns(t *testing.T) {
	m := newModel(t, twoPane, 80, 24)
	m = press(t, m, runes(":"))
	v := m.View()
	assertFrameSize(t, v, 80, 24)
	if !strings.Contains(ansi.Strip(v), "commands") {
		t.Fatalf(": did not open the palette:\n%s", ansi.Strip(v))
	}
	m = typeText(t, m, "sp")
	if !strings.Contains(plain(m), "› split") {
		t.Fatalf("sp should rank split first:\n%s", plain(m))
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(plain(m), "split · Left") {
		t.Fatalf("running split did not open the split prompt:\n%s", plain(m))
	}
}

func TestPaletteTabCompletes(t *testing.T) {
	m := newModel(t, twoPane, 80, 24)
	m = press(t, m, runes(":"))
	m = typeText(t, m, "zo")
	m = press(t, m, tea.KeyMsg{Type: tea.KeyTab})
	if !strings.Contains(plain(m), ": zoom-▏") {
		t.Fatalf("Tab should complete the common prefix zoom-:\n%s", plain(m))
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyTab})
	if !strings.Contains(plain(m), ": zoom-in▏") {
		t.Fatalf("second Tab should take the selected command:\n%s", plain(m))
	}
}

func TestPaletteGoToPaneAndNoMatch(t *testing.T) {
	m := newModel(t, twoPane, 80, 24)
	m = press(t, m, runes(":"))
	m = typeText(t, m, "go right")
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.Focused() != "Right" {
		t.Fatalf("go right focused %q", m.Focused())
	}

	m = press(t, m, runes(":"))
	m = typeText(t, m, "xyzzy")
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	s := plain(m)
	if !strings.Contains(s, "no command matches") {
		t.Fatalf("no-match Enter should keep the palette open with a note:\n%s", s)
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if strings.Contains(plain(m), "no command matches") {
		t.Fatal("Esc did not close the palette")
	}
}

func TestPaletteMouseClickRunsRowAndOutsideDismisses(t *testing.T) {
	m := newModel(t, twoPane, 80, 24)
	m = press(t, m, runes(":"))
	lines := strings.Split(plain(m), "\n")
	x, y := -1, -1
	for i, ln := range lines {
		if j := strings.Index(ln, "focus-prev"); j >= 0 {
			x, y = lipgloss.Width(ln[:j]), i
			break
		}
	}
	if y < 0 {
		t.Fatalf("focus-prev row not found:\n%s", strings.Join(lines, "\n"))
	}
	u, _ := m.Update(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m = u.(*engine.Model)
	if m.Focused() != "Right" { // focus-prev from the first pane wraps
		t.Fatalf("clicking focus-prev focused %q, want Right", m.Focused())
	}

	m = press(t, m, runes(":"))
	u, _ = m.Update(tea.MouseMsg{X: 0, Y: 0, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m = u.(*engine.Model)
	if strings.Contains(plain(m), "Tab complete") {
		t.Fatal("click outside did not dismiss the palette")
	}
}

func statusLine(m *engine.Model) string {
	lines := strings.Split(plain(m), "\n")
	return lines[len(lines)-1]
}

func TestStatusBarHintsDegradeOneAtATime(t *testing.T) {
	wide := newModel(t, twoPane, 140, 24)
	if s := statusLine(wide); !strings.Contains(s, "pane menu") || !strings.Contains(s, "commands") || !strings.Contains(s, "help") {
		t.Fatalf("wide bar should show every hint: %q", s)
	}
	for _, w := range []int{80, 60, 40} {
		m := newModel(t, twoPane, w, 24)
		v := m.View()
		assertFrameSize(t, v, w, 24)
		s := statusLine(m)
		if !strings.Contains(s, "F1") || !strings.Contains(s, "help") {
			t.Fatalf("at %d cols the bar lost the F1 help hint: %q", w, s)
		}
	}
	if s := statusLine(newModel(t, twoPane, 80, 24)); strings.Contains(s, "pane menu") {
		t.Fatalf("at 80 cols the lowest-priority hint should be dropped first: %q", s)
	}
}

func TestStatusBarIsContextAwareWhenLocked(t *testing.T) {
	m := newModel(t, twoPane, 100, 24)
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	s := statusLine(m)
	if !strings.Contains(s, "release") || strings.Contains(s, "quit") {
		t.Fatalf("locked bar should offer release, not quit: %q", s)
	}
}

func TestEmptyPaneShowsGuidanceButKeepsConfigEmpty(t *testing.T) {
	src := `{"name":"e","layout":{"direction":"row","children":[
	  {"size":"50%","pane":{"type":"text","title":"full","content":"hi"}},
	  {"size":"*","pane":{"type":"text","title":"blank"}}]}}`
	m := newModel(t, src, 100, 24)
	s := plain(m)
	if !strings.Contains(s, "Empty pane.") || !strings.Contains(s, "alt+w") {
		t.Fatalf("empty pane shows no guidance:\n%s", s)
	}
	if strings.Count(s, "Empty pane.") != 1 {
		t.Fatalf("guidance should appear only in the empty pane:\n%s", s)
	}
}

func TestBorderlessEmptyTextPaneStaysBlank(t *testing.T) {
	src := `{"name":"s","layout":{"direction":"column","children":[
	  {"size":"3","pane":{"type":"text","border":false}},
	  {"size":"*","pane":{"type":"text","title":"body","content":"hi"}}]}}`
	m := newModel(t, src, 80, 24)
	if strings.Contains(plain(m), "Empty pane.") {
		t.Fatalf("a borderless spacer must not show guidance:\n%s", plain(m))
	}
}
