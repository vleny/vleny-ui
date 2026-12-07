package vlenyui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The wrapper aligns the base's row to the inline height, and the plus button
// steps the value by the step's decimals.
func TestDecimalInputSteps(t *testing.T) {
	value := ui.NewSignal("1234.50")
	var rowEl ui.Element
	tr := ui.NewTester(func() {
		rowEl = DecimalInput(value, DecimalInputProps{Step: "0.01"})
	}, 400, 120)
	tr.Frame()
	row := rowEl.Bounds()

	if !near(row.H, InlineHeight) {
		t.Fatalf("row height = %v, want the InlineHeight token %v", row.H, InlineHeight)
	}
	if err := tr.Click("Increase"); err != nil {
		t.Fatalf("click Increase: %v", err)
	}
	if got := value.Get(); got != "1234.51" {
		t.Errorf("value %q after one step, want %q", got, "1234.51")
	}
}

// An out-of-range text leaves the value as it was and marks the input invalid,
// which the enclosing Field shows.
func TestDecimalInputRejectsOutOfRange(t *testing.T) {
	value := ui.NewSignal("")
	tr := ui.NewTester(func() {
		Field(FieldProps{Label: "Amount"}, func() {
			DecimalInput(value, DecimalInputProps{Lo: "10", Step: "0.01"})
		})
	}, 400, 200)
	tr.Frame()

	if err := tr.Click("Amount"); err != nil {
		t.Fatalf("click Amount: %v", err)
	}
	tr.Type("5")
	info, ok := tr.AccessByRole(ui.RoleTextField, "Amount")
	if !ok {
		t.Fatal("no text field named Amount")
	}
	if !info.Invalid {
		t.Errorf("the input = %+v, want it marked invalid", info)
	}
	if got := value.Get(); got != "" {
		t.Errorf("a below-range text changed the value to %q, want it left empty", got)
	}
}

// The zero value is usable: an empty Step means one.
func TestDecimalInputZeroPropsStepOne(t *testing.T) {
	value := ui.NewSignal("41")
	tr := ui.NewTester(func() {
		DecimalInput(value, DecimalInputProps{})
	}, 400, 120)
	tr.Frame()

	if err := tr.Click("Increase"); err != nil {
		t.Fatalf("click Increase: %v", err)
	}
	if got := value.Get(); got != "42" {
		t.Errorf("value %q after one step, want %q", got, "42")
	}
}

// DecimalInput needs the value it edits; a nil one is a programming error,
// caught before the context is read.
func TestDecimalInputNilValuePanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		DecimalInput(nil, DecimalInputProps{})
	})
	if !panicked {
		t.Fatal("DecimalInput with a nil value pointer did not panic")
	}
	if !strings.Contains(msg, "DecimalInput") || !strings.Contains(msg, "value") {
		t.Fatalf("panic message = %q, want it to name DecimalInput and the value pointer", msg)
	}
}
