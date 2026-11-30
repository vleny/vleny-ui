package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// A chosen chip keeps the spotlight fill, a resting one stays flat, and a
// disabled one drops both the fill and the text contrast.
func TestChipColors(t *testing.T) {
	tk := theme.Dark()
	cases := []struct {
		name                            string
		selected, hovered, pressed, off bool
		wantBG, wantBorder, wantFG      ui.Color
	}{
		{"rest", false, false, false, false, ui.Transparent, tk.Border, tk.TextSecondary},
		{"hover", false, true, false, false, tk.FillStrong, tk.Border, tk.TextPrimary},
		{"pressed", false, false, true, false, tk.FillStrong, tk.Border, tk.TextPrimary},
		{"selected", true, false, false, false, tk.SurfaceOverlay, tk.Border, tk.TextPrimary},
		{"selected hover", true, true, false, false, tk.FillStrong, tk.Border, tk.TextPrimary},
		{"selected pressed", true, false, true, false, tk.FillStrong, tk.Border, tk.TextPrimary},
		{"disabled", true, true, true, true, ui.Transparent, tk.BorderHairline, tk.TextDisabled},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bg, border, fg := chipColors(&tk, tc.selected, tc.hovered, tc.pressed, tc.off)
			if bg != tc.wantBG || border != tc.wantBorder || fg != tc.wantFG {
				t.Fatalf("got %v/%v/%v, want %v/%v/%v",
					bg, border, fg, tc.wantBG, tc.wantBorder, tc.wantFG)
			}
		})
	}
}

// Clicking a chip runs its callback, which owns the toggle.
func TestChipClickRunsCallback(t *testing.T) {
	selected, clicks := false, 0
	tr := ui.NewTester(func(c *ui.Context) {
		Chip(c, "Filter", ChipProps{
			Selected: selected,
			OnClick: func() {
				selected, clicks = !selected, clicks+1
			},
		})
	}, 240, 80)
	if err := tr.Click("Filter"); err != nil {
		t.Fatalf("click: %v", err)
	}
	if clicks != 1 || !selected {
		t.Fatalf("after one click selected=%v clicks=%d, want true and 1", selected, clicks)
	}
}

// A disabled chip takes the disabled state on the base, so a click does not
// reach the callback.
func TestChipDisabledIgnoresClick(t *testing.T) {
	clicks := 0
	tr := ui.NewTester(func(c *ui.Context) {
		Chip(c, "Locked", ChipProps{Disabled: true, OnClick: func() { clicks++ }})
	}, 240, 80)
	_ = tr.Click("Locked")
	if clicks != 0 {
		t.Fatalf("a disabled chip ran its callback %d times", clicks)
	}
}
