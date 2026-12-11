package vlenyui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ProgressRingProps is a progress ring's size and tone. The zero value is a
// ProgressRingSize ring in the neutral tone.
type ProgressRingProps struct {
	// Size is the ring's outer diameter in DIPs. Zero or less takes
	// ProgressRingSize.
	Size float32
	// Tone colors the arc. The zero value is neutral.
	Tone Tone
}

// ProgressRing draws a determinate ring filled to value, as WinUI 3's
// ProgressRing: a track one step above the surface, and the tone's arc from
// the top clockwise. The value is clamped to [0,1]; a negative or NaN value
// draws the track alone, as Progress draws an empty bar. Name it with Label.
//
// value may be a number, a function or a signal of one; the arc follows it.
// MyGo has no ring base, so the kit draws the two arcs inside a progress bar:
// the bar's role and range reach assistive technology unchanged, and only its
// paint is replaced.
func ProgressRing[V ui.FloatValue](value V, p ProgressRingProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = ProgressRingSize
	}
	_, fg := toneColorsOf(p.Tone)
	// The bar's base paints a bordered box behind its fill; a ring has no
	// fill, so that box would read as a square chip around it.
	ring := ui.ProgressBar(func() float64 { return clampProgress(progressValue(value)) }).Style(
		s.Width(size), s.Height(size), s.MinWidth(size), s.NoShrink(true),
		s.Background(s.Transparent),
	)
	ring.Draw(func(pl *ui.Painter, r ui.Rect) {
		progressRingPaint(pl, r, theme.OfPainter(pl), float32(clampProgress(progressValue(value))), fg)
	})
	// Draw reads the value without following it, so a move of the value asks
	// for a repaint. A plain number never moves, and an effect following it
	// would depend on nothing.
	if progressFollows(value) {
		ui.Effect(func() {
			_ = progressValue(value)
			ring.Repaint()
		})
	}
	return ring
}

// progressRingPaint draws the track and the arc of a ring in r. The stroke is
// a tenth of the diameter, never thinner than a DIP; the arc starts at the top
// and runs clockwise through fraction f of the turn.
func progressRingPaint(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, f float32, arc s.Color) {
	d := min(r.W, r.H)
	if d <= 0 {
		return
	}
	w := max(d*progressRingStroke, 1)
	radius := (d - w) / 2
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	// Both arcs are strokes: a filled disc would read as a badge, not a ring.
	pl.StrokePolyline(arcPoints(cx, cy, radius, 1, progressRingSteps), w, tk.FillSubtle)
	switch {
	case f <= 0:
		return
	case f >= 1:
		pl.StrokePolyline(arcPoints(cx, cy, radius, 1, progressRingSteps), w, arc)
		return
	}
	pl.StrokePolyline(arcPoints(cx, cy, radius, f, progressRingSteps), w, arc)
}

// arcPoints returns the points of an arc from the top clockwise through
// fraction f of the turn, at steps points. A full turn is drawn as a circle
// instead: its ends would meet and leave a seam at the join.
func arcPoints(cx, cy, radius, f float32, steps int) [][2]float32 {
	pts := make([][2]float32, 0, steps+1)
	for i := 0; i <= steps; i++ {
		a := float64(f) * 2 * math.Pi * float64(i) / float64(steps)
		pts = append(pts, [2]float32{
			cx + radius*float32(math.Sin(a)),
			cy - radius*float32(math.Cos(a)),
		})
	}
	return pts
}
