package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// The check box face is the whole look: the box fill, its border and the
// check. A hover border that survived while on would make the filled box
// flicker as the pointer moves across the row.
func TestCheckboxFace(t *testing.T) {
	tk := theme.Dark()
	offBorder := theme.Mix(tk.Border, tk.TextPrimary, 0.25)
	cases := []struct {
		name      string
		on, hover bool
		bg, edge  ui.Color
		glyph     ui.Color
	}{
		{"off", false, false, tk.ControlFill, offBorder, ui.Transparent},
		{"off hover", false, true, tk.ControlFillHover, tk.Primary, ui.Transparent},
		{"on", true, false, tk.Primary, tk.Primary, tk.PrimaryForeground},
		{"on hover", true, true, tk.PrimaryHover, tk.PrimaryHover, tk.PrimaryForeground},
	}
	for _, tc := range cases {
		bg, edge, glyph := checkboxFace(&tk, tc.on, tc.hover)
		if bg != tc.bg {
			t.Errorf("%s: fill = %v, want %v", tc.name, bg, tc.bg)
		}
		if edge != tc.edge {
			t.Errorf("%s: border = %v, want %v", tc.name, edge, tc.edge)
		}
		if glyph != tc.glyph {
			t.Errorf("%s: check = %v, want %v", tc.name, glyph, tc.glyph)
		}
	}
}

// The animated face reads its ends off the still face, so a finished toggle
// lands on exactly the colors a direct one draws, and the way between is the
// plain mix of them.
func TestCheckboxFaceAt(t *testing.T) {
	tk := theme.Dark()
	for _, hover := range []bool{false, true} {
		offBg, offBorder, _ := checkboxFace(&tk, false, hover)
		onBg, onBorder, _ := checkboxFace(&tk, true, hover)

		bg, border := checkboxFaceAt(&tk, 0, hover)
		if bg != offBg || border != offBorder {
			t.Errorf("hover=%v: face at 0 = %v/%v, want the off face %v/%v",
				hover, bg, border, offBg, offBorder)
		}
		bg, border = checkboxFaceAt(&tk, 1, hover)
		if bg != onBg || border != onBorder {
			t.Errorf("hover=%v: face at 1 = %v/%v, want the on face %v/%v",
				hover, bg, border, onBg, onBorder)
		}
		bg, border = checkboxFaceAt(&tk, 0.5, hover)
		if want := theme.Mix(offBg, onBg, 0.5); bg != want {
			t.Errorf("hover=%v: fill at 0.5 = %v, want %v", hover, bg, want)
		}
		if want := theme.Mix(offBorder, onBorder, 0.5); border != want {
			t.Errorf("hover=%v: border at 0.5 = %v, want %v", hover, border, want)
		}
	}
}

// Past either end the face clamps to that end's colors instead of mixing on
// past them.
func TestCheckboxFaceAtClamps(t *testing.T) {
	tk := theme.Dark()
	offBg, offBorder, _ := checkboxFace(&tk, false, false)
	onBg, onBorder, _ := checkboxFace(&tk, true, false)

	bg, border := checkboxFaceAt(&tk, -1, false)
	if bg != offBg || border != offBorder {
		t.Errorf("face below 0 = %v/%v, want the off face %v/%v", bg, border, offBg, offBorder)
	}
	bg, border = checkboxFaceAt(&tk, 2, false)
	if bg != onBg || border != onBorder {
		t.Errorf("face above 1 = %v/%v, want the on face %v/%v", bg, border, onBg, onBorder)
	}
}

// The off border is the mix of the border and the text tokens, not either
// alone: the box has to read on the layout surface without a full text edge.
func TestCheckboxOffBorderIsTheTokenMix(t *testing.T) {
	tk := theme.Dark()
	_, edge, _ := checkboxFace(&tk, false, false)
	if want := theme.Mix(tk.Border, tk.TextPrimary, 0.25); edge != want {
		t.Errorf("off border = %v, want %v", edge, want)
	}
	if edge == tk.Border || edge == tk.TextPrimary {
		t.Error("off border must be the mix, not one of its ends")
	}
}
