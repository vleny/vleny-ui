package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// SearchFieldProps is a search field's placeholder, width, state and name. The
// zero value is an enabled field that sizes to its parent and shows the base's
// own placeholder.
type SearchFieldProps struct {
	// Placeholder shows in the input while the query is empty. Empty keeps the
	// base's localized placeholder.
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
// API cannot resize (L-010). The kit keeps the 32-high recipe and accepts the
// smaller accessible bounds; a click anywhere in the field, padding included,
// focuses the input.
func SearchField(c *ui.Context, query *string, p SearchFieldProps) ui.Element {
	if query == nil {
		panic("uikit: SearchField needs a non-nil query pointer")
	}
	tk := theme.Of(c)
	m := searchFieldMetrics(tk)

	f := ui.SearchField(c, query)
	f.Height(m.height).Padding(m.padY, m.padX).
		Radius(m.radius).Background(tk.BgContainer).
		Border(1, tk.Border).FontSize(tk.FontSize).TextColor(tk.Text)
	if p.Placeholder != "" {
		f.Placeholder(p.Placeholder)
	}
	if p.Label != "" {
		f.Label(p.Label)
	}
	if p.Width > 0 {
		f.Width(p.Width)
	}
	return f.Disabled(p.Disabled)
}

// searchFieldMetrics is the field's outer box: the input's box, so a search
// field lines up with Input.
func searchFieldMetrics(tk *theme.Tokens) inputMetric {
	return inputMetrics(tk)
}
