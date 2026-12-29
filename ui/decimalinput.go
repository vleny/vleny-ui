package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DecimalInputProps is a decimal input's bounds, step and width. The zero
// value is an unbounded input stepping by one.
type DecimalInputProps struct {
	// Lo and Hi bound the value, written with at most as many decimals as
	// Step; "" leaves that side unbounded. A bound with more decimals than
	// Step is a programming error, which the base reports by panicking.
	Lo, Hi string
	// Step is the amount the arrows and the buttons move the value by, as a
	// positive decimal string such as "0.01". A step that is not a positive
	// decimal is a programming error, which the base reports by panicking.
	Step string
	// Width sets the row's width in DIPs. Zero leaves it unconstrained.
	Width float32
}

// DecimalInput is a text input editing *value as an exact decimal between Lo
// and Hi, which the arrows Up and Down, and the buttons beside it, step by
// Step: a number input for amounts of money, which it never rounds. *value is
// written with exactly the decimals of Step. What is typed applies as soon as
// it is a number in range; text with more decimals than Step's (other than
// zeros), out of range or not a number leaves *value as it was and marks the
// input with an error the enclosing Field shows. An empty Step steps by one.
//
// Known limitation: MyGo draws the whole row, its input and its two buttons
// with the kit's compiled theme and exposes no handle to them, so the wrapper
// only aligns the row to the inline height and sets its width. The same kind
// of limitation applies to DateField's calendar and SplitButton's shared face.
// A nil value pointer is a programming error and panics.
func DecimalInput(value *ui.Signal[string], p DecimalInputProps) ui.Element {
	if value == nil {
		panic("vlenyui: DecimalInput needs a non-nil value pointer")
	}
	step := p.Step
	if step == "" {
		step = "1"
	}
	row := ui.DecimalInput(value, p.Lo, p.Hi, step).Style(s.Height(InlineHeight))
	return withWidth(row.Element, p.Width)
}
