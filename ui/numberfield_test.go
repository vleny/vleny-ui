package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The plus button steps the value, and the base owns the clamp.
func TestNumberFieldSteps(t *testing.T) {
	value := ui.NewSignal(1.0)
	tr := ui.NewTester(func() {
		NumberField(value, 1, 9, 1, NumberFieldProps{})
	}, 400, 120)
	if err := tr.Click("Increase"); err != nil {
		t.Fatalf("click Increase: %v", err)
	}
	if got := value.Get(); got != 2 {
		t.Fatalf("value %v after one step, want 2", got)
	}
}

// The field takes its accessible name from Label.
func TestNumberFieldLabel(t *testing.T) {
	value := ui.NewSignal(1.0)
	tr := ui.NewTester(func() {
		NumberField(value, 0, 10, 1, NumberFieldProps{Label: "Copies"})
	}, 400, 120)
	if _, ok := tr.AccessNamed("Copies"); !ok {
		t.Fatal("no field named Copies")
	}
}

// The upper arrow of the stepper steps the value.
func TestStepperSteps(t *testing.T) {
	value := ui.NewSignal(1.0)
	tr := ui.NewTester(func() {
		Stepper(value, 0, 10, 1, StepperProps{Label: "Volume"})
	}, 400, 160)
	info, ok := tr.AccessNamed("Volume")
	if !ok {
		t.Fatal("no stepper named Volume")
	}
	b := info.Bounds
	tr.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/4})
	if got := value.Get(); got != 2 {
		t.Fatalf("value %v after the upper arrow, want 2", got)
	}
}

// Nil value pointers are programming errors.
func TestNumberFieldNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil value did not panic")
		}
	}()
	tr := ui.NewTester(func() {
		NumberField(nil, 0, 1, 1, NumberFieldProps{})
	}, 400, 120)
	tr.Frame()
}

func TestStepperNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil value did not panic")
		}
	}()
	tr := ui.NewTester(func() {
		Stepper(nil, 0, 1, 1, StepperProps{})
	}, 400, 120)
	tr.Frame()
}

// KeepPrecision keeps typed digits as the float64 they parse to while the
// buttons still step by step.
func TestNumberFieldKeepPrecision(t *testing.T) {
	value := ui.NewSignal(2.0)
	tr := ui.NewTester(func() {
		NumberField(value, 0, 10, 0.1, NumberFieldProps{Label: "Copies", KeepPrecision: true})
	}, 400, 120)
	tr.Frame()
	tr.Key(0, ui.KeyTab)
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("0.375")
	if got := value.Peek(); got != 0.375 {
		t.Fatalf("typed 0.375 with KeepPrecision: value %v, want 0.375", got)
	}
	if err := tr.Click("Increase"); err != nil {
		t.Fatalf("click Increase: %v", err)
	}
	if got := value.Peek(); got != 0.475 {
		t.Errorf("one step up from 0.375: value %v, want 0.475", got)
	}
}
