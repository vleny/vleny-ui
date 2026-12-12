package vlenyui

import (
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// sliderTester shows one labeled slider, wide enough to drag.
func sliderTester(value *ui.Signal[float64], lo, hi float64, p SliderProps) *ui.Tester {
	return ui.NewTester(func() {
		Slider(value, lo, hi, p).Style(s.Width(200)).Label("Volume")
	}, 320, 240)
}

// The arrows move by Step, and Home and End reach the ends of the range. The
// accessible range follows lo and hi.
func TestSliderArrowsAndStep(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := sliderTester(value, 0, 100, SliderProps{Step: 10})
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("the slider is not named Volume")
	}
	if info.Min != 0 || info.Max != 100 || info.Now != 50 {
		t.Errorf("range = %v..%v now %v, want 0..100 now 50", info.Min, info.Max, info.Now)
	}

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if value.Get() != 60 {
		t.Errorf("Right with Step 10 = %v, want 60", value.Get())
	}
	tt.Key(0, ui.KeyLeft)
	if value.Get() != 50 {
		t.Errorf("Left with Step 10 = %v, want 50", value.Get())
	}
	tt.Key(0, ui.KeyHome)
	if value.Get() != 0 {
		t.Errorf("Home = %v, want the low end 0", value.Get())
	}
	tt.Key(0, ui.KeyEnd)
	if value.Get() != 100 {
		t.Errorf("End = %v, want the high end 100", value.Get())
	}
}

// A zero Step leaves the base's default: a hundredth of the range per arrow.
func TestSliderDefaultStep(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := sliderTester(value, 0, 100, SliderProps{})
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if value.Get() != 51 {
		t.Errorf("Right with the default step = %v, want 51", value.Get())
	}
}

// Right to left, lo is at the right, so the arrows swap: Left raises the value
// and Right lowers it.
func TestSliderRTLSwapsArrows(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := sliderTester(value, 0, 100, SliderProps{Step: 10})
	tt.SetDirection(ui.RightToLeft)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if value.Get() != 60 {
		t.Errorf("Left right to left = %v, want 60", value.Get())
	}
	tt.Key(0, ui.KeyRight)
	if value.Get() != 50 {
		t.Errorf("Right right to left = %v, want 50", value.Get())
	}
}

// A drag across the track sets the value at the pointer, and the ends clamp.
func TestSliderDragSetsValue(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := sliderTester(value, 0, 100, SliderProps{Step: 10})
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("the slider is not named Volume")
	}
	r := info.Bounds
	y := r.Y + r.H/2

	tt.Press(ui.Point{X: r.X + 0.5, Y: y}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W - 0.5, Y: y})
	tt.Release(ui.Point{X: r.X + r.W - 0.5, Y: y})
	if value.Get() != 100 {
		t.Errorf("dragging to the right end = %v, want 100", value.Get())
	}

	tt.Press(ui.Point{X: r.X + r.W - 0.5, Y: y}, 0)
	tt.MoveTo(ui.Point{X: r.X + 0.5, Y: y})
	tt.Release(ui.Point{X: r.X + 0.5, Y: y})
	if value.Get() != 0 {
		t.Errorf("dragging to the left end = %v, want 0", value.Get())
	}
}

// Right to left, dragging to the left raises the value and dragging to the
// right lowers it.
func TestSliderRTLDrag(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := sliderTester(value, 0, 100, SliderProps{Step: 10})
	tt.SetDirection(ui.RightToLeft)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("the slider is not named Volume")
	}
	r := info.Bounds
	y := r.Y + r.H/2

	tt.Press(ui.Point{X: r.X + 0.5, Y: y}, 0)
	tt.Release(ui.Point{X: r.X + 0.5, Y: y})
	if value.Get() != 100 {
		t.Errorf("pressing the left end right to left = %v, want 100", value.Get())
	}

	tt.Press(ui.Point{X: r.X + r.W - 0.5, Y: y}, 0)
	tt.Release(ui.Point{X: r.X + r.W - 0.5, Y: y})
	if value.Get() != 0 {
		t.Errorf("pressing the right end right to left = %v, want 0", value.Get())
	}
}

// A slider with no width of its own keeps sliderMinWidth in a row, so the
// track does not collapse to the thumb.
func TestSliderRowKeepsATrack(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := ui.NewTester(func() {
		ui.Row().Children(func() {
			Slider(value, 0, 100, SliderProps{}).Label("Volume")
		})
	}, 320, 240)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("the slider is not named Volume")
	}
	if info.Bounds.W < sliderMinWidth {
		t.Errorf("unconstrained slider width = %v, want at least sliderMinWidth %v",
			info.Bounds.W, sliderMinWidth)
	}
	if info.Bounds.W <= sliderThumbSize {
		t.Errorf("slider width %v leaves no track for the %v thumb", info.Bounds.W, sliderThumbSize)
	}
}

// sliderThumbX maps a value to its physical x: lo at the left, or at the
// right right to left.
func TestSliderThumbX(t *testing.T) {
	const trackX, trackW float32 = 10, 100
	cases := []struct {
		name  string
		value float64
		rtl   bool
		want  float32
	}{
		{"ltr low", 0, false, trackX},
		{"ltr middle", 50, false, trackX + trackW/2},
		{"ltr high", 100, false, trackX + trackW},
		{"rtl low", 0, true, trackX + trackW},
		{"rtl middle", 50, true, trackX + trackW/2},
		{"rtl high", 100, true, trackX},
	}
	for _, tc := range cases {
		if got := sliderThumbX(trackX, trackW, tc.value, 0, 100, tc.rtl); got != tc.want {
			t.Errorf("%s: sliderThumbX = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// sliderFraction clamps to [0,1], and an empty range or a NaN value sits at
// the low end.
func TestSliderFraction(t *testing.T) {
	cases := []struct {
		name          string
		value, lo, hi float64
		want          float32
	}{
		{"low", 0, 0, 100, 0},
		{"middle", 50, 0, 100, 0.5},
		{"high", 100, 0, 100, 1},
		{"below", -20, 0, 100, 0},
		{"above", 120, 0, 100, 1},
		{"empty range", 5, 10, 10, 0},
		{"inverted range", 5, 10, 0, 0},
	}
	for _, tc := range cases {
		if got := sliderFraction(tc.value, tc.lo, tc.hi); got != tc.want {
			t.Errorf("%s: sliderFraction(%v, %v, %v) = %v, want %v",
				tc.name, tc.value, tc.lo, tc.hi, got, tc.want)
		}
	}
}

// The thumb's disc and its outline hold still at every pointer state; its
// accent dot steps through the accent's pointer tones, mixing between them and
// clamping past either end.
func TestSliderThumbLook(t *testing.T) {
	tk := theme.Dark()
	edge := tk.BorderHover(sliderThumbEdgeLift)

	for _, state := range []float32{0, 1, 2} {
		disc, gotEdge, _ := sliderThumbLook(&tk, state)
		if disc != tk.SurfaceRaised || gotEdge != edge {
			t.Errorf("state %v: disc = %v/%v, want %v/%v", state, disc, gotEdge, tk.SurfaceRaised, edge)
		}
	}

	cases := []struct {
		name  string
		state float32
		want  s.Color
	}{
		{"rest", 0, tk.Accent},
		{"hot", 1, tk.AccentHover},
		{"pressed", 2, tk.AccentActive},
		{"below rest", -1, tk.Accent},
		{"past pressed", 3, tk.AccentActive},
	}
	for _, tc := range cases {
		if _, _, dot := sliderThumbLook(&tk, tc.state); dot != tc.want {
			t.Errorf("%s: dot = %v, want %v", tc.name, dot, tc.want)
		}
	}

	if _, _, dot := sliderThumbLook(&tk, 0.5); dot != theme.Mix(tk.Accent, tk.AccentHover, 0.5) {
		t.Errorf("between rest and hot: dot = %v, want the mix", dot)
	}
	if _, _, dot := sliderThumbLook(&tk, 1.5); dot != theme.Mix(tk.AccentHover, tk.AccentActive, 0.5) {
		t.Errorf("between hot and pressed: dot = %v, want the mix", dot)
	}
}

// The dot rests a little under its base size, grows under the pointer, and
// shrinks below the rest size while pressed, so a held thumb reads as held.
func TestSliderThumbDot(t *testing.T) {
	const tol = 1e-4
	check := func(name string, hot, press, wantScale float32) {
		got := sliderThumbDot(hot, press)
		want := sliderThumbDotSize * wantScale
		if math.Abs(float64(got-want)) > tol {
			t.Errorf("%s: dot = %v, want %v", name, got, want)
		}
	}
	check("rest", 0, 0, sliderThumbDotRest)
	check("hot", 1, 0, sliderThumbDotHot)
	check("pressed", 1, 1, sliderThumbDotPress)
	check("halfway to hot", 0.5, 0, (sliderThumbDotRest+sliderThumbDotHot)/2)
	check("halfway from hot to pressed", 1, 0.5, (sliderThumbDotHot+sliderThumbDotPress)/2)

	if !(sliderThumbDotPress < sliderThumbDotRest && sliderThumbDotRest < sliderThumbDotHot) {
		t.Errorf("scales %v/%v/%v, want pressed < rest < hot",
			sliderThumbDotPress, sliderThumbDotRest, sliderThumbDotHot)
	}
}

// Slider needs the value it sets; a nil one is a programming error, caught
// before the context is read.
func TestSliderNilValuePanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		Slider(nil, 0, 100, SliderProps{})
	})
	if !panicked {
		t.Fatal("Slider with a nil value signal did not panic")
	}
	if !strings.Contains(msg, "Slider") || !strings.Contains(msg, "value") {
		t.Fatalf("panic message = %q, want it to name Slider and the value signal", msg)
	}
}

// sliderTickX spaces the ticks evenly from lo's end toward hi: the first tick
// sits at lo, the last at hi when the range divides evenly, and the rest
// between, mirrored right to left.
func TestSliderTickPositions(t *testing.T) {
	const trackX, trackW float32 = 10, 100
	cases := []struct {
		name string
		k    int
		rtl  bool
		want float32
	}{
		{"ltr first at lo", 0, false, trackX},
		{"ltr middle", 5, false, trackX + trackW/2},
		{"ltr last at hi", 10, false, trackX + trackW},
		{"rtl first at lo", 0, true, trackX + trackW},
		{"rtl middle", 5, true, trackX + trackW/2},
		{"rtl last at hi", 10, true, trackX},
	}
	for _, tc := range cases {
		if got := sliderTickX(trackX, trackW, tc.k, 10, 0, 100, tc.rtl); got != tc.want {
			t.Errorf("%s: sliderTickX = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// sliderTickCount counts lo and every multiple of step from it up to hi, and
// leaves the ticks out without a step, without a real range, or past the cap.
func TestSliderTickCount(t *testing.T) {
	cases := []struct {
		name         string
		lo, hi, step float64
		want         int
	}{
		{"tens", 0, 100, 10, 11},
		{"at the cap", 0, 100, 1, sliderTickMax},
		{"past the cap", 0, 100, 0.5, 0},
		{"just past the cap", 0, 100, 0.99, 0},
		{"uneven range", 0, 10, 3, 4},
		{"no step", 0, 100, 0, 0},
		{"negative step", 0, 100, -10, 0},
		{"empty range", 10, 10, 1, 0},
		{"inverted range", 10, 0, 1, 0},
	}
	for _, tc := range cases {
		if got := sliderTickCount(tc.lo, tc.hi, tc.step); got != tc.want {
			t.Errorf("%s: sliderTickCount(%v, %v, %v) = %d, want %d",
				tc.name, tc.lo, tc.hi, tc.step, got, tc.want)
		}
	}
}

// Ticks change only what is drawn: the arrows still move by Step, and the
// accessible range still follows lo and hi.
func TestSliderTicksFollowStep(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := sliderTester(value, 0, 100, SliderProps{Step: 10, Ticks: true})
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("the slider is not named Volume")
	}
	if info.Min != 0 || info.Max != 100 || info.Now != 50 {
		t.Errorf("range = %v..%v now %v, want 0..100 now 50", info.Min, info.Max, info.Now)
	}

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if value.Get() != 60 {
		t.Errorf("Right with ticks and Step 10 = %v, want 60", value.Get())
	}
}

// Ticks off draws nothing and leaves the slider as it was.
func TestSliderTicksOffByDefault(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := sliderTester(value, 0, 100, SliderProps{Step: 10})
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if value.Get() != 60 {
		t.Errorf("Right with Step 10 and no ticks = %v, want 60", value.Get())
	}
}
