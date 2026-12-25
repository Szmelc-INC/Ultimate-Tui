package engine

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// TODO.md bug 2: zoom in/out must work in *any* pane, gradually, and
// independently of the other panes and of the rest of the TUI.
const zoomAnySrc = `{
  "name": "zoom-any",
  "layout": { "direction": "row", "children": [
    { "size": "50%", "pane": { "type": "markdown", "title": "MD", "content": "# Head\n\nsome body text that wraps" } },
    { "size": "50%", "pane": { "type": "text", "title": "TX", "content": "hello world\nsecond line" } }
  ]}
}`

func zoomModel(t *testing.T) *Model {
	t.Helper()
	m := mkModelSized(t, zoomAnySrc, 100, 30)
	_ = m.View()
	return m
}

// paneBody is pane i's rendered rows as plain text, cut out of the frame.
func paneBody(m *Model, i int) []string {
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	lf := m.leaves[i]
	var out []string
	for y := lf.y; y < lf.y+lf.ph && y < len(lines); y++ {
		out = append(out, ansi.Cut(lines[y], lf.x, lf.x+lf.pw))
	}
	return out
}

func eqRows(a, b []string) bool { return strings.Join(a, "\n") == strings.Join(b, "\n") }

func TestZoomInChangesAnyPaneOnlyThatPane(t *testing.T) {
	for _, focus := range []int{0, 1} { // markdown, text
		m := zoomModel(t)
		m.focus = focus
		other := 1 - focus
		base, baseOther := paneBody(m, focus), paneBody(m, other)

		m = pressAlt(m, "=")
		in := paneBody(m, focus)
		if eqRows(in, base) {
			t.Errorf("pane %d: alt+= changed nothing", focus)
		}
		if !eqRows(paneBody(m, other), baseOther) {
			t.Errorf("pane %d: zooming it changed pane %d too", focus, other)
		}
		m = pressAlt(m, "=")
		if eqRows(paneBody(m, focus), in) {
			t.Errorf("pane %d: a second alt+= did not zoom further (not gradual)", focus)
		}
		if v := m.View(); len(strings.Split(v, "\n")) != 30 || lipglossWidthMax(v) != 100 {
			t.Errorf("pane %d: zoom changed the frame size", focus)
		}
		m = pressAlt(m, "0")
		if !eqRows(paneBody(m, focus), base) {
			t.Errorf("pane %d: alt+0 did not restore the unzoomed rendering", focus)
		}
	}
}

func TestZoomOutBelowHundredPercent(t *testing.T) {
	m := zoomModel(t)
	m.focus = 0
	base := paneBody(m, 0)
	m = pressAlt(m, "-")
	if m.leaves[0].contentZoom >= 0 {
		t.Fatalf("alt+- at 100%% stayed at level %d", m.leaves[0].contentZoom)
	}
	if eqRows(paneBody(m, 0), base) {
		t.Fatal("alt+- at 100% changed nothing")
	}
	if !strings.Contains(ansi.Strip(m.View()), "zoom 80%") {
		t.Fatal("zoomed-out pane title does not show its level")
	}
}

func lipglossWidthMax(v string) int {
	w := 0
	for _, ln := range strings.Split(v, "\n") {
		w = max(w, ansi.StringWidth(ln))
	}
	return w
}
