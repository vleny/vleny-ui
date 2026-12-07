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
func selectChevron(size float32) ui.Element {
	return ui.Icon(Icon("chevron-down")).
		Style(s.Width(size), s.Height(size), s.TextColor(func() s.Color { return theme.Of().Icon }), s.NoShrink(true)).
		AccessHidden(true)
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
func Select[T comparable](selected *ui.Signal[T], options []SelectOption[T], p SelectProps) ui.Element {
	if selected == nil {
		panic("vlenyui: Select needs a non-nil selected pointer")
	}
	tk := theme.Of()
	m := selectMetrics(tk)
	open := ui.NewSignal(false)
	sel := ui.SelectBaseOpen(selected, open)
	trig := sel.Trigger

	text := ui.NewMemo(func() string {
		label, _ := selectText(options, selected.Get(), p.Placeholder)
		return label
	})
	// chosenIndex marks only the first option holding the selected value, as
	// the trigger shows the first label; -1 means the placeholder shows.
	chosenIndex := ui.NewMemo(func() int {
		_, index := selectText(options, selected.Get(), p.Placeholder)
		return index
	})
	chosen := func() bool { return chosenIndex.Get() >= 0 }
	trig.Style(s.Height(m.height), s.Gap(m.gap), s.Align(s.Center), s.Cursor(s.CursorPointer)).
		Disabled(p.Disabled).
		// The base reads the raw value; the visible text is what a screen
		// reader should hear, whether it is an option's label or the
		// placeholder.
		Value(text)
	box := inputMetric{padY: m.triggerPadY, padX: m.triggerPadX, radius: m.radius}
	controlBox(trig, tk, box, controlSurfaceRaised)
	trig.Style(
		s.TextColor(func() s.Color {
			if chosen() {
				return theme.Of().TextPrimary
			}
			return theme.Of().TextPlaceholder
		}),
		triggerFillStates(),
	)
	fieldEdgeOpen(trig, tk, open, false)
	trig = withWidth(trig, p.Width)
	trig.Children(func() {
		// An empty text still takes the free space, so the chevron stays at
		// the trigger's end.
		ui.Text(text).Style(s.SingleLine(true), s.Grow(1))
		selectChevron(m.glyph)
	})

	sel.Popup(func(panel ui.Element) {
		// The base attaches the popup flush to the trigger, as WinUI's
		// drop-down does; no offset keeps it there. The layout reads the
		// placement as the gap above the popup when it flips, and a flush
		// popup stays flush either way.
		applyPanel(panel, selected, tk, dropdownMetrics(tk))
		// The panel stops at the dropdown height; the list scrolls inside
		// it, so a long option list never draws past the window.
		scroll := ui.ScrollView().Style(s.Shrink(1))
		scroll.Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				for i, opt := range options {
					option, index := opt, i
					selectItem(tk, sel, option, func() bool { return chosenIndex.Get() == index }, m)
				}
			})
		})
	}, ui.Placement{})
	return trig
}

// selectPill is the bar that marks the chosen option at its leading edge.
// Every row draws it, clear unless chosen, so the labels stay in one column
// whether or not a row is chosen.
func selectPill(chosen func() bool) ui.Element {
	return ui.Box().Style(
		s.Width(selectPillWidth), s.Height(selectPillHeight),
		s.Radius(selectPillRadius), s.NoShrink(true),
		s.Background(s.Transparent),
		s.When(chosen, s.Background(s.Palette.Accent)),
	).AccessHidden(true)
}

// selectItem builds one option. The option the pointer or the keys are on
// takes the tertiary fill; the chosen one marks its leading edge with the
// accent bar and tells assistive technology it is selected.
func selectItem[T comparable](tk *theme.Tokens, sel *ui.SelectParts[T], opt SelectOption[T], chosen func() bool, m selectMetric) {
	item := sel.Item(opt.Value)
	item = stylePopupRow(item, tk, popupRowProps{
		gap: m.gap,
		fg:  s.Palette.Text,
	}).Style(
		themed(func(tk *theme.Tokens) s.Attr { return s.Focused(s.Background(tk.FillSubtle)) }),
	).Label(opt.Label).Disabled(opt.Disabled).AccessSelected(chosen)
	item.Children(func() {
		selectPill(chosen)
		ui.Text(opt.Label).Style(s.SingleLine(true), s.Grow(1))
	})
}
