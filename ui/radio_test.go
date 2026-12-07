package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The dot grows in from 0.4 of its size, stays centered on the way, and lands
// on the resting dot at 1.
func TestRadioDotRectStateRest(t *testing.T) {
	size := float32(choiceBoxSize)
	full := radioDotRect(size)
	center := [2]float32{full.X + full.W/2, full.Y + full.H/2}

	at1 := radioDotRectState(size, 1, 0)
	if at1 != full {
		t.Errorf("dot at 1 = %v, want the resting dot %v", at1, full)
	}
	at0 := radioDotRectState(size, 0, 0)
	if want := full.W * 0.4; at0.W != want || at0.H != want {
		t.Errorf("dot at 0 = %vx%v, want %vx%v", at0.W, at0.H, want, want)
	}
	for _, pos := range []float32{0, 0.25, 0.5, 0.75, 1} {
		d := radioDotRectState(size, pos, 0)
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
func TestRadioDotRectStateClamps(t *testing.T) {
	size := float32(choiceBoxSize)
	full := radioDotRect(size)
	if got := radioDotRectState(size, -1, 0); got != radioDotRectState(size, 0, 0) {
		t.Errorf("dot below 0 = %v, want the dot at 0 %v", got, radioDotRectState(size, 0, 0))
	}
	if got := radioDotRectState(size, 2, 0); got != full {
		t.Errorf("dot above 1 = %v, want the resting dot %v", got, full)
	}
}

// The dot is 6 across and centered in the 16 box at every size the box takes.
func TestRadioDotRect(t *testing.T) {
	for _, size := range []float32{16, 20} {
		d := radioDotRect(size)
		if d.W != radioDotSize || d.H != radioDotSize {
			t.Errorf("size %v: dot = %vx%v, want %v", size, d.W, d.H, radioDotSize)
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

// A row-styled group fills its width, keeps the height it is given, and stacks
// vertically even when Horizontal is set. A click in the row's own inset, away
// from the dot and the label, still chooses it.
func TestRadioGroupRowIsClickable(t *testing.T) {
	selected := ui.NewSignal("a")
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Width(240)).Children(func() {
			RadioGroup(selected, []RadioOption[string]{
				{Value: "a", Label: "Alpha"},
				{Value: "b", Label: "Beta"},
			}, RadioGroupProps{Label: "Pick", Horizontal: true, Row: true, RowHeight: 44})
		})
	}, 400, 300)
	tr.Frame()

	alpha, ok := tr.AccessByRole(ui.RoleRadio, "Alpha")
	if !ok {
		t.Fatal("no Alpha row")
	}
	beta, ok := tr.AccessByRole(ui.RoleRadio, "Beta")
	if !ok {
		t.Fatal("no Beta row")
	}
	if !near(alpha.Bounds.W, 240) {
		t.Errorf("Alpha row width = %v, want the group's 240", alpha.Bounds.W)
	}
	if !near(alpha.Bounds.H, 44) {
		t.Errorf("Alpha row height = %v, want RowHeight 44", alpha.Bounds.H)
	}
	if beta.Bounds.Y < alpha.Bounds.Y+alpha.Bounds.H {
		t.Errorf("Beta row starts at %v, want it below Alpha's %v", beta.Bounds.Y, alpha.Bounds.Y+alpha.Bounds.H)
	}
	// The inset before the dot is part of the row.
	tr.ClickAt(ui.Point{X: beta.Bounds.X + 2, Y: beta.Bounds.Y + beta.Bounds.H/2})
	if got := selected.Get(); got != "b" {
		t.Errorf("a click in Beta's inset selected %q, want b", got)
	}
}

// A description sits under the label, keeps the choice's accessible name the
// label alone, and lets the row grow past its minimum height.
func TestRadioGroupDescription(t *testing.T) {
	selected := ui.NewSignal("a")
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Width(240)).Children(func() {
			RadioGroup(selected, []RadioOption[string]{
				{Value: "a", Label: "Alpha", Description: "First choice"},
			}, RadioGroupProps{Row: true, RowHeight: 32})
		})
	}, 400, 300)
	tr.Frame()

	if !tr.HasText("First choice") {
		t.Error("the description is not drawn")
	}
	info, ok := tr.AccessByRole(ui.RoleRadio, "Alpha")
	if !ok {
		t.Fatal("the row's accessible name is not the label alone")
	}
	if info.Bounds.H <= 32 {
		t.Errorf("the row is %v high with two lines, want it to grow past 32", info.Bounds.H)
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
