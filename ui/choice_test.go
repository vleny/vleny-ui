package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// choiceState turns a rest/hover flag into the pointer amount choiceFaceState
// takes: 0 at rest, 1 under the pointer.
func choiceState(hovered bool) float32 {
	if hovered {
		return 1
	}
	return 0
}

// The choice face is the whole look a check box or a radio takes from it: the
// fill and the border. A hover border that survived while on would make the
// filled box flicker as the pointer moves across the row.
func TestChoiceFace(t *testing.T) {
	tk := theme.Dark()
	offBorder := theme.Mix(tk.Border, tk.TextPrimary, 0.25)
	cases := []struct {
		name      string
		on, hover bool
		bg, edge  s.Color
	}{
		{"off", false, false, tk.ControlFill, offBorder},
		{"off hover", false, true, tk.ControlFillHover, tk.Primary},
		{"on", true, false, tk.Primary, tk.Primary},
		{"on hover", true, true, tk.PrimaryHover, tk.PrimaryHover},
	}
	for _, tc := range cases {
		bg, edge := choiceFaceState(&tk, onAmount(tc.on), choiceState(tc.hover))
		if bg != tc.bg {
			t.Errorf("%s: fill = %v, want %v", tc.name, bg, tc.bg)
		}
		if edge != tc.edge {
			t.Errorf("%s: border = %v, want %v", tc.name, edge, tc.edge)
		}
	}
}

// The animated face reads its ends off the still face, so a finished toggle
// lands on exactly the colors a direct one draws, and the way between is the
// plain mix of them.
func TestChoiceFaceAt(t *testing.T) {
	tk := theme.Dark()
	for _, hover := range []bool{false, true} {
		state := choiceState(hover)
		offBg, offBorder := choiceFaceState(&tk, 0, state)
		onBg, onBorder := choiceFaceState(&tk, 1, state)

		bg, border := choiceFaceState(&tk, 0, state)
		if bg != offBg || border != offBorder {
			t.Errorf("hover=%v: face at 0 = %v/%v, want the off face %v/%v",
				hover, bg, border, offBg, offBorder)
		}
		bg, border = choiceFaceState(&tk, 1, state)
		if bg != onBg || border != onBorder {
			t.Errorf("hover=%v: face at 1 = %v/%v, want the on face %v/%v",
				hover, bg, border, onBg, onBorder)
		}
		bg, border = choiceFaceState(&tk, 0.5, state)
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
func TestChoiceFaceAtClamps(t *testing.T) {
	tk := theme.Dark()
	offBg, offBorder := choiceFaceState(&tk, 0, 0)
	onBg, onBorder := choiceFaceState(&tk, 1, 0)

	bg, border := choiceFaceState(&tk, -1, 0)
	if bg != offBg || border != offBorder {
		t.Errorf("face below 0 = %v/%v, want the off face %v/%v", bg, border, offBg, offBorder)
	}
	bg, border = choiceFaceState(&tk, 2, 0)
	if bg != onBg || border != onBorder {
		t.Errorf("face above 1 = %v/%v, want the on face %v/%v", bg, border, onBg, onBorder)
	}
}

// A disabled choice paints at rest: MyGo still tells its OnHover of the
// pointer, so the row's signal can run hot, but the painter reports no hover or
// press for a disabled element and the kit's gate drops the amount. A moving
// pointer and a press leave it at 0; enabling it releases the gate.
func TestDisabledChoicePaintsAtRest(t *testing.T) {
	checked := ui.NewSignal(false)
	disabled := ui.NewSignal(true)
	var amounts []float32
	tt := ui.NewTester(func() {
		row := Checkbox(checked, "Off")
		row.Disabled(disabled)
		row.Draw(func(p *ui.Painter, _ ui.Rect) {
			amounts = append(amounts, choicePointerPaint(p, 1))
		})
	}, 200, 80)
	tt.Frame()

	box, ok := tt.Find("Off")
	if !ok {
		t.Fatal("no check box labeled Off")
	}
	at := box.Center()
	tt.MoveTo(at)
	if got := amounts[len(amounts)-1]; got != 0 {
		t.Fatalf("a disabled check box under the pointer paints at %v, want 0", got)
	}

	tt.PressButton(at, 0, 1)
	if got := amounts[len(amounts)-1]; got != 0 {
		t.Fatalf("a disabled check box pressed paints at %v, want 0", got)
	}
	tt.ReleaseButton(at, 0)

	disabled.Set(false)
	tt.Frame()
	if got := amounts[len(amounts)-1]; got != 1 {
		t.Fatalf("an enabled check box under the pointer paints at %v, want 1", got)
	}
}

// The off border is the mix of the border and the text tokens, not either
// alone: the box has to read on the layout surface without a full text edge.
func TestChoiceOffBorderIsTheTokenMix(t *testing.T) {
	tk := theme.Dark()
	_, edge := choiceFaceState(&tk, 0, 0)
	if want := theme.Mix(tk.Border, tk.TextPrimary, 0.25); edge != want {
		t.Errorf("off border = %v, want %v", edge, want)
	}
	if edge == tk.Border || edge == tk.TextPrimary {
		t.Error("off border must be the mix, not one of its ends")
	}
}
