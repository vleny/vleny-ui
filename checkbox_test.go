package uikit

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
	offBorder := theme.Mix(tk.Border, tk.Text, 0.25)
	cases := []struct {
		name      string
		on, hover bool
		bg, edge  ui.Color
		glyph     ui.Color
	}{
		{"off", false, false, tk.BgLayout, offBorder, ui.Transparent},
		{"off hover", false, true, tk.BgLayout, tk.Primary, ui.Transparent},
		{"on", true, false, tk.Primary, tk.Primary, tk.PrimaryForeground},
		{"on hover", true, true, tk.Primary, tk.Primary, tk.PrimaryForeground},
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

// The off border is the mix of the border and the text tokens, not either
// alone: the box has to read on the layout surface without a full text edge.
func TestCheckboxOffBorderIsTheTokenMix(t *testing.T) {
	tk := theme.Dark()
	_, edge, _ := checkboxFace(&tk, false, false)
	if want := theme.Mix(tk.Border, tk.Text, 0.25); edge != want {
		t.Errorf("off border = %v, want %v", edge, want)
	}
	if edge == tk.Border || edge == tk.Text {
		t.Error("off border must be the mix, not one of its ends")
	}
}
