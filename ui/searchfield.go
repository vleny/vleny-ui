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
// The field's box is InlineHeight (32 DIPs) tall, and MyGo's search input owns
// that box, its padding included: a click anywhere in the field, padding
// included, focuses typing.
func SearchField(query *ui.Signal[string], p SearchFieldProps) *ui.TextInputElement {
	if query == nil {
		panic("vlenyui: SearchField needs a non-nil query pointer")
	}
	tk := theme.Snapshot()
	m := searchFieldMetrics(tk)

	f := ui.SearchField(query)
	f.Placeholder(p.Placeholder)
	f.Disabled(p.Disabled)
	// MyGo's search field reserves room for its magnifier and clear button in
	// its own padding, so the kit draws the surface without touching it: the
	// shared control inset would start the text under the magnifier.
	el := controlShell(f.Element, tk, m, controlSurfaceRaised).Style(s.Height(m.height), disabledCursor)
	el = fieldEdge(el, tk, false)
	withWidth(withLabel(el, p.Label), p.Width)
	return f
}

// searchFieldMetrics is the field's outer box: the input's box, so a search
// field lines up with Input.
func searchFieldMetrics(tk *theme.Tokens) inputMetric {
	return inputMetrics(tk)
}
