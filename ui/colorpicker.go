package vlenyui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ColorSwatch is one preset color and the name assistive technology reads for
// it. An empty name leaves the swatch unnamed; the color still draws.
type ColorSwatch struct {
	Color style.Color
	Label string
}

// ColorPickerLabels names the picker's parts for assistive technology. Every
// one is the caller's: an empty name leaves that part unnamed, and the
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
	// ColorPickerWidth; a narrower request is widened to colorPickerMinWidth.
	// The swatch rows take as many columns as the width leaves room for.
	Width float32
	// SquareRatio is the saturation and brightness area's height over its
	// width. Zero takes colorPickerSquareRatio; a negative value is clamped to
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
	OnChange func(style.Color)
	// OnCommit reports the color once the user is done changing it: the
	// pointer let go, a key or a swatch chose it, Enter or the text field lost
	// the focus, or the focus left the picker. Nil is fine.
	OnCommit func(style.Color)
	// Adjust maps each candidate color before it is written, for snapping to a
	// palette or enforcing a custom rule. Nil keeps the color.
	Adjust func(style.Color) style.Color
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
	last     style.Color
	text     string
	invalid  bool
	editing  bool
	format   int
	recent   []style.Color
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
func ColorPicker(color *style.Color, p ColorPickerProps) ui.Element {
	if color == nil {
		panic("vlenyui: ColorPicker needs a non-nil color pointer")
	}
	tk := theme.Of()
	w := pickerWidth(p)
	// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(tk.RadiusLG) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(tk.BorderHairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	panel := ui.Column().Style(style.Gap(colorPickerGap), style.Width(w), style.Padding(colorPickerPadding), style.Radius(tk.RadiusLG), style.Background(tk.SurfaceRaised), style.BorderWidth(colorPickerBorder), style.BorderColor(tk.BorderHairline), style.TextColor(tk.TextPrimary)).Disabled(p.Disabled)
	if p.Label != "" {
		panel.Label(p.Label)
	}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(panel, colorPickerKey{}, func() colorPickerState {
		return newColorPickerState(*color, p)
	})
	colorPickerFill(panel, color, p, st, pickerInner(w))
	return panel
}

// pickerWidth returns the width of the picker's panel.
func pickerWidth(p ColorPickerProps) float32 {
	w := p.Width
	if w <= 0 {
		w = ColorPickerWidth
	}
	return max(w, colorPickerMinWidth)
}

// pickerInner returns the width the picker's parts draw in: the panel's width
// less its padding and its hairline edge on both sides.
func pickerInner(w float32) float32 {
	return w - 2*colorPickerPadding - 2*colorPickerBorder
}

// colorPickerFill builds the picker's parts in panel. inner is the width the
// parts draw in, already less the panel's padding.
func colorPickerFill(panel ui.Element, color *style.Color, p ColorPickerProps, st *colorPickerState, inner float32) {
	tk := theme.Of()
	f := st.formatFor(p)
	st.sync(*color, p)
	ratio := p.SquareRatio
	if ratio == 0 {
		ratio = colorPickerSquareRatio
	}
	ratio = max(ratio, 0)
	squareHeight := inner * ratio

	panel.Children(func() {
		if p.Header != nil {
			p.Header()
		}
		colorPickerArea(tk, color, p, st, inner, squareHeight)
		colorPickerChannel(tk, color, p, st, colorChannelHue, inner)
		if !p.HideAlpha {
			colorPickerChannel(tk, color, p, st, colorChannelAlpha, inner)
		}
		colorPickerFormatRow(p, st)
		if letters := channelLetters(f); len(letters) > 0 {
			colorPickerChannels(tk, color, p, st, f)
		}
		colorPickerFreeText(color, p, st, f)
		if !p.HideSwatches {
			colorPickerSwatches(tk, color, p, st, p.Swatches, p.Labels.Swatches)
			if p.ShowRecent && len(st.recent) > 0 {
				colorPickerRecent(tk, color, p, st)
			}
		}
		if p.ShowContrast {
			colorPickerContrast(tk, *color)
		}
		if p.Footer != nil {
			p.Footer()
		}
	})
	if panel.FocusLeft() {
		st.commit(color, p)
	}
}

// newColorPickerState starts a picker from c.
func newColorPickerState(c style.Color, p ColorPickerProps) colorPickerState {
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
func (st *colorPickerState) sync(c style.Color, p ColorPickerProps) {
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
func (st *colorPickerState) set(color *style.Color, p ColorPickerProps, next hsva, updateText bool) {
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
func (st *colorPickerState) commit(color *style.Color, p ColorPickerProps) {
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
// colorPickerRecentMax entries.
func (st *colorPickerState) pushRecent(c style.Color) {
	for i, old := range st.recent {
		if old == c {
			copy(st.recent[1:i+1], st.recent[:i])
			st.recent[0] = c
			return
		}
	}
	st.recent = append(st.recent, style.Color{})
	copy(st.recent[1:], st.recent[:len(st.recent)-1])
	st.recent[0] = c
	if len(st.recent) > colorPickerRecentMax {
		st.recent = st.recent[:colorPickerRecentMax]
	}
}

// colorPickerArea is the saturation and brightness square. Saturation runs
// left to right and brightness from the bottom up; the color axes stay
// physical in a right-to-left window.
func colorPickerArea(tk *theme.Tokens, color *style.Color, p ColorPickerProps, st *colorPickerState, width, height float32) {
	if width <= 0 || height <= 0 {
		return
	}
	x := st.hsv
	area := ui.ButtonBase().Style(style.Height(height), style.Cursor(style.CursorCrosshair)).FocusRing(false).
		Role(ui.RoleSlider).Label(p.Labels.Area).
		Range(0, 100, x.s*100).Step(1).
		Value(fmt.Sprintf("%d%%, %d%%", roundInt(x.s*100), roundInt(x.v*100)))

	if !p.Disabled {
		// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
		area.HandleInput(func(ev ui.InputEvent) bool {
			// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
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
func (st *colorPickerState) setArea(color *style.Color, p ColorPickerProps, x, y, width, height float32) {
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
func colorPickerChannel(tk *theme.Tokens, color *style.Color, p ColorPickerProps, st *colorPickerState, kind colorChannelKind, width float32) {
	c := ui.Current()
	label, hi, step := p.Labels.Hue, 360.0, 1.0
	now, text := st.hsv.h, fmt.Sprintf("%d°", roundInt(st.hsv.h))
	if kind == colorChannelAlpha {
		label, hi = p.Labels.Alpha, 100
		now, text = st.hsv.a*100, fmt.Sprintf("%d%%", roundInt(st.hsv.a*100))
	}
	bar := ui.ButtonBase().Style(style.Height(colorPickerBarHeight), style.Cursor(style.CursorPointer)).FocusRing(false).
		Role(ui.RoleSlider).Label(label).
		Range(0, hi, now).Step(step).Value(text)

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
		// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
		bar.HandleInput(func(ev ui.InputEvent) bool {
			// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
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
	inset := float32(colorPickerThumbSize / 2)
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
func colorPickerFormatRow(p ColorPickerProps, st *colorPickerState) {
	formats := pickerFormats(p)
	if len(formats) < 2 {
		return
	}
	labels := make([]string, len(formats))
	for i, f := range formats {
		labels[i] = f.Label
	}
	row := ui.Row().Style(style.Width(style.Fill))
	row.Children(func() {
		track := Segmented(&st.format, labels)
		if p.Labels.Format != "" {
			track.Label(p.Labels.Format)
		}
	})
}

// colorPickerFreeText is the field that reads and writes the color in any
// notation a person writes or pastes, whatever the chosen one: it parses hex,
// rgb() and hsl() alike, so a value copied elsewhere applies without switching.
func colorPickerFreeText(color *style.Color, p ColorPickerProps, st *colorPickerState, f ColorFormat) {
	in := Input(&st.text, InputProps{Invalid: st.invalid})
	// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
	in.Grow(1).Label(p.Labels.Value)
	if !in.Focused() {
		st.editing = false
		st.invalid = false
		if expected := formatColor(*color, f); st.text != expected {
			st.text = expected
		}
	}
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	if in.Changed() {
		st.editing = true
		if col, ok := parseColor(st.text); ok {
			st.invalid = false
			st.set(color, p, hsvFromColor(st.hsv, col), false)
		} else {
			st.invalid = true
		}
	}
	// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
	// TODO(mygo 1.0): FocusLeft() is gone: run the code in .OnFocusLeave(func() { … })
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
func channelReading(f ColorFormat, i int, c style.Color) channelRange {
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
func (st *colorPickerState) setChannel(color *style.Color, p ColorPickerProps, f ColorFormat, i, v int) {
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
func colorPickerChannels(tk *theme.Tokens, color *style.Color, p ColorPickerProps, st *colorPickerState, f ColorFormat) {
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
	row := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(colorPickerChannelGap), style.Align(style.Center))
	row.Children(func() {
		for i, letter := range letters {
			colorPickerChannelBox(tk, color, p, st, f, i, letter)
		}
	})
}

// colorPickerChannelBox is one channel: the notation's letter and the number
// it reads, in the kit's input box. A number outside the channel's bounds is
// marked, and left unwritten until it is corrected or the box loses the focus.
func colorPickerChannelBox(tk *theme.Tokens, color *style.Color, p ColorPickerProps, st *colorPickerState, f ColorFormat, i int, letter string) {
	reading := channelReading(f, i, *color)
	expected := strconv.Itoa(reading.value)
	draft := &st.chanDraft[i]

	// TODO(mygo 1.0): .Radius(tk.RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(tk.SurfaceInput) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(tk.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .FontSize(tk.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	box := ui.Row().Style(style.Height(InlineHeight), style.Basis(colorPickerBoxWidth), style.Grow(1), style.NoShrink(true), style.MinWidth(0), style.Gap(colorPickerChannelGap), style.Align(style.Center), style.Padding(controlPadY, colorPickerChannelPadX), style.Radius(tk.RadiusSM), style.Background(tk.SurfaceInput), style.BorderWidth(1), style.BorderColor(tk.Border), style.FontSize(tk.FontSize), style.TextColor(tk.TextPrimary)).Transition(controlTransition)
	name := p.Labels.channelName(f, i)
	var in ui.Element
	if name == "" {
		name = letter
	}
	box.Role(ui.RoleNone).Label(name)
	box.Children(func() {
		// The letter is the notation's, as ° and % are: decorative, so the
		// box's name reads once rather than twice.
		// TODO(mygo 1.0): .FontSize(tk.FontSizeSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(letter).Style(style.FontSize(tk.FontSizeSM), style.TextColor(tk.TextSecondary), style.SingleLine(true), style.NoShrink(true)).AccessHidden(true)
		// TODO(mygo 1.0): .PlaceholderColor(tk.TextPlaceholder) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PlaceholderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in = ui.TextInputBase(draft).Style(style.Grow(1), style.MinWidth(0), style.PlaceholderColor(tk.TextPlaceholder)).FocusRing(false)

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
	fieldEdge(box.Invalid(st.chanBad[i]), tk, in.Focused(), st.chanBad[i])
}

// colorPickerSwatches draws the preset swatches in rows of colorSwatchCols.
func colorPickerSwatches(tk *theme.Tokens, color *style.Color, p ColorPickerProps, st *colorPickerState, swatches []ColorSwatch, groupLabel string) {
	if len(swatches) == 0 {
		return
	}
	group := ui.Column().Style(style.Gap(colorPickerSwatchGap))
	if groupLabel != "" {
		group.Label(groupLabel)
	}
	group.Children(func() {
		colorPickerSwatchRows(tk, color, p, st, len(swatches), func(i int) ColorSwatch {
			return swatches[i]
		})
	})
}

// colorPickerRecent draws the recently committed colors, named by their hex.
func colorPickerRecent(tk *theme.Tokens, color *style.Color, p ColorPickerProps, st *colorPickerState) {
	group := ui.Column().Style(style.Gap(colorPickerSwatchGap))
	if p.Labels.Recent != "" {
		group.Label(p.Labels.Recent)
	}
	group.Children(func() {
		colorPickerSwatchRows(tk, color, p, st, len(st.recent), func(i int) ColorSwatch {
			return ColorSwatch{Color: st.recent[i], Label: colorHexOf(st.recent[i])}
		})
	})
}

// colorSwatchCols is the number of swatches a picker of the given props fits
// on one row: colorPickerSwatchCols when the panel has the room, fewer on a
// panel the caller narrowed.
func colorSwatchCols(p ColorPickerProps) int {
	inner := pickerInner(pickerWidth(p))
	cols := int((inner + colorPickerSwatchGap) / (colorPickerSwatchSize + colorPickerSwatchGap))
	return max(1, min(cols, colorPickerSwatchCols))
}

// colorPickerSwatchRows lays n swatches out in rows of colorSwatchCols, each
// one from swatch.
func colorPickerSwatchRows(tk *theme.Tokens, color *style.Color, p ColorPickerProps, st *colorPickerState, n int, swatch func(i int) ColorSwatch) {
	cols := colorSwatchCols(p)
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for start := 0; start < n; start += cols {
		end := min(start+cols, n)
		row := ui.Row().Style(style.Gap(colorPickerSwatchGap), style.Align(style.Center))
		row.Children(func() {
			for i := start; i < end; i++ {
				colorPickerSwatch(tk, color, p, st, swatch(i))
			}
		})
	}
}

// colorPickerSwatch is one preset swatch. The chosen color takes an inner
// accent ring, so it reads even beside a near-identical swatch.
func colorPickerSwatch(tk *theme.Tokens, color *style.Color, p ColorPickerProps, st *colorPickerState, sw ColorSwatch) {
	// TODO(mygo 1.0): .Radius(tk.RadiusXS) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Size(colorPickerSwatchSize, colorPickerSwatchSize).Style(style.NoShrink(true), style.Radius(tk.RadiusXS), style.Cursor(style.CursorPointer)).FocusRing(false).
		AccessSelected(sw.Color == *color)
	if sw.Label != "" {
		b.Label(sw.Label)
	}
	b.Draw(func(pl *ui.Painter, r ui.Rect) {
		drawColorSwatch(pl, r, tk, sw.Color)
		if sw.Color == *color {
			inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
			pl.Border(inner, tk.Primary, 2, tk.RadiusXS)
		}
		if live(b) && b.FocusVisible() {
			// TODO(mygo 1.0): p.FocusRing takes one radius in 1.0, not four: p.FocusRing(r, radius) (was [4]float32{tk.RadiusXS, tk.RadiusXS, tk.RadiusXS, tk.RadiusXS})
			pl.FocusRing(r, [4]float32{tk.RadiusXS, tk.RadiusXS, tk.RadiusXS, tk.RadiusXS})
		}
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if !p.Disabled && b.Clicked() {
		st.set(color, p, hsvFromColor(st.hsv, sw.Color), true)
		st.commit(color, p)
	}
}

// colorPickerContrast draws the contrast of black and white text on the color.
// The pair is decorative and hidden from assistive technology.
func colorPickerContrast(tk *theme.Tokens, col style.Color) {
	bg := col.Over(tk.SurfaceRaised)
	ratio := math.Max(contrastRatio(bg, style.RGB(0, 0, 0)), contrastRatio(bg, style.RGB(255, 255, 255)))
	row := ui.Row().Style(style.Gap(colorPickerGap), style.Align(style.Center)).AccessHidden(true)
	row.Children(func() {
		contrastSample(tk, col, style.RGB(0, 0, 0))
		contrastSample(tk, col, style.RGB(255, 255, 255))
		// TODO(mygo 1.0): .FontSize(tk.FontSizeSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("%.2f:1", ratio).Style(style.FontSize(tk.FontSizeSM), style.TextColor(tk.TextSecondary), style.SingleLine(true))
	})
}

// contrastSample draws one sample letter on the color. The letter is a glyph,
// not copy: black and white are the two extremes the hint compares.
func contrastSample(tk *theme.Tokens, col, ink style.Color) {
	// TODO(mygo 1.0): .Radius(tk.RadiusXS) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	chip := ui.Row().Size(colorPickerChipWidth, colorPickerChipHeight).Style(style.Radius(tk.RadiusXS), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Background(col)).AccessHidden(true)
	chip.Children(func() {
		// TODO(mygo 1.0): .FontSize(tk.FontSizeSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("A").Style(style.FontSize(tk.FontSizeSM), style.TextColor(ink), style.SingleLine(true))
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
			From: style.RGB(255, 255, 255), To: hue, Angle: 90,
		}, 0)
		pl.FillGradient(r, ui.LinearGradient{
			From: style.RGBA(255, 255, 255, 0), To: style.RGB(0, 0, 0), Angle: 180,
		}, 0)
	})
	pl.Border(r, tk.Border, 1, radius)
	cx := r.X + r.W*float32(x.s)
	cy := r.Y + r.H*float32(1-x.v)
	d := colorPickerMarkerSize
	drawColorRing(pl, ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, tk)
	if focused {
		// TODO(mygo 1.0): p.FocusRing takes one radius in 1.0, not four: p.FocusRing(r, radius) (was [4]float32{radius, radius, radius, radius})
		pl.FocusRing(r, [4]float32{radius, radius, radius, radius})
	}
}

// drawColorChannel paints one channel bar and its thumb at x.
func drawColorChannel(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, kind colorChannelKind, x hsva, rtl, focused bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	inset := colorPickerThumbSize / 2
	track := ui.Rect{
		X: r.X + inset,
		Y: r.Y + (r.H-colorPickerBarTrack)/2,
		W: r.W - 2*inset,
		H: colorPickerBarTrack,
	}
	if track.W <= 0 {
		return
	}
	radius := colorPickerBarTrack / 2
	if kind == colorChannelHue {
		// The six hues are the color wheel itself, not palette colors: a hue
		// bar has to show the whole space whatever the theme. A right-to-left
		// bar runs the wheel backwards, as its pointer and thumb do.
		hues := []style.Color{
			style.RGB(255, 0, 0), style.RGB(255, 255, 0), style.RGB(0, 255, 0),
			style.RGB(0, 255, 255), style.RGB(0, 0, 255), style.RGB(255, 0, 255),
			style.RGB(255, 0, 0),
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
	pl.Border(track, tk.Border, 1, radius)

	f := x.a
	if kind == colorChannelHue {
		f = x.h / 360
	}
	if rtl {
		f = 1 - f
	}
	cx := track.X + track.W*float32(clamp01(f))
	thumb := ui.Rect{
		X: cx - colorPickerThumbSize/2,
		Y: r.Y + (r.H-colorPickerThumbSize)/2,
		W: colorPickerThumbSize,
		H: colorPickerThumbSize,
	}
	fill := hsva{x.h, 1, 1, 1}.color()
	if kind == colorChannelAlpha {
		fill = hsva{x.h, x.s, x.v, 1}.color()
	}
	pl.Fill(thumb, fill, colorPickerThumbSize/2)
	drawColorRing(pl, thumb, tk)
	if focused {
		focusRadius := float32(r.H) / 2
		// TODO(mygo 1.0): p.FocusRing takes one radius in 1.0, not four: p.FocusRing(r, radius) (was [4]float32{focusRadius, focusRadius, focusRadius, focusRadius})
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
	pl.Border(box, tk.SurfaceRaised, 3, box.W/2)
	inner := ui.Rect{X: box.X + 1, Y: box.Y + 1, W: box.W - 2, H: box.H - 2}
	pl.Border(inner, tk.TextPrimary, 2, inner.W/2)
}

// drawColorSwatch paints a color over the transparency checkerboard and
// outlines it.
func drawColorSwatch(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, col style.Color) {
	radius := tk.RadiusXS
	pl.Clip(r, radius, func() {
		pl.Fill(r, tk.SurfaceRaised, 0)
		drawColorCheckers(pl, r, tk)
		pl.Fill(r, col, 0)
	})
	pl.Border(r, tk.Border, 1, radius)
}

// drawColorCheckers paints the alternate squares of the transparency
// checkerboard over a filled surface.
func drawColorCheckers(pl *ui.Painter, r ui.Rect, tk *theme.Tokens) {
	size := colorPickerCheckerSize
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
func colorSwatchBox(tk *theme.Tokens, col style.Color, size, radius float32) ui.Element {
	b := ui.Box().Size(size, size).Style(style.NoShrink(true), style.Radius(radius)).AccessHidden(true)
	b.Draw(func(pl *ui.Painter, r ui.Rect) {
		drawColorSwatch(pl, r, tk, col)
	})
	return b
}
