package engine

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// resample keeps styling and exact geometry: a 2x magnification of a styled
// 2x1 frame is 4x2 cells with the style still applied to every cell.
func TestResampleMagnifiesCellsAndKeepsStyle(t *testing.T) {
	src := "\x1b[31mab\x1b[0m"
	out := resample(src, 2, 1, 4, 2)
	rows := strings.Split(out, "\n")
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	for _, r := range rows {
		if got := ansi.Strip(r); got != "aabb" {
			t.Fatalf("row = %q, want aabb", got)
		}
		if !strings.Contains(r, "\x1b[31m") {
			t.Fatalf("row lost its colour: %q", r)
		}
	}
	// Wide graphemes never leave a row the wrong width.
	if w := ansi.StringWidth(resample("中x", 3, 1, 5, 1)); w != 5 {
		t.Fatalf("wide-char row width = %d, want 5", w)
	}
}

// Condensing folds rows and keeps a line of text over a blank spacer.
func TestResampleZoomOutKeepsTextOverBlankRows(t *testing.T) {
	out := ansi.Strip(resample("a\n \nb\n ", 1, 4, 1, 2))
	if out != "a\nb" {
		t.Fatalf("folded rows = %q, want %q", out, "a\nb")
	}
}
