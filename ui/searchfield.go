package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// SearchFieldProps is a search field's placeholder, width, state and name. The
// zero value is an enabled field that sizes to its parent and draws no
// placeholder.
type SearchFieldProps struct {
	// Placeholder shows in the input while the query is empty. Empty draws
	// none, including the base's localized placeholder.
	Placeholder string
	// Width sets the field's width in DIPs. Zero leaves it unconstrained: the
	// field takes the width its parent layout gives it.
	Width float32
	// Disabled blocks typing, the clear button and the focus.
	Disabled bool
	// Label names the input for assistive technology and for finding it in
	// tests. Empty leaves it unnamed.
	Label string
}

// SearchField wraps MyGo's search field, editing *query: MyGo owns the
// magnifying glass, the clear button, Escape clearing, Enter submitting, the
// focus and the search semantics; the kit sets the field's box and surface so
// a search field lines up with Input. The caller names it with Label; the kit
// supplies no visible text.
//
// The field's visible box is InlineHeight (32 DIPs) tall, but the accessible
// input inside it is only one line tall: MyGo's base sizes the input to the
// line and keeps its padding and border on the outer field, which its public
// API cannot resize. The kit keeps the 32-high recipe and accepts the smaller
// accessible bounds; a click anywhere in the field, padding included,
// focuses the input.
func SearchField(query *string, p SearchFieldProps) ui.Element {
	if query == nil {
		panic("vlenyui: SearchField needs a non-nil query pointer")
	}
	tk := theme.Of()
	m := searchFieldMetrics(tk)

	// TODO(mygo 1.0): .Height(m.height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	f := controlBox(ui.SearchField(query), tk, m, tk.ControlFill, tk.Border, tk.TextPrimary).
		Style(s.Height(m.height)).Placeholder(p.Placeholder)
	f = fieldEdge(f, tk, f.Focused(), false)
	return withWidth(withLabel(f.Disabled(p.Disabled), p.Label), p.Width)
}

// searchFieldMetrics is the field's outer box: the input's box, so a search
// field lines up with Input.
func searchFieldMetrics(tk *theme.Tokens) inputMetric {
	return inputMetrics(tk)
}
