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
// The kit aligns the row to the inline height and takes a width. It returns
// MyGo's number input element, so the caller can reach the text input and the
// step buttons through Input, Decrease and Increase, focus the input, and
// style or name the row. A nil value pointer is a programming error and
// panics.
func DecimalInput(value *ui.Signal[string], p DecimalInputProps) *ui.NumberInputElement {
	if value == nil {
		panic("vlenyui: DecimalInput needs a non-nil value pointer")
	}
	step := p.Step
	if step == "" {
		step = "1"
	}
	row := ui.DecimalInput(value, p.Lo, p.Hi, step).Style(s.Height(InlineHeight))
	if p.Width > 0 {
		row.Style(s.Width(p.Width))
	}
	return row
}
