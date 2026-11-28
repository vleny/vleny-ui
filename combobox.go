package uikit

import (
	"strings"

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
// opens. An option clicked or chosen with Enter is written back to *text. The
// caller names it with Label; the kit supplies no visible text.
//
// The option that matches the typed text first is shown first, and the match
// ignores case and surrounding spaces.
func Combobox(c *ui.Context, text *string, options []string, p ComboboxProps) ui.Element {
	if text == nil {
		panic("uikit: Combobox needs a non-nil text pointer")
	}
	tk := theme.Of(c)
	cb := ui.ComboboxBase(c, text)
	in := cb.Input
	rtl := c.Direction() == ui.RightToLeft
	active := cb.Open() || in.FocusVisible() || in.Hovered()

	// The chevron sits at the trigger's end, outside the text: draw it in the
	// input's paint, as the input lays out no children, and keep the text
	// clear of its slot. The slot mirrors with the text's start.
	chevronSlot := ControlPadX + SelectGlyphSize + SelectGap
	padStart, padEnd := ControlPadX, chevronSlot
	if rtl {
		padStart, padEnd = chevronSlot, ControlPadX
	}
	in.Height(InlineHeight).Padding(ControlPadY, padEnd, ControlPadY, padStart).
		Radius(tk.BorderRadiusSM).Background(tk.BgContainer).
		Border(1, selectBorder(tk, active)).TextColor(tk.Text).
		PlaceholderColor(tk.TextPlaceholder).FontSize(tk.FontSize).
		AutoComplete(ui.AutoCompleteList).Disabled(p.Disabled)
	if p.Placeholder != "" {
		in.Placeholder(p.Placeholder)
	}
	if p.Width > 0 {
		in.Width(p.Width)
	}
	chevron := Icon("chevron-down")
	in.DrawOver(func(pl *ui.Painter, r ui.Rect) {
		// Too narrow to hold both the text's start and the glyph, the
		// trigger keeps the text alone.
		if r.W < chevronSlot+SelectGlyphSize {
			return
		}
		x := r.X + r.W - ControlPadX - SelectGlyphSize
		if rtl {
			x = r.X + ControlPadX
		}
		y := r.Y + (r.H-SelectGlyphSize)/2
		pl.Icon(chevron, ui.Rect{X: x, Y: y, W: SelectGlyphSize, H: SelectGlyphSize}, tk.Icon)
	})

	// The base reports whether the text is what the user typed; matching is
	// the wrapper's, as in MyGo's own Combobox, and runs only while typing.
	shown := options
	if cb.Filtering() {
		shown = comboboxMatching(options, *text)
	}
	cb.Popup(func(panel ui.Element) {
		panel.Margin(PopoverGap, 0, 0, 0)
		applyPanel(panel, tk, popupMetrics(tk))
		for _, opt := range shown {
			comboboxItem(c, tk, cb, opt)
		}
	})
	// Chosen flushes the options' input, so a click or Enter applies in this
	// build pass; the text input syncs the pointer on the next one.
	if choice, ok := cb.Chosen(); ok {
		*text = choice
	}
	return in
}

// comboboxItem builds one option with the select's row recipe: the highlighted
// row takes the tertiary fill, and the row is named by its text.
func comboboxItem(c *ui.Context, tk *theme.Tokens, cb ui.ComboboxParts, option string) {
	item := cb.Item(option)
	bg := ui.Transparent
	if item.Highlighted() {
		bg = tk.FillTertiary
	}
	item.Padding(SelectItemPadY, SelectItemPadX).Radius(tk.BorderRadiusSM).
		Gap(SelectGap).AlignItems(ui.Center).FontSize(tk.FontSize).
		Background(bg).TextColor(tk.Text).Label(option)
	item.Children(func() { ui.Text(c, option).SingleLine() })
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
