package vlenyui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeWidgetKey identifies one widget box among the canvas's children. The
// empty widget names the node's container.
type nodeWidgetKey struct {
	node   graph.NodeID
	widget string
}

// edgeMarkerKey identifies one wire marker among the canvas's children.
type edgeMarkerKey struct {
	edge   graph.EdgeID
	marker string
}

// nodeWidgetLayoutKey is what decides the inline controls' identity: the
// projected geometry, the viewport that maps it to the screen and the canvas
// size. Hover and selection changes leave it alone, so a control being edited
// stays mounted.
type nodeWidgetLayoutKey struct {
	geomRev uint64
	view    graph.Viewport
	size    graph.Size
}

func (s *NodeEditorState) widgetLayoutKey() nodeWidgetLayoutKey {
	return nodeWidgetLayoutKey{geomRev: s.proj.geomGen, view: s.View, size: s.size}
}

// widgetMinZoom returns the scale below which inline controls are not built.
func (s *NodeEditorState) widgetMinZoom() float64 {
	if s.props.Behavior.WidgetMinZoom > 0 {
		return s.props.Behavior.WidgetMinZoom
	}
	return float64(nodeWidgetMinZoom)
}

// buildWidgets places the real controls a node type declares in its body.
// The controls are children of the canvas, sized in world units and scaled
// with the viewport, so MyGo gives them focus, text input and pointer
// capture before the canvas's own drag and link gestures.
func (s *NodeEditorState) buildWidgets() {
	if s == nil || s.ctx == nil || s.active == nil {
		return
	}
	if s.size.W <= 0 || s.size.H <= 0 {
		return
	}
	view := s.View.Normalized()
	zoom := view.Zoom
	if zoom < s.widgetMinZoom() {
		return
	}
	s.buildEdgeMarkers(view, zoom)
	if s.props.Style.Widgets == nil && s.props.Style.DefaultWidgets == nil {
		return
	}

	for _, n := range s.visibleNodes(view.Visible(s.size)) {
		gm := s.proj.geom[n.ID]
		if gm == nil || n.Collapsed || n.Placeholder || gm.rect.Empty() || gm.rect.H <= gm.header.H {
			continue
		}
		s.buildNodeWidgets(n, view, zoom)
	}
}

// buildEdgeMarkers places the real controls a host attaches to wires. They are
// siblings of the canvas like node widgets, so a press on one never starts a
// canvas gesture.
func (s *NodeEditorState) buildEdgeMarkers(view graph.Viewport, zoom float64) {
	if s.props.Style.EdgeMarkers == nil || s.active == nil {
		return
	}
	for _, id := range s.visibleEdgeIDs(view.Visible(s.size)) {
		e := s.active.Edge(id)
		if e == nil || !s.edgeShown(e) {
			continue
		}
		path, ok := s.proj.paths[id]
		if !ok {
			continue
		}
		from, to := s.active.Port(e.From), s.active.Port(e.To)
		if from == nil || to == nil {
			continue
		}
		ev := s.edgeView(e, path, from, to, float32(zoom))
		if s.props.Style.EdgeLabel != nil {
			ev.Label = s.props.Style.EdgeLabel(ev)
		}
		for _, marker := range s.props.Style.EdgeMarkers(ev) {
			s.buildEdgeMarker(ev, path, marker, view, zoom)
		}
	}
}

func (s *NodeEditorState) buildEdgeMarker(ev EdgeView, path graph.Path, marker EdgeMarker, view graph.Viewport, zoom float64) {
	if marker.Build == nil || marker.Size.W <= 0 || marker.Size.H <= 0 {
		return
	}
	if marker.Key == "" {
		panic("vlenyui: EdgeMarker.Key must not be empty")
	}
	at := clampf(marker.At, 0, 1)
	center := path.At(at)
	rect := graph.Rect{
		X: center.X - marker.Size.W/2, Y: center.Y - marker.Size.H/2,
		W: marker.Size.W, H: marker.Size.H,
	}
	topLeft := view.WorldToScreen(graph.Point{X: rect.X, Y: rect.Y})
	mv := EdgeMarkerView{
		View: ev, Rect: rect, At: at, Zoom: zoom,
		ReadOnly: s.props.Behavior.ReadOnly, State: s, Graph: s.active,
	}
	box := ui.Box().
		Key(edgeMarkerKey{edge: ev.Edge.ID, marker: marker.Key}).
		Style(
			style.Position(style.Absolute),
			style.Left(float32(topLeft.X)),
			style.Top(float32(topLeft.Y)),
			style.Width(float32(rect.W)),
			style.Height(float32(rect.H)),
			style.Overflow(style.Clip),
			style.Scale(float32(zoom)),
			style.Origin(0, 0),
		).
		HitTest(func(x, y float32, _ ui.Rect) bool {
			return x >= 0 && y >= 0 && float64(x) < rect.W && float64(y) < rect.H
		})
	if s.props.Behavior.ReadOnly {
		box = box.IgnoreInput(true)
	}
	// A wheel or pinch over a marker still pans or zooms the canvas when the
	// marker itself does not use it.
	box.OnScroll(func(ev ui.ScrollEvent) bool {
		at := view.WorldToScreen(graph.Point{
			X: rect.X + float64(ev.X),
			Y: rect.Y + float64(ev.Y),
		})
		return s.scrollAt(at, ev.Mods, ev.DX, ev.DY, ev.Precise)
	}).OnPinch(func(pn ui.Pinch) {
		at := view.WorldToScreen(graph.Point{
			X: rect.X + float64(pn.X),
			Y: rect.Y + float64(pn.Y),
		})
		s.zoomAtPoint(at, float64(pn.Scale))
	})
	box.Children(func() {
		// A popup a marker opens is a layer of its own: build it knowing the
		// viewport scale so that its panel scales with the marker.
		withCanvasPopupScale(s.ctx, zoom, func() { marker.Build(mv) })
	})
}

func (s *NodeEditorState) buildNodeWidgets(n *graph.Node, view graph.Viewport, zoom float64) {
	items := s.props.Style.DefaultWidgets
	if fn, ok := s.props.Style.Widgets[n.Type]; ok {
		items = fn
	}
	if items == nil {
		return
	}
	gm := s.proj.geom[n.ID]
	if gm == nil {
		return
	}
	body := graph.Rect{
		X: gm.rect.X,
		Y: gm.rect.Y + gm.header.H,
		W: gm.rect.W,
		H: gm.rect.H - gm.header.H,
	}
	if body.Empty() {
		return
	}
	nodeView := s.nodeView(n, gm, body)
	widgets := items(nodeView)
	if len(widgets) == 0 {
		return
	}

	at := view.WorldToScreen(graph.Point{X: body.X, Y: body.Y})
	container := ui.Box().
		Key(nodeWidgetKey{node: n.ID}).
		Style(
			style.Position(style.Absolute),
			style.Left(float32(at.X)),
			style.Top(float32(at.Y)),
			style.Width(float32(body.W)),
			style.Height(float32(body.H)),
			style.Overflow(style.Clip),
			style.Scale(float32(zoom)),
			style.Origin(0, 0),
		).
		// Only the declared rects take the pointer; the rest of the body
		// stays the canvas's, so dragging a node by its body still works.
		HitTest(func(x, y float32, _ ui.Rect) bool {
			for _, item := range widgets {
				r := item.Rect
				if r.W > 0 && r.H > 0 && float64(x) >= r.X && float64(x) < r.X+r.W &&
					float64(y) >= r.Y && float64(y) < r.Y+r.H {
					return true
				}
			}
			return false
		})
	// A control that leaves the wheel or a pinch alone still pans and zooms
	// the canvas, as it would over an empty body area.
	container.OnScroll(func(ev ui.ScrollEvent) bool {
		at := view.WorldToScreen(graph.Point{
			X: body.X + float64(ev.X),
			Y: body.Y + float64(ev.Y),
		})
		return s.scrollAt(at, ev.Mods, ev.DX, ev.DY, ev.Precise)
	}).OnPinch(func(pn ui.Pinch) {
		at := view.WorldToScreen(graph.Point{
			X: body.X + float64(pn.X),
			Y: body.Y + float64(pn.Y),
		})
		s.zoomAtPoint(at, float64(pn.Scale))
	})
	container.Children(func() {
		// The controls are scaled with their container; a popup they open is
		// a layer of its own, so build them knowing the scale the panel takes.
		withCanvasPopupScale(s.ctx, zoom, func() {
			for _, item := range widgets {
				s.buildNodeWidget(n, body, nodeView, item, zoom)
			}
		})
	})
}

func (s *NodeEditorState) buildNodeWidget(n *graph.Node, body graph.Rect, nodeView NodeView, item NodeWidget, zoom float64) {
	if item.Build == nil || item.Rect.W <= 0 || item.Rect.H <= 0 {
		return
	}
	if item.Key == "" {
		panic("vlenyui: NodeWidget.Key must not be empty")
	}
	r := item.Rect
	w := NodeWidgetView{
		View:     nodeView,
		Rect:     graph.Rect{X: body.X + r.X, Y: body.Y + r.Y, W: r.W, H: r.H},
		Local:    r,
		Zoom:     zoom,
		ReadOnly: s.props.Behavior.ReadOnly,
		State:    s,
		Graph:    s.active,
	}
	box := ui.Box().
		Key(nodeWidgetKey{node: n.ID, widget: item.Key}).
		Style(style.Position(style.Absolute), style.Left(float32(r.X)), style.Top(float32(r.Y)), style.Width(float32(r.W)), style.Height(float32(r.H)))
	if s.props.Behavior.ReadOnly {
		// The container still forwards the wheel to the canvas; only the
		// controls themselves stop taking input.
		box = box.IgnoreInput(true)
	}
	box.Children(func() { item.Build(w) })
}
