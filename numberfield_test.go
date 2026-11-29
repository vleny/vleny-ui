package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The plus button steps the value, and the base owns the clamp.
func TestNumberFieldSteps(t *testing.T) {
	value := 1.0
	tr := ui.NewTester(func(c *ui.Context) {
		NumberField(c, &value, 1, 9, 1, NumberFieldProps{})
	}, 400, 120)
	if err := tr.Click("Increase"); err != nil {
		t.Fatalf("click Increase: %v", err)
	}
	if value != 2 {
		t.Fatalf("value %v after one step, want 2", value)
	}
}

// The field takes its accessible name from Label.
func TestNumberFieldLabel(t *testing.T) {
	value := 1.0
	tr := ui.NewTester(func(c *ui.Context) {
		NumberField(c, &value, 0, 10, 1, NumberFieldProps{Label: "Copies"})
	}, 400, 120)
	if _, ok := tr.Access("Copies"); !ok {
		t.Fatal("no field named Copies")
	}
}

// The upper arrow of the stepper steps the value.
func TestStepperSteps(t *testing.T) {
	value := 1.0
	tr := ui.NewTester(func(c *ui.Context) {
		Stepper(c, &value, 0, 10, 1, StepperProps{Label: "Volume"})
	}, 400, 160)
	info, ok := tr.Access("Volume")
	if !ok {
		t.Fatal("no stepper named Volume")
	}
	b := info.Bounds
	tr.ClickAt(b.X+b.W/2, b.Y+b.H/4)
	if value != 2 {
		t.Fatalf("value %v after the upper arrow, want 2", value)
	}
}

// Nil value pointers are programming errors.
func TestNumberFieldNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil value did not panic")
		}
	}()
	tr := ui.NewTester(func(c *ui.Context) {
		NumberField(c, nil, 0, 1, 1, NumberFieldProps{})
	}, 400, 120)
	tr.Frame()
}

func TestStepperNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil value did not panic")
		}
	}()
	tr := ui.NewTester(func(c *ui.Context) {
		Stepper(c, nil, 0, 1, 1, StepperProps{})
	}, 400, 120)
	tr.Frame()
}
