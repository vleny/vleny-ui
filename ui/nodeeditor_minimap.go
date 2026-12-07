package vlenyui

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeMinimapKey identifies the overlay among the canvas's children. There
// is one, but a stable key keeps its hover and local state across frames.
type nodeMinimapKey struct{}

// nodeMinimap is one frame's fit of the graph's content into the overlay:
// a uniform scale and the local offset that centres it.
type nodeMinimap struct {
	content graph.Rect
	scale   float64
	ox, oy  float64
}

// buildMinimap places the overview as a real sibling of the canvas, above
// every other child. A press on it never enters the canvas's handler, so it
// cannot start a node drag, marquee or link; KeepFocus leaves the keyboard
// focus on the canvas.
func (s *NodeEditorState) buildMinimap() {
	if s == nil || s.ctx == nil || !s.props.Minimap {
		return
	}
	if s.active == nil || len(s.active.Nodes) == 0 {
		return
	}
	if s.size.W <= 0 || s.size.H <= 0 {
		return
	}
	if s.minimapContent().Empty() {
		return
	}
	// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
	ui.Box(s.ctx).
		Key(nodeMinimapKey{}).
		Style(style.Position(style.Absolute), style.Right(float32(nodeMinimapMargin)), style.Bottom(float32(nodeMinimapMargin)), style.Width(float32(nodeMinimapWidth)), style.Height(float32(nodeMinimapHeight)), style.Overflow(style.Clip), style.Cursor(style.CursorPointer)).KeepFocus().
		AccessHidden(true).
		HandleInput(func(ev ui.InputEvent) bool { return s.minimapInput(ev) }).
		Draw(func(pl *ui.Painter, r ui.Rect) { s.drawMinimap(pl, r) })
}

// minimapContent is the world rectangle the overlay fits: every projected
// node, plus groups and annotations. It reads the geometry already built for
// the frame instead of walking the graph anew.
func (s *NodeEditorState) minimapContent() graph.Rect {
	var r graph.Rect
	for _, gm := range s.geom {
		if gm != nil && !gm.hidden && !gm.rect.Empty() {
			r = r.Union(gm.rect)
		}
	}
	g := s.active
	if g == nil {
		return r
	}
	for _, gr := range g.Groups {
		if gr != nil {
			r = r.Union(groupFrame(gr))
		}
	}
	for _, an := range g.Annotations {
		if an != nil {
			r = r.Union(an.Rect)
		}
	}
	return r
}

// minimapMap fits the content into a w by h box with one scale for both
// axes and equal air around it. It reports false when nothing can be fitted.
func (s *NodeEditorState) minimapMap(w, h float64) (nodeMinimap, bool) {
	content := s.minimapContent()
	if content.Empty() || w <= 0 || h <= 0 {
		return nodeMinimap{}, false
	}
	pad := float64(nodeMinimapPadding)
	aw, ah := w-2*pad, h-2*pad
	if aw <= 0 || ah <= 0 {
		return nodeMinimap{}, false
	}
	scale := math.Min(aw/content.W, ah/content.H)
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return nodeMinimap{}, false
	}
	return nodeMinimap{
		content: content,
		scale:   scale,
		ox:      pad + (aw-content.W*scale)/2 - content.X*scale,
		oy:      pad + (ah-content.H*scale)/2 - content.Y*scale,
	}, true
}

// point maps a world point to the overlay's local coordinates.
func (m nodeMinimap) point(p graph.Point) graph.Point {
	return graph.Point{X: m.ox + p.X*m.scale, Y: m.oy + p.Y*m.scale}
}

// world maps an overlay-local point back to the world.
func (m nodeMinimap) world(x, y float64) graph.Point {
	return graph.Point{X: (x - m.ox) / m.scale, Y: (y - m.oy) / m.scale}
}

// uiRect maps a world rectangle to the overlay, offset into the element's
// box at (ox, oy).
func (m nodeMinimap) uiRect(r graph.Rect, ox, oy float32) ui.Rect {
	a := m.point(graph.Point{X: r.X, Y: r.Y})
	return ui.Rect{
		X: ox + float32(a.X),
		Y: oy + float32(a.Y),
		W: float32(r.W * m.scale),
		H: float32(r.H * m.scale),
	}
}

// minimapInput pans the canvas from the overlay. Panning is not an edit, so
// ReadOnly keeps working. The wheel is consumed and ignored: the overlay owns
// the pointer here, and the canvas is a sibling rather than a bubble target.
func (s *NodeEditorState) minimapInput(ev ui.InputEvent) bool {
	// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 {
			return false
		}
		s.miniDrag = true
		s.minimapCenterAt(float64(ev.X), float64(ev.Y))
		return true
	case ui.InputPointerMove:
		if !s.miniDrag {
			return false
		}
		s.minimapCenterAt(float64(ev.X), float64(ev.Y))
		return true
	case ui.InputPointerUp:
		if !s.miniDrag {
			return false
		}
		s.miniDrag = false
		if !ev.Canceled {
			s.minimapCenterAt(float64(ev.X), float64(ev.Y))
		}
		return true
	case ui.InputScroll, ui.InputZoom:
		return true
	}
	return false
}

// minimapCenterAt puts the world point under an overlay-local pointer at the
// canvas centre.
func (s *NodeEditorState) minimapCenterAt(x, y float64) {
	m, ok := s.minimapMap(float64(nodeMinimapWidth), float64(nodeMinimapHeight))
	if !ok {
		return
	}
	world := m.world(x, y)
	size := s.size
	if size.W <= 0 || size.H <= 0 {
		size = graph.Sz(800, 600)
	}
	s.View = s.View.CenterOn(world, size)
	s.notifyView()
}

// drawMinimap paints the surface, one tiny rect per node, and the current
// viewport when it does not cover the whole content. It runs in a Draw
// callback, so it only reads the frame's geometry (L-030).
func (s *NodeEditorState) drawMinimap(pl *ui.Painter, r ui.Rect) {
	tk := s.tk
	g := s.active
	if tk == nil || g == nil {
		return
	}
	m, ok := s.minimapMap(float64(r.W), float64(r.H))
	if !ok {
		return
	}
	radius := tk.RadiusSM
	pl.Fill(r, tk.SurfaceOverlay.Alpha(0.94), radius)
	pl.Border(r, tk.Border, 1, radius)
	for _, n := range g.SortedNodes() {
		if n == nil {
			continue
		}
		gm := s.geom[n.ID]
		if gm == nil || gm.rect.Empty() || gm.hidden {
			continue
		}
		mr := m.uiRect(gm.rect, r.X, r.Y)
		if mr.W < 1 {
			mr.W = 1
		}
		if mr.H < 1 {
			mr.H = 1
		}
		col := tk.BorderStrong
		if s.Selection.HasNode(n.ID) {
			col = tk.Accent
		}
		pl.Fill(mr, col, float32(nodeMinimapNodeRadius))
	}
	vis := s.View.Visible(s.size)
	if m.content.ContainsRect(vis) {
		return
	}
	pl.Border(m.uiRect(vis, r.X, r.Y), tk.AccentBorder, 1, 1)
}
