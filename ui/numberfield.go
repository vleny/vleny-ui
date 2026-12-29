package vlenyui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberFieldProps is a number field's name, state and width. The zero value
// is an enabled field sized to the base's input and step buttons.
type NumberFieldProps struct {
	// Label names the field's input for assistive technology. An empty label
	// leaves the base's name, the number shown.
	Label string
	// Width sets the whole row in DIPs, input and step buttons together.
	// Zero leaves the base's content width.
	Width float32
	// Disabled blocks typing, the arrows and the buttons.
	Disabled bool
	// KeepPrecision keeps what is typed as the float64 it parses to, between
	// lo and hi, instead of rounding it to step's decimals; stepping still
	// moves by step. Values show in full, padded to at least step's decimals.
	KeepPrecision bool
}

// NumberField edits *value as a number between lo and hi, stepping by step:
// a text input with a minus and a plus button after it. Typed digits apply as
// soon as they form a number in range, and Up and Down step as the buttons do.
// MyGo owns the input, the buttons, the keys, the focus and the accessible
// range; the kit aligns the row to the inline height, names it and takes a
// width. It returns MyGo's number input element, so the caller can reach the
// text input and the step buttons through Input, Decrease and Increase, focus
// the input, and style the row.
//
// The base's input and buttons draw with the kit's compiled theme, so the field
// already shares the input surface, border and text colors; the kit does not
// wrap them in a second box. A nil value pointer is a programming error and
// panics.
func NumberField(value *ui.Signal[float64], lo, hi, step float64, p NumberFieldProps) *ui.NumberInputElement {
	if value == nil {
		panic("vlenyui: NumberField needs a non-nil value pointer")
	}
	row := ui.NumberInput(value, lo, hi, step, ui.NumberInputOptions{KeepPrecision: p.KeepPrecision}).
		Style(style.Height(InlineHeight)).Disabled(p.Disabled)
	if p.Label != "" {
		row.Label(p.Label)
	}
	if p.Width > 0 {
		row.Style(style.Width(p.Width))
	}
	return row
}

// StepperProps is a stepper's name, state and width. The zero value is an
// enabled stepper at the base's narrow width.
type StepperProps struct {
	// Label names the stepper for assistive technology. An empty label leaves
	// it unnamed.
	Label string
	// Width sets the stepper in DIPs. Zero keeps the base's narrow column,
	// which suits a stepper beside a field.
	Width float32
	// Disabled blocks the arrows and the keys.
	Disabled bool
}

// Stepper is a pair of arrows changing *value by step between lo and hi, as a
// number field's stepper beside it. A click steps once, holding an arrow keeps
// stepping, and Up and Down step while it has the focus. MyGo owns the arrows,
// the hold, the keys, the focus and the accessible spin button; the kit only
// aligns the box to the inline height and takes a width.
//
// The base draws with the kit's compiled theme, so it already takes the input
// surface, border and corner. A nil value pointer is a programming error and
// panics.
func Stepper(value *ui.Signal[float64], lo, hi, step float64, p StepperProps) ui.Element {
	if value == nil {
		panic("vlenyui: Stepper needs a non-nil value pointer")
	}
	s := ui.Stepper(value, lo, hi, step).Style(style.Height(InlineHeight)).Disabled(p.Disabled)
	return withWidth(withLabel(s, p.Label), p.Width)
}
