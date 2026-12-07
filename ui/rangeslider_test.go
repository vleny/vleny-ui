package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The label names both knobs, the low one first.
func TestRangeSliderNamesBothKnobs(t *testing.T) {
	low, high := ui.NewSignal(2.0), ui.NewSignal(8.0)
	tr := ui.NewTester(func() {
		RangeSlider(low, high, 0, 10, RangeSliderProps{Step: 1, Label: "Price"})
	}, 400, 120)
	for _, name := range []string{"Price minimum", "Price maximum"} {
		if _, ok := tr.AccessNamed(name); !ok {
			t.Fatalf("no knob named %q", name)
		}
	}
}

// Tab reaches the low knob and the right arrow steps it by the range slider's
// step.
func TestRangeSliderStepsLowKnob(t *testing.T) {
	low, high := ui.NewSignal(2.0), ui.NewSignal(8.0)
	tr := ui.NewTester(func() {
		RangeSlider(low, high, 0, 10, RangeSliderProps{Step: 1, Label: "Price"})
	}, 400, 120)
	tr.Key(0, ui.KeyTab)
	tr.Key(0, ui.KeyRight)
	if got := low.Get(); got != 3 {
		t.Fatalf("low %v after one step, want 3", got)
	}
	if got := high.Get(); got != 8 {
		t.Fatalf("high %v moved with the low knob, want 8", got)
	}
}

// A nil knob signal is a programming error.
func TestRangeSliderNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil signal did not panic")
		}
	}()
	high := ui.NewSignal(8.0)
	tr := ui.NewTester(func() {
		RangeSlider(nil, high, 0, 10, RangeSliderProps{})
	}, 400, 120)
	tr.Frame()
}
