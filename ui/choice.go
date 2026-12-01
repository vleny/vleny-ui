package vlenyui

import (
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

// choicePointerMotion is the tempo of the pointer states, WinUI's
// control-faster step, as the switch's.
var choicePointerMotion = ui.Animation{Duration: MotionFaster, Ease: EaseEnter}

// choicePointerOf reads how far the pointer has taken a row from its rest
// look: 0 at rest, 1 under the pointer, 2 while pressed. The base reports no
// hover and no press while disabled, so a disabled choice keeps the rest look.
func choicePointerOf(e ui.Element) float32 {
	if e.Pressed() {
		return 2
	}
	if e.Hovered() {
		return 1
	}
	return 0
}

// pointerStep walks a three-step state ramp far enough for hot and press, each
// from 0 to 1: the rest color, the one under the pointer, and the pressed one.
func pointerStep(rest, hover, press ui.Color, hot, pressed float32) ui.Color {
	return theme.Mix(theme.Mix(rest, hover, hot), press, pressed)
}

// choiceFace returns the fill, border and mark colors a choice shows at rest
// under the pointer when hovered. The mark is transparent while off, so a
// caller draws nothing there.
//
// An empty box takes the control fill rather than the canvas: a choice often
// sits on a card, and an opaque canvas square would read as a well punched
// through it. The translucent fill belongs to whatever surface holds the row,
// as WinUI's check box does.
func choiceFace(tk *theme.Tokens, on, hovered bool) (bg, border, mark ui.Color) {
	state := float32(0)
	if hovered {
		state = 1
	}
	bg, border = choiceFaceState(tk, onAmount(on), state)
	if !on {
		return bg, border, ui.Transparent
	}
	return bg, border, tk.PrimaryForeground
}

// applyGroupLook gives a check box group or a radio group the look they share:
// the step between choices, a row when horizontal, and the accessible name.
func applyGroupLook(g ui.Element, label string, horizontal bool) ui.Element {
	g.Gap(radioGap(horizontal))
	if horizontal {
		g.Row()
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
	e.AlignItems(ui.Center).FontSize(tk.FontSize).Cursor(ui.CursorPointer).
		TextColor(choiceTextColor(tk, on, hovered, disabled)).Disabled(disabled).
		Transition(RowTransition)
	if on {
		e.FontWeight(FontWeightMedium)
	} else if hovered && !disabled {
		e.Background(tk.FillSubtle)
	}
	return e
}

// choiceFaceAt returns the fill and border part way to the chosen face at the
// rest pointer state: pos 0 is the off face and 1 the on face. The hover
// border fades out as the fill comes in.
func choiceFaceAt(tk *theme.Tokens, pos float32, hovered bool) (bg, border ui.Color) {
	state := float32(0)
	if hovered {
		state = 1
	}
	return choiceFaceState(tk, pos, state)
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
func choiceFaceState(tk *theme.Tokens, pos, state float32) (bg, border ui.Color) {
	hot := max(float32(0), min(state, 1))
	press := max(float32(0), min(state-1, 1))
	offBg := pointerStep(tk.ControlFill, tk.ControlFillHover, tk.FillStrong, hot, press)
	offBorder := pointerStep(tk.BorderHover(ChoiceBorderHoverLift), tk.Primary, tk.ControlStrokeStrong, hot, press)
	onBg := pointerStep(tk.Primary, tk.PrimaryHover, tk.PrimaryActive, hot, press)
	return theme.Mix(offBg, onBg, pos), theme.Mix(offBorder, onBg, pos)
}
