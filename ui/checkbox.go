package vlenyui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Checkbox is a check box toggling *checked, with an optional label. An empty
// label draws the box alone. The base owns the pointer, Space, the focus and
// the accessible state; the caller may disable the result and explain it with
// DisabledTip.
func Checkbox(checked *bool, label string) ui.Element {
	if checked == nil {
		panic("vlenyui: Checkbox needs a non-nil checked pointer")
	}
	return styleCheckboxRow(ui.CheckboxBase(checked), checked, label)
}

// styleCheckboxRow gives row, a check box of any kind such as a group's
// choice, the kit's box and mark. A disabled row is set on the base by the
// caller, so the state it shows and the state assistive technology reads stay
// one value.
func styleCheckboxRow(row ui.Element, checked *bool, label string) ui.Element {
	tk := theme.Of()
	row.Gap(choiceGap).AlignItems(s.Center).FocusRing(false)
	row.Children(func() {
		// TODO(mygo 1.0): .Radius(tk.RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Box().Size(choiceBoxSize, choiceBoxSize).
			Style(s.Radius(tk.RadiusSM), s.NoShrink(true))
		// One amount drives the face and the mark, so a box part way through
		// the toggle reads as one state instead of a fill that steps and a
		// mark that lags behind it. The pointer steps the face on its own,
		// over WinUI's faster beat.
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		pos := box.AnimateTo("state", onAmount(*checked), choiceToggleAnimation)
		state := box.AnimateTo("pointer", pointerStateOf(row), choicePointerMotion)
		bg, border := choiceFaceState(tk, pos, state)
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		box.Background(bg).Border(1, border)
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if pos > choiceGlyphFloor {
				drawCheck(p, r, tk.FontSizeSM, tk.PrimaryForeground.Alpha(pos), pos)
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
