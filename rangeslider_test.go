package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The label names both knobs, the low one first.
func TestRangeSliderNamesBothKnobs(t *testing.T) {
	low, high := 2.0, 8.0
	tr := ui.NewTester(func(c *ui.Context) {
		RangeSlider(c, &low, &high, 0, 10, RangeSliderProps{Step: 1, Label: "Price"})
	}, 400, 120)
	for _, name := range []string{"Price minimum", "Price maximum"} {
		if _, ok := tr.Access(name); !ok {
			t.Fatalf("no knob named %q", name)
		}
	}
}

// Tab reaches the low knob and the right arrow steps it by the range slider's
// step.
func TestRangeSliderStepsLowKnob(t *testing.T) {
	low, high := 2.0, 8.0
	tr := ui.NewTester(func(c *ui.Context) {
		RangeSlider(c, &low, &high, 0, 10, RangeSliderProps{Step: 1, Label: "Price"})
	}, 400, 120)
	tr.Key(0, ui.KeyTab)
	tr.Key(0, ui.KeyRight)
	if low != 3 {
		t.Fatalf("low %v after one step, want 3", low)
	}
	if high != 8 {
		t.Fatalf("high %v moved with the low knob, want 8", high)
	}
}

// A nil knob pointer is a programming error.
func TestRangeSliderNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil pointer did not panic")
		}
	}()
	high := 8.0
	tr := ui.NewTester(func(c *ui.Context) {
		RangeSlider(c, nil, &high, 0, 10, RangeSliderProps{})
	}, 400, 120)
	tr.Frame()
}
