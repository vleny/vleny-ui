package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// SelectOption is one choice of a Select. Value is what the selected pointer
// holds; Label is what the trigger and the option show, and names the option
// for assistive technology.
type SelectOption[T comparable] struct {
	Value T
	Label string
	// Disabled leaves the option out of the keys' way and the pointer's, as
	// RadioOption does.
	Disabled bool
}

// SelectProps is a select's placeholder, state and width. The zero value is an
// enabled select that sizes to its content.
type SelectProps struct {
	// Placeholder shows while selected holds no option's value. An empty
	// placeholder draws an empty trigger.
	Placeholder string
	// Disabled blocks the trigger, the keys and the popup.
	Disabled bool
	// Width sets the trigger's width in DIPs. Zero leaves it unconstrained:
	// the trigger takes the width its parent layout gives it.
	Width float32
}

// selectMetric is the select's geometry: the trigger's height, inset, gap,
// glyph and text size, and the options' inset and gap.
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
		triggerPadY: controlPadY,
		triggerPadX: controlPadX,
		itemPadY:    SelectItemPadY,
		itemPadX:    SelectItemPadX,
		gap:         selectGap,
		glyph:       selectGlyphSize,
		radius:      tk.RadiusSM,
		fontSize:    tk.FontSize,
	}
}

// selectText returns what the trigger shows: the matching option's label, or
// the placeholder when no option holds value. The second result is the index
// of the matching option, or -1 for the placeholder; the option loop uses it
// so that a value shared by several options marks only the first, as the
// trigger does.
func selectText[T comparable](options []SelectOption[T], value T, placeholder string) (string, int) {
	for i, opt := range options {
		if opt.Value == value {
			return opt.Label, i
		}
	}
	return placeholder, -1
}

// selectChevron is the trailing mark that says a control opens a list.
func selectChevron(tk *theme.Tokens, size float32) ui.Element {
	// TODO(mygo 1.0): .TextColor(tk.Icon) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Icon(Icon("chevron-down")).Size(size, size).
		Style(s.TextColor(tk.Icon), s.NoShrink(true)).AccessHidden(true)
}

// controlBorder is the edge of a control that opens something: the resting
// border, or the primary token while it is hovered, focused or open. Primary
// is the kit's bright control edge — the check box and radio use it on hover —
// so a trigger brightens with the other controls instead of inventing a
// border-hover role.
func controlBorder(tk *theme.Tokens, active bool) s.Color {
	if active {
		return tk.Primary
	}
	return tk.Border
}

// Select is a select over options, choosing *selected. The trigger shows the
// matching option's label or the placeholder. MyGo owns the trigger's focus,
// the arrows, Home and End, Enter and Space, Escape, the press outside and the
// accessible popup button; the kit owns the trigger's box and the popup's
// surface. An empty options list draws an empty popup.
func Select[T comparable](selected *T, options []SelectOption[T], p SelectProps) ui.Element {
	if selected == nil {
		panic("vlenyui: Select needs a non-nil selected pointer")
	}
	tk := theme.Of()
	m := selectMetrics(tk)
	sel := ui.SelectBase(selected)
	trig := sel.Trigger

	text, chosenIndex := selectText(options, *selected, p.Placeholder)
	fg := tk.TextPrimary
	if chosenIndex < 0 {
		fg = tk.TextPlaceholder
	}
	active := sel.Open() || trig.FocusVisible() || trig.Hovered()
	trig.Height(m.height).Gap(m.gap).AlignItems(s.Center).Cursor(s.CursorPointer).
		Disabled(p.Disabled).
		// The base reads the raw value; the visible text is what a screen
		// reader should hear, whether it is an option's label or the
		// placeholder.
		Value(text)
	box := inputMetric{padY: m.triggerPadY, padX: m.triggerPadX, radius: m.radius}
	controlBox(trig, tk, box, triggerFill(tk, trig), controlBorder(tk, active), fg)
	fieldEdge(trig, tk, sel.Open() || trig.FocusVisible(), false)
	withWidth(trig, p.Width)
	trig.Children(func() {
		// An empty text still takes the free space, so the chevron stays at
		// the trigger's end.
		ui.Text(text).Style(s.SingleLine(true), s.Grow(1))
		selectChevron(tk, m.glyph)
	})

	sel.Popup(func(panel ui.Element) {
		// The base attaches the popup flush to the trigger, as WinUI's
		// drop-down does; no margin keeps it there. The layout reads the
		// margin as the gap above the popup when it flips, and a flush popup
		// stays flush either way.
		applyPanel(panel, selected, tk, dropdownMetrics(tk))
		// The panel stops at the dropdown height; the list scrolls inside
		// it, so a long option list never draws past the window.
		scroll := ui.ScrollView().Style(s.Shrink(1))
		scroll.Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				for i, opt := range options {
					selectItem(tk, sel, opt, i == chosenIndex, m)
				}
			})
		})
	})
	return trig
}

// selectPill is the bar that marks the chosen option at its leading edge.
// Every row draws it, clear unless chosen, so the labels stay in one column
// whether or not a row is chosen.
func selectPill(tk *theme.Tokens, chosen bool) ui.Element {
	fill := s.Transparent
	if chosen {
		fill = tk.Accent
	}
	return ui.Box().Size(selectPillWidth, selectPillHeight).
		Style(s.Radius(selectPillRadius), s.Background(fill), s.NoShrink(true)).AccessHidden(true)
}

// selectItem builds one option. The option the pointer or the arrows are on
// takes the tertiary fill; the chosen one marks its leading edge with the
// accent bar and tells assistive technology it is selected.
func selectItem[T comparable](tk *theme.Tokens, sel ui.SelectParts[T], opt SelectOption[T], chosen bool, m selectMetric) {
	item := sel.Item(opt.Value)
	stylePopupRow(item, tk, popupRowProps{
		gap:         m.gap,
		fg:          tk.TextPrimary,
		highlighted: item.Highlighted(),
	}).Label(opt.Label).Disabled(opt.Disabled).AccessSelected(chosen)
	item.Children(func() {
		selectPill(tk, chosen)
		ui.Text(opt.Label).Style(s.SingleLine(true), s.Grow(1))
	})
}
