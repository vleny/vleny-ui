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
// ignores case and surrounding spaces. Equal options are drawn as separate
// rows; the caller need not deduplicate them.
//
// options is a slice, or a function, signal, memo or async list giving one,
// and the popup follows it as it changes.
func Combobox[L ui.ListValue[string]](text *ui.Signal[string], options L, p ComboboxProps) ui.Element {
	if text == nil {
		panic("vlenyui: Combobox needs a non-nil text pointer")
	}
	c := ui.Current()
	tk := theme.Snapshot()
	// A popup opened inside a zoomed canvas takes the canvas's scale.
	scale := popupScale(c)
	cb := ui.ComboboxBase(text)
	in := cb.Input
	rtl := ui.Untrack(c.Direction) == ui.RightToLeft

	// The chevron sits at the trigger's end, outside the text: draw it in the
	// input's paint, as the input lays out no children, and keep the text
	// clear of its slot.
	left, right := comboboxPads(rtl)
	m := inputMetrics(tk)
	in.AutoComplete(ui.AutoCompleteList)
	if p.Placeholder != "" {
		in.Placeholder(p.Placeholder)
	}
	el := in.Element.Disabled(p.Disabled)
	el = controlBox(el, tk, m, controlSurfaceRaised).
		Style(s.Height(m.height), s.Padding(controlPadY, right, controlPadY, left), s.PlaceholderColor(placeholderColor), disabledCursor)
	el = el.Style(triggerFillStates())
	el = fieldEdge(el, tk, false)
	el = withWidth(el, p.Width)
	chevron := Icon("chevron-down")
	el.DrawOver(func(pl *ui.Painter, r ui.Rect) {
		// Below the chevron's slot plus its own size, the glyph is left
		// out; the inset stays reserved, so a trigger this narrow may show
		// no text either, and the caller should give it room.
		if r.W < comboboxChevronSlot+selectGlyphSize {
			return
		}
		tk := theme.OfPainter(pl)
		x := r.X + r.W - controlPadX - selectGlyphSize
		if rtl {
			x = r.X + controlPadX
		}
		y := r.Y + (r.H-selectGlyphSize)/2
		pl.Icon(chevron, ui.Rect{X: x, Y: y, W: selectGlyphSize, H: selectGlyphSize}, tk.Icon)
	})

	// A choice selects the whole text, so the next keystroke replaces it as it
	// did when the base exposed Chosen. The base writes the choice before the
	// option's OnClick runs.
	choose := func() { in.SetTextSelection(0, math.MaxInt) }
	// The base moves the highlight only when the arrows do; Enter right after
	// typing, with nothing highlighted, chooses the first option the text
	// matches, as the old wrapper's typing highlight did.
	in.OnSubmit(func() {
		if !cb.Open() || !cb.Filtering() {
			return
		}
		if _, ok := cb.Highlighted(); ok {
			return
		}
		shown := comboboxOptions(cb, text, options)()
		if len(shown) == 0 {
			return
		}
		in.ReplaceText(0, math.MaxInt, shown[0])
		in.SetTextSelection(0, math.MaxInt)
		cb.Close()
	})
	// The options the popup shows: all until the user types, then those the
	// text matches.
	shown := comboboxOptions(cb, text, options)
	cb.Popup(func(panel ui.Element) {
		scalePopup(panel, scale)
		// The list takes the select's dropdown placement: a gap below the
		// input, the window's edge margin, and a height capped to the room
		// the window has for it.
		applyPanel(panel, dropdownMetrics(tk))
		// The base hides the panel while it has no options yet, before the
		// rows are made. Follow the options instead: show the panel while
		// there are some, so the first Down highlights the first option as it
		// opens, and hide it when the filtered options go.
		panel.Hidden(func() bool { return len(shown()) == 0 })
		scroll := ui.ScrollView().Style(s.Shrink(1))
		scroll.Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.For(listRows(shown, func(s string) string { return s }),
					func(r listRow[string]) optionKey { return r.key },
					func(r listRow[string]) { comboboxItem(cb, r.item, choose) })
			})
		})
	}, dropdownPlacement())
	return el
}

// comboboxOptions yields the options to show: all of them until the user types,
// then those containing the text, ignoring case and surrounding spaces. The
// function reads the base's filtering and the text, and follows the list, so
// the popup updates as either changes.
func comboboxOptions[L ui.ListValue[string]](cb *ui.ComboboxParts, text *ui.Signal[string], options L) func() []string {
	read := listReader[string](options)
	return func() []string {
		list := read()
		if !cb.Filtering() {
			return list
		}
		return comboboxMatching(list, text.Get())
	}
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

// comboboxItem builds one option with the kit's popup row recipe; the
// highlighted row takes the tertiary fill, and the row is named by its text.
// onChoose, when not nil, runs after the choice writes the text, as selecting
// it does.
func comboboxItem(cb *ui.ComboboxParts, option string, onChoose func()) {
	item := cb.Item(option)
	row := stylePopupRow(item, popupRowProps{
		gap:     selectGap,
		fg:      s.Palette.Text,
		checked: true,
	}).Label(option)
	if onChoose != nil {
		row.OnClick(onChoose)
	}
	row.Children(func() { ui.Text(option).Style(s.SingleLine(true)) })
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
