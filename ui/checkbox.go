package vlenyui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Checkbox is a check box toggling checked, with an optional label. An empty
// label draws the box alone. The base owns the pointer, Space, the focus and
// the accessible state; the caller may disable the result and explain it with
// DisabledTip.
func Checkbox(checked *ui.Signal[bool], label string) ui.Element {
	if checked == nil {
		panic("vlenyui: Checkbox needs a non-nil checked signal")
	}
	return styleCheckboxRow(ui.CheckboxBase(checked), checked, label)
}

// styleCheckboxRow gives row, a check box of any kind such as a group's
// choice, the kit's box and mark. A disabled row is set on the base by the
// caller, so the state it shows and the state assistive technology reads stay
// one value.
func styleCheckboxRow(row ui.Element, checked *ui.Signal[bool], label string) ui.Element {
	row.Style(s.Gap(choiceGap), s.Align(s.Center)).FocusRing(false)
	hover, press := choicePointerSignals(row)
	row.Children(func() {
		// One amount drives the face and the mark, so a box part way through
		// the toggle reads as one state instead of a fill that steps and a
		// mark that lags behind it. The pointer steps the face on its own,
		// over WinUI's faster beat.
		pos := ui.AnimateTo(func() float32 { return onAmount(checked.Get()) }, choiceToggleAnimation)
		state := choicePointerState(hover, press, choicePointerMotion)
		box := ui.Box().Style(
			s.Width(choiceBoxSize), s.Height(choiceBoxSize),
			s.Radius(theme.RadiusSM), s.NoShrink(true),
		)
		// The face reads the two amounts as it paints, so it follows them as
		// they move rather than freezing at the view's first pass. The painter
		// gates the pointer state, so a disabled box keeps its rest face even
		// though the base still tells the row's OnHover of the pointer.
		box.Draw(func(pl *ui.Painter, r ui.Rect) {
			tk := theme.OfPainter(pl)
			bg, border := choiceFaceState(tk, pos.Peek(), choicePointerPaint(pl, state.Peek()))
			pl.Fill(r, bg, tk.RadiusSM)
			pl.Border(r, border, 1, tk.RadiusSM)
		})
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			amount := pos.Peek()
			tk := theme.OfPainter(p)
			if amount > choiceGlyphFloor {
				drawCheck(p, r, tk.FontSizeSM, tk.PrimaryForeground.Alpha(amount), amount)
			}
			if live(row) && row.FocusVisible() {
				focusVisual(p, r, tk.RadiusSM)
			}
		})
		// Draw does not follow the amounts it reads, so the toggle and the
		// pointer each ask for a repaint as they move.
		ui.Effect(func() {
			pos.Get()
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

// drawCheck paints the kit's check in r: a size-wide mark, centered, drawn as
// a folded line rather than an icon so it keeps its weight at 16. progress
// runs the stroke along the fold, as WinUI's check draws itself on rather than
// growing: 0 draws nothing, 1 the whole mark.
func drawCheck(p *ui.Painter, r ui.Rect, size float32, col s.Color, progress float32) {
	x := r.X + (r.W-size)/2
	y := r.Y + (r.H-size)/2
	drawTrimmedLine(p, [][2]float32{
		{x + size*0.17, y + size*0.53},
		{x + size*0.42, y + size*0.76},
		{x + size*0.82, y + size*0.28},
	}, max(1, size/6), col, progress)
}

// drawTrimmedLine strokes points as StrokePolyline does, but only the part
// from the first point to progress of the line's length, so the mark draws
// itself on from the fold's start instead of fading or scaling in.
func drawTrimmedLine(p *ui.Painter, points [][2]float32, width float32, col s.Color, progress float32) {
	progress = max(0, min(progress, 1))
	if progress <= 0 || len(points) < 2 {
		return
	}
	total := float32(0)
	for i := 1; i < len(points); i++ {
		total += distance(points[i-1], points[i])
	}
	if total == 0 {
		return
	}
	left := total * progress
	trimmed := [][2]float32{points[0]}
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		seg := distance(a, b)
		if left >= seg {
			trimmed = append(trimmed, b)
			left -= seg
			continue
		}
		if left > 0 {
			t := left / seg
			trimmed = append(trimmed, [2]float32{
				a[0] + (b[0]-a[0])*t,
				a[1] + (b[1]-a[1])*t,
			})
		}
		break
	}
	if len(trimmed) > 1 {
		p.StrokePolyline(trimmed, width, col)
	}
}

// distance is the straight-line length between two points.
func distance(a, b [2]float32) float32 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	return float32(math.Hypot(float64(dx), float64(dy)))
}
