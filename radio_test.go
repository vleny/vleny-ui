package uikit

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

func TestRadioFace(t *testing.T) {
	tk := theme.Dark()
	offBorder := theme.Mix(tk.Border, tk.Text, 0.25)
	cases := []struct {
		name     string
		selected bool
		hover    bool
		bg, edge ui.Color
		dot      ui.Color
	}{
		{"unselected", false, false, tk.BgLayout, offBorder, ui.Transparent},
		{"unselected hover", false, true, tk.BgLayout, tk.Primary, ui.Transparent},
		{"selected", true, false, tk.Primary, tk.Primary, tk.PrimaryForeground},
		{"selected hover", true, true, tk.Primary, tk.Primary, tk.PrimaryForeground},
	}
	for _, tc := range cases {
		bg, edge, dot := radioFace(&tk, tc.selected, tc.hover)
		if bg != tc.bg {
			t.Errorf("%s: fill = %v, want %v", tc.name, bg, tc.bg)
		}
		if edge != tc.edge {
			t.Errorf("%s: border = %v, want %v", tc.name, edge, tc.edge)
		}
		if dot != tc.dot {
			t.Errorf("%s: dot = %v, want %v", tc.name, dot, tc.dot)
		}
	}
}

// The dot is 6 across and centered in the 16 box at every size the box takes.
func TestRadioDotRect(t *testing.T) {
	for _, size := range []float32{16, 20} {
		d := radioDotRect(size)
		if d.W != RadioDotSize || d.H != RadioDotSize {
			t.Errorf("size %v: dot = %vx%v, want %v", size, d.W, d.H, RadioDotSize)
		}
		if d.X != d.Y {
			t.Errorf("size %v: dot is not centered vertically: %v", size, d)
		}
		if want := size - (d.X + d.W); d.X != want {
			t.Errorf("size %v: dot is not centered horizontally: left %v, right %v", size, d.X, want)
		}
	}
}

func TestRadioGap(t *testing.T) {
	if got := radioGap(false); got != 8 {
		t.Errorf("vertical gap = %v, want 8", got)
	}
	if got := radioGap(true); got != 16 {
		t.Errorf("horizontal gap = %v, want 16", got)
	}
}

// RadioGroup and RadioOption must instantiate for every comparable type the
// callers use; the compiler checks each one here.
func TestRadioGroupInstantiates(t *testing.T) {
	var _ = RadioGroup[int]
	var _ = RadioGroup[string]
	var _ = RadioOption[int]{Value: 1}
	var _ = RadioOption[string]{Value: "a"}
}
