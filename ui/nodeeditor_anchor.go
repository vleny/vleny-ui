package vlenyui

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// AddEdgePoint inserts a route point at at, projected onto the edge's current
// route, and selects the edge. The point is presentation data: it bends the
// wire without reconnecting anything. It returns true when the graph changed;
// ReadOnly and a missing edge return false.
func (s *NodeEditorState) AddEdgePoint(id graph.EdgeID, at graph.Point) bool {
	if s == nil || s.active == nil || s.active.Edge(id) == nil {
		return false
	}
	if path, ok := s.proj.paths[id]; ok && len(path) > 0 {
		at, _ = pathNearest(path, at)
	}
	return s.insertPoint(id, at)
}

// RemoveEdgePoint removes the route point at index from an edge's route and
// selects the edge. It returns true when the graph changed; ReadOnly, a
// missing edge and an out-of-range index return false.
func (s *NodeEditorState) RemoveEdgePoint(id graph.EdgeID, index int) bool {
	if s == nil || s.active == nil {
		return false
	}
	return s.removePoint(id, index)
}

// syncAnchor follows the pointer onto or off a wire. The dwell state survives a
// move between the wire and its own add-anchor button, so the button does not
// disappear as the pointer lands on it.
func (s *NodeEditorState) syncAnchor(h nodeEditorHit) {
	var edge graph.EdgeID
	switch h.kind {
	case hitEdge, hitAddAnchor:
		edge = h.edge
	}
	if edge == s.input.anchorEdge {
		return
	}
	s.resetAnchor()
	s.input.anchorEdge = edge
}

func (s *NodeEditorState) resetAnchor() {
	s.input.anchorEdge = 0
	s.input.anchorArmed = time.Time{}
	s.input.anchorAt = graph.Point{}
	s.input.anchorShown = false
	s.input.anchorTipArmed = time.Time{}
}

// anchorAllowed reports whether the wire controls can show at all.
func (s *NodeEditorState) anchorAllowed() bool {
	if s == nil || s.active == nil || s.props.Behavior.ReadOnly ||
		s.props.Behavior.Links.DisableReroute || s.input.mode != modeIdle {
		return false
	}
	return s.overlay.menuOpen == nil || !s.overlay.menuOpen.Peek()
}

// anchorButtonAt returns the add-anchor button's world position. It reports
// false while no button is shown.
func (s *NodeEditorState) anchorButtonAt() (graph.Point, bool) {
	if !s.anchorAllowed() || !s.input.anchorShown || s.input.anchorEdge == 0 {
		return graph.Point{}, false
	}
	return s.input.anchorAt, true
}

// drawAnchorButton paints the add-anchor button on the hovered wire. It arms
// the dwell timer on the painter's clock and asks for the frame that shows the
// button, so a still pointer costs one timer instead of a stream of frames.
func (s *NodeEditorState) drawAnchorButton(p *ui.Painter, k float32) {
	if !s.anchorAllowed() || s.input.anchorEdge == 0 {
		return
	}
	path, ok := s.proj.paths[s.input.anchorEdge]
	if !ok || len(path) == 0 {
		return
	}
	if !s.input.anchorShown {
		now := p.Now()
		if s.input.anchorArmed.IsZero() {
			s.input.anchorArmed = now
		}
		left := nodeAnchorDwell - now.Sub(s.input.anchorArmed)
		if left > 0 {
			p.RepaintAfter(left)
			return
		}
		s.input.anchorShown = true
		s.input.anchorAt, _ = pathNearest(path, s.input.lastWorld)
	}
	at := s.input.anchorAt
	r := float32(nodeAnchorRadius) / k
	ring := float32(nodeAnchorRingWidth) / k
	cx, cy := float32(at.X), float32(at.Y)
	box := ui.Rect{X: cx - r, Y: cy - r, W: r * 2, H: r * 2}
	fill := s.tk.Accent
	if s.input.hover.kind == hitAddAnchor {
		fill = s.tk.AccentHover
	}
	p.Fill(box, fill, r)
	p.Border(box, s.tk.Canvas, ring, r)
	arm := r * 0.42
	stroke := float32(1.5) / k
	p.Line(cx-arm, cy, cx+arm, cy, stroke, s.tk.AccentForeground)
	p.Line(cx, cy-arm, cx, cy+arm, stroke, s.tk.AccentForeground)
}

// drawAnchorTip names the add-anchor button above it once the pointer rests on
// the button itself. It waits the theme's TooltipDelay, as every other tip in
// the kit does, so the name never competes with the dwell timer that reveals
// the button. An empty Labels.AddAnchor draws nothing.
func (s *NodeEditorState) drawAnchorTip(p *ui.Painter, r ui.Rect) {
	if s.tk == nil || s.input.hover.kind != hitAddAnchor ||
		!s.input.anchorShown || !s.anchorAllowed() {
		s.input.anchorTipArmed = time.Time{}
		return
	}
	text := s.props.Labels.AddAnchor
	if text == "" {
		return
	}
	now := p.Now()
	if s.input.anchorTipArmed.IsZero() {
		s.input.anchorTipArmed = now
	}
	left := s.tk.TooltipDelay - now.Sub(s.input.anchorTipArmed)
	if left > 0 {
		p.RepaintAfter(left)
		return
	}
	size := nodeMetaSize
	maxW := popoverMaxWidth - 2*tooltipPaddingX
	text = s.fitText(p, text, size, maxW, 0)
	if text == "" {
		return
	}
	at := s.View.WorldToScreen(s.input.anchorAt)
	tw := s.measureText(p, text, size, 0)
	w := tw + 2*tooltipPaddingX
	h := size + 2*tooltipPaddingY
	// The tip sits above the circle, as MyGo places a tip above its anchor,
	// and flips below when the canvas edge leaves no room.
	top := float32(at.Y) - nodeAnchorRadius - nodeAnchorTipGap - h
	if top < 2 {
		top = float32(at.Y) + nodeAnchorRadius + nodeAnchorTipGap
	}
	lo, hi := float32(2), float32(r.W)-w-2
	if hi < lo {
		hi = lo
	}
	x := clampf32(float32(at.X)-w/2, lo, hi)
	box := ui.Rect{X: r.X + x, Y: r.Y + top, W: w, H: h}
	p.Fill(box, s.tk.SurfaceRaised, s.tk.RadiusSM)
	p.Border(box, s.tk.Border, 1, s.tk.RadiusSM)
	// The tip is screen-placed and screen-sized, so its text is drawn here in
	// screen positions. paintTexts would map it as world coordinates through
	// the current pan and zoom and slide it off the box drawn above.
	tx := float32(math.Round(float64(box.X + tooltipPaddingX)))
	ty := float32(math.Round(float64(box.Y + (h-size*0.62)/2)))
	p.Text(p.ShapeText(text, style.Of(style.FontSize(size)), 0), tx, ty, s.tk.TextLabel)
}

// pathPasses reports whether path comes within tol of at. A waypoint handle
// only means something on a route that runs through it: a custom EdgeRoute may
// bend a wire away from the points the graph stores.
func pathPasses(path graph.Path, at graph.Point, tol float64) bool {
	_, d := pathNearest(path, at)
	return d <= tol
}

// pathNearest returns the point on a route nearest q. Sampling each cubic at
// the resolution Curve.Distance uses is enough for a pointer-sized control.
func pathNearest(path graph.Path, q graph.Point) (graph.Point, float64) {
	best := math.Inf(1)
	var at graph.Point
	for _, c := range path {
		const steps = 32
		for i := 0; i <= steps; i++ {
			p := c.At(float64(i) / steps)
			if d := p.Distance(q); d < best {
				best, at = d, p
			}
		}
	}
	return at, best
}
