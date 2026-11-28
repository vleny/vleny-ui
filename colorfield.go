package uikit

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ColorFieldProps is a color field's name, state and width. The zero value is
// an enabled color field sized to its content.
type ColorFieldProps struct {
	// Label names the field for assistive technology. An empty label leaves
	// the color's hex as the name.
	Label string
	// Width sets the trigger's width in DIPs. Zero leaves it sized to the
	// swatch, the hex and the chevron.
	Width float32
	// Disabled blocks the trigger and closes the picker.
	Disabled bool
}

type colorFieldState struct{}

// ColorField edits *color through a trigger showing a swatch and the color's
// hex, and a popover holding MyGo's color picker: the saturation and brightness
// square, the hue and opacity sliders, the editable hex field and the swatch
// row. MyGo owns the picker's keys, focus and accessible roles; the kit owns
// the trigger, the popover's surface and the gap to it.
//
// Known limitation: the picker inside the popover keeps MyGo's own look for its
// square, sliders and swatches, and exposes no handle to restyle them, so the
// kit does not draw a second picker. This is the same limit as DateField's
// calendar.
//
// A nil color pointer is a programming error and panics.
func ColorField(c *ui.Context, color *ui.Color, p ColorFieldProps) ui.Element {
	if color == nil {
		panic("uikit: ColorField needs a non-nil color pointer")
	}
	tk := theme.Of(c)
	m := inputMetrics(tk)
	hex := colorHexOf(*color)

	// The open state lives on a zero-size box built before the trigger, as
	// MenuButton's does: PopoverBase needs the pointer before the trigger
	// exists, and the box takes no cell of a gapped parent.
	state := ui.Box(c).Size(0, 0).Shrink(0).Absolute()
	open := ui.Local(state, colorFieldState{}, func() bool { return false })
	if p.Disabled {
		*open = false
	}

	trig := ui.ButtonBase(c).Height(m.height).Padding(m.padY, m.padX).
		Gap(SelectGap).AlignItems(ui.Center).Cursor(ui.CursorPointer).
		Radius(m.radius).Background(tk.BgContainer).
		TextColor(tk.Text).FontSize(tk.FontSize).Disabled(p.Disabled).
		HasPopup(ui.PopupDialog).Expanded(*open)
	name := p.Label
	if name == "" {
		name = hex
	}
	trig.Label(name).Value(hex)
	active := *open || trig.FocusVisible() || trig.Hovered()
	trig.Border(1, selectBorder(tk, active))
	if p.Width > 0 {
		trig.Width(p.Width)
	}
	trig.Children(func() {
		ui.Box(c).Size(ColorSwatchSize, ColorSwatchSize).
			Radius(tk.BorderRadiusXS).Shrink(0).
			Background(*color).Border(1, tk.Border).AccessHidden(true)
		ui.Text(c, hex).SingleLine().Grow(1)
		ui.Icon(c, Icon("chevron-down")).Size(SelectGlyphSize, SelectGlyphSize).
			TextColor(tk.Icon).Shrink(0).AccessHidden(true)
	})
	if trig.Clicked() {
		*open = !*open
	}

	Popover(c, trig, open, PopoverProps{Label: p.Label}, func() {
		ui.ColorPicker(c, color)
	})
	return trig
}

// colorHexOf writes a color as the field shows and a person types: #RRGGBB,
// or #RRGGBBAA when it is not opaque. Uppercase, as the app's own hex fields
// write it, so the trigger and a typed value read alike.
func colorHexOf(c ui.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}
