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
	// TODO(mygo 1.0): .Left(float32(at.X)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Top(float32(at.Y)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Width(float32(body.W)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(float32(body.H)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
	// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	container := ui.Box(s.ctx).
		Key(nodeWidgetKey{node: n.ID}).
		Style(style.Position(style.Absolute), style.Left(float32(at.X)), style.Top(float32(at.Y)), style.Width(float32(body.W)), style.Height(float32(body.H)), style.Overflow(style.Clip)).Scale(float32(zoom), float32(zoom)).
		TransformOrigin(0, 0).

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
		}).
		// A control that leaves the wheel alone still pans and zooms the
		// canvas, as it would over an empty body area.
		HandleInput(func(ev ui.InputEvent) bool {
			// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
			switch ev.Kind {
			case ui.InputScroll, ui.InputZoom:
				at := view.WorldToScreen(graph.Point{
					X: body.X + float64(ev.X),
					Y: body.Y + float64(ev.Y),
				})
				ev.X, ev.Y = float32(at.X), float32(at.Y)
				if ev.Kind == ui.InputScroll {
					ev.DX *= float32(zoom)
					ev.DY *= float32(zoom)
				}
				return s.handleInput(ev)
			}
			return false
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
	// TODO(mygo 1.0): .Left(float32(r.X)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Top(float32(r.Y)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Width(float32(r.W)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(float32(r.H)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box(s.ctx).
		Key(nodeWidgetKey{node: n.ID, widget: item.Key}).
		Style(style.Position(style.Absolute), style.Left(float32(r.X)), style.Top(float32(r.Y)), style.Width(float32(r.W)), style.Height(float32(r.H)))
	if s.props.ReadOnly {
		// The container still forwards the wheel to the canvas; only the
		// controls themselves stop taking input.
		box = box.IgnoreInput(true)
	}
	box.Children(func() { item.Build(s.ctx, w) })
}
