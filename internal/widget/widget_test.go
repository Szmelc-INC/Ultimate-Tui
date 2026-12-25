package widget_test

import (
	"strings"
	"testing"

	"github.com/Szmelc-INC/ultimate-tui/internal/config"
	"github.com/Szmelc-INC/ultimate-tui/internal/widget"
)

func TestUnknownTypeSuggestsTheNearestKind(t *testing.T) {
	_, err := widget.New(&config.Pane{Type: "txt"})
	if err == nil || !strings.Contains(err.Error(), `did you mean "text"?`) || !strings.Contains(err.Error(), "known:") {
		t.Fatalf("unknown type error not actionable: %v", err)
	}
	_, err = widget.New(&config.Pane{Type: "qqqqqqqq"})
	if err == nil || strings.Contains(err.Error(), "did you mean") {
		t.Fatalf("far-off type should not get a suggestion: %v", err)
	}
}
