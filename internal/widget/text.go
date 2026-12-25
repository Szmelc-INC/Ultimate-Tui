package widget

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/silverx/ultimate-tui/internal/config"
)

func init() { Register("text", newText) }

// textWidget renders a fixed string, scrollable if it overflows the pane.
// Content zoom (mod+=/-/0) is the engine's generic per-pane resample
// (engine/zoom.go), same as every other widget kind.
type textWidget struct {
	box scrollBox
}

func newText(p *config.Pane) (Widget, error) {
	t := &textWidget{}
	t.box.setText(p.Content)
	return t, nil
}

func (t *textWidget) Init() tea.Cmd { return nil }

func (t *textWidget) Update(msg tea.Msg) (Widget, tea.Cmd) {
	switch m := msg.(type) {
	case tea.KeyMsg:
		t.box.handleKey(m)
	case tea.MouseMsg:
		t.box.handleMouse(m)
	}
	return t, nil
}

func (t *textWidget) View(width, height int) string {
	return t.box.view(width, height)
}

func (t *textWidget) ScrollFraction() float64 { return t.box.scrollFraction() }
