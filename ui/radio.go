package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// RadioOption is one choice of a RadioGroup.
type RadioOption[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
}

// RadioGroupProps is a radio group's look. The zero value is an unnamed,
// vertical group. Label names the group for assistive technology only; it is
// not drawn, so a visible title stays with the caller.
type RadioGroupProps struct {
	Label      string
	Horizontal bool
}

// RadioGroup is a set of mutually exclusive choices. The group is one stop of
// Tab: the arrows, Home and End move the choice, past the disabled options,
// and Space picks the one with the focus. MyGo owns that behaviour and the
// accessible group; the caller owns the selected value, and a selection that
// is not among options leaves the group with none. An empty options list draws
// an empty group.
func RadioGroup[T comparable](c *ui.Context, selected *T, options []RadioOption[T], p RadioGroupProps) ui.Element {
	if len(options) > 0 && selected == nil {
		panic("vlenyui: RadioGroup needs a non-nil selected pointer")
	}
	g := ui.RadioGroup(c, func() {
		for _, opt := range options {
			row := radioRow(c, selected, opt)
			row.Disabled(opt.Disabled)
		}
	})
	return applyGroupLook(g, p.Label, p.Horizontal)
}

// radioRow builds one choice of a group. The option's value keys the row, not
// its place: when the list shrinks, the rows that remain keep the focus, hover
// and animation state they had. Options of a group must therefore have
// distinct values, as a choice list does.
func radioRow[T comparable](c *ui.Context, selected *T, opt RadioOption[T]) ui.Element {
	tk := theme.Of(c)
	on := *selected == opt.Value
	row := ui.RadioBase(c.Key(opt.Value), selected, opt.Value).
		Gap(ChoiceGap).AlignItems(ui.Center).FocusRing(false)
	row.Children(func() {
		dot := ui.Box(c).Size(ChoiceBoxSize, ChoiceBoxSize).
			Radius(ChoiceBoxSize / 2).Shrink(0)
		// The face and the inner dot share one amount, so the ring fills while
		// the dot grows in the middle instead of appearing after the fill. The
		// pointer steps the face on its own, over WinUI's faster beat.
		pos := dot.AnimateTo("state", onAmount(on), choiceToggleAnimation)
		state := dot.AnimateTo("pointer", choicePointerOf(row), choicePointerMotion)
		bg, border := choiceFaceState(tk, pos, state)
		dot.Background(bg).Border(1, border)
		dot.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if pos > choiceGlyphFloor {
				d := radioDotRectState(ChoiceBoxSize, pos, state)
				p.Fill(ui.Rect{
					X: r.X + d.X, Y: r.Y + d.Y,
					W: d.W, H: d.H,
				}, tk.PrimaryForeground.Alpha(pos), d.W/2)
			}
			if live(row) && row.FocusVisible() {
				radius := r.H / 2
				p.FocusRing(r, [4]float32{radius, radius, radius, radius})
			}
		})
		if opt.Label != "" {
			ui.Text(c, opt.Label)
		}
	})
	return row
}

// radioFace returns the fill, border and inner dot colors of a radio. The
// radio shares the choice face with a check box, so the two cannot drift.
func radioFace(tk *theme.Tokens, selected, hovered bool) (bg, border, dot ui.Color) {
	return choiceFace(tk, selected, hovered)
}

// radioFaceAt returns the radio's fill and border part way to the selected
// face: pos 0 is the unselected face and 1 the selected face.
func radioFaceAt(tk *theme.Tokens, pos float32, hovered bool) (bg, border ui.Color) {
	return choiceFaceAt(tk, pos, hovered)
}

// radioDotRectAt is the dot part way in at rest: it starts at a little under
// half its final size and grows to it, so a fresh selection reads as a dot
// opening rather than one popping in.
func radioDotRectAt(size, pos float32) ui.Rect {
	return radioDotRectState(size, pos, 0)
}

// radioDotRectState is the dot part way in at pointer state state, which runs
// from 0 at rest through 1 under the pointer to 2 pressed. The pointer steps
// the dot as WinUI's radio does, a size larger under it and a size smaller on
// a press, and the selection amount grows the dot in as radioDotRectAt does.
func radioDotRectState(size, pos, state float32) ui.Rect {
	hot := max(float32(0), min(state, 1))
	press := max(float32(0), min(state-1, 1))
	base := float32(RadioDotSize) +
		(RadioDotHoverSize-RadioDotSize)*hot -
		(RadioDotHoverSize-RadioDotPressSize)*press
	scale := 0.4 + 0.6*max(0, min(pos, 1))
	w := base * scale
	d := radioDotRect(size)
	return ui.Rect{
		X: d.X + (d.W-w)/2,
		Y: d.Y + (d.H-w)/2,
		W: w,
		H: w,
	}
}

// radioDotRect is the chosen radio's dot inside a box of size, centered.
func radioDotRect(size float32) ui.Rect {
	return ui.Rect{
		X: (size - RadioDotSize) / 2,
		Y: (size - RadioDotSize) / 2,
		W: RadioDotSize,
		H: RadioDotSize,
	}
}

// radioGap is the space between choices: a vertical stack sits closer than a
// row, which needs room for its labels.
func radioGap(horizontal bool) float32 {
	if horizontal {
		return ChoiceGapWide
	}
	return ChoiceGap
}
