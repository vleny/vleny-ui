package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// choiceGlyphFloor is the smallest state amount worth painting a choice's mark
// at: below it the mark is a nearly transparent hairline, which only costs a
// draw.
const choiceGlyphFloor = 0.02

// choiceToggleAnimation is how a check box or a radio travels from its off
// face to its on face. The face and the mark share one amount, so a toggle
// reads as one state.
var choiceToggleAnimation = ui.Animation{Duration: MotionFast, Ease: EaseEnter}

// choicePointerMotion is the tempo of a choice's face as the pointer steps it,
// WinUI's control-faster step, as the switch's. A radio's inner dot takes the
// slower normal step instead, which radioDotMotion holds.
var choicePointerMotion = ui.Animation{Duration: MotionFaster, Ease: EaseEnter}

// choicePointerSignals reports a control's pointer state as two signals. MyGo
// 1.0 does not let a view read hover and press: OnHover and OnPress write the
// signals as the pointer comes and goes, and an animated value follows them. A
// disabled element still hears OnHover, though the base sets no hover state on
// it, so what draws gates the signals with choicePointerPaint.
func choicePointerSignals(el ui.Element) (hover, press *ui.Signal[bool]) {
	hover = ui.NewSignal(false)
	press = ui.NewSignal(false)
	el.OnHover(func(in bool) { hover.Set(in) })
	el.OnPress(func(down bool) { press.Set(down) })
	return hover, press
}

// choicePointerPaint is the pointer state a control paints at: state, unless
// the painter's element, or an element it is inside, is disabled. The base sets
// no hover or press state on a disabled element, so the painter, which reads
// those states, reports neither; a signal the base's OnHover wrote while
// disabled must not reach the face. Reading the painter also repaints the
// control as it is disabled or enabled.
func choicePointerPaint(p *ui.Painter, state float32) float32 {
	if p.Disabled() {
		return 0
	}
	return state
}

// choicePointerTarget is the pointer state the two signals describe: 0 at
// rest, 1 under the pointer, 2 while pressed. A disabled control paints at
// rest through choicePointerPaint, whatever the signals still hold.
func choicePointerTarget(hover, press *ui.Signal[bool]) float32 {
	if press.Get() {
		return 2
	}
	if hover.Get() {
		return 1
	}
	return 0
}

// choicePointerState follows the pointer's state at the tempo a says.
func choicePointerState(hover, press *ui.Signal[bool], a ui.Animation) *ui.Animated {
	return ui.AnimateTo(func() float32 { return choicePointerTarget(hover, press) }, a)
}

// choicePointerAmounts splits a pointer state into a hover amount and a press
// amount, each from 0 to 1, for a fill or a size that steps through the two.
func choicePointerAmounts(state float32) (hot, press float32) {
	return max(float32(0), min(state, 1)), max(float32(0), min(state-1, 1))
}

// pointerStep walks a three-step state ramp far enough for hot and press, each
// from 0 to 1: the rest color, the one under the pointer, and the pressed one.
func pointerStep(rest, hover, press s.Color, hot, pressed float32) s.Color {
	return theme.Mix(theme.Mix(rest, hover, hot), press, pressed)
}

// applyGroupLook gives a check box group or a radio group the look they share:
// the step between choices, a row when horizontal, and the accessible name.
func applyGroupLook(g ui.Element, label string, horizontal bool) ui.Element {
	g.Style(s.Gap(radioGap(horizontal)))
	if horizontal {
		g.Style(s.Direction(s.Horizontal))
	}
	if label != "" {
		g.Label(label)
	}
	return g
}

// styleStripChoice gives a tab or a segment the look the two share: the body
// type, the pointer cursor, the choice text tone, the chosen weight and the
// idle hover fill. A disabled choice keeps the idle tone; the base dims it.
// The hover fill fades on the kit's row transition, so it does not flash
// while the pill is still travelling.
func styleStripChoice(e ui.Element, tk *theme.Tokens, on, hovered, disabled bool) ui.Element {
	e.Disabled(disabled).Style(
		s.Align(s.Center),
		s.FontSize(tk.FontSize),
		s.Cursor(s.CursorPointer),
		s.TextColor(choiceTextColor(tk, on, hovered, disabled)),
		RowTransition,
	)
	if on {
		e.Style(s.FontWeight(fontWeightMedium))
	} else if hovered && !disabled {
		e.Style(s.Background(tk.FillSubtle))
	}
	return e
}

// choiceFaceState returns the fill and border of a choice part way to the
// chosen face at pointer state state, which runs from 0 at rest through 1
// under the pointer to 2 pressed. Each end steps one fill as the pointer comes
// in, as WinUI's check box and radio do: the off end walks the control fill's
// own ramp, the on end the accent's, so a chosen box answers the pointer
// instead of freezing at its accent.
//
// The off box's press takes FillStrong rather than the control fill's own
// pressed step: WinUI's empty check box gathers its fill as the pointer presses
// it, where a button's press is quieter than its rest. The pressed border
// drops to the strong stroke, the kit's stand-in for WinUI's dimmed one.
//
// An empty box takes the control fill rather than the canvas: a choice often
// sits on a card, and an opaque canvas square would read as a well punched
// through it. The translucent fill belongs to whatever surface holds the row,
// as WinUI's check box does.
func choiceFaceState(tk *theme.Tokens, pos, state float32) (bg, border s.Color) {
	hot, press := choicePointerAmounts(state)
	offBg := pointerStep(tk.ControlFill, tk.ControlFillHover, tk.FillStrong, hot, press)
	offBorder := pointerStep(tk.BorderHover(choiceBorderHoverLift), tk.Primary, tk.ControlStrokeStrong, hot, press)
	onBg := pointerStep(tk.Primary, tk.PrimaryHover, tk.PrimaryActive, hot, press)
	return theme.Mix(offBg, onBg, pos), theme.Mix(offBorder, onBg, pos)
}
