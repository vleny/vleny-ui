package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// radioDotMotion is the pointer tempo of a radio's inner dot: WinUI 3 grows it
// from 12 to 14 DIPs under the pointer and shrinks it to 10 on a press, both
// over the normal step.
var radioDotMotion = ui.Animation{Duration: MotionNormal, Ease: EaseEnter}

// RadioOption is one choice of a RadioGroup.
type RadioOption[T comparable] struct {
	Value T
	Label string
	// Description is a second line under the label, smaller and dimmer; empty
	// draws none. A settings row pairs a choice with what it means, and the
	// row grows to hold both lines. The description is a hint: the choice's
	// accessible name stays the label alone.
	Description string
	Disabled    bool
}

// RadioGroupProps is a radio group's look. The zero value is an unnamed,
// vertical group. Label names the group for assistive technology only; it is
// not drawn, so a visible title stays with the caller.
type RadioGroupProps struct {
	Label      string
	Horizontal bool
	// Row draws each choice as a full-width row: the whole row takes the
	// pointer, the chosen row fills with the accent's tint and the row under
	// the pointer with the neutral one. Row stacks the group vertically and
	// takes precedence over Horizontal. The keyboard, the focus and the
	// accessible group behave the same in either look.
	Row bool
	// RowHeight is the minimum height of a row in DIPs, so a column of rows
	// lines up with the rows beside it. Zero takes InlineHeight. A row holding
	// a description grows past it.
	RowHeight float32
}

// RadioGroup is a set of mutually exclusive choices. The group is one stop of
// Tab: the arrows, Home and End move the choice, past the disabled options,
// and Space picks the one with the focus. MyGo owns that behaviour and the
// accessible group; the caller owns the selected value, and a selection that
// is not among options leaves the group with none. An empty options list draws
// an empty group.
//
// With Row the choices read as setting rows rather than as a column of dots:
// each one fills the group's width, draws its own hover and selection fill,
// and keeps the focus ring around the row. The accessible roles and the keys
// stay the same.
func RadioGroup[T comparable](selected *T, options []RadioOption[T], p RadioGroupProps) ui.Element {
	if len(options) > 0 && selected == nil {
		panic("vlenyui: RadioGroup needs a non-nil selected pointer")
	}
	horizontal := p.Horizontal && !p.Row
	g := ui.RadioGroup(func() {
		for _, opt := range options {
			row := radioRow(selected, opt, p)
			row.Disabled(opt.Disabled)
		}
	})
	g = applyGroupLook(g, p.Label, horizontal)
	if p.Row {
		// Rows that paint a fill sit closer than plain choices: the fill runs
		// to the row's edge, so a wider gap would read as a missing rhythm.
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		g.Gap(hoverRowGap)
	}
	return g
}

// radioRow builds one choice of a group. The option's value keys the row, not
// its place: when the list shrinks, the rows that remain keep the focus, hover
// and animation state they had. Options of a group must therefore have
// distinct values, as a choice list does.
func radioRow[T comparable](selected *T, opt RadioOption[T], p RadioGroupProps) ui.Element {
	tk := theme.Of()
	on := *selected == opt.Value
	rowLook := p.Row
	row := ui.RadioBase(selected, opt.Value).Key(opt.Value).
		Style(s.Gap(choiceGap), s.Align(s.Center)).FocusRing(false)
	if rowLook {
		height := p.RowHeight
		if height <= 0 {
			height = InlineHeight
		}
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
		row.FillWidth().MinHeight(height).Padding(0, SelectItemPadX).
			Radius(tk.RadiusSM).Transition(RowTransition)
		// The row is the target, so the ring wraps the row rather than the
		// dot. A chosen row keeps its tint under the pointer; a disabled one
		// keeps the tint that says what is chosen but takes no hover.
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		row.FocusRing(true).Background(rowTone(tk, on, !opt.Disabled && row.Hovered()))
	}
	if opt.Description != "" && opt.Label != "" {
		// The description is a hint under the choice, not part of its value.
		row.Label(opt.Label)
	}
	row.Children(func() {
		dot := ui.Box().Size(choiceBoxSize, choiceBoxSize).
			Style(s.Radius(choiceBoxSize/2), s.NoShrink(true))
		// The face and the inner dot share one amount, so the ring fills while
		// the dot grows in the middle instead of appearing after the fill. The
		// face steps with the pointer on WinUI's faster beat; the dot takes the
		// normal one, as WinUI's radio sizes its glyph over 250 ms.
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		pos := dot.AnimateTo("state", onAmount(on), choiceToggleAnimation)
		state := dot.AnimateTo("pointer", pointerStateOf(row), choicePointerMotion)
		point := dot.AnimateTo("dot", pointerStateOf(row), radioDotMotion)
		bg, border := choiceFaceState(tk, pos, state)
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		dot.Background(bg).Border(1, border)
		dot.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if pos > choiceGlyphFloor {
				d := radioDotRectState(choiceBoxSize, pos, point)
				p.Fill(ui.Rect{
					X: r.X + d.X, Y: r.Y + d.Y,
					W: d.W, H: d.H,
				}, tk.PrimaryForeground.Alpha(pos), d.W/2)
			}
			if !rowLook && live(row) && row.FocusVisible() {
				radius := r.H / 2
				// TODO(mygo 1.0): p.FocusRing takes one radius in 1.0, not four: p.FocusRing(r, radius) (was [4]float32{radius, radius, radius, radius})
				p.FocusRing(r, [4]float32{radius, radius, radius, radius})
			}
		})
		radioText(tk, opt.Label, opt.Description)
	})
	return row
}

// radioText draws a choice's label and, when it has one, the description under
// it. The pair takes the settings row's type: the label on the control line and
// the description on the caption line, in the helper tone. A label alone keeps
// the plain text the other choices use.
func radioText(tk *theme.Tokens, label, description string) {
	if description == "" {
		if label != "" {
			ui.Text(label)
		}
		return
	}
	ui.Column().Style(s.MinWidth(0)).Children(func() {
		if label != "" {
			// TODO(mygo 1.0): .FontSize(tk.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(tk.FontSize), s.FixedLineHeight(ControlTextLine), s.TextColor(tk.TextPrimary), s.SingleLine(true))
		}
		// TODO(mygo 1.0): .TextColor(tk.TextDescription) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(description).Style(s.FontSize(MetaSize), s.FixedLineHeight(MetaLine), s.TextColor(tk.TextDescription))
	})
}

// radioDotRectState is the dot part way in at pointer state state, which runs
// from 0 at rest through 1 under the pointer to 2 pressed. The pointer steps
// the dot as WinUI's radio does, a size larger under it and a size smaller on
// a press, and the selection amount grows it in: it starts at a little under
// half its final size, so a fresh selection reads as a dot opening rather than
// one popping in.
func radioDotRectState(size, pos, state float32) ui.Rect {
	hot, press := pointerAmounts(state)
	base := float32(radioDotSize) +
		(radioDotHoverSize-radioDotSize)*hot -
		(radioDotHoverSize-radioDotPressSize)*press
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
		X: (size - radioDotSize) / 2,
		Y: (size - radioDotSize) / 2,
		W: radioDotSize,
		H: radioDotSize,
	}
}

// radioGap is the space between choices: a vertical stack sits closer than a
// row, which needs room for its labels.
func radioGap(horizontal bool) float32 {
	if horizontal {
		return choiceGapWide
	}
	return choiceGap
}
