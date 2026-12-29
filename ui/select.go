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

// virtualOptionThreshold is the option count above which a popup virtualizes
// its rows through MyGo's Items instead of building every row. It matches
// MyGo's built-in select and combobox threshold, so a kit list switches at
// the same size.
const virtualOptionThreshold = 50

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
		Style(s.Width(size), s.Height(size), s.TextColor(theme.Icon), s.NoShrink(true)).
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
//
// options is a slice, or a function, signal, memo or async list giving one,
// and the popup follows it as it changes.
func Select[T comparable, L ui.ListValue[SelectOption[T]]](selected *ui.Signal[T], options L, p SelectProps) ui.Element {
	if selected == nil {
		panic("vlenyui: Select needs a non-nil selected pointer")
	}
	tk := theme.Snapshot()
	// A popup opened inside a zoomed canvas takes the canvas's scale.
	scale := popupScale(ui.Current())
	m := selectMetrics(tk)
	open := ui.NewSignal(false)
	sel := ui.SelectBaseOpen(selected, open)
	trig := sel.Trigger

	read := listReader[SelectOption[T]](options)
	rows := listRows(read, func(opt SelectOption[T]) string { return opt.Label })
	text := ui.NewMemo(func() string {
		label, _ := selectText(read(), selected.Get(), p.Placeholder)
		return label
	})
	// first is the index of the first option holding the selected value, or -1
	// for the placeholder, as the trigger shows the first label. A slice's rows
	// take it as their identity, so a static list needs no keys; a followed
	// list keys its rows and compares the key.
	first := ui.NewMemo(func() int {
		_, index := selectText(read(), selected.Get(), p.Placeholder)
		return index
	})
	chosen := ui.NewMemo(func() selectChoice {
		index := first.Get()
		if index < 0 {
			return selectChoice{}
		}
		return selectChoice{key: rows()[index].key, ok: true}
	})
	trig.Style(s.Height(m.height), s.Gap(m.gap), s.Align(s.Center), s.Radius(m.radius)).
		Disabled(p.Disabled).
		// The base reads the raw value; the visible text is what a screen
		// reader should hear, whether it is an option's label or the
		// placeholder.
		Value(text)
	box := inputMetric{padY: m.triggerPadY, padX: m.triggerPadX, radius: m.radius}
	controlBox(trig, tk, box, controlSurfaceRaised)
	trig.Style(
		s.TextColor(func() s.Color {
			if first.Get() >= 0 {
				return theme.TextPrimary
			}
			return theme.TextPlaceholder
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
		scalePopup(panel, scale)
		applyPanel(panel, dropdownMetrics(tk))
		// The panel stops at the dropdown height; the list scrolls inside
		// it, so a long option list never draws past the window.
		if list, ok := any(options).([]SelectOption[T]); ok {
			// A slice keeps its order and length for the life of the view: its
			// index is the row's identity, so the popup need not key rows it
			// makes afresh on every open. The base marks an option selected
			// with the focus, or the chosen one while none has it, which a
			// unique value already narrows to the first option. A repeated
			// value needs the kit's access narrowing, which asks a row's
			// position, while a virtual row sees only its value: a list with a
			// repeated value keeps building its rows.
			dup := duplicatedValues(list)
			if len(list) > virtualOptionThreshold && len(dup) == 0 {
				// A long list virtualizes through MyGo: only the rows in view
				// are built, and opening focuses and scrolls to the chosen
				// option. The option list scrolls itself, so it is not wrapped
				// in a scroll view; a list with the focus already marks a
				// focused row as selected, which a unique value satisfies.
				values := make([]T, len(list))
				labels := make(map[T]string, len(list))
				disabled := make(map[T]bool, len(list))
				for i, opt := range list {
					values[i] = opt.Value
					labels[opt.Value] = opt.Label
					if opt.Disabled {
						disabled[opt.Value] = true
					}
				}
				sel.Items(values, func(v T, item ui.Element) {
					row := stylePopupRow(item, popupRowProps{
						gap:     m.gap,
						fg:      s.Palette.Text,
						focused: true,
					}).Label(labels[v])
					row.Children(func() {
						selectPill(func() bool { return selected.Get() == v })
						ui.Text(labels[v]).Style(s.SingleLine(true), s.Grow(1))
					})
				}).
					ItemLabel(func(v T) string { return labels[v] }).
					ItemDisabled(func(v T) bool { return disabled[v] })
				return
			}
			var chosenRow ui.Element
			scroll := ui.ScrollView().Style(s.Shrink(1))
			scroll.Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					chosenAt := first.Peek()
					for i, opt := range list {
						isChosen := func() bool { return first.Get() == i }
						var access func() bool
						if dup[opt.Value] {
							access = isChosen
						}
						item := selectItem(tk, sel, opt, isChosen, access, m)
						if i == chosenAt {
							chosenRow = item
						}
					}
				})
			})
			// The rows are made, not laid out: the scroll lands in the frame
			// that gives the panel its height.
			if chosenRow.ID() != 0 {
				chosenRow.ScrollIntoView(ui.ScrollIntoViewOptions{
					Align:            s.Start,
					NearestContainer: true,
				})
			}
			return
		}
		// A followed list builds keyed rows, so it follows the options as
		// they change. It is not virtualized: the rows carry the list's keys
		// across changes, and binding rows that come and go to a list that
		// may also be dropped would need a sync path of its own.
		var chosenRow ui.Element
		scroll := ui.ScrollView().Style(s.Shrink(1))
		scroll.Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.For(rows, func(r listRow[SelectOption[T]]) optionKey { return r.key },
					func(r listRow[SelectOption[T]]) {
						isChosen := func() bool {
							return chosen.Get() == selectChoice{key: r.key, ok: true}
						}
						item := selectItem(tk, sel, r.item, isChosen, isChosen, m)
						if chosen.Peek() == (selectChoice{key: r.key, ok: true}) {
							chosenRow = item
						}
					})
			})
		})
		if chosenRow.ID() != 0 {
			chosenRow.ScrollIntoView(ui.ScrollIntoViewOptions{
				Align:            s.Start,
				NearestContainer: true,
			})
		}
	}, dropdownPlacement())
	return hitRounded(trig, m.radius)
}

// dropdownPlacement places a dropdown's panel under its trigger: dropdownGap
// below it and dropdownEdgeMargin from the window's edges. MyGo flips the
// panel above when the window leaves more room there and caps its height to
// the room it has, so a long list scrolls instead of drawing past the edge.
// WinUI lays the chosen option over the trigger; a MyGo layer is placed beside
// its anchor and cannot take a row's place for its offset, so the kit keeps
// the standard dropdown and sets the panel apart from the trigger instead of
// fusing the two rings.
func dropdownPlacement() ui.Placement {
	return ui.Placement{Offset: dropdownGap, EdgeMargin: dropdownEdgeMargin}
}

// selectChoice is the option a followed list's row marks: the key of the first
// option holding the selected value, or ok false for the placeholder.
type selectChoice struct {
	key optionKey
	ok  bool
}

// duplicatedValues returns the values more than one option holds. The base
// marks the option with the focus, or the chosen one while none has it, which
// a unique value already satisfies, so the kit only narrows that to the first
// when a value repeats.
func duplicatedValues[T comparable](options []SelectOption[T]) map[T]bool {
	seen := make(map[T]struct{}, len(options))
	var dup map[T]bool
	for _, opt := range options {
		if _, ok := seen[opt.Value]; ok {
			if dup == nil {
				dup = make(map[T]bool)
			}
			dup[opt.Value] = true
		} else {
			seen[opt.Value] = struct{}{}
		}
	}
	return dup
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

// selectItem builds one option and returns its row, which the popup keeps to
// scroll the chosen one into view. The option the pointer or the keys are on
// takes the tertiary fill; the chosen one marks its leading edge with the
// accent bar. access, when not nil, narrows the base's selected state to the
// first option holding a repeated value; nil leaves the base's own marking,
// which reports the option with the focus, or the chosen one while none has
// it.
func selectItem[T comparable](tk *theme.Tokens, sel *ui.SelectParts[T], opt SelectOption[T], chosen func() bool, access func() bool, m selectMetric) ui.Element {
	item := sel.Item(opt.Value)
	item = stylePopupRow(item, popupRowProps{
		gap:     m.gap,
		fg:      s.Palette.Text,
		focused: true,
	}).Label(opt.Label).Disabled(opt.Disabled)
	if access != nil {
		item = item.AccessSelected(access)
	}
	item.Children(func() {
		selectPill(chosen)
		ui.Text(opt.Label).Style(s.SingleLine(true), s.Grow(1))
	})
	return item
}
