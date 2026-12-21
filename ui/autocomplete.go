package vlenyui

import (
	"strings"

	"github.com/egoist/mygo/style"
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
// no empty-result row. Equal suggestions are drawn as separate rows; the
// caller need not deduplicate them.
//
// suggestions is a slice, or a function, signal, memo or async list giving
// one, and the popup follows it as it changes.
func Autocomplete[L ui.ListValue[string]](value *ui.Signal[string], suggestions L, p AutocompleteProps) ui.Element {
	if value == nil {
		panic("vlenyui: Autocomplete needs a non-nil value pointer")
	}
	tk := theme.Snapshot()
	// A popup opened inside a zoomed canvas takes the canvas's scale.
	scale := popupScale(ui.Current())
	cb := ui.ComboboxBase(value)
	in := cb.Input

	// The kit's text input recipe: the same box, surface, placeholder tone and
	// focus edge as Input, without a trigger's padding or chevron slot.
	m := inputMetrics(tk)
	in.AutoComplete(ui.AutoCompleteList)
	if p.Placeholder != "" {
		in.Placeholder(p.Placeholder)
	}
	el := controlBox(in.Element, tk, m, controlSurfaceInput).
		Style(style.Height(m.height), style.PlaceholderColor(placeholderColor), disabledCursor).
		Disabled(p.Disabled)
	el = fieldEdge(el, tk, false)
	el = withWidth(el, p.Width)

	// The base reports whether the text is what the user typed; matching is
	// the wrapper's, as in MyGo's own autocomplete, and runs only while typing.
	cb.Popup(func(panel ui.Element) {
		scalePopup(panel, scale)
		// The list takes the select's dropdown placement: a gap below the
		// input, the window's edge margin, and a height capped to the room
		// the window has for it.
		applyPanel(panel, dropdownMetrics(tk))
		scroll := ui.ScrollView().Style(style.Shrink(1))
		scroll.Children(func() {
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				ui.For(listRows(autocompleteSuggestions(cb, value, suggestions), func(s string) string { return s }),
					func(r listRow[string]) optionKey { return r.key },
					func(r listRow[string]) { comboboxItem(cb, r.item, nil) })
			})
		})
	}, dropdownPlacement())
	return el
}

// autocompleteSuggestions yields the suggestions to show: those containing the
// typed text, ignoring case, leaving out the one equal to it, and none while
// the text is blank. The function reads the base's filtering and the value,
// and follows the list, so the popup updates as either changes.
func autocompleteSuggestions[L ui.ListValue[string]](cb *ui.ComboboxParts, value *ui.Signal[string], suggestions L) func() []string {
	read := listReader[string](suggestions)
	return func() []string {
		if !cb.Filtering() {
			return nil
		}
		q := value.Get()
		if strings.TrimSpace(q) == "" {
			return nil
		}
		trimmed := strings.TrimSpace(q)
		var shown []string
		for _, s := range comboboxMatching(read(), q) {
			if !strings.EqualFold(s, trimmed) {
				shown = append(shown, s)
			}
		}
		return shown
	}
}
