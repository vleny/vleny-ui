package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// SelectOption is one choice of a Select. Value is what the selected pointer
// holds; Label is what the trigger and the option show, and names the option
// for assistive technology.
type SelectOption[T comparable] struct {
	Value T
	Label string
}

// SelectProps is a select's placeholder, state and width. The zero value is an
// enabled select that sizes to its content.
type SelectProps struct {
	// Placeholder shows while selected holds no option's value. An empty
	// placeholder draws an empty trigger.
	Placeholder string
	// Disabled blocks the trigger, the keys and the popup.
	Disabled bool
	// Width sets the trigger's width in DIPs; zero sizes it to its content.
	Width float32
}

// selectMetric is the select's geometry: the trigger's height, inset, gap and
// text size, and the options' inset, which share the trigger's corner and
// glyph size.
type selectMetric struct {
	height, triggerPadY, triggerPadX float32
	itemPadY, itemPadX               float32
	gap, glyph, radius, fontSize     float32
}

// selectMetrics is the select's box. The trigger takes the inline height, so
// it lines up with a text input and a table control; its text keeps the body
// size, while the options sit closer together than the trigger's padding.
func selectMetrics(tk *theme.Tokens) selectMetric {
	return selectMetric{
		height:      InlineHeight,
		triggerPadY: SelectTriggerPadY,
		triggerPadX: SelectTriggerPadX,
		itemPadY:    SelectItemPadY,
		itemPadX:    SelectItemPadX,
		gap:         SelectGap,
		glyph:       SelectGlyphSize,
		radius:      tk.BorderRadiusSM,
		fontSize:    tk.FontSize,
	}
}

// selectText returns what the trigger shows: the matching option's label, or
// the placeholder when no option holds value. The second result reports that
// the trigger shows the placeholder.
func selectText[T comparable](options []SelectOption[T], value T, placeholder string) (string, bool) {
	for _, opt := range options {
		if opt.Value == value {
			return opt.Label, false
		}
	}
	return placeholder, true
}

// selectBorder is the trigger's edge: the resting border, or the established
// mix of the border and text tokens while the select is hovered, focused or
// open. The palette has no separate border-hover role, so the mix the check
// box and radio already use marks the active state.
func selectBorder(tk *theme.Tokens, active bool) ui.Color {
	if active {
		return theme.Mix(tk.Border, tk.Text, 0.25)
	}
	return tk.Border
}

// Select is a select over options, choosing *selected. The trigger shows the
// matching option's label or the placeholder. MyGo owns the trigger's focus,
// the arrows, Home and End, Enter and Space, Escape, the press outside and the
// accessible popup button; the kit owns the trigger's box and the popup's
// surface. An empty options list draws an empty popup.
func Select[T comparable](c *ui.Context, selected *T, options []SelectOption[T], p SelectProps) ui.Element {
	if selected == nil {
		panic("uikit: Select needs a non-nil selected pointer")
	}
	tk := theme.Of(c)
	m := selectMetrics(tk)
	sel := ui.SelectBase(c, selected)
	trig := sel.Trigger

	text, placeholder := selectText(options, *selected, p.Placeholder)
	fg := tk.Text
	if placeholder {
		fg = tk.TextPlaceholder
	}
	active := sel.Open() || trig.FocusVisible() || trig.Hovered()
	trig.Height(m.height).Padding(m.triggerPadY, m.triggerPadX).
		Gap(m.gap).AlignItems(ui.Center).Cursor(ui.CursorPointer).
		Radius(m.radius).Background(tk.BgContainer).
		Border(1, selectBorder(tk, active)).TextColor(fg).
		FontSize(m.fontSize).Disabled(p.Disabled)
	if p.Width > 0 {
		trig.Width(p.Width)
	}
	trig.Children(func() {
		// An empty text still takes the free space, so the chevron stays at
		// the trigger's end.
		ui.Text(c, text).SingleLine().Grow(1)
		ui.Icon(c, Icon("chevron-down")).Size(m.glyph, m.glyph).
			TextColor(tk.Icon).Shrink(0).AccessHidden(true)
	})

	sel.Popup(func(panel ui.Element) {
		applyPanel(panel, tk, popupMetrics(tk))
		for _, opt := range options {
			selectItem(c, tk, sel, opt, opt.Value == *selected, m)
		}
	})
	return trig
}

// selectItem builds one option. The option the pointer or the arrows are on
// takes the tertiary fill; the chosen one keeps a check at its end and tells
// assistive technology it is selected.
func selectItem[T comparable](c *ui.Context, tk *theme.Tokens, sel ui.SelectParts[T], opt SelectOption[T], chosen bool, m selectMetric) {
	item := sel.Item(opt.Value)
	bg := ui.Transparent
	if item.Highlighted() {
		bg = tk.FillTertiary
	}
	item.Padding(m.itemPadY, m.itemPadX).Radius(m.radius).
		Gap(m.gap).AlignItems(ui.Center).FontSize(m.fontSize).
		Background(bg).TextColor(tk.Text).Label(opt.Label).
		AccessSelected(chosen)
	item.Children(func() {
		ui.Text(c, opt.Label).SingleLine().Grow(1)
		if chosen {
			ui.Icon(c, Icon("check")).Size(m.glyph, m.glyph).
				TextColor(tk.Text).Shrink(0).AccessHidden(true)
		}
	})
}
