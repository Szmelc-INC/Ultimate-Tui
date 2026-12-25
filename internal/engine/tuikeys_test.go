package engine_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// A TUI config's own keybinding must appear in F1 help exactly once — under
// "This TUI's own keys" — not also folded into the key column of the
// built-in row for the same action ("Tab / alt+n" there plus "alt+n" again
// below).
func TestHelpListsConfigKeyOnlyOnce(t *testing.T) {
	src := `{"name":"k","keybindings":{"mod+n":"focus-next","mod+j":"zoom-in"},"layout":{"pane":{"type":"text","title":"A","content":"a"}}}`
	m := newModel(t, src, 100, 120)
	m = press(t, m, tea.KeyMsg{Type: tea.KeyF1})
	s := plain(m)
	if !strings.Contains(s, "This TUI's own keys") {
		t.Fatalf("no TUI section:\n%s", s)
	}
	for _, k := range []string{"alt+n", "alt+j"} {
		if n := strings.Count(s, k); n != 1 {
			t.Errorf("%s shown %d times in help, want 1:\n%s", k, n, s)
		}
	}
	// The built-in rows keep their own default keys.
	if !strings.Contains(s, "Tab") || !strings.Contains(s, "alt+=") {
		t.Fatalf("built-in keys vanished from their rows:\n%s", s)
	}
}

// The ":" palette offers the config's own keybindings too, each with its
// readable description, and Enter runs the bound action.
func TestPaletteOffersConfigKeybindings(t *testing.T) {
	src := `{"name":"k","keybindings":{"mod+h":"help","mod+u":"unlock"},"layout":{"pane":{"type":"text","title":"A","content":"a"}}}`
	m := newModel(t, src, 100, 30)
	m = press(t, m, runes(":"))
	m = typeText(t, m, "alt+u")
	s := plain(m)
	if !strings.Contains(s, "› alt+u") || !strings.Contains(s, "release the focus lock") {
		t.Fatalf("palette lacks the config's alt+u binding with its description:\n%s", s)
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEsc}, runes(":"))
	m = typeText(t, m, "alt+h")
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(plain(m), "ULTIMATE TUI — keys") {
		t.Fatalf("running the config's alt+h (help) from the palette did not open help:\n%s", plain(m))
	}
}
