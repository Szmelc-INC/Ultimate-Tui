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

type clock struct{ n int }

func (c *clock) Init() tea.Cmd              { return nil }
func (c *clock) Update(msg tea.Msg) tea.Cmd { c.n++; return nil }
func (c *clock) View(w, h int) string       { return "go widget\ntoo\nmany\nlines\nhere" }

func TestGoWidget(t *testing.T) {
	Register("test-clock", func(p Pane) (Widget, error) { return &clock{}, nil })
	m, err := New([]byte(`{"name":"t","layout":{"pane":{"type":"test-clock","title":" clock"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	m.Init()
	m.Update(tea.WindowSizeMsg{Width: 30, Height: 6})
	v := m.View()
	if !strings.Contains(v, "go widget") || !strings.Contains(v, "clock") {
		t.Errorf("view:\n%s", v)
	}
	if got := len(strings.Split(exact("a\nb\nc", 4, 2), "\n")); got != 2 {
		t.Errorf("exact kept %d lines, want 2", got)
	}
}

func TestHostTheme(t *testing.T) {
	m, err := New([]byte(`{"name":"t","layout":{"pane":{"type":"text","title":" x","content":"hi"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 20, Height: 5})
	m.Theme(Colors{Accent: "#ff0000", Subtle: "#00ff00"})
	_ = m.View() // must not panic; colours depend on the terminal profile
}

func TestAtTop(t *testing.T) {
	m, err := New([]byte(`{"name":"t","layout":{"pane":{"type":"text","content":"x"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	m.Init()
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 8})
	if !m.AtTop() {
		t.Fatal("a fresh layout is not at its top level")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.AtTop() {
		t.Error("a locked pane counts as the top level")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if !m.AtTop() {
		t.Error("Esc did not release the lock")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	if m.AtTop() {
		t.Error("an open help overlay counts as the top level")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if !m.AtTop() {
		t.Error("Esc did not close the help overlay")
	}
}
