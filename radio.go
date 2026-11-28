package uikit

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
		panic("uikit: RadioGroup needs a non-nil selected pointer")
	}
	g := ui.RadioGroup(c, func() {
		for i, opt := range options {
			row := radioRow(c, selected, opt, i)
			row.Disabled(opt.Disabled)
		}
	}).Gap(radioGap(p.Horizontal))
	if p.Horizontal {
		g.Row()
	}
	if p.Label != "" {
		g.Label(p.Label)
	}
	return g
}

// radioRow builds one choice of a group. key keys the row by its place, since
// the group grows and shrinks with the options.
func radioRow[T comparable](c *ui.Context, selected *T, opt RadioOption[T], key int) ui.Element {
	tk := theme.Of(c)
	on := *selected == opt.Value
	row := ui.RadioBase(c.Key(key), selected, opt.Value).
		Gap(ChoiceGap).AlignItems(ui.Center).FocusRing(false)
	row.Children(func() {
		dot := ui.Box(c).Size(ChoiceBoxSize, ChoiceBoxSize).
			Radius(ChoiceBoxSize / 2).Shrink(0)
		// The face and the inner dot share one amount, so the ring fills while
		// the dot grows in the middle instead of appearing after the fill.
		pos := dot.AnimateTo("state", onAmount(on),
			ui.Animation{Duration: MotionFast, Ease: EaseEnter})
		bg, border := radioFaceAt(tk, pos, row.Hovered())
		dot.Background(bg).Border(1, border)
		dot.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if pos > choiceGlyphFloor {
				d := radioDotRectAt(ChoiceBoxSize, pos)
				p.Fill(ui.Rect{
					X: r.X + d.X, Y: r.Y + d.Y,
					W: d.W, H: d.H,
				}, tk.PrimaryForeground.Alpha(pos), d.W/2)
			}
			if row.FocusVisible() {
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
// hover border marks the whole row; it is ignored while selected, so the
// filled radio keeps its face as the pointer moves.
func radioFace(tk *theme.Tokens, selected, hovered bool) (bg, border, dot ui.Color) {
	if selected {
		return tk.Primary, tk.Primary, tk.PrimaryForeground
	}
	border = tk.BorderHover(ChoiceBorderHoverLift)
	if hovered {
		border = tk.Primary
	}
	return tk.BgLayout, border, ui.Transparent
}

// radioFaceAt returns the radio's fill and border part way to the selected
// face: pos 0 is the unselected face and 1 the selected face. The hover border
// fades out as the fill comes in.
func radioFaceAt(tk *theme.Tokens, pos float32, hovered bool) (bg, border ui.Color) {
	offBg, offBorder, _ := radioFace(tk, false, hovered)
	onBg, onBorder, _ := radioFace(tk, true, hovered)
	return theme.Mix(offBg, onBg, pos), theme.Mix(offBorder, onBorder, pos)
}

// radioDotRectAt is the dot part way in: it starts at a little under half its
// final size and grows to it, so a fresh selection reads as a dot opening
// rather than one popping in.
func radioDotRectAt(size, pos float32) ui.Rect {
	d := radioDotRect(size)
	scale := 0.4 + 0.6*max(0, min(pos, 1))
	w, h := d.W*scale, d.H*scale
	return ui.Rect{
		X: d.X + (d.W-w)/2,
		Y: d.Y + (d.H-h)/2,
		W: w,
		H: h,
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
