package vlenyui

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// AutocompleteProps is an autocomplete's placeholder, state and width. The
// zero value is an enabled autocomplete that sizes to its content.
type AutocompleteProps struct {
	// Placeholder shows while the input's text is empty.
	Placeholder string
	// Disabled blocks the input, its keys and the popup.
	Disabled bool
	// Width sets the input's width in DIPs. Zero leaves it unconstrained.
	Width float32
}

// Autocomplete is a text input over suggestions, editing *value: a field with
// a suggestion list under it and no chevron, WinUI's AutoSuggestBox. MyGo owns
// the typing, the filtering signal, the arrows, Enter, Escape, the focus and
// the accessible combo box; the kit draws the field like Input and the popup
// with the select's option rows. A suggestion clicked or chosen with Enter
// fills *value, and the caret stays at its end, so the user continues typing
// from the choice instead of replacing it. The caller names it with Label; the
// kit supplies no visible text.
//
// The popup shows only while the user is typing and the text is not blank, and
// leaves out the suggestion equal to the text, so a finished value offers
// nothing more to take. When nothing matches, the popup disappears and shows
// no empty-result row.
func Autocomplete(c *ui.Context, value *string, suggestions []string, p AutocompleteProps) ui.Element {
	if value == nil {
		panic("vlenyui: Autocomplete needs a non-nil value pointer")
	}
	tk := theme.Of(c)
	cb := ui.ComboboxBase(c, value)
	in := cb.Input

	// The kit's text input recipe: the same box, surface, placeholder tone and
	// focus edge as Input, without a trigger's padding or chevron slot.
	bg, fg, placeholder := inputLook(tk, false)
	m := inputMetrics(tk)
	in = controlBox(in, tk, m, bg, tk.Border, fg).Height(m.height).
		PlaceholderColor(placeholder).
		AutoComplete(ui.AutoCompleteList).Disabled(p.Disabled).
		Placeholder(p.Placeholder)
	in = fieldEdge(in, tk, in.FocusVisible(), false)
	withWidth(in, p.Width)

	// The base reports whether the text is what the user typed; matching is
	// the wrapper's, as in MyGo's own autocomplete, and runs only while typing.
	var shown []string
	if cb.Filtering() && strings.TrimSpace(*value) != "" {
		for _, s := range comboboxMatching(suggestions, *value) {
			if !strings.EqualFold(s, *value) {
				shown = append(shown, s)
			}
		}
	}
	cb.Popup(func(panel ui.Element) {
		// The base attaches the popup flush to the input.
		applyPanel(c, panel, value, tk, dropdownMetrics(tk))
		scroll := ui.Scroll(c).Shrink(1)
		scroll.Children(func() {
			ui.Column(c).FillWidth().Children(func() {
				for _, s := range shown {
					comboboxItem(c, tk, cb, s)
				}
			})
		})
	})
	// Chosen flushes the options' input, so a click or Enter applies in this
	// build pass. Replace the whole text as one edit; the caret then sits at
	// the choice's end, for the user to continue typing from it.
	if choice, ok := cb.Chosen(); ok {
		in.ReplaceText(0, math.MaxInt, choice)
	}
	return in
}
