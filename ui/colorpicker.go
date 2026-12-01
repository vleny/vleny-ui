package vlenyui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ColorSwatch is one preset color and the name assistive technology reads for
// it. An empty name leaves the swatch unnamed (L-008); the color still draws.
type ColorSwatch struct {
	Color ui.Color
	Label string
}

// ColorPickerLabels names the picker's parts for assistive technology. Every
// one is the caller's (L-008): an empty name leaves that part unnamed, and the
// picker draws no visible text for any of them. The channel boxes are the
// exception: their letters belong to the notation, as ° and % do, so a box
// draws its letter whatever name it is given.
type ColorPickerLabels struct {
	// Area names the saturation and brightness square.
	Area string
	// Hue names the hue bar.
	Hue string
	// Alpha names the opacity bar.
	Alpha string
	// Value names the text field that reads and writes the color in any
	// notation.
	Value string
	// Format names the row of notation choices.
	Format string
	// Channel names the channel box at index: 0 to 2 for the notation's
	// channels and 3 for the opacity. Nil leaves each box named by its letter
	// alone.
	Channel func(format ColorFormat, index int) string
	// Swatches names the group of preset swatches.
	Swatches string
	// Recent names the group of recently committed colors.
	Recent string
}

// channelName returns the caller's name for one channel box, or an empty name.
func (l ColorPickerLabels) channelName(f ColorFormat, index int) string {
	if l.Channel == nil {
		return ""
	}
	return l.Channel(f, index)
}

// ColorPickerProps is a picker's look, content and callbacks. The zero value
// is an enabled hex picker with an opaque color, no presets and no labels.
type ColorPickerProps struct {
	// Label names the panel for assistive technology. An empty label leaves
	// it unnamed.
	Label string
	// Width is the panel's width in DIPs. Zero and negative take
	// ColorPickerWidth; a narrower request is widened to ColorPickerMinWidth.
	// The swatch rows take as many columns as the width leaves room for.
	Width float32
	// SquareRatio is the saturation and brightness area's height over its
	// width. Zero takes ColorPickerSquareRatio; a negative value is clamped to
	// zero.
	SquareRatio float32
	// HideAlpha hides the opacity bar. The color keeps its alpha and the text
	// notations still write it.
	HideAlpha bool
	// HideSwatches hides the preset and recent swatch rows.
	HideSwatches bool
	// Formats are the notations the picker offers, in the order the choice row
	// shows them. Empty offers hex alone and draws no choice row. The first is
	// the starting notation; a click on another chooses it at once, so the
	// user never steps past the one they want.
	Formats []ColorFormatOption
	// Swatches are the presets drawn under the bars. Empty draws no presets.
	// The caller owns the list: adding or removing an entry adds or removes a
	// swatch.
	Swatches []ColorSwatch
	// ShowRecent keeps the last committed colors under the presets. The
	// picker owns this short list; empty draws no recents.
	ShowRecent bool
	// ShowContrast draws the color's contrast against black and white. The
	// hint is decorative and hidden from assistive technology.
	ShowContrast bool
	// Disabled blocks the pointer, the keys and the text field.
	Disabled bool
	// OnChange reports every color change, including each step of a drag.
	// Nil is fine.
	OnChange func(ui.Color)
	// OnCommit reports the color once the user is done changing it: the
	// pointer let go, a key or a swatch chose it, Enter or the text field lost
	// the focus, or the focus left the picker. Nil is fine.
	OnCommit func(ui.Color)
	// Adjust maps each candidate color before it is written, for snapping to a
	// palette or enforcing a custom rule. Nil keeps the color.
	Adjust func(ui.Color) ui.Color
	// Labels name the panel's parts for assistive technology.
	Labels ColorPickerLabels
	// Header and Footer draw caller content above and below the picker's own
	// parts. Nil draws nothing.
	Header func(c *ui.Context)
	Footer func(c *ui.Context)
}

// colorPickerKey keys the picker's state on its panel.
type colorPickerKey struct{}

// colorPickerState is what a picker keeps between frames: the canonical color,
// the color it last wrote or read, the text field's draft, the chosen notation
// and the recent colors. The canonical form is HSVA so the hue survives the
// grays and blacks the color bytes cannot express.
type colorPickerState struct {
	hsv      hsva
	last     ui.Color
	text     string
	invalid  bool
	editing  bool
	format   int
	recent   []ui.Color
	dirty    bool
	dragging bool
	// chanDraft holds the channel boxes' drafts and chanBad marks the ones
	// whose text is not a number, so each box keeps what the user typed.
	chanDraft [4]string
	chanBad   [4]bool
	// chanFormat is the notation the drafts were written for, so choosing
	// another one drops them instead of showing the old letters' numbers.
	chanFormat ColorFormat
}

// colorFormatsHex is the notation list of a picker that offers no switch.
var colorFormatsHex = []ColorFormatOption{{Format: ColorFormatHex}}

// ColorPicker draws an inline picker of *color: a saturation and brightness
// square, a hue bar, an optional opacity bar, a row of notation choices, the
// chosen notation's own channel boxes, a text field that reads any notation,
// and optional preset and recent swatches. The pointer sets the square and the
// bars on press and follows the drag; the arrows step by one percent, Shift
// with the arrows by ten, Home and End jump the horizontal axis to its ends,
// and Page Up and Page Down move brightness by ten. Assistive technology sees
// sliders for the square and the bars.
//
// A notation is chosen with one click, never by stepping through the others;
// the chosen one then shows its channels as editable numbers, so rgb is the
// red, green and blue rather than one string to take apart. The text field
// stays free: it reads and writes any notation, so a value copied elsewhere
// applies as it is.
//
// The color is kept as HSVA, so dropping saturation or brightness to zero and
// raising it again returns to the same hue. OnChange reports each change and
// OnCommit the end of a gesture or an edit. A nil color pointer is a
// programming error and panics.
func ColorPicker(c *ui.Context, color *ui.Color, p ColorPickerProps) ui.Element {
	if color == nil {
		panic("vlenyui: ColorPicker needs a non-nil color pointer")
	}
	tk := theme.Of(c)
	w := pickerWidth(p)
	panel := ui.Column(c).Gap(ColorPickerGap).Width(w).
		Padding(ColorPickerPadding).Radius(tk.RadiusLG).
		Background(tk.SurfaceRaised).Border(ColorPickerBorder, tk.BorderHairline).
		TextColor(tk.TextPrimary).Disabled(p.Disabled)
	if p.Label != "" {
		panel.Label(p.Label)
	}
	st := ui.Local(panel, colorPickerKey{}, func() colorPickerState {
		return newColorPickerState(*color, p)
	})
	colorPickerFill(c, panel, color, p, st, pickerInner(w))
	return panel
}

// pickerWidth returns the width of the picker's panel.
func pickerWidth(p ColorPickerProps) float32 {
	w := p.Width
	if w <= 0 {
		w = ColorPickerWidth
	}
	return max(w, ColorPickerMinWidth)
}

// pickerInner returns the width the picker's parts draw in: the panel's width
// less its padding and its hairline edge on both sides.
func pickerInner(w float32) float32 {
	return w - 2*ColorPickerPadding - 2*ColorPickerBorder
}

// colorPickerFill builds the picker's parts in panel. inner is the width the
// parts draw in, already less the panel's padding.
func colorPickerFill(c *ui.Context, panel ui.Element, color *ui.Color, p ColorPickerProps, st *colorPickerState, inner float32) {
	tk := theme.Of(c)
	f := st.formatFor(p)
	st.sync(*color, p)
	ratio := p.SquareRatio
	if ratio == 0 {
		ratio = ColorPickerSquareRatio
	}
	ratio = max(ratio, 0)
	squareHeight := inner * ratio

	panel.Children(func() {
		if p.Header != nil {
			p.Header(c)
		}
		colorPickerArea(c, tk, color, p, st, inner, squareHeight)
		colorPickerChannel(c, tk, color, p, st, colorChannelHue, inner)
		if !p.HideAlpha {
			colorPickerChannel(c, tk, color, p, st, colorChannelAlpha, inner)
		}
		colorPickerFormatRow(c, p, st)
		if letters := channelLetters(f); len(letters) > 0 {
			colorPickerChannels(c, tk, color, p, st, f)
		}
		colorPickerFreeText(c, color, p, st, f)
		if !p.HideSwatches {
			colorPickerSwatches(c, tk, color, p, st, p.Swatches, p.Labels.Swatches)
			if p.ShowRecent && len(st.recent) > 0 {
				colorPickerRecent(c, tk, color, p, st)
			}
		}
		if p.ShowContrast {
			colorPickerContrast(c, tk, *color)
		}
		if p.Footer != nil {
			p.Footer(c)
		}
	})
	if panel.FocusLeft() {
		st.commit(color, p)
	}
}

// newColorPickerState starts a picker from c.
func newColorPickerState(c ui.Color, p ColorPickerProps) colorPickerState {
	st := colorPickerState{hsv: colorToHSVA(c), last: c}
	st.text = formatColor(c, st.formatFor(p))
	return st
}

// formatIndex clamps the chosen notation to the offered list.
func (st *colorPickerState) formatIndex(p ColorPickerProps) int {
	formats := pickerFormats(p)
	if st.format < 0 || st.format >= len(formats) {
		st.format = 0
	}
	return st.format
}

// formatFor returns the notation the text field reads and writes.
func (st *colorPickerState) formatFor(p ColorPickerProps) ColorFormat {
	return pickerFormats(p)[st.formatIndex(p)].Format
}

// pickerFormats returns the offered notations; an empty list offers hex alone.
func pickerFormats(p ColorPickerProps) []ColorFormatOption {
	if len(p.Formats) == 0 {
		return colorFormatsHex
	}
	return p.Formats
}

// sync adopts a color the picker did not write, keeping the hue a gray or
// black cannot express. A focused text field keeps its draft.
func (st *colorPickerState) sync(c ui.Color, p ColorPickerProps) {
	if c == st.last {
		return
	}
	st.hsv = hsvFromColor(st.hsv, c)
	st.last = c
	if !st.editing {
		st.text = formatColor(c, st.formatFor(p))
		st.invalid = false
	}
}

// set writes next through Adjust and records it. updateText refreshes the text
// field's draft, which a typed value leaves alone.
func (st *colorPickerState) set(color *ui.Color, p ColorPickerProps, next hsva, updateText bool) {
	next = clampHSVA(next)
	col := next.color()
	if p.Adjust != nil {
		if adjusted := p.Adjust(col); adjusted != col {
			next = clampHSVA(hsvFromColor(next, adjusted))
			col = next.color()
		}
	}
	st.hsv = next
	st.last = col
	if updateText {
		st.text = formatColor(col, st.formatFor(p))
		st.invalid = false
	}
	if *color == col {
		return
	}
	*color = col
	st.dirty = true
	if p.OnChange != nil {
		p.OnChange(col)
	}
}

// commit reports the current color once the user's gesture or edit ends. It
// adds the color to the recents when they show.
func (st *colorPickerState) commit(color *ui.Color, p ColorPickerProps) {
	st.editing = false
	if !st.dirty {
		return
	}
	st.dirty = false
	st.text = formatColor(*color, st.formatFor(p))
	st.invalid = false
	if p.ShowRecent && !p.HideSwatches {
		st.pushRecent(*color)
	}
	if p.OnCommit != nil {
		p.OnCommit(*color)
	}
}

// pushRecent puts c first in the recent list, without duplicates and up to
// ColorPickerRecentMax entries.
func (st *colorPickerState) pushRecent(c ui.Color) {
	for i, old := range st.recent {
		if old == c {
			copy(st.recent[1:i+1], st.recent[:i])
			st.recent[0] = c
			return
		}
	}
	st.recent = append(st.recent, ui.Color{})
	copy(st.recent[1:], st.recent[:len(st.recent)-1])
	st.recent[0] = c
	if len(st.recent) > ColorPickerRecentMax {
		st.recent = st.recent[:ColorPickerRecentMax]
	}
}

// colorPickerArea is the saturation and brightness square. Saturation runs
// left to right and brightness from the bottom up; the color axes stay
// physical in a right-to-left window.
func colorPickerArea(c *ui.Context, tk *theme.Tokens, color *ui.Color, p ColorPickerProps, st *colorPickerState, width, height float32) {
	if width <= 0 || height <= 0 {
		return
	}
	x := st.hsv
	area := ui.ButtonBase(c).Height(height).FocusRing(false).
		Role(ui.RoleSlider).Label(p.Labels.Area).
		Range(0, 100, x.s*100).Step(1).
		Value(fmt.Sprintf("%d%%, %d%%", roundInt(x.s*100), roundInt(x.v*100))).
		Cursor(ui.CursorCrosshair)
	if !p.Disabled {
		area.HandleInput(func(ev ui.InputEvent) bool {
			switch ev.Kind {
			case ui.InputPointerDown:
				if ev.Button != 0 {
					return false
				}
				st.dragging = true
				st.setArea(color, p, ev.X, ev.Y, width, height)
				return true
			case ui.InputPointerMove:
				if !st.dragging || ev.Button != 0 {
					return false
				}
				st.setArea(color, p, ev.X, ev.Y, width, height)
				return true
			case ui.InputPointerUp:
				if !st.dragging || ev.Button != 0 {
					return false
				}
				st.dragging = false
				if !ev.Canceled {
					st.commit(color, p)
				}
				return true
			}
			return false
		})
		move := func(ds, dv float64) {
			x := st.hsv
			st.set(color, p, hsva{x.h, clamp01(x.s + ds), clamp01(x.v + dv), x.a}, true)
			st.commit(color, p)
		}
		area.OnShortcut(0, ui.KeyLeft, func() { move(-0.01, 0) })
		area.OnShortcut(0, ui.KeyRight, func() { move(0.01, 0) })
		area.OnShortcut(0, ui.KeyUp, func() { move(0, 0.01) })
		area.OnShortcut(0, ui.KeyDown, func() { move(0, -0.01) })
		area.OnShortcut(ui.Shift, ui.KeyLeft, func() { move(-0.1, 0) })
		area.OnShortcut(ui.Shift, ui.KeyRight, func() { move(0.1, 0) })
		area.OnShortcut(ui.Shift, ui.KeyUp, func() { move(0, 0.1) })
		area.OnShortcut(ui.Shift, ui.KeyDown, func() { move(0, -0.1) })
		area.OnShortcut(0, ui.KeyPageUp, func() { move(0, 0.1) })
		area.OnShortcut(0, ui.KeyPageDown, func() { move(0, -0.1) })
		area.OnShortcut(0, ui.KeyHome, func() {
			x := st.hsv
			st.set(color, p, hsva{x.h, 0, x.v, x.a}, true)
			st.commit(color, p)
		})
		area.OnShortcut(0, ui.KeyEnd, func() {
			x := st.hsv
			st.set(color, p, hsva{x.h, 1, x.v, x.a}, true)
			st.commit(color, p)
		})
	}
	area.Draw(func(pl *ui.Painter, r ui.Rect) {
		drawColorArea(pl, r, tk, st.hsv, live(area) && area.FocusVisible())
	})
}

// setArea sets saturation and brightness from a pointer at x, y inside a
// width by height square.
func (st *colorPickerState) setArea(color *ui.Color, p ColorPickerProps, x, y, width, height float32) {
	s := clamp01(float64(x / width))
	v := 1 - clamp01(float64(y/height))
	x0 := st.hsv
	st.set(color, p, hsva{x0.h, s, v, x0.a}, true)
}

// colorChannelKind is which channel a bar edits.
type colorChannelKind uint8

const (
	colorChannelHue colorChannelKind = iota
	colorChannelAlpha
)

// colorPickerChannel is one channel bar. A press and a drag set the value
// under the pointer; the arrows step by one, Shift with the arrows by ten, and
// Home and End jump to the ends. The bar mirrors in a right-to-left window, as
// the kit's sliders do.
func colorPickerChannel(c *ui.Context, tk *theme.Tokens, color *ui.Color, p ColorPickerProps, st *colorPickerState, kind colorChannelKind, width float32) {
	label, hi, step := p.Labels.Hue, 360.0, 1.0
	now, text := st.hsv.h, fmt.Sprintf("%d°", roundInt(st.hsv.h))
	if kind == colorChannelAlpha {
		label, hi = p.Labels.Alpha, 100
		now, text = st.hsv.a*100, fmt.Sprintf("%d%%", roundInt(st.hsv.a*100))
	}
	bar := ui.ButtonBase(c).Height(ColorPickerBarHeight).FocusRing(false).
		Role(ui.RoleSlider).Label(label).
		Range(0, hi, now).Step(step).Value(text).
		Cursor(ui.CursorPointer)
	rtl := c.Direction() == ui.RightToLeft
	apply := func(f float64) {
		x := st.hsv
		if kind == colorChannelAlpha {
			st.set(color, p, hsva{x.h, x.s, x.v, clamp01(f)}, true)
		} else {
			st.set(color, p, hsva{f * 360, x.s, x.v, x.a}, true)
		}
	}
	if !p.Disabled {
		bar.HandleInput(func(ev ui.InputEvent) bool {
			switch ev.Kind {
			case ui.InputPointerDown:
				if ev.Button != 0 {
					return false
				}
				st.dragging = true
				apply(channelFraction(ev.X, width, rtl))
				return true
			case ui.InputPointerMove:
				if !st.dragging || ev.Button != 0 {
					return false
				}
				apply(channelFraction(ev.X, width, rtl))
				return true
			case ui.InputPointerUp:
				if !st.dragging || ev.Button != 0 {
					return false
				}
				st.dragging = false
				if !ev.Canceled {
					st.commit(color, p)
				}
				return true
			}
			return false
		})
		back, forth := ui.KeyLeft, ui.KeyRight
		if rtl {
			back, forth = forth, back
		}
		delta := func(d float64) {
			x := st.hsv
			if kind == colorChannelAlpha {
				st.set(color, p, hsva{x.h, x.s, x.v, clamp01(x.a + d)}, true)
			} else {
				st.set(color, p, hsva{x.h + d*360, x.s, x.v, x.a}, true)
			}
			st.commit(color, p)
		}
		bar.OnShortcut(0, back, func() { delta(-0.01) })
		bar.OnShortcut(0, forth, func() { delta(0.01) })
		bar.OnShortcut(0, ui.KeyDown, func() { delta(-0.01) })
		bar.OnShortcut(0, ui.KeyUp, func() { delta(0.01) })
		bar.OnShortcut(ui.Shift, back, func() { delta(-0.1) })
		bar.OnShortcut(ui.Shift, forth, func() { delta(0.1) })
		bar.OnShortcut(ui.Shift, ui.KeyDown, func() { delta(-0.1) })
		bar.OnShortcut(ui.Shift, ui.KeyUp, func() { delta(0.1) })
		bar.OnShortcut(0, ui.KeyHome, func() {
			if kind == colorChannelAlpha {
				x := st.hsv
				st.set(color, p, hsva{x.h, x.s, x.v, 0}, true)
			} else {
				x := st.hsv
				st.set(color, p, hsva{0, x.s, x.v, x.a}, true)
			}
			st.commit(color, p)
		})
		bar.OnShortcut(0, ui.KeyEnd, func() {
			if kind == colorChannelAlpha {
				x := st.hsv
				st.set(color, p, hsva{x.h, x.s, x.v, 1}, true)
			} else {
				// End stops at the ramp's right edge instead of wrapping to its
				// start: 360 and 0 are one hue, but the thumb must stay put.
				x := st.hsv
				st.set(color, p, hsva{colorHueEnd, x.s, x.v, x.a}, true)
			}
			st.commit(color, p)
		})
	}
	bar.Draw(func(pl *ui.Painter, r ui.Rect) {
		drawColorChannel(pl, r, tk, kind, st.hsv, rtl, live(bar) && bar.FocusVisible())
	})
}

// channelFraction returns where a pointer at x sits along a bar of width
// width, with the thumb's half width kept clear at both ends and the fraction
// mirrored for a right-to-left bar.
func channelFraction(x, width float32, rtl bool) float64 {
	inset := float32(ColorPickerThumbSize / 2)
	track := width - 2*inset
	if track <= 0 {
		return 0
	}
	f := clamp01(float64((x - inset) / track))
	if rtl {
		f = 1 - f
	}
	return f
}

// colorPickerFormatRow is the row of notations. A click chooses one at once,
// so the user never steps past the notation they want; one notation draws no
// row at all.
func colorPickerFormatRow(c *ui.Context, p ColorPickerProps, st *colorPickerState) {
	formats := pickerFormats(p)
	if len(formats) < 2 {
		return
	}
	labels := make([]string, len(formats))
	for i, f := range formats {
		labels[i] = f.Label
	}
	row := ui.Row(c).FillWidth()
	row.Children(func() {
		track := Segmented(c, &st.format, labels)
		if p.Labels.Format != "" {
			track.Label(p.Labels.Format)
		}
	})
}

// colorPickerFreeText is the field that reads and writes the color in any
// notation a person writes or pastes, whatever the chosen one: it parses hex,
// rgb() and hsl() alike, so a value copied elsewhere applies without switching.
func colorPickerFreeText(c *ui.Context, color *ui.Color, p ColorPickerProps, st *colorPickerState, f ColorFormat) {
	in := Input(c, &st.text, InputProps{Invalid: st.invalid})
	in.Grow(1).Label(p.Labels.Value)
	if !in.Focused() {
		st.editing = false
		st.invalid = false
		if expected := formatColor(*color, f); st.text != expected {
			st.text = expected
		}
	}
	if in.Changed() {
		st.editing = true
		if col, ok := parseColor(st.text); ok {
			st.invalid = false
			st.set(color, p, hsvFromColor(st.hsv, col), false)
		} else {
			st.invalid = true
		}
	}
	if in.Submitted() || in.FocusLeft() {
		st.commit(color, p)
	}
}

// channelLetters returns the letters the notation's channel boxes draw, in
// order; nil for hex, whose box is the free-text field itself.
func channelLetters(f ColorFormat) []string {
	switch f {
	case ColorFormatRGB:
		return []string{"R", "G", "B"}
	case ColorFormatHSL:
		return []string{"H", "S", "L"}
	}
	return nil
}

// channelRange is one channel box's reading: the value the color holds and the
// bounds its box accepts.
type channelRange struct {
	value, lo, hi int
}

// channelReading reads channel i of f from the color: a byte of the red, green
// or blue, hue in degrees, saturation or lightness in percent, or the opacity
// in percent at the last index of a row that offers it.
func channelReading(f ColorFormat, i int, c ui.Color) channelRange {
	switch f {
	case ColorFormatRGB:
		values := [3]int{int(c.R), int(c.G), int(c.B)}
		if i < len(values) {
			return channelRange{value: values[i], lo: 0, hi: 255}
		}
	case ColorFormatHSL:
		h, s, l := colorToHSLA(c)
		values := [3]int{roundInt(h), roundInt(s * 100), roundInt(l * 100)}
		if i < len(values) {
			if i == 0 {
				return channelRange{value: values[i], lo: 0, hi: 360}
			}
			return channelRange{value: values[i], lo: 0, hi: 100}
		}
	}
	return channelRange{value: roundInt(float64(c.A) / 255 * 100), lo: 0, hi: 100}
}

// setChannel writes channel i of f and keeps the hue a gray cannot express.
// Any change refreshes the free-text field, so the two never disagree.
func (st *colorPickerState) setChannel(color *ui.Color, p ColorPickerProps, f ColorFormat, i, v int) {
	x := st.hsv
	switch f {
	case ColorFormatRGB:
		if i < 3 {
			c := x.color()
			switch i {
			case 0:
				c.R = uint8(clampRange(float64(v), 0, 255))
			case 1:
				c.G = uint8(clampRange(float64(v), 0, 255))
			default:
				c.B = uint8(clampRange(float64(v), 0, 255))
			}
			st.set(color, p, hsvFromColor(x, c), true)
			return
		}
	case ColorFormatHSL:
		if i < 3 {
			h, s, l := colorToHSLA(x.color())
			values := [3]float64{h, s * 100, l * 100}
			values[i] = clampRange(float64(v), 0, float64(channelReading(f, i, x.color()).hi))
			c := hslColor(values[0], values[1]/100, values[2]/100, x.a)
			st.set(color, p, hsvFromColor(x, c), true)
			return
		}
	}
	st.set(color, p, hsva{x.h, x.s, x.v, clamp01(float64(v) / 100)}, true)
}

// colorPickerChannels draws the chosen notation's own boxes: a letter and an
// editable number each, so an rgb color is red, green and blue rather than one
// string to parse. The opacity box joins them unless the bar is hidden. Hex
// draws none: its box is the free-text field below.
//
// The boxes wrap on a panel too narrow for them in one line, rather than
// squeezing every box past the number it has to show.
func colorPickerChannels(c *ui.Context, tk *theme.Tokens, color *ui.Color, p ColorPickerProps, st *colorPickerState, f ColorFormat) {
	letters := channelLetters(f)
	if len(letters) == 0 {
		return
	}
	if st.chanFormat != f {
		// Start the new notation's boxes on the color at once, so the frame
		// the choice lands in never shows empty boxes.
		st.chanFormat = f
		st.chanBad = [4]bool{}
		for i := range st.chanDraft {
			value := channelReading(f, i, *color).value
			st.chanDraft[i] = strconv.Itoa(value)
		}
	}
	if !p.HideAlpha {
		letters = append(slices.Clip(letters), "A")
	}
	row := ui.Row(c).FillWidth().Wrap().Gap(ColorPickerChannelGap).AlignItems(ui.Center)
	row.Children(func() {
		for i, letter := range letters {
			colorPickerChannelBox(c, tk, color, p, st, f, i, letter)
		}
	})
}

// colorPickerChannelBox is one channel: the notation's letter and the number
// it reads, in the kit's input box. A number outside the channel's bounds is
// marked, and left unwritten until it is corrected or the box loses the focus.
func colorPickerChannelBox(c *ui.Context, tk *theme.Tokens, color *ui.Color, p ColorPickerProps, st *colorPickerState, f ColorFormat, i int, letter string) {
	reading := channelReading(f, i, *color)
	expected := strconv.Itoa(reading.value)
	draft := &st.chanDraft[i]

	box := ui.Row(c).Height(InlineHeight).Basis(ColorPickerBoxWidth).Grow(1).Shrink(0).MinWidth(0).
		Gap(ColorPickerChannelGap).AlignItems(ui.Center).
		Padding(ControlPadY, ColorPickerChannelPadX).Radius(tk.RadiusSM).
		Background(tk.SurfaceInput).Border(1, tk.Border).FontSize(tk.FontSize).
		TextColor(tk.TextPrimary).Transition(controlTransition)
	name := p.Labels.channelName(f, i)
	var in ui.Element
	if name == "" {
		name = letter
	}
	box.Role(ui.RoleNone).Label(name)
	box.Children(func() {
		// The letter is the notation's, as ° and % are: decorative, so the
		// box's name reads once rather than twice.
		ui.Text(c, letter).FontSize(tk.FontSizeSM).TextColor(tk.TextSecondary).
			SingleLine().Shrink(0).AccessHidden(true)
		in = ui.TextInputBase(c, draft).Grow(1).MinWidth(0).FocusRing(false).
			PlaceholderColor(tk.TextPlaceholder)
	})
	// The box captions its number, as a Field's caption does: a click on the
	// letter or the box's padding focuses the input, so the box reads as one
	// field rather than a bare input inside a frame.
	in.LabelledBy(box)

	if !in.Focused() {
		if *draft != expected {
			*draft = expected
		}
		st.chanBad[i] = false
	}
	if in.Changed() {
		if v, err := strconv.Atoi(strings.TrimSpace(*draft)); err == nil && v >= reading.lo && v <= reading.hi {
			st.chanBad[i] = false
			st.setChannel(color, p, f, i, v)
			*draft = strconv.Itoa(channelReading(f, i, *color).value)
		} else {
			st.chanBad[i] = true
		}
	}
	if in.Submitted() || in.FocusLeft() {
		// The number as the color now holds it: what was out of range or
		// unreadable snaps back instead of lingering marked.
		*draft = strconv.Itoa(channelReading(f, i, *color).value)
		st.chanBad[i] = false
		st.commit(color, p)
	}
	// The box carries the marks, so the number reads as one field rather than
	// a bare input inside a frame; the input carries the invalid state too, so
	// assistive technology hears it on the field it reads. They are applied
	// after the edit above, so a rejected number marks its box in the frame it
	// was typed.
	in.Invalid(st.chanBad[i])
	box = fieldEdge(box.Invalid(st.chanBad[i]), tk, in.Focused(), st.chanBad[i])
}

// colorPickerSwatches draws the preset swatches in rows of colorSwatchCols.
func colorPickerSwatches(c *ui.Context, tk *theme.Tokens, color *ui.Color, p ColorPickerProps, st *colorPickerState, swatches []ColorSwatch, groupLabel string) {
	if len(swatches) == 0 {
		return
	}
	group := ui.Column(c).Gap(ColorPickerSwatchGap)
	if groupLabel != "" {
		group.Label(groupLabel)
	}
	group.Children(func() {
		colorPickerSwatchRows(c, tk, color, p, st, len(swatches), func(i int) ColorSwatch {
			return swatches[i]
		})
	})
}

// colorPickerRecent draws the recently committed colors, named by their hex.
func colorPickerRecent(c *ui.Context, tk *theme.Tokens, color *ui.Color, p ColorPickerProps, st *colorPickerState) {
	group := ui.Column(c).Gap(ColorPickerSwatchGap)
	if p.Labels.Recent != "" {
		group.Label(p.Labels.Recent)
	}
	group.Children(func() {
		colorPickerSwatchRows(c, tk, color, p, st, len(st.recent), func(i int) ColorSwatch {
			return ColorSwatch{Color: st.recent[i], Label: colorHexOf(st.recent[i])}
		})
	})
}

// colorSwatchCols is the number of swatches a picker of the given props fits
// on one row: ColorPickerSwatchCols when the panel has the room, fewer on a
// panel the caller narrowed.
func colorSwatchCols(p ColorPickerProps) int {
	inner := pickerInner(pickerWidth(p))
	cols := int((inner + ColorPickerSwatchGap) / (ColorPickerSwatchSize + ColorPickerSwatchGap))
	return max(1, min(cols, ColorPickerSwatchCols))
}

// colorPickerSwatchRows lays n swatches out in rows of colorSwatchCols, each
// one from swatch.
func colorPickerSwatchRows(c *ui.Context, tk *theme.Tokens, color *ui.Color, p ColorPickerProps, st *colorPickerState, n int, swatch func(i int) ColorSwatch) {
	cols := colorSwatchCols(p)
	for start := 0; start < n; start += cols {
		end := min(start+cols, n)
		row := ui.Row(c).Gap(ColorPickerSwatchGap).AlignItems(ui.Center)
		row.Children(func() {
			for i := start; i < end; i++ {
				colorPickerSwatch(c, tk, color, p, st, swatch(i))
			}
		})
	}
}

// colorPickerSwatch is one preset swatch. The chosen color takes an inner
// accent ring, so it reads even beside a near-identical swatch.
func colorPickerSwatch(c *ui.Context, tk *theme.Tokens, color *ui.Color, p ColorPickerProps, st *colorPickerState, sw ColorSwatch) {
	b := ui.ButtonBase(c).Size(ColorPickerSwatchSize, ColorPickerSwatchSize).Shrink(0).
		Radius(tk.RadiusXS).Cursor(ui.CursorPointer).FocusRing(false).
		AccessSelected(sw.Color == *color)
	if sw.Label != "" {
		b.Label(sw.Label)
	}
	b.Draw(func(pl *ui.Painter, r ui.Rect) {
		drawColorSwatch(pl, r, tk, sw.Color)
		if sw.Color == *color {
			inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
			pl.Stroke(inner, tk.Primary, tk.RadiusXS, 2)
		}
		if live(b) && b.FocusVisible() {
			pl.FocusRing(r, [4]float32{tk.RadiusXS, tk.RadiusXS, tk.RadiusXS, tk.RadiusXS})
		}
	})
	if !p.Disabled && b.Clicked() {
		st.set(color, p, hsvFromColor(st.hsv, sw.Color), true)
		st.commit(color, p)
	}
}

// colorPickerContrast draws the contrast of black and white text on the color.
// The pair is decorative and hidden from assistive technology.
func colorPickerContrast(c *ui.Context, tk *theme.Tokens, col ui.Color) {
	bg := col.Over(tk.SurfaceRaised)
	ratio := math.Max(contrastRatio(bg, ui.RGB(0, 0, 0)), contrastRatio(bg, ui.RGB(255, 255, 255)))
	row := ui.Row(c).Gap(ColorPickerGap).AlignItems(ui.Center).AccessHidden(true)
	row.Children(func() {
		contrastSample(c, tk, col, ui.RGB(0, 0, 0))
		contrastSample(c, tk, col, ui.RGB(255, 255, 255))
		ui.Text(c, fmt.Sprintf("%.2f:1", ratio)).FontSize(tk.FontSizeSM).
			TextColor(tk.TextSecondary).SingleLine()
	})
}

// contrastSample draws one sample letter on the color. The letter is a glyph,
// not copy: black and white are the two extremes the hint compares.
func contrastSample(c *ui.Context, tk *theme.Tokens, col, ink ui.Color) {
	chip := ui.Row(c).Size(ColorPickerChipWidth, ColorPickerChipHeight).Radius(tk.RadiusXS).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).Background(col).AccessHidden(true)
	chip.Children(func() {
		ui.Text(c, "A").FontSize(tk.FontSizeSM).TextColor(ink).SingleLine()
	})
}

// drawColorArea paints the saturation and brightness square at x.
func drawColorArea(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, x hsva, focused bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	radius := tk.RadiusSM
	hue := hsva{x.h, 1, 1, 1}.color()
	pl.Clip(r, radius, func() {
		// White to the hue across, then transparent to black down: the two
		// axes of HSV. These are the color space's endpoints, not theme
		// colors, so they stay white and black in both palettes.
		pl.FillGradient(r, ui.LinearGradient{
			From: ui.RGB(255, 255, 255), To: hue, Angle: 90,
		}, 0)
		pl.FillGradient(r, ui.LinearGradient{
			From: ui.RGBA(255, 255, 255, 0), To: ui.RGB(0, 0, 0), Angle: 180,
		}, 0)
	})
	pl.Stroke(r, tk.Border, radius, 1)
	cx := r.X + r.W*float32(x.s)
	cy := r.Y + r.H*float32(1-x.v)
	d := ColorPickerMarkerSize
	drawColorRing(pl, ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, tk)
	if focused {
		pl.FocusRing(r, [4]float32{radius, radius, radius, radius})
	}
}

// drawColorChannel paints one channel bar and its thumb at x.
func drawColorChannel(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, kind colorChannelKind, x hsva, rtl, focused bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	inset := ColorPickerThumbSize / 2
	track := ui.Rect{
		X: r.X + inset,
		Y: r.Y + (r.H-ColorPickerBarTrack)/2,
		W: r.W - 2*inset,
		H: ColorPickerBarTrack,
	}
	if track.W <= 0 {
		return
	}
	radius := ColorPickerBarTrack / 2
	if kind == colorChannelHue {
		// The six hues are the color wheel itself, not palette colors: a hue
		// bar has to show the whole space whatever the theme. A right-to-left
		// bar runs the wheel backwards, as its pointer and thumb do.
		hues := []ui.Color{
			ui.RGB(255, 0, 0), ui.RGB(255, 255, 0), ui.RGB(0, 255, 0),
			ui.RGB(0, 255, 255), ui.RGB(0, 0, 255), ui.RGB(255, 0, 255),
			ui.RGB(255, 0, 0),
		}
		if rtl {
			for i, j := 0, len(hues)-1; i < j; i, j = i+1, j-1 {
				hues[i], hues[j] = hues[j], hues[i]
			}
		}
		pl.Clip(track, radius, func() {
			segment := track.W / 6
			for i := 0; i < 6; i++ {
				pl.FillGradient(ui.Rect{
					X: track.X + segment*float32(i),
					Y: track.Y,
					W: segment + 0.5,
					H: track.H,
				}, ui.LinearGradient{From: hues[i], To: hues[i+1], Angle: 90}, 0)
			}
		})
	} else {
		opaque := hsva{x.h, x.s, x.v, 1}.color()
		from, to := opaque.Alpha(0), opaque
		if rtl {
			from, to = to, from
		}
		pl.Clip(track, radius, func() {
			pl.Fill(track, tk.SurfaceRaised, 0)
			drawColorCheckers(pl, track, tk)
			pl.FillGradient(track, ui.LinearGradient{
				From: from, To: to, Angle: 90,
			}, 0)
		})
	}
	pl.Stroke(track, tk.Border, radius, 1)

	f := x.a
	if kind == colorChannelHue {
		f = x.h / 360
	}
	if rtl {
		f = 1 - f
	}
	cx := track.X + track.W*float32(clamp01(f))
	thumb := ui.Rect{
		X: cx - ColorPickerThumbSize/2,
		Y: r.Y + (r.H-ColorPickerThumbSize)/2,
		W: ColorPickerThumbSize,
		H: ColorPickerThumbSize,
	}
	fill := hsva{x.h, 1, 1, 1}.color()
	if kind == colorChannelAlpha {
		fill = hsva{x.h, x.s, x.v, 1}.color()
	}
	pl.Fill(thumb, fill, ColorPickerThumbSize/2)
	drawColorRing(pl, thumb, tk)
	if focused {
		focusRadius := float32(r.H) / 2
		pl.FocusRing(r, [4]float32{focusRadius, focusRadius, focusRadius, focusRadius})
	}
}

// drawColorRing rings a marker with a light and a dark stroke, so it stays
// visible on white, on black and on the transparency checkerboard. The pair
// comes from the palette: one is the raised surface, the other the primary
// text tone, so each theme rings with its own light and dark.
func drawColorRing(pl *ui.Painter, box ui.Rect, tk *theme.Tokens) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	pl.Stroke(box, tk.SurfaceRaised, box.W/2, 3)
	inner := ui.Rect{X: box.X + 1, Y: box.Y + 1, W: box.W - 2, H: box.H - 2}
	pl.Stroke(inner, tk.TextPrimary, inner.W/2, 2)
}

// drawColorSwatch paints a color over the transparency checkerboard and
// outlines it.
func drawColorSwatch(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, col ui.Color) {
	radius := tk.RadiusXS
	pl.Clip(r, radius, func() {
		pl.Fill(r, tk.SurfaceRaised, 0)
		drawColorCheckers(pl, r, tk)
		pl.Fill(r, col, 0)
	})
	pl.Stroke(r, tk.Border, radius, 1)
}

// drawColorCheckers paints the alternate squares of the transparency
// checkerboard over a filled surface.
func drawColorCheckers(pl *ui.Painter, r ui.Rect, tk *theme.Tokens) {
	size := ColorPickerCheckerSize
	for row, y := 0, r.Y; y < r.Y+r.H; row, y = row+1, y+size {
		for col, x := 0, r.X; x < r.X+r.W; col, x = col+1, x+size {
			if (row+col)%2 == 0 {
				continue
			}
			pl.Fill(ui.Rect{
				X: x,
				Y: y,
				W: min(size, r.X+r.W-x),
				H: min(size, r.Y+r.H-y),
			}, tk.FillStrong, 0)
		}
	}
}

// colorSwatchBox is the color field's and the color well's trigger swatch: a
// checkerboard under the color, with the control's hairline edge.
func colorSwatchBox(c *ui.Context, tk *theme.Tokens, col ui.Color, size, radius float32) ui.Element {
	b := ui.Box(c).Size(size, size).Shrink(0).Radius(radius).AccessHidden(true)
	b.Draw(func(pl *ui.Painter, r ui.Rect) {
		drawColorSwatch(pl, r, tk, col)
	})
	return b
}
