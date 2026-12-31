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
	Header func()
	Footer func()
}

// colorPickerState is what a picker keeps between frames: the canonical color,
// the color it last wrote or read, the text field's draft, the chosen notation
// and the recent colors. The canonical form is HSVA so the hue survives the
// grays and blacks the color bytes cannot express.
//
// The drafts are signals of their own, so the text fields that edit them follow
// them: the state is a signal too, and the view runs once, so nothing here is
// written from the view body.
type colorPickerState struct {
	hsv        hsva
	last       style.Color
	text       *ui.Signal[string]
	invalid    *ui.Signal[bool]
	editing    bool
	recent     []style.Color
	dirty      bool
	dragging   bool
	format     *ui.Signal[int]
	chanFormat *ui.Signal[ColorFormat]
	// chanDraft holds the channel boxes' drafts, chanBad marks the ones whose
	// text is not a number, and chanFocus reports the one being typed in, so a
	// change elsewhere does not rewrite it.
	chanDraft [4]*ui.Signal[string]
	chanBad   [4]*ui.Signal[bool]
	chanFocus [4]*ui.Signal[bool]
	textFocus *ui.Signal[bool]
}

// colorFormatsHex is the notation list of a picker that offers no switch.
var colorFormatsHex = []ColorFormatOption{{Format: ColorFormatHex}}

// resolvedColor returns c as the theme shows it, so the picker's math reads a
// palette color's channels instead of the token's empty bytes. A binding
// reading it follows the window's theme.
func resolvedColor(c style.Color) style.Color {
	return ui.Current().Theme().Resolve(c)
}

// resolvedColorNow is resolvedColor for a constructor that fixes the result as
// it makes the element: it reads the theme as it is, without following it.
func resolvedColorNow(c style.Color) style.Color {
	return ui.Untrack(func() style.Color { return resolvedColor(c) })
}

// ColorPicker draws an inline picker of the color signal: a saturation and
// brightness square, a hue bar, an optional opacity bar, a row of notation
// choices, the chosen notation's own channel boxes, a text field that reads
// any notation, and optional preset and recent swatches. The pointer sets the
// square and the bars on press and follows the drag; the arrows step by one
// percent, Shift with the arrows by ten, Home and End jump the horizontal
// axis to its ends, and Page Up and Page Down move brightness by ten.
// Assistive technology sees sliders for the square and the bars.
//
// A notation is chosen with one click, never by stepping through the others;
// the chosen one then shows its channels as editable numbers, so rgb is the
// red, green and blue rather than one string to take apart. The text field
// stays free: it reads and writes any notation, so a value copied elsewhere
// applies as it is.
//
// The color is kept as HSVA, so dropping saturation or brightness to zero and
// raising it again returns to the same hue. A write made elsewhere wakes the
// parts here. OnChange reports each change and OnCommit the end of a gesture
// or an edit. A nil color signal is a programming error and panics.
func ColorPicker(color *ui.Signal[style.Color], p ColorPickerProps) ui.Element {
	if color == nil {
		panic("vlenyui: ColorPicker needs a non-nil color signal")
	}
	w := pickerWidth(p)
	panel := ui.Column().Style(
		style.Gap(colorPickerGap),
		style.Width(w),
		style.Padding(colorPickerPadding),
		style.Radius(theme.RadiusLG),
		style.Background(theme.SurfaceRaised),
		style.BorderWidth(colorPickerBorder),
		style.BorderColor(theme.BorderHairline),
		style.TextColor(style.Palette.Text),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: MotionFast, Ease: EaseStandard},
			Colors:    true,
		}),
	).Disabled(p.Disabled)
	if p.Label != "" {
		panel.Label(p.Label)
	}
	st := ui.NewSignalFunc(newColorPickerState(color.Peek(), p), nil)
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

// colorPickerSnapshot is what the drafts follow: the chosen notation and the
// canonical color. Both are comparable, so the watch runs only on a change.
type colorPickerSnapshot struct {
	format int
	hsv    hsva
}

// colorPickerFill builds the picker's parts in panel. inner is the width the
// parts draw in, already less the panel's padding.
func colorPickerFill(panel ui.Element, color *ui.Signal[style.Color], p ColorPickerProps, st *ui.Signal[colorPickerState], inner float32) {
	// Adopt a color the picker did not write, keeping the hue a gray or black
	// cannot express. The picker's own writes land before the watch runs, so an
	// equal color stops the loop; a write made elsewhere syncs the state here.
	ui.Watch(func() style.Color { return color.Get() }, func(_, _ style.Color) {
		c := resolvedColor(color.Peek())
		if c == st.Peek().last {
			return
		}
		st.Update(func(v colorPickerState) colorPickerState {
			v.sync(c, p)
			return v
		})
	})
	// Keep the channel drafts and the free text on the current color and
	// notation, unless a field is being typed in.
	ui.Watch(
		func() colorPickerSnapshot {
			v := st.Get()
			return colorPickerSnapshot{format: v.format.Get(), hsv: v.hsv}
		},
		func(cur, _ colorPickerSnapshot) {
			v := st.Peek()
			f := pickerFormatAt(p, cur.format)
			c := resolvedColor(color.Peek())
			if v.chanFormat.Peek() != f {
				v.chanFormat.Set(f)
				for i := range v.chanDraft {
					v.chanBad[i].Set(false)
					v.chanFocus[i].Set(false)
				}
			}
			for i := range v.chanDraft {
				if v.chanFocus[i].Peek() {
					continue
				}
				v.chanDraft[i].Set(strconv.Itoa(channelReading(f, i, c, v.hsv.h).value))
				v.chanBad[i].Set(false)
			}
			if !v.textFocus.Peek() && !v.editing {
				v.text.Set(formatColor(c, f))
				v.invalid.Set(false)
			}
		},
	)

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
		colorPickerArea(color, p, st, inner, squareHeight)
		colorPickerChannel(color, p, st, colorChannelHue, inner)
		if !p.HideAlpha {
			colorPickerChannel(color, p, st, colorChannelAlpha, inner)
		}
		colorPickerFormatRow(p, st)
		ui.DynamicOn(
			func() ColorFormat { return pickerFormatAt(p, st.Peek().format.Get()) },
			func(f ColorFormat) { colorPickerChannels(color, p, st, f) },
		)
		colorPickerFreeText(color, p, st)
		if !p.HideSwatches {
			colorPickerSwatches(color, p, st, p.Swatches, p.Labels.Swatches)
			ui.Show(
				func() bool { return p.ShowRecent && len(st.Get().recent) > 0 },
				func() { colorPickerRecent(color, p, st) },
			)
		}
		if p.ShowContrast {
			colorPickerContrast(color, p, st)
		}
		if p.Footer != nil {
			p.Footer()
		}
	})
	// The popover takes Escape and the outside press, so the panel itself may
	// never build as the focus leaves: commit what the user left unfinished.
	panel.OnFocusLeave(func() {
		st.Update(func(v colorPickerState) colorPickerState {
			v.commit(color, p)
			return v
		})
	})
}

// newColorPickerState starts a picker from c.
func newColorPickerState(c style.Color, p ColorPickerProps) colorPickerState {
	c = resolvedColorNow(c)
	f := pickerFormats(p)[0].Format
	st := colorPickerState{
		hsv:        colorToHSVA(c),
		last:       c,
		text:       ui.NewSignal(formatColor(c, f)),
		invalid:    ui.NewSignal(false),
		format:     ui.NewSignal(0),
		chanFormat: ui.NewSignal(f),
		textFocus:  ui.NewSignal(false),
	}
	for i := range st.chanDraft {
		st.chanDraft[i] = ui.NewSignal(strconv.Itoa(channelReading(f, i, c, st.hsv.h).value))
		st.chanBad[i] = ui.NewSignal(false)
		st.chanFocus[i] = ui.NewSignal(false)
	}
	return st
}

// formatFor returns the notation the text field reads and writes.
func (st *colorPickerState) formatFor(p ColorPickerProps) ColorFormat {
	return pickerFormatAt(p, st.format.Peek())
}

// pickerFormats returns the offered notations; an empty list offers hex alone.
func pickerFormats(p ColorPickerProps) []ColorFormatOption {
	if len(p.Formats) == 0 {
		return colorFormatsHex
	}
	return p.Formats
}

// pickerFormatAt returns the notation at i, or the first one for an index the
// offered list does not hold.
func pickerFormatAt(p ColorPickerProps, i int) ColorFormat {
	formats := pickerFormats(p)
	if i < 0 || i >= len(formats) {
		i = 0
	}
	return formats[i].Format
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
		st.text.Set(formatColor(c, st.formatFor(p)))
		st.invalid.Set(false)
	}
}

// set writes next through Adjust and records it. updateText refreshes the text
// field's draft, which a typed value leaves alone.
func (st *colorPickerState) set(color *ui.Signal[style.Color], p ColorPickerProps, next hsva, updateText bool) {
	next = clampHSVA(next)
	col := next.color()
	if p.Adjust != nil {
		if adjusted := p.Adjust(col); adjusted != col {
			next = clampHSVA(hsvFromColor(next, resolvedColor(adjusted)))
			col = next.color()
		}
	}
	st.hsv = next
	st.last = col
	if updateText {
		st.text.Set(formatColor(col, st.formatFor(p)))
		st.invalid.Set(false)
	}
	if color.Peek() == col {
		return
	}
	color.Set(col)
	st.dirty = true
	if p.OnChange != nil {
		p.OnChange(col)
	}
}

// commit reports the current color once the user's gesture or edit ends. It
// adds the color to the recents when they show.
func (st *colorPickerState) commit(color *ui.Signal[style.Color], p ColorPickerProps) {
	st.editing = false
	if !st.dirty {
		return
	}
	st.dirty = false
	c := resolvedColor(color.Peek())
	st.text.Set(formatColor(c, st.formatFor(p)))
	st.invalid.Set(false)
	if p.ShowRecent && !p.HideSwatches {
		st.pushRecent(c)
	}
	if p.OnCommit != nil {
		p.OnCommit(c)
	}
}

// pushRecent puts c first in the recent list, without duplicates and up to
// colorPickerRecentMax entries. It builds a new slice: the recents are a list
// signal's value, so a change in place would leave the rows reading it
// unchanged.
func (st *colorPickerState) pushRecent(c style.Color) {
	next := make([]style.Color, 0, min(len(st.recent)+1, colorPickerRecentMax))
	next = append(next, c)
	for _, old := range st.recent {
		if old == c {
			continue
		}
		next = append(next, old)
		if len(next) == colorPickerRecentMax {
			break
		}
	}
	st.recent = next
}

// colorPickerArea is the saturation and brightness square. Saturation runs
// left to right and brightness from the bottom up; the color axes stay
// physical in a right-to-left window.
func colorPickerArea(color *ui.Signal[style.Color], p ColorPickerProps, st *ui.Signal[colorPickerState], width, height float32) {
	if width <= 0 || height <= 0 {
		return
	}
	area := ui.ButtonBase().Style(style.Height(height)).FocusRing(false).
		Role(ui.RoleSlider).Label(p.Labels.Area).
		Range(0, 100, func() float64 { return st.Get().hsv.s * 100 }).Step(1).
		Value(func() string {
			x := st.Get().hsv
			return fmt.Sprintf("%d%%, %d%%", roundInt(x.s*100), roundInt(x.v*100))
		})

	if !p.Disabled {
		// A finger drags the square both ways, as MyGo's own color picker's
		// square does, rather than scrolling what is around it.
		area.DragAxis().OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				st.Update(func(v colorPickerState) colorPickerState {
					v.dragging = true
					v.setArea(color, p, ev.X, ev.Y, width, height)
					return v
				})
			case ui.PointerMove:
				if !st.Peek().dragging || ev.Button != 0 {
					return
				}
				st.Update(func(v colorPickerState) colorPickerState {
					v.setArea(color, p, ev.X, ev.Y, width, height)
					return v
				})
			case ui.PointerRelease, ui.PointerCancel:
				if !st.Peek().dragging {
					return
				}
				st.Update(func(v colorPickerState) colorPickerState {
					v.dragging = false
					if ev.Kind == ui.PointerRelease {
						v.commit(color, p)
					}
					return v
				})
			}
		})
		move := func(ds, dv float64) {
			st.Update(func(v colorPickerState) colorPickerState {
				x := v.hsv
				v.set(color, p, hsva{x.h, clamp01(x.s + ds), clamp01(x.v + dv), x.a}, true)
				v.commit(color, p)
				return v
			})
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
			st.Update(func(v colorPickerState) colorPickerState {
				x := v.hsv
				v.set(color, p, hsva{x.h, 0, x.v, x.a}, true)
				v.commit(color, p)
				return v
			})
		})
		area.OnShortcut(0, ui.KeyEnd, func() {
			st.Update(func(v colorPickerState) colorPickerState {
				x := v.hsv
				v.set(color, p, hsva{x.h, 1, x.v, x.a}, true)
				v.commit(color, p)
				return v
			})
		})
	}
	area.Draw(func(pl *ui.Painter, r ui.Rect) {
		drawColorArea(pl, r, theme.OfPainter(pl), st.Peek().hsv, area.FocusVisible())
	})
	ui.Effect(func() {
		st.Get()
		area.Repaint()
	})
}

// setArea sets saturation and brightness from a pointer at x, y inside a
// width by height square.
func (st *colorPickerState) setArea(color *ui.Signal[style.Color], p ColorPickerProps, x, y, width, height float32) {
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
func colorPickerChannel(color *ui.Signal[style.Color], p ColorPickerProps, st *ui.Signal[colorPickerState], kind colorChannelKind, width float32) {
	// The window's direction may change after the picker is built, so the bar
	// reads it where it draws and takes the pointer, not once here.
	rtl := func() bool { return ui.Current().Direction() == ui.RightToLeft }
	label, hi, step := p.Labels.Hue, 360.0, 1.0
	if kind == colorChannelAlpha {
		label, hi = p.Labels.Alpha, 100
	}
	bar := ui.ButtonBase().Style(style.Height(colorPickerBarHeight)).FocusRing(false).
		Role(ui.RoleSlider).Label(label).
		Range(0, hi, func() float64 {
			x := st.Get().hsv
			if kind == colorChannelAlpha {
				return x.a * 100
			}
			return x.h
		}).Step(step).Value(func() string {
		x := st.Get().hsv
		if kind == colorChannelAlpha {
			return fmt.Sprintf("%d%%", roundInt(x.a*100))
		}
		return fmt.Sprintf("%d°", roundInt(x.h))
	})

	apply := func(f float64) {
		st.Update(func(v colorPickerState) colorPickerState {
			x := v.hsv
			if kind == colorChannelAlpha {
				v.set(color, p, hsva{x.h, x.s, x.v, clamp01(f)}, true)
			} else {
				v.set(color, p, hsva{f * 360, x.s, x.v, x.a}, true)
			}
			return v
		})
	}
	if !p.Disabled {
		// A finger dragging the bar sideways sets the channel; one dragging it
		// across scrolls what is around it.
		bar.DragAxis(style.Horizontal).OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				st.Update(func(v colorPickerState) colorPickerState {
					v.dragging = true
					return v
				})
				apply(channelFraction(ev.X, width, rtl()))
			case ui.PointerMove:
				if !st.Peek().dragging || ev.Button != 0 {
					return
				}
				apply(channelFraction(ev.X, width, rtl()))
			case ui.PointerRelease, ui.PointerCancel:
				if !st.Peek().dragging {
					return
				}
				st.Update(func(v colorPickerState) colorPickerState {
					v.dragging = false
					if ev.Kind == ui.PointerRelease {
						v.commit(color, p)
					}
					return v
				})
			}
		})
		delta := func(d float64) {
			st.Update(func(v colorPickerState) colorPickerState {
				x := v.hsv
				if kind == colorChannelAlpha {
					v.set(color, p, hsva{x.h, x.s, x.v, clamp01(x.a + d)}, true)
				} else {
					v.set(color, p, hsva{x.h + d*360, x.s, x.v, x.a}, true)
				}
				v.commit(color, p)
				return v
			})
		}
		keyStep := func(d float64) func() {
			return func() {
				if rtl() {
					delta(-d)
					return
				}
				delta(d)
			}
		}
		bar.OnShortcut(0, ui.KeyLeft, keyStep(-0.01))
		bar.OnShortcut(0, ui.KeyRight, keyStep(0.01))
		bar.OnShortcut(0, ui.KeyDown, func() { delta(-0.01) })
		bar.OnShortcut(0, ui.KeyUp, func() { delta(0.01) })
		bar.OnShortcut(ui.Shift, ui.KeyLeft, keyStep(-0.1))
		bar.OnShortcut(ui.Shift, ui.KeyRight, keyStep(0.1))
		bar.OnShortcut(ui.Shift, ui.KeyDown, func() { delta(-0.1) })
		bar.OnShortcut(ui.Shift, ui.KeyUp, func() { delta(0.1) })
		bar.OnShortcut(0, ui.KeyHome, func() {
			st.Update(func(v colorPickerState) colorPickerState {
				x := v.hsv
				if kind == colorChannelAlpha {
					v.set(color, p, hsva{x.h, x.s, x.v, 0}, true)
				} else {
					v.set(color, p, hsva{0, x.s, x.v, x.a}, true)
				}
				v.commit(color, p)
				return v
			})
		})
		bar.OnShortcut(0, ui.KeyEnd, func() {
			st.Update(func(v colorPickerState) colorPickerState {
				x := v.hsv
				if kind == colorChannelAlpha {
					v.set(color, p, hsva{x.h, x.s, x.v, 1}, true)
				} else {
					// End stops at the ramp's right edge instead of wrapping to its
					// start: 360 and 0 are one hue, but the thumb must stay put.
					v.set(color, p, hsva{colorHueEnd, x.s, x.v, x.a}, true)
				}
				v.commit(color, p)
				return v
			})
		})
	}
	bar.Draw(func(pl *ui.Painter, r ui.Rect) {
		drawColorChannel(pl, r, theme.OfPainter(pl), kind, st.Peek().hsv, rtl(), bar.FocusVisible())
	})
	ui.Effect(func() {
		st.Get()
		bar.Repaint()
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
func colorPickerFormatRow(p ColorPickerProps, st *ui.Signal[colorPickerState]) {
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
		track := ui.Segmented(st.Peek().format, labels...)
		track.Style(
			style.Height(InlineHeight),
			style.Padding(segmentedPadding),
			style.Gap(segmentedGap),
			style.Radius(theme.RadiusSM),
			style.Background(theme.FillSubtle),
			style.Align(style.Center),
			style.AlignSelf(style.Start),
		)
		if p.Labels.Format != "" {
			track.Label(p.Labels.Format)
		}
		// The kit's segments fill the track, its padding and corner left.
		for i := range formats {
			track.Choice(i).Style(
				style.Height(InlineHeight-2*segmentedPadding),
				style.PaddingX(segmentedSegmentPadX),
				style.Radius(func() float32 {
					return max(theme.RadiusSM-segmentedPadding, 0)
				}),
			)
		}
	})
}

// colorPickerFreeText is the field that reads and writes the color in any
// notation a person writes or pastes, whatever the chosen one: it parses hex,
// rgb() and hsl() alike, so a value copied elsewhere applies without switching.
func colorPickerFreeText(color *ui.Signal[style.Color], p ColorPickerProps, st *ui.Signal[colorPickerState]) {
	v := st.Peek()
	in := ui.TextInput(v.text)
	in.Style(
		style.Height(InlineHeight),
		style.Padding(controlPadY, controlPadX),
		style.Radius(theme.RadiusSM),
		style.Background(theme.SurfaceInput),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.FontSize(theme.FontSize),
		style.TextColor(style.Palette.Text),
		style.PlaceholderColor(theme.TextPlaceholder),
		style.FocusWithin(style.BorderColor(style.Palette.Accent)),
		style.Invalid(style.BorderColor(style.Palette.Danger)),
		style.Grow(1),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: MotionFast, Ease: EaseStandard},
			Colors:    true,
		}),
	)
	in.Label(p.Labels.Value)
	in.OnFocus(v.textFocus.Set)
	in.OnChange(func() {
		text := v.text.Peek()
		st.Update(func(v colorPickerState) colorPickerState {
			v.editing = true
			if col, ok := parseColor(text); ok {
				v.invalid.Set(false)
				v.set(color, p, hsvFromColor(v.hsv, col), false)
			} else {
				v.invalid.Set(true)
			}
			return v
		})
	})
	// Leaving the field, by Enter or by the focus going elsewhere, commits
	// what it holds. A draft that never made a valid color snaps back to the
	// color's own notation instead of lingering marked.
	leave := func() {
		st.Update(func(v colorPickerState) colorPickerState {
			v.commit(color, p)
			v.editing = false
			v.invalid.Set(false)
			v.text.Set(formatColor(resolvedColor(color.Peek()), v.formatFor(p)))
			return v
		})
	}
	in.OnSubmit(leave)
	in.OnFocusLeave(leave)
	in.Invalid(func() bool { return v.invalid.Get() })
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
func channelReading(f ColorFormat, i int, c style.Color, hue float64) channelRange {
	switch f {
	case ColorFormatRGB:
		values := [3]int{int(c.R), int(c.G), int(c.B)}
		if i < len(values) {
			return channelRange{value: values[i], lo: 0, hi: 255}
		}
	case ColorFormatHSL:
		h, s, l := colorToHSLA(c)
		if s == 0 {
			h = hue
		}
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
func (st *colorPickerState) setChannel(color *ui.Signal[style.Color], p ColorPickerProps, f ColorFormat, i, v int) {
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
			_, s, l := colorToHSLA(x.color())
			values := [3]float64{x.h, s * 100, l * 100}
			values[i] = clampRange(float64(v), 0, float64(channelReading(f, i, x.color(), x.h).hi))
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
func colorPickerChannels(color *ui.Signal[style.Color], p ColorPickerProps, st *ui.Signal[colorPickerState], f ColorFormat) {
	letters := channelLetters(f)
	if len(letters) == 0 {
		return
	}
	if !p.HideAlpha {
		letters = append(slices.Clip(letters), "A")
	}
	row := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(colorPickerChannelGap), style.Align(style.Center))
	row.Children(func() {
		for i, letter := range letters {
			colorPickerChannelBox(color, p, st, f, i, letter)
		}
	})
}

// colorPickerChannelBox is one channel: the notation's letter and the number
// it reads, in the kit's input box. A number outside the channel's bounds is
// marked, and left unwritten until it is corrected or the box loses the focus.
func colorPickerChannelBox(color *ui.Signal[style.Color], p ColorPickerProps, st *ui.Signal[colorPickerState], f ColorFormat, i int, letter string) {
	v := st.Peek()
	reading := channelReading(f, i, resolvedColorNow(color.Peek()), v.hsv.h)
	draft := v.chanDraft[i]
	bad := v.chanBad[i]
	focus := v.chanFocus[i]

	box := ui.Row().
		Style(
			style.Height(InlineHeight),
			style.Basis(colorPickerBoxWidth),
			style.Grow(1),
			style.NoShrink(true),
			style.MinWidth(0),
			style.Gap(colorPickerChannelGap),
			style.Align(style.Center),
			style.Padding(controlPadY, colorPickerChannelPadX),
			style.Radius(theme.RadiusSM),
			style.Background(theme.SurfaceInput),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.FocusWithin(style.BorderColor(style.Palette.Accent)),
			style.Invalid(style.BorderColor(style.Palette.Danger)),
			style.FontSize(theme.FontSize),
			style.TextColor(style.Palette.Text),
			ui.Animate(&ui.Transition{
				Animation: ui.Animation{Duration: MotionFast, Ease: EaseStandard},
				Colors:    true,
			}),
		)
	name := p.Labels.channelName(f, i)
	if name == "" {
		name = letter
	}
	box.Role(ui.RoleNone).Label(name)
	box.Invalid(bad)
	var in *ui.TextInputElement
	box.Children(func() {
		// The letter is the notation's, as ° and % are: decorative, so the
		// box's name reads once rather than twice.
		ui.Text(letter).
			Style(
				style.FontSize(theme.FontSizeSM),
				style.TextColor(style.Palette.TextMuted),
				style.SingleLine(true),
				style.NoShrink(true),
			).
			AccessHidden(true)
		in = ui.TextInputBase(draft)
		in.Style(
			style.Grow(1),
			style.MinWidth(0),
			style.PlaceholderColor(theme.TextPlaceholder),
		)
		in.FocusRing(false)
		in.OnFocus(focus.Set)
		in.Invalid(bad)
		in.OnChange(func() {
			text := draft.Peek()
			st.Update(func(v colorPickerState) colorPickerState {
				if n, err := strconv.Atoi(strings.TrimSpace(text)); err == nil && n >= reading.lo && n <= reading.hi {
					bad.Set(false)
					v.setChannel(color, p, f, i, n)
					draft.Set(strconv.Itoa(channelReading(f, i, resolvedColor(color.Peek()), v.hsv.h).value))
				} else {
					bad.Set(true)
				}
				return v
			})
		})
		reset := func() {
			st.Update(func(v colorPickerState) colorPickerState {
				// The number as the color now holds it: what was out of range or
				// unreadable snaps back instead of lingering marked.
				draft.Set(strconv.Itoa(channelReading(f, i, resolvedColor(color.Peek()), v.hsv.h).value))
				bad.Set(false)
				v.commit(color, p)
				return v
			})
		}
		in.OnSubmit(reset)
		in.OnFocusLeave(reset)
	})
	// The box captions its number, as a Field's caption does: a click on the
	// letter or the box's padding focuses the input, so the box reads as one
	// field rather than a bare input inside a frame.
	in.LabelledBy(box)
}

// colorPickerSwatches draws the preset swatches in rows of colorSwatchCols.
func colorPickerSwatches(color *ui.Signal[style.Color], p ColorPickerProps, st *ui.Signal[colorPickerState], swatches []ColorSwatch, groupLabel string) {
	if len(swatches) == 0 {
		return
	}
	group := ui.Column().Style(style.Gap(colorPickerSwatchGap))
	if groupLabel != "" {
		group.Label(groupLabel)
	}
	group.Children(func() {
		colorPickerSwatchRows(color, p, st, len(swatches), func(i int) ColorSwatch {
			return swatches[i]
		})
	})
}

// colorPickerRecent draws the recently committed colors, named by their hex.
// The rows follow the state, so a commit shows its color at once.
func colorPickerRecent(color *ui.Signal[style.Color], p ColorPickerProps, st *ui.Signal[colorPickerState]) {
	group := ui.Column().Style(style.Gap(colorPickerSwatchGap))
	if p.Labels.Recent != "" {
		group.Label(p.Labels.Recent)
	}
	group.Children(func() {
		ui.Row().
			Style(style.Width(style.Fill), style.Wrap(true), style.Gap(colorPickerSwatchGap), style.Align(style.Center)).
			Children(func() {
				ui.For(
					func() []style.Color { return st.Get().recent },
					func(c style.Color) style.Color { return c },
					func(c style.Color) {
						colorPickerSwatch(color, p, st, ColorSwatch{Color: c, Label: colorHexOf(c)})
					},
				)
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
func colorPickerSwatchRows(color *ui.Signal[style.Color], p ColorPickerProps, st *ui.Signal[colorPickerState], n int, swatch func(i int) ColorSwatch) {
	cols := colorSwatchCols(p)
	for start := 0; start < n; start += cols {
		end := min(start+cols, n)
		row := ui.Row().Style(style.Gap(colorPickerSwatchGap), style.Align(style.Center))
		row.Children(func() {
			for i := start; i < end; i++ {
				colorPickerSwatch(color, p, st, swatch(i))
			}
		})
	}
}

// colorPickerSwatch is one preset swatch. The chosen color takes an inner
// accent ring, so it reads even beside a near-identical swatch.
func colorPickerSwatch(color *ui.Signal[style.Color], p ColorPickerProps, st *ui.Signal[colorPickerState], sw ColorSwatch) {
	b := ui.ButtonBase().
		Style(
			style.Width(colorPickerSwatchSize),
			style.Height(colorPickerSwatchSize),
			style.NoShrink(true),
			style.Radius(theme.RadiusXS),
		).
		FocusRing(false).
		AccessSelected(func() bool {
			st.Get()
			return resolvedColor(sw.Color) == resolvedColor(color.Get())
		})
	if sw.Label != "" {
		b.Label(sw.Label)
	}
	b.Draw(func(pl *ui.Painter, r ui.Rect) {
		tk := theme.OfPainter(pl)
		swatch := pl.Theme().Resolve(sw.Color)
		drawColorSwatch(pl, r, tk, swatch)
		if swatch == pl.Theme().Resolve(color.Peek()) {
			inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
			pl.Border(inner, tk.Primary, 2, tk.RadiusXS)
		}
		if b.FocusVisible() {
			focusVisual(pl, r, tk.RadiusXS)
		}
	})
	ui.Effect(func() {
		st.Get()
		b.Repaint()
	})
	if !p.Disabled {
		b.OnClick(func() {
			st.Update(func(v colorPickerState) colorPickerState {
				v.set(color, p, hsvFromColor(v.hsv, resolvedColorNow(sw.Color)), true)
				v.commit(color, p)
				return v
			})
		})
	}
}

// colorPickerContrast draws the contrast of black and white text on the color.
// The pair is decorative and hidden from assistive technology.
func colorPickerContrast(color *ui.Signal[style.Color], p ColorPickerProps, st *ui.Signal[colorPickerState]) {
	ratio := func() float64 {
		st.Get()
		// The surface is a LightDark pair, which carries no channels until a
		// theme resolves it; compositing a translucent color over the pair
		// would read as black. Resolve it first, so the readout follows the
		// window's appearance as well as the color.
		surface := ui.Current().Theme().Resolve(theme.SurfaceRaised)
		bg := resolvedColor(color.Get()).Over(surface)
		return math.Max(contrastRatio(bg, style.RGB(0, 0, 0)), contrastRatio(bg, style.RGB(255, 255, 255)))
	}
	row := ui.Row().Style(style.Gap(colorPickerGap), style.Align(style.Center)).AccessHidden(true)
	row.Children(func() {
		contrastSample(color, style.RGB(0, 0, 0), st)
		contrastSample(color, style.RGB(255, 255, 255), st)
		ui.Text(func() string { return fmt.Sprintf("%.2f:1", ratio()) }).
			Style(
				style.FontSize(theme.FontSizeSM),
				style.TextColor(style.Palette.TextMuted),
				style.SingleLine(true),
			)
	})
}

// contrastSample draws one sample letter on the color. The letter is a glyph,
// not copy: black and white are the two extremes the hint compares.
func contrastSample(color *ui.Signal[style.Color], ink style.Color, st *ui.Signal[colorPickerState]) {
	chip := ui.Row().
		Style(
			style.Width(colorPickerChipWidth),
			style.Height(colorPickerChipHeight),
			style.Radius(theme.RadiusXS),
			style.NoShrink(true),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Background(func() style.Color {
				st.Get()
				return resolvedColor(color.Get())
			}),
		).
		AccessHidden(true)
	chip.Children(func() {
		ui.Text("A").
			Style(
				style.FontSize(theme.FontSizeSM),
				style.TextColor(ink),
				style.SingleLine(true),
			)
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
		focusVisual(pl, r, radius)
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
		focusVisual(pl, r, float32(r.H)/2)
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
// checkerboard under the color, with the control's hairline edge. col is read
// at paint, so the swatch follows the color the picker writes.
func colorSwatchBox(col func() style.Color, size, radius float32) ui.Element {
	b := ui.Box().
		Style(style.Width(size), style.Height(size), style.NoShrink(true), style.Radius(radius)).
		AccessHidden(true)
	b.Draw(func(pl *ui.Painter, r ui.Rect) {
		drawColorSwatch(pl, r, theme.OfPainter(pl), col())
	})
	return b
}
