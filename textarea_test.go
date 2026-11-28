package uikit

import (
	"testing"

	"github.com/vleny/vleny-ui/theme"
)

func TestTextAreaMetrics(t *testing.T) {
	tk := theme.Dark()
	m := textAreaMetrics(&tk)
	if m.minHeight != 80 {
		t.Fatalf("text area min height = %v, want 80", m.minHeight)
	}
	if m.padY != 6 || m.padX != 10 {
		t.Fatalf("text area padding = (%v, %v), want (6, 10)", m.padY, m.padX)
	}
	if m.radius != tk.BorderRadiusSM {
		t.Fatalf("text area radius = %v, want the BorderRadiusSM token %v", m.radius, tk.BorderRadiusSM)
	}
}
