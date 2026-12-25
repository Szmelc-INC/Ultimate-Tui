package config_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Szmelc-INC/ultimate-tui/internal/config"
	"github.com/Szmelc-INC/ultimate-tui/internal/widget"
)

func TestParseErrorsPointAtLineAndColumn(t *testing.T) {
	cases := []struct {
		name, src string
		want      []string
	}{
		{"syntax", "{\"name\": \"x\",\n  \"layout\": {\"pane\": {\"type\": \"text\" \"title\": \"a\"}}}", []string{"line 2, column", "missing comma"}},
		{"unknown key", "{\"name\": \"x\",\n  \"layout\": {\"pane\": {\"type\": \"text\", \"titel\": \"a\"}}}", []string{"line 2", `unknown key "titel"`, "spelling"}},
		{"wrong type", `{"name": "x", "layout": {"pane": {"type": "text", "border": "yes"}}}`, []string{"line 1", `"layout.pane.border" must be true or false`}},
		{"truncated", `{"name": "x", "layout": {`, []string{"ends too early"}},
		{"empty", ``, []string{"file is empty"}},
		{"no name", `{"layout": {"pane": {"type": "text"}}}`, []string{`"name" is required`, `"name": "my-tui"`}},
		{"no type", `{"name": "x", "layout": {"pane": {}}}`, []string{`"type" is required`, "one of: "}},
	}
	for _, c := range cases {
		_, err := config.Parse([]byte(c.src))
		if err == nil {
			t.Fatalf("%s: expected an error", c.name)
		}
		for _, w := range c.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %q lacks %q", c.name, err.Error(), w)
			}
		}
	}
}

func fakeKind(*config.Pane) (widget.Widget, error) { return nil, nil }

// The "type is required" error lists the widget registry, not a hard-coded
// list: every registered kind appears, including one registered only here.
func TestMissingTypeListsRegisteredKinds(t *testing.T) {
	if !slices.Contains(widget.Kinds(), "zz-test-kind") { // -count=N safe
		widget.Register("zz-test-kind", fakeKind)
	}
	_, err := config.Parse([]byte(`{"name": "x", "layout": {"pane": {}}}`))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, k := range widget.Kinds() {
		if !strings.Contains(err.Error(), k) {
			t.Errorf("%q lacks registered kind %q", err.Error(), k)
		}
	}
	if !strings.Contains(err.Error(), "zz-test-kind") {
		t.Errorf("%q lacks the test-only kind", err.Error())
	}
}

func TestParseErrorStillUnwrapsToJSONError(t *testing.T) {
	_, err := config.Parse([]byte(`{"name": "x" "layout": {}}`))
	var syn *json.SyntaxError
	if !errors.As(err, &syn) {
		t.Fatalf("errors.As(*json.SyntaxError) failed for %v", err)
	}
}

func TestClosest(t *testing.T) {
	kinds := []string{"command", "form", "input", "list", "markdown", "shell", "text"}
	for in, want := range map[string]string{"txt": "text", "Shel": "shell", "markdwon": "markdown", "zzzzzz": ""} {
		if got := config.Closest(in, kinds); got != want {
			t.Errorf("Closest(%q) = %q, want %q", in, got, want)
		}
	}
}
