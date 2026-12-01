package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

func TestRadioFace(t *testing.T) {
	tk := theme.Dark()
	offBorder := theme.Mix(tk.Border, tk.TextPrimary, 0.25)
	cases := []struct {
		name     string
		selected bool
		hover    bool
		bg, edge ui.Color
		dot      ui.Color
	}{
		{"unselected", false, false, tk.ControlFill, offBorder, ui.Transparent},
		{"unselected hover", false, true, tk.ControlFillHover, tk.Primary, ui.Transparent},
		{"selected", true, false, tk.Primary, tk.Primary, tk.PrimaryForeground},
		{"selected hover", true, true, tk.PrimaryHover, tk.PrimaryHover, tk.PrimaryForeground},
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

// The animated face reads its ends off the still face, so a finished selection
// lands on exactly the colors a direct one draws, and the way between is the
// plain mix of them.
func TestRadioFaceAt(t *testing.T) {
	tk := theme.Dark()
	for _, hover := range []bool{false, true} {
		offBg, offBorder, _ := radioFace(&tk, false, hover)
		onBg, onBorder, _ := radioFace(&tk, true, hover)

		bg, border := radioFaceAt(&tk, 0, hover)
		if bg != offBg || border != offBorder {
			t.Errorf("hover=%v: face at 0 = %v/%v, want the unselected face %v/%v",
				hover, bg, border, offBg, offBorder)
		}
		bg, border = radioFaceAt(&tk, 1, hover)
		if bg != onBg || border != onBorder {
			t.Errorf("hover=%v: face at 1 = %v/%v, want the selected face %v/%v",
				hover, bg, border, onBg, onBorder)
		}
		bg, border = radioFaceAt(&tk, 0.5, hover)
		if want := theme.Mix(offBg, onBg, 0.5); bg != want {
			t.Errorf("hover=%v: fill at 0.5 = %v, want %v", hover, bg, want)
		}
		if want := theme.Mix(offBorder, onBorder, 0.5); border != want {
			t.Errorf("hover=%v: border at 0.5 = %v, want %v", hover, border, want)
		}
	}
}

// The dot grows in from 0.4 of its size, stays centered on the way, and lands
// on the resting dot at 1.
func TestRadioDotRectAt(t *testing.T) {
	size := float32(ChoiceBoxSize)
	full := radioDotRect(size)
	center := [2]float32{full.X + full.W/2, full.Y + full.H/2}

	at1 := radioDotRectAt(size, 1)
	if at1 != full {
		t.Errorf("dot at 1 = %v, want the resting dot %v", at1, full)
	}
	at0 := radioDotRectAt(size, 0)
	if want := full.W * 0.4; at0.W != want || at0.H != want {
		t.Errorf("dot at 0 = %vx%v, want %vx%v", at0.W, at0.H, want, want)
	}
	for _, pos := range []float32{0, 0.25, 0.5, 0.75, 1} {
		d := radioDotRectAt(size, pos)
		if cx := d.X + d.W/2; cx != center[0] {
			t.Errorf("pos %v: dot center x = %v, want %v", pos, cx, center[0])
		}
		if cy := d.Y + d.H/2; cy != center[1] {
			t.Errorf("pos %v: dot center y = %v, want %v", pos, cy, center[1])
		}
		if d.W < at0.W || d.W > full.W {
			t.Errorf("pos %v: dot width %v is outside [%v, %v]", pos, d.W, at0.W, full.W)
		}
	}
}

// Past either end the dot clamps to that end's size instead of shrinking away
// or growing past the box.
func TestRadioDotRectAtClamps(t *testing.T) {
	size := float32(ChoiceBoxSize)
	full := radioDotRect(size)
	if got := radioDotRectAt(size, -1); got != radioDotRectAt(size, 0) {
		t.Errorf("dot below 0 = %v, want the dot at 0 %v", got, radioDotRectAt(size, 0))
	}
	if got := radioDotRectAt(size, 2); got != full {
		t.Errorf("dot above 1 = %v, want the resting dot %v", got, full)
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
