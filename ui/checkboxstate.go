package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// CheckboxState is a check box that can also read as mixed, as the select-all
// box over a list: a click, or Space while it has the focus, sets *state to
// CheckOn, or to CheckOff when it was CheckOn, and Changed reports the change.
// A mixed box goes to CheckOn, so one click selects all. Assistive technology
// reads the three states. The caller owns *state and derives it from its rows;
// the label is optional, and an empty one draws the box alone.
func CheckboxState(c *ui.Context, state *ui.CheckState, label string) ui.Element {
	if state == nil {
		panic("vlenyui: CheckboxState needs a non-nil state pointer")
	}
	return styleCheckboxStateRow(c, ui.CheckboxStateBase(c, state), state, label)
}

// styleCheckboxStateRow gives row, a check box of any kind, the kit's box and
// mark. It mirrors styleCheckboxRow because the base writes a CheckState
// rather than a bool: the amount runs toward either chosen state, and a mixed
// box shows a dash where a chosen one shows the check.
func styleCheckboxStateRow(c *ui.Context, row ui.Element, state *ui.CheckState, label string) ui.Element {
	tk := theme.Of(c)
	row.Gap(choiceGap).AlignItems(ui.Center).FocusRing(false)
	row.Children(func() {
		box := ui.Box(c).Size(choiceBoxSize, choiceBoxSize).
			Radius(tk.RadiusSM).Shrink(0)
		pos := box.AnimateTo("state", onAmount(*state != ui.CheckOff), choiceToggleAnimation)
		pointer := box.AnimateTo("pointer", pointerStateOf(row), choicePointerMotion)
		bg, border := choiceFaceState(tk, pos, pointer)
		box.Background(bg).Border(1, border)
		// The mark follows the state this pass read with pos, so a box on its
		// way to mixed or chosen keeps one mark instead of switching mid-way.
		target := *state
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if pos > choiceGlyphFloor {
				col := tk.PrimaryForeground.Alpha(pos)
				if target == ui.CheckMixed {
					drawMixedMark(p, r, tk.FontSizeSM, col)
				} else {
					drawCheck(p, r, tk.FontSizeSM, col, pos)
				}
			}
			if live(row) && row.FocusVisible() {
				radius := [4]float32{
					tk.RadiusSM, tk.RadiusSM,
					tk.RadiusSM, tk.RadiusSM,
				}
				p.FocusRing(r, radius)
			}
		})
		if label != "" {
			ui.Text(c, label)
		}
	})
	return row
}

// drawMixedMark paints the mixed check box's mark: a horizontal dash centered
// in r, as WinUI shows a partly chosen group. It keeps drawCheck's stroke
// weight and spans a little over half the mark, so the two marks read as one
// family at 16.
func drawMixedMark(p *ui.Painter, r ui.Rect, size float32, col ui.Color) {
	thick := max(1, size/6)
	width := size * 0.6
	p.Fill(ui.Rect{
		X: r.X + (r.W-width)/2,
		Y: r.Y + (r.H-thick)/2,
		W: width,
		H: thick,
	}, col, thick/2)
}
