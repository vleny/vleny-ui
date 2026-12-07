package vlenyui

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ComboboxProps is a combobox's placeholder, state and width. The zero value
// is an enabled combobox that sizes to its content.
type ComboboxProps struct {
	// Placeholder shows while the input's text is empty. An empty placeholder
	// draws no placeholder.
	Placeholder string
	// Disabled blocks the input, its keys and the popup.
	Disabled bool
	// Width sets the trigger's width in DIPs. Zero leaves it unconstrained:
	// the trigger takes the width its parent layout gives it.
	Width float32
}

// Combobox is a text input over options, editing *text. MyGo owns the typing,
// the filtering signal, the arrows, Enter, Escape, the focus and the accessible
// combo box; the kit draws the trigger like a select's and the popup with the
// select's option rows, filtering options to what was typed after the popup
// opens. An option clicked or chosen with Enter replaces *text and is selected,
// so the next keystroke replaces it instead of appending. The caller names it
// with Label; the kit supplies no visible text.
//
// The chevron is painted on the input, so a click on it is a click in the
// input and opens the popup. While the popup shows, a click in the input does
// not close it: Escape, losing the focus, or choosing an option closes it. When
// nothing matches, the popup disappears and shows no empty-result row; the kit
// supplies no copy.
//
// The option that matches the typed text first is shown first, and the match
// ignores case and surrounding spaces.
func Combobox(text *string, options []string, p ComboboxProps) ui.Element {
	c := ui.Current()
	if text == nil {
		panic("vlenyui: Combobox needs a non-nil text pointer")
	}
	tk := theme.Of()
	cb := ui.ComboboxBase(text)
	in := cb.Input
	rtl := c.Direction() == ui.RightToLeft
	active := cb.Open() || in.FocusVisible() || in.Hovered()

	// The chevron sits at the trigger's end, outside the text: draw it in the
	// input's paint, as the input lays out no children, and keep the text
	// clear of its slot.
	left, right := comboboxPads(rtl)
	m := inputMetrics(tk)
	// TODO(mygo 1.0): .Height(m.height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(right) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .PlaceholderColor(tk.TextPlaceholder) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PlaceholderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	in = controlBox(in, tk, m, triggerFill(tk, in), controlBorder(tk, active), tk.TextPrimary).
		Style(s.Height(m.height), s.Padding(controlPadY, right, controlPadY, left), s.PlaceholderColor(tk.TextPlaceholder)).
		AutoComplete(ui.AutoCompleteList).Disabled(p.Disabled).
		Placeholder(p.Placeholder)
	in = fieldEdge(in, tk, cb.Open() || in.FocusVisible(), false)
	withWidth(in, p.Width)
	chevron := Icon("chevron-down")
	in.DrawOver(func(pl *ui.Painter, r ui.Rect) {
		// Below the chevron's slot plus its own size, the glyph is left
		// out; the inset stays reserved, so a trigger this narrow may show
		// no text either, and the caller should give it room.
		if r.W < comboboxChevronSlot+selectGlyphSize {
			return
		}
		x := r.X + r.W - controlPadX - selectGlyphSize
		if rtl {
			x = r.X + controlPadX
		}
		y := r.Y + (r.H-selectGlyphSize)/2
		pl.Icon(chevron, ui.Rect{X: x, Y: y, W: selectGlyphSize, H: selectGlyphSize}, tk.Icon)
	})

	// The base reports whether the text is what the user typed; matching is
	// the wrapper's, as in MyGo's own Combobox, and runs only while typing.
	shown := options
	if cb.Filtering() {
		shown = comboboxMatching(options, *text)
	}
	cb.Popup(func(panel ui.Element) {
		// The base attaches the popup flush to the input, as the select's
		// popup sits against its trigger.
		applyPanel(panel, text, tk, dropdownMetrics(tk))
		scroll := ui.ScrollView().Style(s.Shrink(1))
		scroll.Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				for _, opt := range shown {
					comboboxItem(tk, cb, opt)
				}
			})
		})
	})
	// Chosen flushes the options' input, so a click or Enter applies in this
	// build pass. Replace the whole text as one edit and keep it selected, so
	// the next keystroke replaces the choice.
	// TODO(mygo 1.0): .Chosen is not in 1.0: see docs/ui/migration.md
	if choice, ok := cb.Chosen(); ok {
		in.ReplaceText(0, math.MaxInt, choice)
		in.SetTextSelection(0, math.MaxInt)
	}
	return in
}

// comboboxChevronSlot is the trigger's inset at the chevron's end: the control
// padding, the glyph, and the gap before it.
const comboboxChevronSlot = controlPadX + selectGlyphSize + selectGap

// comboboxPads returns the trigger's left and right padding. The chevron's slot
// sits at the inline end, which swaps with the start right to left.
func comboboxPads(rightToLeft bool) (left, right float32) {
	if rightToLeft {
		return comboboxChevronSlot, controlPadX
	}
	return controlPadX, comboboxChevronSlot
}

// comboboxItem builds one option with the select's row recipe: the highlighted
// row takes the tertiary fill, and the row is named by its text. It is the same
// row as select.go's selectItem; a change to the recipe needs to move both.
func comboboxItem(tk *theme.Tokens, cb ui.ComboboxParts, option string) {
	item := cb.Item(option)
	stylePopupRow(item, tk, popupRowProps{
		gap:         selectGap,
		fg:          tk.TextPrimary,
		highlighted: item.Highlighted(),
	}).Label(option)
	item.Children(func() { ui.Text(option).Style(s.SingleLine(true)) })
}

// comboboxMatching returns the options containing query, ignoring case and
// surrounding spaces, those starting with it first. A blank query matches every
// option.
func comboboxMatching(options []string, query string) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return options
	}
	var starts, contains []string
	for _, o := range options {
		switch l := strings.ToLower(o); {
		case strings.HasPrefix(l, q):
			starts = append(starts, o)
		case strings.Contains(l, q):
			contains = append(contains, o)
		}
	}
	return append(starts, contains...)
}
