package vlenyui

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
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

// buildWireMenu makes the built-in right-click menu offered when the host
// leaves context menus to the editor. The trigger is a hidden zero-size box at
// the pointer; the canvas opens the menu from a right-click it already handled.
func (s *NodeEditorState) buildWireMenu() {
	if s == nil || s.props.Events.OnContextMenu != nil || s.props.Behavior.ReadOnly ||
		!s.props.Behavior.Links.Reroute || s.props.Labels.AddAnchor == "" {
		return
	}
	m := ui.MenuBase(s.overlay.menuOpen)
	m.Trigger.
		Style(
			style.Position(style.Absolute),
			style.Dynamic(func() style.Attr {
				return style.Of(
					style.Left(s.overlay.menuX.Get()),
					style.Top(s.overlay.menuY.Get()),
					style.Width(0),
					style.Height(0),
					style.Opacity(0),
				)
			}),
			style.Cursor(style.CursorDefault),
		).
		TabStop(false).
		AccessHidden(true)
	m.Popup(func(panel ui.Element) {
		if s.overlay.menuEdge == 0 {
			return
		}
		tk := theme.Of()
		panel.Style(style.Margin(popoverGap, 0, 0, 0))
		applyPanel(panel, popupMetrics(tk))
		edge, at := s.overlay.menuEdge, s.overlay.menuWorld
		menuRows(tk, m, []MenuItemProps{{
			Label:  s.props.Labels.AddAnchor,
			Action: func() { s.AddEdgePoint(edge, at) },
		}}, nil)
	})
}

// openWireMenu opens the built-in menu for a wire at a world point and the
// screen anchor to place it. It reports whether the menu took the click.
func (s *NodeEditorState) openWireMenu(edge graph.EdgeID, world, screen graph.Point) bool {
	if s == nil || s.props.Behavior.ReadOnly || !s.props.Behavior.Links.Reroute ||
		s.props.Events.OnContextMenu != nil || s.props.Labels.AddAnchor == "" ||
		s.overlay.menuOpen == nil || edge == 0 {
		return false
	}
	path, ok := s.proj.paths[edge]
	if !ok {
		return false
	}
	at, _ := pathNearest(path, world)
	s.overlay.menuEdge = edge
	s.overlay.menuWorld = at
	s.overlay.menuX.Set(float32(screen.X))
	s.overlay.menuY.Set(float32(screen.Y))
	s.resetAnchor()
	s.overlay.menuOpen.Set(true)
	return true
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
}

// anchorAllowed reports whether the wire controls can show at all.
func (s *NodeEditorState) anchorAllowed() bool {
	if s == nil || s.active == nil || s.props.Behavior.ReadOnly ||
		!s.props.Behavior.Links.Reroute || s.input.mode != modeIdle {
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
