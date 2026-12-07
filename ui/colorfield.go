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
	picker  *ui.Signal[colorPickerState]
	wasOpen bool
}

// colorFieldKey keys the field's state; it is comparable, unlike the state.
type colorFieldKey struct{}

// ColorField edits the color signal through a trigger showing a swatch and
// the color's hex, and a popover holding the kit's own picker. The trigger,
// the popover's surface and the picker follow the kit's tokens; MyGo owns the
// trigger's focus and the popover's placement, Escape, outside press and
// accessible popup role.
//
// The picker reads and writes the color as HSVA, so the hue survives the grays
// and blacks the color bytes cannot express; Picker adds notations, presets,
// recent colors, contrast and the change and commit callbacks. A write made
// elsewhere wakes the trigger, its swatch and the picker. A nil color signal
// is a programming error and panics.
func ColorField(color *ui.Signal[s.Color], p ColorFieldProps) ui.Element {
	if color == nil {
		panic("vlenyui: ColorField needs a non-nil color signal")
	}
	tk := theme.Of()
	pp := colorFieldPicker(p)
	hex := colorHexOf(resolvedColor(color.Peek()))

	// The open state and the picker live on a zero-size box built before the
	// trigger, as MenuButton's does: the popover needs the pointer before the
	// trigger exists. Both are signals: the view runs once, so a handler may
	// only change them.
	open := detachedState(colorFieldOpenKey{}, func() bool { return false })
	fs := detachedState(colorFieldKey{}, func() colorTriggerState {
		return colorTriggerState{picker: ui.NewSignalFunc(newColorPickerState(color.Peek(), pp), nil)}
	})
	hovered := ui.NewSignal(false)

	trig := ui.ButtonBase().
		Style(
			s.Height(InlineHeight),
			s.Padding(controlPadY, controlPadX),
			s.Radius(func() float32 { return theme.Of().RadiusSM }),
			s.Gap(selectGap),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.FontSize(func() float32 { return theme.Of().FontSize }),
			s.Background(s.Palette.Surface),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Pressed(s.Background(s.Palette.SurfacePressed)),
			s.BorderWidth(1),
			s.TextColor(s.Palette.Text),
			ui.Animate(&ui.Transition{
				Animation: ui.Animation{Duration: MotionFast, Ease: EaseStandard},
				Colors:    true,
			}),
		).
		Disabled(p.Disabled).
		HasPopup(ui.PopupDialog).
		Expanded(open)
	// The edge brightens while the pointer is over the trigger, the popover is
	// open or the keyboard focus shows, as the kit's other triggers do.
	trig.Style(s.Dynamic(func() s.Attr {
		edge := s.Palette.Border
		if open.Get() || hovered.Get() || trig.FocusVisible() {
			edge = s.Palette.Text
		}
		return s.BorderColor(edge)
	}))
	trig.OnHover(func(on bool) {
		if p.Disabled {
			on = false
		}
		hovered.Set(on)
	})
	name := p.Label
	if name == "" {
		trig.Label(func() string { return colorHexOf(resolvedColor(color.Get())) })
	} else {
		trig.Label(name)
	}
	trig.Value(func() string { return colorHexOf(resolvedColor(color.Get())) })
	trig = withWidth(trig, p.Width)
	trig.Children(func() {
		swatch := colorSwatchBox(func() s.Color {
			return resolvedColor(color.Peek())
		}, colorSwatchSize, tk.RadiusXS)
		ui.Effect(func() {
			fs.Peek().picker.Get()
			color.Get()
			swatch.Repaint()
		})
		ui.Text(func() string { return colorHexOf(resolvedColor(color.Get())) }).
			Style(s.SingleLine(true), s.Grow(1))
		ui.Icon(Icon("chevron-down")).
			Style(
				s.Width(selectGlyphSize),
				s.Height(selectGlyphSize),
				s.TextColor(func() s.Color { return theme.Of().Icon }),
				s.NoShrink(true),
			).
			AccessHidden(true)
	})
	trig.OnClick(func() {
		open.Update(func(v bool) bool { return !v })
	})

	if name == "" {
		name = hex
	}
	colorFieldPopover(trig, open, name, func() {
		colorPickerPopover(color, pp, fs.Peek().picker)
	})
	// The popover takes its own Escape and outside press, so a close may
	// happen without the body building: commit what the user left unfinished.
	ui.Watch(open.Get, func(isOpen, _ bool) {
		v := fs.Peek()
		if v.wasOpen == isOpen {
			return
		}
		if !isOpen && v.wasOpen {
			v.picker.Update(func(v colorPickerState) colorPickerState {
				v.commit(color, pp)
				// The body goes with the close, so no field keeps the focus that
				// would otherwise hold its draft still as the picker reopens.
				v.textFocus.Set(false)
				for i := range v.chanFocus {
					v.chanFocus[i].Set(false)
				}
				return v
			})
		}
		fs.Update(func(v colorTriggerState) colorTriggerState {
			v.wasOpen = isOpen
			return v
		})
	})
	return trig
}

// colorFieldOpenKey keys the popover's open flag on its detached box.
type colorFieldOpenKey struct{}

// colorFieldPopover shows body in the kit's raised popover panel below anchor.
// MyGo owns the placement, the flip above the anchor when the window's bottom
// is close, Escape, the press outside and the accessible popup role; the kit
// owns the panel's raised surface, its hairline edge, its shadow and its gap
// to the anchor.
func colorFieldPopover(anchor ui.Element, open *ui.Signal[bool], label string, body func()) {
	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Style(
			s.Padding(popoverPadding),
			s.MinWidth(popoverMinWidth),
			s.MaxWidth(popoverMaxWidth),
			s.Background(func() s.Color { return theme.Of().SurfaceRaised }),
			s.Radius(func() float32 { return theme.Of().RadiusLG }),
			s.BorderWidth(1),
			s.BorderColor(func() s.Color { return theme.Of().BorderHairline }),
			s.TextColor(s.Palette.Text),
		)
		theme.Of().Elevate(panel, theme.ElevationOverlay)
		panel.Style(overlayEnter(0, -MotionOverlayY))
		if label != "" {
			panel.Label(label)
		}
		panel.Children(body)
	}, ui.Placement{Offset: popoverGap})
}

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
func colorPickerPopover(color *ui.Signal[s.Color], p ColorPickerProps, st *ui.Signal[colorPickerState]) {
	// The body draws on the popover's surface, with no edge or padding of its
	// own, so its width is the panel's less the inline padding alone.
	inner := float32(clampRange(
		float64(pickerWidth(p)-2*colorPickerPadding),
		float64(popoverMinWidth-2*popoverPadding),
		float64(popoverMaxWidth-2*popoverPadding),
	))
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
// A write made elsewhere wakes the well and its picker. A nil color signal is
// a programming error and panics.
func ColorWell(color *ui.Signal[s.Color], p ColorWellProps) ui.Element {
	if color == nil {
		panic("vlenyui: ColorWell needs a non-nil color signal")
	}
	size := p.Size
	if size <= 0 {
		size = ColorWellSize
	}
	hex := colorHexOf(resolvedColor(color.Peek()))
	pp := p.Picker
	if pp.Label == "" {
		pp.Label = p.Label
	}
	if p.Disabled {
		pp.Disabled = true
	}
	open := detachedState(colorWellOpenKey{}, func() bool { return false })
	ws := detachedState(colorWellKey{}, func() colorTriggerState {
		return colorTriggerState{picker: ui.NewSignalFunc(newColorPickerState(color.Peek(), pp), nil)}
	})
	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)

	well := ui.ButtonBase().
		Style(
			s.Width(size),
			s.Height(size),
			s.Radius(func() float32 { return theme.Of().RadiusSM }),
			s.Cursor(s.CursorPointer),
		).
		Role(ui.RoleColorWell).
		Disabled(p.Disabled).
		HasPopup(ui.PopupDialog).
		Expanded(open)
	well.OnHover(func(on bool) {
		if p.Disabled {
			on = false
		}
		hovered.Set(on)
	})
	well.OnPress(pressed.Set)
	name := p.Label
	if name == "" {
		well.Label(func() string { return colorHexOf(resolvedColor(color.Get())) })
	} else {
		well.Label(name)
	}
	well.Value(func() string { return colorHexOf(resolvedColor(color.Get())) })
	well.Draw(func(pl *ui.Painter, r ui.Rect) {
		var pressedNow, hoveredNow bool
		if live(well) {
			// A copy leaving the window replays this callback from the pass
			// that built it, where the element is expired (L-030).
			pressedNow, hoveredNow = pressed.Peek(), hovered.Peek()
		}
		tk := theme.Of()
		fill := tk.ControlFill
		switch {
		case pressedNow:
			fill = tk.ControlFillPressed
		case hoveredNow:
			fill = tk.ControlFillHover
		}
		pl.Fill(r, fill, tk.RadiusSM)
		inset := max((size-colorSwatchSize)/2, 0)
		swatch := ui.Rect{
			X: r.X + inset,
			Y: r.Y + inset,
			W: size - 2*inset,
			H: size - 2*inset,
		}
		drawColorSwatch(pl, swatch, tk, resolvedColor(color.Peek()))
		edge := tk.Border
		if hoveredNow || live(well) && well.FocusVisible() {
			edge = tk.Primary
		}
		pl.Border(r, edge, 1, tk.RadiusSM)
	})
	ui.Effect(func() {
		ws.Peek().picker.Get()
		color.Get()
		well.Repaint()
	})
	well.OnClick(func() {
		open.Update(func(v bool) bool { return !v })
	})

	if name == "" {
		name = hex
	}
	colorFieldPopover(well, open, name, func() {
		colorPickerPopover(color, pp, ws.Peek().picker)
	})
	ui.Watch(open.Get, func(isOpen, _ bool) {
		v := ws.Peek()
		if v.wasOpen == isOpen {
			return
		}
		if !isOpen && v.wasOpen {
			v.picker.Update(func(v colorPickerState) colorPickerState {
				v.commit(color, pp)
				v.textFocus.Set(false)
				for i := range v.chanFocus {
					v.chanFocus[i].Set(false)
				}
				return v
			})
		}
		ws.Update(func(v colorTriggerState) colorTriggerState {
			v.wasOpen = isOpen
			return v
		})
	})
	return well
}
