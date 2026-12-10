package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// CheckboxState is a check box that can also read as mixed, as the select-all
// box over a list: a click, or Space while it has the focus, sets state to
// CheckOn, or to CheckOff when it was CheckOn, and OnChange reports the
// change. A mixed box goes to CheckOn, so one click selects all. Assistive
// technology reads the three states. The caller owns state and derives it from
// its rows; the label is optional, and an empty one draws the box alone.
func CheckboxState(state *ui.Signal[ui.CheckState], label string) ui.Element {
	if state == nil {
		panic("vlenyui: CheckboxState needs a non-nil state signal")
	}
	return styleCheckboxStateRow(ui.CheckboxStateBase(state), state, label)
}

// styleCheckboxStateRow gives row, a check box of any kind, the kit's box and
// mark. It mirrors styleCheckboxRow because the base writes a CheckState
// rather than a bool: the amount runs toward either chosen state, and a mixed
// box shows a dash where a chosen one shows the check.
func styleCheckboxStateRow(row ui.Element, state *ui.Signal[ui.CheckState], label string) ui.Element {
	row.Style(s.Gap(choiceGap), s.Align(s.Center)).FocusRing(false)
	hover, press := choicePointerSignals(row)
	row.Children(func() {
		pos := ui.AnimateTo(func() float32 {
			return onAmount(state.Get() != ui.CheckOff)
		}, choiceToggleAnimation)
		pointer := choicePointerState(hover, press, choicePointerMotion)
		box := ui.Box().Style(
			s.Width(choiceBoxSize), s.Height(choiceBoxSize),
			s.Radius(theme.RadiusSM), s.NoShrink(true),
		)
		// The face is painted from the amounts, gated by the painter, so a
		// disabled box keeps its rest face even though the base still tells
		// the row's OnHover of the pointer.
		box.Draw(func(pl *ui.Painter, r ui.Rect) {
			tk := theme.OfPainter(pl)
			bg, border := choiceFaceState(tk, pos.Peek(), choicePointerPaint(pl, pointer.Peek()))
			pl.Fill(r, bg, tk.RadiusSM)
			pl.Border(r, border, 1, tk.RadiusSM)
		})
		// The mark follows the state this pass read with pos, so a box on its
		// way to mixed or chosen keeps one mark instead of switching mid-way.
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			amount := pos.Peek()
			tk := theme.OfPainter(p)
			if amount > choiceGlyphFloor {
				col := tk.PrimaryForeground.Alpha(amount)
				if state.Peek() == ui.CheckMixed {
					drawMixedMark(p, r, tk.FontSizeSM, col)
				} else {
					drawCheck(p, r, tk.FontSizeSM, col, amount)
				}
			}
			if live(row) && row.FocusVisible() {
				focusVisual(p, r, tk.RadiusSM)
			}
		})
		// Draw does not follow the amounts it reads, so the toggle and the
		// pointer each ask for a repaint as they move.
		ui.Effect(func() {
			pos.Get()
			pointer.Get()
			box.Repaint()
		})
		// The amount does not move between chosen and mixed, so the mark
		// needs its own repaint as the state changes.
		ui.Effect(func() {
			state.Get()
			box.Repaint()
		})
		// The ring is drawn here rather than by the base, so a focus change
		// asks for the box to paint again.
		ui.Effect(func() {
			row.FocusVisible()
			box.Repaint()
		})
		if label != "" {
			ui.Text(label)
		}
	})
	return row
}

// drawMixedMark paints the mixed check box's mark: a horizontal dash centered
// in r, as WinUI shows a partly chosen group. It keeps drawCheck's stroke
// weight and spans a little over half the mark, so the two marks read as one
// family at 16.
func drawMixedMark(p *ui.Painter, r ui.Rect, size float32, col s.Color) {
	thick := max(1, size/6)
	width := size * 0.6
	p.Fill(ui.Rect{
		X: r.X + (r.W-width)/2,
		Y: r.Y + (r.H-thick)/2,
		W: width,
		H: thick,
	}, col, thick/2)
}
