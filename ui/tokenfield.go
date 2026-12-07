package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TokenFieldProps is a token field's suggestions, name and state. The zero
// value is an enabled field that offers no suggestions and shows no
// placeholder.
type TokenFieldProps struct {
	// Suggestions offers values while the user types; those already tokens
	// are left out. An empty list offers none, and assistive technology sees
	// the inner input as a plain text field rather than a combo box.
	Suggestions []string
	// Placeholder shows in the input while it is empty. An empty placeholder
	// draws none.
	Placeholder string
	// Width sets the field's width in DIPs. Zero leaves it to the parent
	// layout, which is the usual case in a column.
	Width float32
	// Disabled blocks the chips, their removal buttons, the input and the
	// suggestions. It dims them with the rest of the page.
	Disabled bool
	// Label names the field's input for assistive technology. The kit draws
	// no visible text.
	Label string
}

// tokenFieldMetrics is the token field's box: the inline height as a floor and
// the corner of its surface. The height is a floor rather than a fixed height
// because the chips wrap and grow the box past it. The padding is MyGo's: the
// base pads the field and its chips as one layout, so the kit leaves it alone.
func tokenFieldMetrics(tk *theme.Tokens) inputMetric {
	return inputMetrics(tk)
}

// TokenField wraps tokens in a field of chips, as tags or the recipients of a
// mail. MyGo owns the chips, each removal button, the suggestions, Enter and
// the comma adding what was typed, Backspace taking out the last token while
// the input is empty, the focus and the accessible combo box; the kit only
// sets the box and surface of the field around them to match Input, so the two
// line up in a form.
//
// The field must stay a field: the chips wrap and the base owns their gaps, so
// the caller should give it width, not height. Placeholder reaches the inner
// input through the base's field. Disabled is set on the field and inherited
// by the chips and input inside it. Tokens must be unique: the base keys each
// chip by its token, so a repeated token is a programming error that panics in
// the Tester as a duplicate key.
func TokenField(tokens *ui.Signal[[]string], p TokenFieldProps) ui.Element {
	if tokens == nil {
		panic("vlenyui: TokenField needs a non-nil tokens pointer")
	}
	tk := theme.Of()
	m := tokenFieldMetrics(tk)
	f := ui.TokenField(tokens, p.Suggestions)
	if p.Placeholder != "" {
		f.Placeholder(p.Placeholder)
	}
	if p.Label != "" {
		f.Label(p.Label)
	}
	// The base pads the field around the chips it lays out and wraps, so the
	// kit draws only the surface and leaves that inset in place: the control
	// inset would push the chips off the rhythm the base gives them.
	el := controlShell(f.Element, tk, m, tk.ControlFill, tk.Border, tk.TextPrimary).
		Style(s.MinHeight(m.height))
	el = fieldEdge(el, tk, false)
	el = el.Disabled(p.Disabled)
	return withWidth(el, p.Width)
}
