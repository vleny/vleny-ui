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

// choiceFace returns the fill, border and mark colors a choice shows. The hover
// border marks the whole row and is ignored while chosen, so the filled mark
// keeps its face as the pointer moves.
//
// An empty box takes the control fill rather than the canvas: a choice often
// sits on a card, and an opaque canvas square would read as a well punched
// through it. The translucent fill belongs to whatever surface holds the row,
// as WinUI's check box does.
func choiceFace(tk *theme.Tokens, on, hovered bool) (bg, border, mark ui.Color) {
	if on {
		return tk.Primary, tk.Primary, tk.PrimaryForeground
	}
	border = tk.BorderHover(ChoiceBorderHoverLift)
	if hovered {
		border = tk.Primary
	}
	return tk.ControlFill, border, ui.Transparent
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

// choiceFaceAt returns the fill and border part way to the chosen face: pos 0
// is the off face and 1 the on face. The hover border fades out as the fill
// comes in.
func choiceFaceAt(tk *theme.Tokens, pos float32, hovered bool) (bg, border ui.Color) {
	offBg, offBorder, _ := choiceFace(tk, false, hovered)
	onBg, onBorder, _ := choiceFace(tk, true, hovered)
	return theme.Mix(offBg, onBg, pos), theme.Mix(offBorder, onBorder, pos)
}
