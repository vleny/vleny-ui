package uikit

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

func TestInputLook(t *testing.T) {
	tk := theme.Dark()
	tests := []struct {
		name                string
		readOnly            bool
		bg, fg, placeholder ui.Color
	}{
		{
			"editable",
			false,
			tk.BgContainer, tk.Text, tk.TextPlaceholder,
		},
		{
			"read only",
			true,
			tk.BgContainerSecondary, tk.TextSecondary, tk.TextPlaceholder,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bg, fg, placeholder := inputLook(&tk, tt.readOnly)
			if bg != tt.bg || fg != tt.fg || placeholder != tt.placeholder {
				t.Fatalf("inputLook(%v) = (%v, %v, %v), want (%v, %v, %v)",
					tt.readOnly, bg, fg, placeholder, tt.bg, tt.fg, tt.placeholder)
			}
		})
	}
}

func TestInputMetrics(t *testing.T) {
	tk := theme.Dark()
	m := inputMetrics(&tk)
	if InlineHeight != 32 {
		t.Fatalf("InlineHeight = %v, want 32", InlineHeight)
	}
	if m.height != InlineHeight {
		t.Fatalf("input height = %v, want InlineHeight", m.height)
	}
	if m.padY != 5 || m.padX != 10 {
		t.Fatalf("input padding = (%v, %v), want (5, 10)", m.padY, m.padX)
	}
	if m.radius != tk.BorderRadiusSM {
		t.Fatalf("input radius = %v, want the BorderRadiusSM token %v", m.radius, tk.BorderRadiusSM)
	}
}
