package vlenyui

import (
	"sort"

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
	return nodeWidgetLayoutKey{geomRev: s.geomRev, view: s.View, size: s.size}
}

// widgetMinZoom returns the scale below which inline controls are not built.
func (s *NodeEditorState) widgetMinZoom() float64 {
	if s.props.WidgetMinZoom > 0 {
		return s.props.WidgetMinZoom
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
	if s.props.Widgets == nil && s.props.DefaultWidgets == nil {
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

	ids := s.nodeGrid.Query(view.Visible(s.size))
	nodes := make([]*graph.Node, 0, len(ids))
	for _, id := range ids {
		n := s.active.Nodes[id]
		gm := s.geom[id]
		if n == nil || gm == nil || gm.hidden || n.Collapsed || n.Placeholder {
			continue
		}
		if gm.rect.Empty() || gm.rect.H <= gm.header.H {
			continue
		}
		nodes = append(nodes, n)
	}
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].Z != nodes[j].Z {
			return nodes[i].Z < nodes[j].Z
		}
		return nodes[i].ID < nodes[j].ID
	})
	for _, n := range nodes {
		s.buildNodeWidgets(n, view, zoom)
	}
}

func (s *NodeEditorState) buildNodeWidgets(n *graph.Node, view graph.Viewport, zoom float64) {
	items := s.props.DefaultWidgets
	if fn, ok := s.props.Widgets[n.Type]; ok {
		items = fn
	}
	if items == nil {
		return
	}
	gm := s.geom[n.ID]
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
		return s.scrollAt(at, ev.Mods, ev.DX*float32(zoom), ev.DY*float32(zoom))
	}).OnPinch(func(pn ui.Pinch) {
		at := view.WorldToScreen(graph.Point{
			X: body.X + float64(pn.X),
			Y: body.Y + float64(pn.Y),
		})
		s.zoomAtPoint(at, float64(pn.Scale))
	})
	container.Children(func() {
		for _, item := range widgets {
			s.buildNodeWidget(n, body, nodeView, item, zoom)
		}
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
		ReadOnly: s.props.ReadOnly,
		State:    s,
	}
	box := ui.Box().
		Key(nodeWidgetKey{node: n.ID, widget: item.Key}).
		Style(style.Position(style.Absolute), style.Left(float32(r.X)), style.Top(float32(r.Y)), style.Width(float32(r.W)), style.Height(float32(r.H)))
	if s.props.ReadOnly {
		// The container still forwards the wheel to the canvas; only the
		// controls themselves stop taking input.
		box = box.IgnoreInput(true)
	}
	box.Children(func() { item.Build(w) })
}
