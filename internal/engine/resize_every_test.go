package engine

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// resizeNestedSrc nests a row inside a column inside a row, equal percents
// everywhere, so every pane has a same-axis sibling on both axes somewhere up
// its chain — but most of them sit flush against an edge of the whole layout
// on at least one side.
const resizeNestedSrc = `{
  "name": "nested",
  "layout": { "direction": "row", "children": [
    { "size": "50%", "pane": { "type": "text", "title": "L", "content": "l" } },
    { "size": "50%", "direction": "column", "children": [
      { "size": "50%", "pane": { "type": "text", "title": "RT", "content": "rt" } },
      { "size": "50%", "direction": "row", "children": [
        { "size": "50%", "pane": { "type": "text", "title": "RBL", "content": "a" } },
        { "size": "50%", "pane": { "type": "text", "title": "RBR", "content": "b" } }
      ]}
    ]}
  ]}
}`

func leafRect(m *Model, i int) [4]int {
	lf := m.leaves[i]
	return [4]int{lf.x, lf.y, lf.pw, lf.ph}
}

// TODO.md bug 1: mod+arrows must resize any pane in any position, in every
// direction. A pane flush against the arrow's edge has nothing to grow into,
// so the boundary on its opposite side moves the arrow's way instead (tmux
// resize-pane semantics) — the pane's rectangle must change for every pane x
// every arrow whenever the layout has a split on that axis at all.
func TestResizeEveryPaneEveryDirectionChangesSomething(t *testing.T) {
	arrows := map[string]struct {
		k tea.KeyType
		d direction
	}{"up": {tea.KeyUp, dirUp}, "down": {tea.KeyDown, dirDown}, "left": {tea.KeyLeft, dirLeft}, "right": {tea.KeyRight, dirRight}}
	n := len(mkModelSized(t, resizeNestedSrc, 120, 40).leaves)
	checked := 0
	for i := 0; i < n; i++ {
		for name, a := range arrows {
			m := mkModelSized(t, resizeNestedSrc, 120, 40)
			if !hasSplitOnAxis(m.leaves[i], axisFor(a.d)) {
				continue // e.g. a full-height pane has nothing to resize vertically
			}
			checked++
			m.focus = i
			_ = m.View()
			before := leafRect(m, i)
			m = pressAltType(m, a.k)
			_ = m.View()
			if after := leafRect(m, i); before == after {
				t.Errorf("pane %s alt+%s: rect unchanged %v", m.leafName(i), name, before)
			}
		}
	}
	if checked < 12 {
		t.Fatalf("only %d pane x arrow combos had a split to act on", checked)
	}
}

// hasSplitOnAxis reports whether any ancestor split of lf runs along axis
// with more than one child — i.e. whether resizing on that axis can mean
// anything at all for this pane.
func hasSplitOnAxis(lf *leaf, axis string) bool {
	for _, l := range lf.chain {
		if splitDir(l.split) == axis && len(l.split.Children) > 1 {
			return true
		}
	}
	return false
}

// The same keys work while the pane is LOCKED (mod+ is a global key), so a
// shell pane can be resized without releasing it first.
func TestResizeWorksWhileLocked(t *testing.T) {
	m := mkModelSized(t, resizeNestedSrc, 120, 40)
	m.focus = 0
	_ = m.View()
	u, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(*Model)
	if !m.locked {
		t.Fatal("Enter did not lock")
	}
	before := leafRect(m, 0)
	m = pressAltType(m, tea.KeyLeft) // L is flush left: moves its right edge
	_ = m.View()
	if leafRect(m, 0) == before {
		t.Fatalf("locked alt+left changed nothing: %v", before)
	}
}

// A thin neighbor (a 3-row header pinned to a few percent) used to make the
// grow refuse outright because one full step would cross resizeFloor; the
// step is now clamped to whatever room is left, and when even that is zero
// the opposite edge moves instead — never a silent no-op.
func TestResizeTowardThinNeighborStillMoves(t *testing.T) {
	src := `{"name":"thin","layout":{"direction":"column","children":[
	  {"size":"3","pane":{"type":"text","title":"H","content":"h"}},
	  {"size":"*","pane":{"type":"text","title":"B","content":"b"}},
	  {"size":"10","pane":{"type":"text","title":"F","content":"f"}}]}}`
	m := mkModelSized(t, src, 120, 40)
	m.focus = 1
	_ = m.View()
	before := leafRect(m, 1)
	m = pressAltType(m, tea.KeyUp)
	_ = m.View()
	if after := leafRect(m, 1); before == after {
		t.Fatalf("alt+up next to a thin header changed nothing: %v", before)
	}
}

// Holding mod+right on RBL until its right neighbor RBR hits resizeFloor must
// stop there — never fall back to moving some other boundary and shrinking
// panes that have nothing to do with RBL's right edge (L, RT).
func TestResizeAtFloorDoesNotTouchUnrelatedPanes(t *testing.T) {
	m := mkModelSized(t, resizeNestedSrc, 120, 40)
	m.focus = 2 // RBL
	if m.leafName(2) != "RBL" {
		t.Fatalf("leaf 2 = %q", m.leafName(2))
	}
	_ = m.View()
	l, rt := leafRect(m, 0), leafRect(m, 1)
	for i := 0; i < 20; i++ {
		m = pressAltType(m, tea.KeyRight)
		_ = m.View()
	}
	if leafRect(m, 0) != l || leafRect(m, 1) != rt {
		t.Fatalf("alt+right on RBL moved L %v->%v or RT %v->%v", l, leafRect(m, 0), rt, leafRect(m, 1))
	}
}
