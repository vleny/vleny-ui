package vlenyui

import (
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// scrubTester shows one scrub label, wide enough to drag, named for the
// accessible lookups.
func scrubTester(value *ui.Signal[float64], lo, hi, step float64, p ScrubLabelProps) *ui.Tester {
	return ui.NewTester(func() {
		ScrubLabel(value, lo, hi, step, p).Label("Opacity")
	}, 480, 200)
}

// scrubCenter returns the middle of the label's box.
func scrubCenter(t *testing.T, tt *ui.Tester) (x, y float32) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleSlider, "Opacity")
	if !ok {
		t.Fatal("the label is not a slider named Opacity")
	}
	return info.Bounds.X + info.Bounds.W/2, info.Bounds.Y + info.Bounds.H/2
}

// A drag to the right raises the value and a drag to the left lowers it, by
// the range over ScrubTravel per DIP.
func TestScrubDragMovesBothWays(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := scrubTester(value, 0, 100, 1, ScrubLabelProps{})
	x, y := scrubCenter(t, tt)

	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + ScrubTravel/4, Y: y})
	if got := value.Get(); got != 75 {
		t.Fatalf("a quarter travel right = %v, want 75", got)
	}
	// The travel counts from the press, so a move back past it lowers the
	// value below where the press found it.
	tt.MoveTo(ui.Point{X: x - ScrubTravel/4, Y: y})
	if got := value.Get(); got != 25 {
		t.Fatalf("a quarter travel left = %v, want 25", got)
	}
	tt.Release(ui.Point{X: x - ScrubTravel/4, Y: y})
}

// Shift scales the drag to a tenth, so the same move changes the value a
// tenth as far. The Tester's moves carry no modifier keys, so the pace is
// checked where the drag reads it.
func TestScrubShiftIsFine(t *testing.T) {
	if got := scrubScale(0); got != 1 {
		t.Errorf("with nothing held, travel counts %v, want 1", got)
	}
	if got := scrubScale(ui.Shift); got != scrubFineFactor {
		t.Errorf("with Shift, travel counts %v, want %v", got, scrubFineFactor)
	}
}

// The travel is counted from where the press began, so moving back returns to
// the value it began with. A press that went past an end holds there, and the
// value turns back as soon as the pointer does: the overshoot is not retraced
// first.
func TestScrubDragReturnsAndClamps(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := scrubTester(value, 0, 100, 1, ScrubLabelProps{})
	x, y := scrubCenter(t, tt)

	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + ScrubTravel, Y: y})
	if got := value.Get(); got != 100 {
		t.Fatalf("a full travel right = %v, want the high end 100", got)
	}
	tt.MoveTo(ui.Point{X: x + 2*ScrubTravel, Y: y})
	if got := value.Get(); got != 100 {
		t.Fatalf("past the high end = %v, want it held at 100", got)
	}
	// Still right of the press, but the value has already turned back: the
	// overshoot is not retraced first.
	tt.MoveTo(ui.Point{X: x + ScrubTravel/4, Y: y})
	if got := value.Get(); got != 75 {
		t.Fatalf("a quarter travel from the press after the overshoot = %v, want 75", got)
	}
	tt.MoveTo(ui.Point{X: x, Y: y})
	if got := value.Get(); got != 50 {
		t.Fatalf("back to the press = %v, want 50", got)
	}
	tt.Release(ui.Point{X: x, Y: y})
}

// A stepped label lands on multiples of its step from the low end.
func TestScrubDragSnapsToStep(t *testing.T) {
	value := ui.NewSignal(0.0)
	tt := scrubTester(value, 0, 100, 5, ScrubLabelProps{})
	x, y := scrubCenter(t, tt)

	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + ScrubTravel/3, Y: y})
	if got := value.Get(); got != 35 {
		t.Fatalf("a third travel with step 5 = %v, want 35", got)
	}
	tt.Release(ui.Point{X: x + ScrubTravel/3, Y: y})
}

// The arrows step on the side they point to, the page keys by ten steps, and
// Home and End reach the ends.
func TestScrubKeys(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := scrubTester(value, 0, 100, 5, ScrubLabelProps{})
	tt.Frame()
	tt.Key(0, ui.KeyTab)

	tt.Key(0, ui.KeyRight)
	if got := value.Get(); got != 55 {
		t.Fatalf("Right = %v, want 55", got)
	}
	tt.Key(0, ui.KeyLeft)
	if got := value.Get(); got != 50 {
		t.Fatalf("Left = %v, want 50", got)
	}
	tt.Key(0, ui.KeyPageUp)
	if got := value.Get(); got != 100 {
		t.Fatalf("PageUp = %v, want it clamped at 100", got)
	}
	tt.Key(0, ui.KeyPageDown)
	if got := value.Get(); got != 50 {
		t.Fatalf("PageDown = %v, want 50", got)
	}
	tt.Key(0, ui.KeyHome)
	if got := value.Get(); got != 0 {
		t.Fatalf("Home = %v, want the low end 0", got)
	}
	tt.Key(0, ui.KeyEnd)
	if got := value.Get(); got != 100 {
		t.Fatalf("End = %v, want the high end 100", got)
	}
}

// Right to left, Left raises the value and Right lowers it, as the arrows
// follow the reading direction.
func TestScrubKeysRTL(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := scrubTester(value, 0, 100, 5, ScrubLabelProps{})
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Key(0, ui.KeyTab)

	tt.Key(0, ui.KeyLeft)
	if got := value.Get(); got != 55 {
		t.Fatalf("Left right to left = %v, want 55", got)
	}
	tt.Key(0, ui.KeyRight)
	if got := value.Get(); got != 50 {
		t.Fatalf("Right right to left = %v, want 50", got)
	}
}

// The label reads to assistive technology as a slider of the range, showing
// the formatted value, and OnCommit reports the value once on release.
func TestScrubAccessibleAndCommit(t *testing.T) {
	value := ui.NewSignal(0.4)
	commits := ui.NewSignalFunc([]float64(nil), slices.Equal)
	tt := ui.NewTester(func() {
		ScrubLabel(value, 0, 1, 0.1, ScrubLabelProps{
			Caption: "Opacity",
			OnCommit: func(v float64) {
				commits.Update(func(c []float64) []float64 { return append(c, v) })
			},
		}).Label("Opacity")
	}, 480, 200)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleSlider, "Opacity")
	if !ok {
		t.Fatal("the label is not a slider named Opacity")
	}
	if info.Min != 0 || info.Max != 1 || info.Now != 0.4 {
		t.Errorf("range = %v..%v now %v, want 0..1 now 0.4", info.Min, info.Max, info.Now)
	}
	if info.Value != "0.4" {
		t.Errorf("value text = %q, want %q", info.Value, "0.4")
	}

	x, y := info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + ScrubTravel/10, Y: y})
	if got := commits.Get(); len(got) != 0 {
		t.Fatalf("a commit came during the drag: %v", got)
	}
	tt.Release(ui.Point{X: x + ScrubTravel/10, Y: y})
	if got := commits.Get(); len(got) != 1 || got[0] != value.Get() {
		t.Fatalf("commits = %v after the release, want one at %v", got, value.Get())
	}
}

// A press the system cancels puts the value back where the press found it.
func TestScrubCancelRestores(t *testing.T) {
	value := ui.NewSignal(50.0)
	commits := ui.NewSignal(0)
	tt := scrubTester(value, 0, 100, 1, ScrubLabelProps{
		OnCommit: func(float64) { commits.Update(func(n int) int { return n + 1 }) },
	})
	x, y := scrubCenter(t, tt)

	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + ScrubTravel/4, Y: y})
	if value.Get() == 50 {
		t.Fatal("the drag changed nothing")
	}
	tt.CancelPress()
	if got := value.Get(); got != 50 {
		t.Fatalf("value %v after the cancel, want 50", got)
	}
	if got := commits.Get(); got != 0 {
		t.Fatalf("%d commits after the cancel, want none", got)
	}
}

// The caller's format renders the text, and a caption draws before it.
func TestScrubFormatAndCaption(t *testing.T) {
	value := ui.NewSignal(0.25)
	tt := ui.NewTester(func() {
		ScrubLabel(value, 0, 1, 0.01, ScrubLabelProps{
			Caption: "Scale",
			Format:  func(v float64) string { return fmtPercent(v) },
		}).Label("Scale")
	}, 480, 200)
	tt.Frame()
	if !tt.HasText("Scale") || !tt.HasText("25%") {
		t.Fatalf("texts = %v, want the caption and the formatted value", tt.Texts())
	}
}

// fmtPercent is a caller's format: the value in whole percents.
func fmtPercent(v float64) string {
	return strconv.Itoa(int(v*100+0.5)) + "%"
}

// A disabled label takes no drag and no keys.
func TestScrubDisabled(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := scrubTester(value, 0, 100, 1, ScrubLabelProps{Disabled: true})
	info, ok := tt.AccessByRole(ui.RoleSlider, "Opacity")
	if !ok {
		t.Fatal("the label is not a slider named Opacity")
	}
	x, y := info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + ScrubTravel/2, Y: y})
	tt.Release(ui.Point{X: x + ScrubTravel/2, Y: y})
	if got := value.Get(); got != 50 {
		t.Fatalf("a disabled label dragged to %v, want it held at 50", got)
	}
}

// A nil value pointer is a programming error.
func TestScrubLabelNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil value did not panic")
		}
	}()
	tt := ui.NewTester(func() {
		ScrubLabel(nil, 0, 1, 0.1, ScrubLabelProps{})
	}, 400, 120)
	tt.Frame()
}

// The caption and the value share one row, and the row grows with its
// content, so a wider caption leaves the value in place instead of clipping.
func TestScrubLabelWidthFollowsContent(t *testing.T) {
	value := ui.NewSignal(0.5)
	var narrowEl, wideEl ui.Element
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			narrowEl = ScrubLabel(value, 0, 1, 0.1, ScrubLabelProps{Caption: "A"}).
				Label("narrow")
			wideEl = ScrubLabel(value, 0, 1, 0.1, ScrubLabelProps{Caption: "Much longer"}).
				Label("wide")
		})
	}, 480, 200)
	tt.Frame()
	narrow, wide := narrowEl.LayoutBounds(), wideEl.LayoutBounds()
	if wide.W <= narrow.W {
		t.Fatalf("the longer caption drew %v wide, no more than the shorter's %v", wide.W, narrow.W)
	}
}
