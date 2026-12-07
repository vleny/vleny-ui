package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ColorFieldProps is a color field's name, state, width and picker. The zero
// value is an enabled color field sized to its content, opening a hex picker.
type ColorFieldProps struct {
	// Label names the trigger and the picker for assistive technology. An
	// empty label leaves the color's hex as the trigger's name and the picker
	// unnamed.
	Label string
	// Width sets the trigger's width in DIPs. Zero leaves it sized to the
	// swatch, the hex and the chevron. The picker's own width is Picker.Width.
	Width float32
	// Disabled blocks the trigger and closes the picker.
	Disabled bool
	// Picker configures the panel the trigger opens. Its Label defaults to
	// the field's Label, and its Disabled is on whenever the field is.
	Picker ColorPickerProps
}

// colorTriggerState keeps a picker across openings and remembers whether its
// popover was open last frame, so a close can commit an unfinished edit. The
// field and the well each hold one, keyed apart.
type colorTriggerState struct {
	picker  colorPickerState
	wasOpen bool
}

// colorFieldKey keys the field's state; it is comparable, unlike the state.
type colorFieldKey struct{}

// ColorField edits *color through a trigger showing a swatch and the color's
// hex, and a popover holding the kit's own picker. The trigger, the popover's
// surface and the picker follow the kit's tokens; MyGo owns the trigger's
// focus and the popover's placement, Escape, outside press and accessible
// popup role.
//
// The picker reads and writes the color as HSVA, so the hue survives the grays
// and blacks the color bytes cannot express; Picker adds notations, presets,
// recent colors, contrast and the change and commit callbacks. A nil color
// pointer is a programming error and panics.
func ColorField(color *s.Color, p ColorFieldProps) ui.Element {
	if color == nil {
		panic("vlenyui: ColorField needs a non-nil color pointer")
	}
	tk := theme.Of()
	m := inputMetrics(tk)
	hex := colorHexOf(*color)
	pp := colorFieldPicker(p)

	// The open state and the picker live on a zero-size box built before the
	// trigger, as MenuButton's does: PopoverBase needs the pointer before the
	// trigger exists.
	open := detachedState(colorFieldOpenKey{}, func() bool { return false })
	fs := detachedState(colorFieldKey{}, func() colorTriggerState {
		return colorTriggerState{picker: newColorPickerState(*color, pp)}
	})
	if p.Disabled {
		*open = false
	}

	// TODO(mygo 1.0): .Height(m.height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	trig := ui.ButtonBase().Style(s.Height(m.height), s.Gap(selectGap), s.Align(s.Center), s.Cursor(s.CursorPointer)).Disabled(p.Disabled).
		HasPopup(ui.PopupDialog).Expanded(*open)
	name := p.Label
	if name == "" {
		name = hex
	}
	trig.Label(name).Value(hex)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	active := *open || trig.FocusVisible() || trig.Hovered()
	controlBox(trig, tk, m, triggerFill(tk, trig), controlBorder(tk, active), tk.TextPrimary)
	fieldEdge(trig, tk, *open || trig.FocusVisible(), false)
	withWidth(trig, p.Width)
	trig.Children(func() {
		colorSwatchBox(tk, *color, colorSwatchSize, tk.RadiusXS)
		ui.Text(hex).Style(s.SingleLine(true), s.Grow(1))
		selectChevron(tk, selectGlyphSize)
	})
	// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	trig.OnClick(func() {
		*open = !*open
	})

	Popover(trig, open, PopoverProps{Label: name}, func() {
		colorPickerPopover(color, pp, &fs.picker)
	})
	// The popover takes its own Escape and outside press, so a close may
	// happen without the body building: commit what the user left unfinished.
	if !*open && fs.wasOpen {
		fs.picker.commit(color, pp)
	}
	fs.wasOpen = *open
	return trig
}

// colorFieldOpenKey keys the popover's open flag on its detached box.
type colorFieldOpenKey struct{}

// colorFieldPicker completes the picker props with the field's name and state.
func colorFieldPicker(p ColorFieldProps) ColorPickerProps {
	pp := p.Picker
	if pp.Label == "" {
		pp.Label = p.Label
	}
	if p.Disabled {
		pp.Disabled = true
	}
	return pp
}

// colorPickerPopover builds the picker inside a popover's padded panel. The
// popover already applies the raised surface, so the body adds no padding; its
// width matches the inline picker's parts, kept inside the panel's own width
// range so a width the popover cannot take leaves no unused strip.
func colorPickerPopover(color *s.Color, p ColorPickerProps, st *colorPickerState) {
	// The body draws on the popover's surface, with no edge or padding of its
	// own, so its width is the panel's less the inline padding alone.
	inner := float32(clampRange(
		float64(pickerWidth(p)-2*colorPickerPadding),
		float64(popoverMinWidth-2*popoverPadding),
		float64(popoverMaxWidth-2*popoverPadding),
	))
	// TODO(mygo 1.0): .Width(inner) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	body := ui.Column().Style(s.Gap(colorPickerGap), s.Width(inner)).Disabled(p.Disabled)
	colorPickerFill(body, color, p, st, inner)
}

// ColorWellProps is a color well's name, size, state and picker. The zero
// value is an enabled 32-high well opening a hex picker.
type ColorWellProps struct {
	// Label names the well and the picker for assistive technology. An empty
	// label leaves the color's hex as the well's name and the picker unnamed.
	Label string
	// Size is the well's square in DIPs. Zero takes ColorWellSize; a value
	// smaller than the swatch still draws a swatch.
	Size float32
	// Disabled blocks the well and closes the picker.
	Disabled bool
	// Picker configures the panel the well opens, as ColorField's does.
	Picker ColorPickerProps
}

// colorWellKey keys the well's state.
type colorWellKey struct{}

// colorWellOpenKey keys the well's open flag.
type colorWellOpenKey struct{}

// ColorWell is the compact display form: a square swatch that opens the
// picker below it. It keeps the trigger's accessible button role, value and
// expanded state; the kit draws the checkerboard under a translucent color.
// A nil color pointer is a programming error and panics.
func ColorWell(color *s.Color, p ColorWellProps) ui.Element {
	if color == nil {
		panic("vlenyui: ColorWell needs a non-nil color pointer")
	}
	tk := theme.Of()
	size := p.Size
	if size <= 0 {
		size = ColorWellSize
	}
	hex := colorHexOf(*color)
	pp := p.Picker
	if pp.Label == "" {
		pp.Label = p.Label
	}
	if p.Disabled {
		pp.Disabled = true
	}
	open := detachedState(colorWellOpenKey{}, func() bool { return false })
	ws := detachedState(colorWellKey{}, func() colorTriggerState {
		return colorTriggerState{picker: newColorPickerState(*color, pp)}
	})
	if p.Disabled {
		*open = false
	}

	// TODO(mygo 1.0): .Radius(tk.RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	well := ui.ButtonBase().Size(size, size).Style(s.Radius(tk.RadiusSM), s.Cursor(s.CursorPointer)).Role(ui.RoleColorWell).Disabled(p.Disabled).
		HasPopup(ui.PopupDialog).Expanded(*open)
	name := p.Label
	if name == "" {
		name = hex
	}
	well.Label(name).Value(hex)
	well.Draw(func(pl *ui.Painter, r ui.Rect) {
		var pressed, hovered bool
		if live(well) {
			// A copy leaving the window replays this callback from the pass
			// that built it, where the element is expired (L-030).
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			pressed, hovered = well.Pressed(), well.Hovered()
		}
		pl.Fill(r, triggerFillAt(tk, pressed, hovered), tk.RadiusSM)
		inset := max((size-colorSwatchSize)/2, 0)
		swatch := ui.Rect{
			X: r.X + inset,
			Y: r.Y + inset,
			W: size - 2*inset,
			H: size - 2*inset,
		}
		drawColorSwatch(pl, swatch, tk, *color)
		edge := controlBorder(tk, hovered || live(well) && well.FocusVisible())
		pl.Border(r, edge, 1, tk.RadiusSM)
	})
	// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	well.OnClick(func() {
		*open = !*open
	})

	Popover(well, open, PopoverProps{Label: name}, func() {
		colorPickerPopover(color, pp, &ws.picker)
	})
	if !*open && ws.wasOpen {
		ws.picker.commit(color, pp)
	}
	ws.wasOpen = *open
	return well
}
