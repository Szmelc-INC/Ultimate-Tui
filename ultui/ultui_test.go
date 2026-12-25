package ultui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestWrapQuit(t *testing.T) {
	if _, ok := wrap(tea.Quit)().(ExitMsg); !ok {
		t.Fatal("tea.Quit not turned into ExitMsg")
	}
	b := wrap(tea.Batch(tea.Quit, func() tea.Msg { return "x" }))().(tea.BatchMsg)
	if _, ok := b[0]().(ExitMsg); !ok {
		t.Error("tea.Quit inside a batch not turned into ExitMsg")
	}
}

func TestEmbed(t *testing.T) {
	m, err := New([]byte(`{"name":"t","layout":{"pane":{"type":"text","content":"hello embed"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	m.Init()
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 8})
	if v := m.View(); !strings.Contains(v, "hello embed") {
		t.Errorf("view does not show the pane:\n%s", v)
	}
	if Validate([]byte(`{`)) == nil {
		t.Error("broken JSON validated")
	}
}
