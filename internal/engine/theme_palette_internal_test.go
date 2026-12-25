package engine

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// The default palette follows the Szmelc UI rules: teal #105c5c fill with
// white text for the loud filled elements, #1f8a8a as the accent text colour.
func TestAutoPaletteUsesTealFillWithWhiteText(t *testing.T) {
	th := buildTheme("auto", "rounded")
	bg, ok := th.barMode.GetBackground().(lipgloss.AdaptiveColor)
	if !ok || bg.Dark != "#105c5c" {
		t.Fatalf("mode chip fill = %#v, want #105c5c", th.barMode.GetBackground())
	}
	if fg, ok := th.barMode.GetForeground().(lipgloss.AdaptiveColor); !ok || strings.ToLower(fg.Dark) != "#ffffff" {
		t.Fatalf("mode chip text = %#v, want white", th.barMode.GetForeground())
	}
	if fc, ok := th.borderFocus.(lipgloss.AdaptiveColor); !ok || fc.Dark != "#1f8a8a" {
		t.Fatalf("focus border = %#v, want #1f8a8a", th.borderFocus)
	}
	// A palette without fill falls back to accent/modeFg.
	tk := buildTheme("tokyo-night", "rounded")
	if c, ok := tk.barMode.GetBackground().(lipgloss.Color); !ok || string(c) != "#7aa2f7" {
		t.Fatalf("tokyo-night mode chip fill = %#v, want its accent", tk.barMode.GetBackground())
	}
}
