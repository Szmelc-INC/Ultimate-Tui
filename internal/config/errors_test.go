package config_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/silverx/ultimate-tui/internal/config"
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
		{"no type", `{"name": "x", "layout": {"pane": {}}}`, []string{`"type" is required`, "text, markdown"}},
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
