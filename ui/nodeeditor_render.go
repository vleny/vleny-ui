package vlenyui

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	"github.com/vleny/vleny-ui/ui/graph"
)

type nodeEditorTextKey struct {
	text   string
	size   float32
	weight int
	font   string
}

// nodeTextOp is one run of canvas text, placed in world units. drawScene
// paints these after the world transform has ended: scaled text is resampled
// through an affine every frame the zoom changes, while untransformed text
// rasterizes once per size and blits. The zoom reaches it as the size and the
// screen position it is painted at.
type nodeTextOp struct {
	x, y, w float32
	size    float32
	text    string
	col     ui.Color
	rich    bool
}

func (s *NodeEditorState) addText(op nodeTextOp) {
	s.texts = append(s.texts, op)
}

// paintTexts draws an entity's world-placed text at its screen position,
// sized by the zoom.
func (s *NodeEditorState) paintTexts(p *ui.Painter, area ui.Rect, ops []nodeTextOp, zoom float32) {
	for _, op := range ops {
		if op.text == "" {
			continue
		}
		at := s.worldToScreen(graph.Point{X: float64(op.x), Y: float64(op.y)}, area.X, area.Y)
		size := op.size * zoom
		if op.rich {
			p.RichText(float32(at.X), float32(at.Y), op.w*zoom, ui.Span{Text: op.text, Size: size, Color: op.col})
			continue
		}
		p.Text(float32(at.X), float32(at.Y), op.text, size, op.col)
	}
}

// draw paints the scene and then the parts that track the pointer. The graph
// is projected through a world transform, so pan and zoom reach every
// coordinate without rebuilding the model; text is painted outside it.
func (s *NodeEditorState) draw(pl *ui.Painter, r ui.Rect) {
	s.size = graph.Size{W: float64(r.W), H: float64(r.H)}
	if s.tk == nil {
		s.tk = theme.Of(s.ctx)
	}
	if s.active == nil {
		pl.Fill(r, s.tk.Canvas, 0)
		if s.focused {
			pl.FocusRing(r, [4]float32{s.tk.RadiusMD, s.tk.RadiusMD, s.tk.RadiusMD, s.tk.RadiusMD})
		}
		return
	}
	zoom := float32(s.View.Normalized().Zoom)
	s.drawScene(pl, r, zoom)
	s.drawOverlay(pl, r)
	if s.focused {
		rr := [4]float32{s.tk.RadiusMD, s.tk.RadiusMD, s.tk.RadiusMD, s.tk.RadiusMD}
		pl.FocusRing(r, rr)
	}
}

func (s *NodeEditorState) worldTransform(offX, offY, k float32) ui.Transform {
	pan := s.View.Normalized().Pan
	// Scale first, then move: Then applies the receiver first, so the
	// translation is in screen DIPs and is not scaled again. With the pan
	// already scaled by k, a view that had been panned or zoomed drifted.
	return ui.Scaling(k, k).Then(ui.Translation(offX-float32(pan.X)*k, offY-float32(pan.Y)*k))
}

// drawScene paints world-space content. k is the scale from world units to the
// painter's units (screen DIPs, or canvas pixels), so screen-constant widths
// divide by k. Shapes paint inside the world transform; each entity's text
// paints after it, without one.
func (s *NodeEditorState) drawScene(p *ui.Painter, area ui.Rect, k float32) {
	g := s.active
	tk := s.tk
	if g == nil || tk == nil {
		return
	}
	vis := s.View.Visible(s.size)
	low := s.lowDetail()
	world := s.worldTransform(area.X, area.Y, k)
	p.Transform(world, 0, 0, func() {
		p.Fill(uiRect(vis.Inflate(8)), tk.Canvas, 0)
		if !s.props.HideGrid {
			s.drawGrid(p, vis, k, k)
		}
	})
	for _, gr := range g.SortedGroups() {
		s.drawGroup(p, area, gr, k)
	}
	for _, an := range g.SortedAnnotations() {
		if an.Rect.Intersects(vis) {
			s.drawAnnotation(p, area, an, k, low)
		}
	}
	var labels []nodeEdgeLabel
	p.Transform(world, 0, 0, func() {
		labels = s.drawEdges(p, vis, k, k, low)
	})
	s.drawNodes(p, area, vis, k, k, low)
	// Labels sit above nodes so a pill stays readable over a body it crosses.
	for _, l := range labels {
		s.drawEdgeLabel(p, area, l.curve, l.text, k)
	}
}

type nodeEdgeLabel struct {
	curve graph.Curve
	text  string
}

func (s *NodeEditorState) drawGrid(p *ui.Painter, vis graph.Rect, k, zoom float32) {
	step := s.gridSize()
	if step <= 0 {
		return
	}
	for step*float64(zoom) < float64(nodeGridMinSpacing) {
		step *= 2
	}
	x0 := math.Floor(vis.X/step) * step
	y0 := math.Floor(vis.Y/step) * step
	x1 := math.Ceil(vis.Right()/step) * step
	y1 := math.Ceil(vis.Bottom()/step) * step
	cols := int((x1 - x0) / step)
	rows := int((y1 - y0) / step)
	for cols+rows > 4000 {
		step *= 5
		x0 = math.Floor(vis.X/step) * step
		y0 = math.Floor(vis.Y/step) * step
		x1 = math.Ceil(vis.Right()/step) * step
		y1 = math.Ceil(vis.Bottom()/step) * step
		cols = int((x1 - x0) / step)
		rows = int((y1 - y0) / step)
	}
	var path ui.Path
	for x := x0; x <= x1; x += step {
		path.MoveTo(float32(x), float32(vis.Y))
		path.LineTo(float32(x), float32(vis.Bottom()))
	}
	for y := y0; y <= y1; y += step {
		path.MoveTo(float32(vis.X), float32(y))
		path.LineTo(float32(vis.Right()), float32(y))
	}
	p.StrokePath(&path, 1/k, s.tk.BorderHairline.Alpha(0.7))
}

func (s *NodeEditorState) drawGroup(p *ui.Painter, area ui.Rect, gr *graph.Group, k float32) {
	frame := groupFrame(gr)
	if gr == nil || frame.Empty() {
		return
	}
	tk := s.tk
	r := uiRect(frame)
	radius := tk.RadiusLG
	selected := s.Selection.HasGroup(gr.ID)
	fill, border, headerFill := tk.FillSubtle.Alpha(0.45), tk.Border, tk.FillSubtle
	if gr.Collapsed {
		fill = tk.SurfaceRaised
	}
	if tint, ok := s.groupTint(gr); ok {
		// A host's palette key tints the frame and title bar but leaves the
		// text on the theme's own ink, so a pale or dark key stays readable.
		if gr.Collapsed {
			fill, border, headerFill = tint.Alpha(0.22), tint.Alpha(0.72), tint.Alpha(0.34)
		} else {
			fill, border, headerFill = tint.Alpha(0.10), tint.Alpha(0.55), tint.Alpha(0.20)
		}
	}
	headerH := minF(float64(nodeGroupHeader), frame.H)
	header := uiRect(graph.Rect{X: frame.X, Y: frame.Y, W: frame.W, H: headerH})
	headerRadius := [4]float32{radius, radius, 0, 0}
	if gr.Collapsed {
		headerRadius = [4]float32{radius, radius, radius, radius}
	}
	chev := float32(nodeChevronSize)
	cx := float32(frame.X) + chev/2 + 8
	cy := float32(frame.Y + headerH/2)
	var path ui.Path
	if gr.Collapsed {
		path.MoveTo(cx-chev/2, cy-chev/2)
		path.LineTo(cx+chev/2, cy)
		path.LineTo(cx-chev/2, cy+chev/2)
	} else {
		path.MoveTo(cx-chev/2, cy-chev/2)
		path.LineTo(cx+chev/2, cy-chev/2)
		path.LineTo(cx, cy+chev/2)
	}
	p.Transform(s.worldTransform(area.X, area.Y, k), 0, 0, func() {
		p.Fill(r, fill, radius)
		p.Stroke(r, border, radius, 1/k)
		if selected {
			p.Stroke(r, tk.Accent, radius, 2/k)
		}
		p.FillRadii(header, headerRadius, headerFill)
		if !gr.Collapsed {
			p.Line(header.X, header.Y+header.H, header.X+header.W, header.Y+header.H, 1/k, tk.BorderHairline)
		}
		p.StrokePath(&path, 1.4/k, tk.TextSecondary)
	})

	s.texts = s.texts[:0]
	titleSize := float32(nodeMetaSize)
	titleX := float32(frame.X + float64(nodeChevronSize) + 14)
	maxW := float32(frame.W) - (titleX - float32(frame.X)) - 12
	title := s.fitText(p, gr.Title, titleSize, maxW, 500)
	s.addText(nodeTextOp{x: titleX, y: float32(cy) - titleSize*0.62, size: titleSize, text: title, col: tk.TextSecondary})
	if gr.Collapsed {
		count := strconv.Itoa(len(s.active.Members(gr.ID)))
		w := s.measureText(p, count, titleSize, 0)
		s.addText(nodeTextOp{x: float32(frame.Right()) - w - 8, y: float32(cy) - titleSize*0.62, size: titleSize, text: count, col: tk.TextTertiary})
	}
	s.paintTexts(p, area, s.texts, k)
}

// groupTint resolves a group's palette key through the host's GroupColors. The
// editor never interprets the key itself; an unmapped key keeps default chrome.
func (s *NodeEditorState) groupTint(gr *graph.Group) (ui.Color, bool) {
	if gr == nil || gr.Color == "" || s.props.GroupColors == nil {
		return ui.Color{}, false
	}
	c, ok := s.props.GroupColors[gr.Color]
	return c, ok
}

func (s *NodeEditorState) drawAnnotation(p *ui.Painter, area ui.Rect, an *graph.Annotation, k float32, low bool) {
	if an == nil || an.Rect.Empty() {
		return
	}
	tk := s.tk
	r := uiRect(an.Rect)
	selected := s.Selection.HasAnnotation(an.ID)
	p.Transform(s.worldTransform(area.X, area.Y, k), 0, 0, func() {
		p.Fill(r, tk.WarningSubtle, tk.RadiusSM)
		p.Stroke(r, tk.WarningBorder, tk.RadiusSM, 1/k)
		if selected {
			p.Stroke(r, tk.Accent, tk.RadiusSM, 2/k)
		}
	})
	pad := float32(nodeAnnotationPad)
	x := float32(an.Rect.X) + pad
	y := float32(an.Rect.Y) + pad
	w := float32(an.Rect.W) - 2*pad
	if w <= 0 || low {
		return
	}
	s.texts = s.texts[:0]
	s.addText(nodeTextOp{x: x, y: y, w: w, size: float32(nodeMetaSize), text: an.Text, col: tk.TextSecondary, rich: true})
	s.paintTexts(p, area, s.texts, k)
}

// drawEdges paints visible wires and returns the default labels to draw after
// nodes. A custom EdgeRenderer replaces the whole edge, labels included.
func (s *NodeEditorState) drawEdges(p *ui.Painter, vis graph.Rect, k, zoom float32, low bool) []nodeEdgeLabel {
	g := s.active
	if g == nil {
		return nil
	}
	ids := s.edgeGrid.Query(vis)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	var labels []nodeEdgeLabel
	now := p.Now()
	reduce := p.Preferences().ReduceMotion
	moving := false
	for _, id := range ids {
		e := g.Edges[id]
		if e == nil {
			continue
		}
		if s.mode == modeLink && s.link.edge == id {
			continue
		}
		from, to := g.Ports[e.From], g.Ports[e.To]
		if from == nil || to == nil {
			continue
		}
		c, ok := s.curves[id]
		if !ok {
			continue
		}
		view := s.edgeView(e, c, from, to, zoom)
		if s.props.EdgeRenderer != nil {
			if s.props.EdgeLabel != nil && !low {
				view.Label = s.props.EdgeLabel(view)
			}
			s.props.EdgeRenderer(p, view)
			continue
		}
		dash := s.edgeDash(view)
		if reduce {
			dash.Speed = 0
		}
		if edgeDashMoving(dash) {
			moving = true
		}
		if zoom < float32(nodeEdgeLODZoom) {
			s.edgeLine(p, c, k, view.Width, view.Color, dash, now)
			continue
		}
		s.edgePath(p, c, k, view.Width, view.Color, dash, now)
		s.drawArrow(p, c, k, zoom, view.Color)
		if low {
			continue
		}
		if s.props.EdgeLabel != nil {
			view.Label = s.props.EdgeLabel(view)
		}
		if view.Label != "" {
			labels = append(labels, nodeEdgeLabel{curve: c, text: view.Label})
		}
	}
	if moving {
		// The dashes move with the clock; repaint them without rebuilding the
		// view. A reduced-motion window stopped them above, so it asks for none.
		p.AnimationFrameRate(nodeEdgeFlowRate)
	}
	return labels
}

// edgeDash resolves the default wire's dash for one edge.
func (s *NodeEditorState) edgeDash(view EdgeView) EdgeDash {
	if s.props.Dash == nil {
		return EdgeDash{}
	}
	return s.props.Dash(view)
}

// edgeView resolves the state the default wire would draw with, so a custom
// renderer inherits the same colors and widths.
func (s *NodeEditorState) edgeView(e *graph.Edge, c graph.Curve, from, to *graph.Port, zoom float32) EdgeView {
	g := s.active
	selected := s.Selection.HasEdge(e.ID)
	hovered := s.hover.kind == hitEdge && s.hover.edge == e.ID
	active := s.props.Runtime != nil && s.props.Runtime.ActiveEdges[e.ID]
	disabled := false
	var fromNode, toNode *graph.Node
	if from != nil {
		fromNode = g.Nodes[from.Node]
		if fromNode != nil && (fromNode.Disabled || fromNode.Bypassed) {
			disabled = true
		}
	}
	if to != nil {
		toNode = g.Nodes[to.Node]
		if toNode != nil && (toNode.Disabled || toNode.Bypassed) {
			disabled = true
		}
	}
	col := s.portColor(from)
	if !s.isTyped(from) {
		col = s.tk.TextTertiary
	}
	if disabled {
		col = col.Alpha(0.35)
	}
	width := float32(nodeEdgeWidth)
	switch {
	case active:
		col = s.tk.Success
		width = 2.5
	case selected:
		col = s.tk.Accent
		width = 2.6
	case hovered:
		col = s.tk.AccentHover
		width = 2.4
	}
	return EdgeView{
		Edge: e, Curve: c, From: from, To: to, FromNode: fromNode, ToNode: toNode,
		Selected: selected, Hovered: hovered, Active: active, Disabled: disabled,
		Color: col, Width: width, Zoom: float64(zoom), Label: e.Label,
	}
}

// drawEdgeLabel paints a label on an opaque pill slightly above the curve, so
// the wire stays visible and the text stays readable over nodes.
func (s *NodeEditorState) drawEdgeLabel(p *ui.Painter, area ui.Rect, c graph.Curve, text string, k float32) {
	tk := s.tk
	size := float32(nodeMetaSize)
	maxW := float32(nodeEdgeLabelMax) - 2*float32(nodeEdgeLabelPadX)
	if maxW <= 0 {
		return
	}
	text = s.fitText(p, text, size, maxW, 0)
	if text == "" {
		return
	}
	mid := c.At(0.5)
	tw := s.measureText(p, text, size, 0)
	padX, padY := float32(nodeEdgeLabelPadX), float32(nodeEdgeLabelPadY)
	w := tw + 2*padX
	h := size + 2*padY
	cx := float32(mid.X)
	cy := float32(mid.Y) - float32(nodeEdgeLabelGap) - h/2
	r := ui.Rect{X: cx - w/2, Y: cy - h/2, W: w, H: h}
	p.Transform(s.worldTransform(area.X, area.Y, k), 0, 0, func() {
		p.Fill(r, tk.SurfaceOverlay, tk.RadiusSM)
		p.Stroke(r, tk.Border, tk.RadiusSM, 1/k)
	})
	s.texts = s.texts[:0]
	s.addText(nodeTextOp{x: cx - tw/2, y: cy - size*0.62, size: size, text: text, col: tk.TextSecondary})
	s.paintTexts(p, area, s.texts, k)
}

func (s *NodeEditorState) edgePath(p *ui.Painter, c graph.Curve, k, width float32, col ui.Color, dash EdgeDash, now time.Time) {
	var path ui.Path
	path.MoveTo(float32(c.P0.X), float32(c.P0.Y))
	path.CubeTo(float32(c.P1.X), float32(c.P1.Y), float32(c.P2.X), float32(c.P2.Y), float32(c.P3.X), float32(c.P3.Y))
	s.strokeEdgePath(p, &path, k, width, col, dash, now)
}

// edgeLine draws the straight segment an edge collapses to at low zoom.
func (s *NodeEditorState) edgeLine(p *ui.Painter, c graph.Curve, k, width float32, col ui.Color, dash EdgeDash, now time.Time) {
	var path ui.Path
	path.MoveTo(float32(c.P0.X), float32(c.P0.Y))
	path.LineTo(float32(c.P3.X), float32(c.P3.Y))
	s.strokeEdgePath(p, &path, k, width, col, dash, now)
}

// strokeEdgePath strokes an edge path in world units. Dash lengths and phase
// are screen DIPs, so both divide by k to stay constant on screen.
func (s *NodeEditorState) strokeEdgePath(p *ui.Painter, path *ui.Path, k, width float32, col ui.Color, dash EdgeDash, now time.Time) {
	if phase, lengths := s.edgeDashStroke(dash, k, now); lengths != nil {
		path.Dash(phase, lengths...)
	}
	p.StrokePath(path, width/k, col)
}

// edgeDashMoving reports whether a dash asks the editor for animation frames:
// it needs a phase speed and a pattern that can actually be dashed.
func edgeDashMoving(dash EdgeDash) bool {
	if dash.Speed == 0 || len(dash.Pattern) == 0 {
		return false
	}
	for _, v := range dash.Pattern {
		if v <= 0 {
			return false
		}
	}
	return true
}

// edgeDashStroke converts a screen-DIP dash to painter units and computes its
// phase at now. It returns nil lengths for a solid wire. The lengths reuse a
// buffer on the state: Path.Dash copies them, and a moving dash runs this for
// every visible edge on every repaint.
func (s *NodeEditorState) edgeDashStroke(dash EdgeDash, k float32, now time.Time) (float32, []float32) {
	if k <= 0 || len(dash.Pattern) == 0 {
		return 0, nil
	}
	period := 0.0
	for _, v := range dash.Pattern {
		if v <= 0 {
			return 0, nil
		}
		period += float64(v)
	}
	phase := float64(dash.Offset)
	if dash.Speed != 0 {
		phase += float64(dash.Speed) * float64(now.UnixNano()) / 1e9
	}
	phase = math.Mod(phase, period)
	if phase < 0 {
		phase += period
	}
	lengths := s.dashBuf[:0]
	if cap(lengths) < len(dash.Pattern) {
		lengths = make([]float32, 0, len(dash.Pattern))
	}
	for _, v := range dash.Pattern {
		lengths = append(lengths, v/k)
	}
	s.dashBuf = lengths
	return float32(phase) / k, lengths
}

func (s *NodeEditorState) drawArrow(p *ui.Painter, c graph.Curve, k, zoom float32, col ui.Color) {
	prev := c.At(0.94)
	d := c.P3.Sub(prev)
	if d.Length() < 0.001 {
		return
	}
	inv := 1 / d.Length()
	d = d.Mul(inv)
	perp := graph.Point{X: -d.Y, Y: d.X}
	size := 6.0 / float64(zoom)
	tip := c.P3.Sub(d.Mul(2 / float64(zoom)))
	a := tip.Sub(d.Mul(size))
	p1 := a.Add(perp.Mul(size * 0.5))
	p2 := a.Sub(perp.Mul(size * 0.5))
	var path ui.Path
	path.MoveTo(float32(tip.X), float32(tip.Y))
	path.LineTo(float32(p1.X), float32(p1.Y))
	path.LineTo(float32(p2.X), float32(p2.Y))
	path.Close()
	p.FillPath(&path, col)
}

func (s *NodeEditorState) drawNodes(p *ui.Painter, area ui.Rect, vis graph.Rect, k, zoom float32, low bool) {
	g := s.active
	if g == nil {
		return
	}
	ids := s.nodeGrid.Query(vis)
	nodes := make([]*graph.Node, 0, len(ids))
	for _, id := range ids {
		if n := g.Nodes[id]; n != nil {
			if gm := s.geom[id]; gm != nil && !gm.hidden {
				nodes = append(nodes, n)
			}
		}
	}
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].Z != nodes[j].Z {
			return nodes[i].Z < nodes[j].Z
		}
		return nodes[i].ID < nodes[j].ID
	})
	for _, n := range nodes {
		s.drawNode(p, area, n, k, zoom, low)
	}
}

func (s *NodeEditorState) drawNode(p *ui.Painter, area ui.Rect, n *graph.Node, k, zoom float32, low bool) {
	tk := s.tk
	gm := s.geom[n.ID]
	if gm == nil {
		return
	}
	r := gm.rect
	if r.Empty() {
		return
	}
	rect := uiRect(r)
	radius := tk.RadiusLG
	selected := s.Selection.HasNode(n.ID)
	runtime := s.props.Runtime
	active := runtime != nil && (runtime.ActiveNodes[n.ID] || runtime.Current == n.ID)
	failed := runtime != nil && runtime.Errors[n.ID] != ""
	broken := s.nodeSev[n.ID] == graph.Error
	warn := s.nodeSev[n.ID] == graph.Warning

	bodyFill := tk.SurfaceRaised
	headerFill := tk.FillSubtle
	textCol := tk.TextPrimary
	if n.Disabled || n.Bypassed {
		bodyFill = tk.Surface
		headerFill = tk.FillSubtle.Alpha(0.5)
		textCol = tk.TextDisabled
	}
	if n.Placeholder {
		bodyFill = tk.WarningSubtle
	}

	// Title and status marks. The title joins the text painted after the
	// shapes, first so it stays above them.
	s.texts = s.texts[:0]
	titleSize := float32(nodeTitleSize)
	if float32(r.H)*zoom >= float32(nodeLODHeight) {
		maxW := float32(r.W) - 2*float32(nodePaddingX) - 10
		if len(n.Ports) > 0 && n.Collapsed {
			maxW -= 40
		}
		title := s.fitText(p, n.Title, titleSize, maxW, 500)
		s.addText(nodeTextOp{
			x: float32(r.X) + float32(nodePaddingX), y: float32(gm.header.Center().Y) - titleSize*0.62,
			size: titleSize, text: title, col: textCol,
		})
	}

	body := graph.Rect{X: r.X, Y: r.Y + gm.header.H, W: r.W, H: r.H - gm.header.H}
	p.Transform(s.worldTransform(area.X, area.Y, k), 0, 0, func() {
		if float32(r.H)*zoom < float32(nodeLODHeight) {
			p.Fill(rect, bodyFill, radius)
			p.Stroke(rect, tk.Border, radius, 1/k)
			return
		}
		p.Fill(rect, bodyFill, radius)
		header := uiRect(gm.header)
		p.FillRadii(header, [4]float32{radius, radius, 0, 0}, headerFill)
		p.Line(header.X, header.Y+header.H, header.X+header.W, header.Y+header.H, 1/k, tk.BorderHairline)

		if runtime != nil && runtime.Breakpoints[n.ID] {
			s.dot(p, graph.Point{X: r.Right() - 14, Y: gm.header.Center().Y}, 3.5/zoom, tk.Warning, k)
		}
		if s.nodeSev[n.ID] != 0 && s.nodeSev[n.ID] != graph.Info {
			col := tk.Warning
			if s.nodeSev[n.ID] == graph.Error {
				col = tk.Error
			}
			s.dot(p, graph.Point{X: r.Right() - 7, Y: r.Y + 7}, 4/zoom, col, k)
		}

		// Ports before the body, so a custom renderer cannot cover them by
		// accident; their labels are inside the node.
		if !n.Collapsed {
			s.drawPortDots(p, n, gm, k, zoom, !low)
		} else {
			s.drawPortDots(p, n, gm, k, zoom, false)
		}

		if body.W > 0 && body.H > 0 {
			view := s.nodeView(n, gm, body)
			renderer := s.props.DefaultRenderer
			if r, ok := s.props.Renderers[n.Type]; ok && r != nil {
				renderer = r
			}
			if renderer != nil {
				p.Clip(uiRect(body), 0, func() { renderer(p, view) })
			} else if !n.Collapsed {
				s.drawDefaultBody(p, n, view, k, zoom)
			}
		}

		border := tk.Border
		bw := float32(1)
		switch {
		case failed || broken:
			border = tk.Error
			bw = 1.6
		case active:
			border = tk.Success
			bw = 1.6
		case selected:
			border = tk.Accent
			bw = 2
		case warn:
			border = tk.WarningBorder
		}
		p.Stroke(rect, border, radius, bw/k)

		if runtime != nil && runtime.Current == n.ID {
			bar := ui.Rect{X: rect.X + 1, Y: rect.Y + radius, W: 3 / k, H: rect.H - 2*radius}
			if bar.H > 0 {
				p.Fill(bar, tk.Accent, 1.5/k)
			}
		}
	})
	s.paintTexts(p, area, s.texts, zoom)
}

func (s *NodeEditorState) nodeView(n *graph.Node, gm *nodeGeom, body graph.Rect) NodeView {
	g := s.active
	var def *graph.NodeType
	if s.props.Registry != nil {
		def, _ = s.props.Registry.Node(n.Type)
	}
	ports := make([]NodePortView, 0, len(n.Ports))
	for _, pid := range n.Ports {
		p := g.Ports[pid]
		if p == nil {
			continue
		}
		pv := NodePortView{Port: p, Center: gm.ports[pid], Connected: s.connected[pid]}
		if s.props.Runtime != nil {
			if v, ok := s.props.Runtime.PortValues[pid]; ok {
				pv.Value, pv.HasValue = v, true
			}
		}
		ports = append(ports, pv)
	}
	var values map[graph.PortID]any
	if s.props.Runtime != nil && len(s.props.Runtime.PortValues) > 0 {
		sort.Slice(ports, func(i, j int) bool {
			if ports[i].Port.Direction != ports[j].Port.Direction {
				return ports[i].Port.Direction > ports[j].Port.Direction
			}
			return ports[i].Port.Index < ports[j].Port.Index
		})
		for _, pv := range ports {
			if pv.HasValue {
				if values == nil {
					values = map[graph.PortID]any{}
				}
				values[pv.Port.ID] = pv.Value
			}
		}
	}
	return NodeView{
		Node: n, Rect: gm.rect, Header: gm.header, Body: body, Ports: ports,
		Selected: s.Selection.HasNode(n.ID), Collapsed: n.Collapsed,
		Disabled: n.Disabled || n.Bypassed, Placeholder: n.Placeholder,
		Runtime: s.props.Runtime, Labels: s.props.Labels, Type: def, PortValues: values,
		Extra: s.props.Extra,
	}
}

func (s *NodeEditorState) drawPortDots(p *ui.Painter, n *graph.Node, gm *nodeGeom, k, zoom float32, labels bool) {
	g := s.active
	tk := s.tk
	radius := float32(nodePortRadius)
	if float32(radius)*zoom < 2.5 {
		radius = 2.5 / zoom
	}
	ring := float32(nodePortRingWidth) / k
	halfW := float32(gm.rect.W) / 2
	for _, pid := range n.Ports {
		port := g.Ports[pid]
		at, ok := gm.ports[pid]
		if port == nil || !ok {
			continue
		}
		col := s.portColor(port)
		connected := s.connected[pid]
		outline := col
		if !connected {
			outline = tk.BorderStrong
			if port.Required && port.Direction == graph.In {
				outline = tk.WarningBorder
			}
		}
		if portSev := s.portSev[pid]; portSev == graph.Error {
			outline = tk.Error
		}
		if s.portSev[pid] == graph.Warning && port.Required {
			outline = tk.WarningBorder
		}
		if connected {
			p.Fill(uiRect(graph.Rect{X: at.X - float64(radius), Y: at.Y - float64(radius), W: float64(radius * 2), H: float64(radius * 2)}), col, radius)
		} else {
			p.Fill(uiRect(graph.Rect{X: at.X - float64(radius), Y: at.Y - float64(radius), W: float64(radius * 2), H: float64(radius * 2)}), tk.Surface, radius)
		}
		circle := ui.Rect{X: float32(at.X) - radius, Y: float32(at.Y) - radius, W: radius * 2, H: radius * 2}
		p.Stroke(circle, outline, radius, ring)
		if s.hover.kind == hitPort && s.hover.port == pid {
			grow := 3 / zoom
			outer := ui.Rect{X: circle.X - grow, Y: circle.Y - grow, W: circle.W + 2*grow, H: circle.H + 2*grow}
			p.Stroke(outer, tk.Accent, radius+grow, 1.5/k)
		}
		if !labels {
			continue
		}
		label := graph.PortLabel(port)
		size := float32(nodeMetaSize)
		lw := s.measureText(p, label, size, 0)
		max := halfW - float32(nodePaddingX) - 8
		if max < 8 {
			continue
		}
		label = s.fitText(p, label, size, max, 0)
		if label == "" {
			continue
		}
		lw = s.measureText(p, label, size, 0)
		x := float32(gm.rect.X) + float32(nodePaddingX)
		if port.Direction == graph.Out {
			x = float32(gm.rect.Right()) - float32(nodePaddingX) - lw
		}
		colText := tk.TextSecondary
		if n.Disabled || n.Bypassed {
			colText = tk.TextDisabled
		}
		s.addText(nodeTextOp{x: x, y: float32(at.Y) - size*0.62, size: size, text: label, col: colText})
	}
}

func (s *NodeEditorState) drawDefaultBody(p *ui.Painter, n *graph.Node, view NodeView, k, zoom float32) {
	tk := s.tk
	body := view.Body
	x := float32(body.X) + float32(nodeBodyPadding)
	y := float32(body.Y) + float32(nodeBodyPadding)
	w := float32(body.W) - 2*float32(nodeBodyPadding)
	if w <= 0 {
		return
	}
	// Port labels own the rows just below the header. The default body uses
	// only the room a host sized beyond them.
	rows := max(viewRowCount(view.Ports, graph.In), viewRowCount(view.Ports, graph.Out))
	contentTop := body.Y + float64(rows)*float64(nodePortRowHeight) + 4
	if contentTop > float64(y) {
		y = float32(contentTop)
	}
	size := float32(nodeMetaSize)
	if n.Placeholder {
		col := tk.Warning
		cy := float32(body.Center().Y)
		tri := float32(6)
		var path ui.Path
		path.MoveTo(float32(body.Center().X), cy-tri)
		path.LineTo(float32(body.Center().X)+tri, cy+tri)
		path.LineTo(float32(body.Center().X)-tri, cy+tri)
		path.Close()
		p.StrokePath(&path, 1.5/k, col)
		if s.props.Labels.Placeholder != "" {
			s.drawCentered(p, s.props.Labels.Placeholder, body, float32(nodeMetaSize), col)
		}
		return
	}
	if view.Type != nil && !s.props.HideTypeNames && view.Type.Name != "" && view.Type.Name != n.Title && y+size <= float32(body.Bottom()) {
		s.addText(nodeTextOp{x: x, y: y, size: size, text: s.fitText(p, view.Type.Name, size, w, 0), col: tk.TextTertiary})
		y += size * 1.35
	}
	if s.props.Runtime != nil {
		if msg := s.props.Runtime.Errors[n.ID]; msg != "" {
			if y < float32(body.Bottom()) {
				s.addText(nodeTextOp{x: x, y: y, w: w, size: size, text: msg, col: tk.Error, rich: true})
			}
			return
		}
		count := 0
		for _, pv := range view.Ports {
			if !pv.HasValue || count >= 3 {
				continue
			}
			line := graph.PortLabel(pv.Port) + ": " + formatNodeValue(pv.Value, 28)
			if y+size > float32(body.Bottom()) {
				break
			}
			s.addText(nodeTextOp{x: x, y: y, size: size, text: s.fitText(p, line, size, w, 0), col: tk.TextSecondary})
			y += size * 1.25
			count++
		}
	}
}

func viewRowCount(ports []NodePortView, dir graph.Direction) int {
	n := 0
	for _, p := range ports {
		if p.Port != nil && p.Port.Direction == dir {
			n++
		}
	}
	return n
}

func (s *NodeEditorState) drawCentered(p *ui.Painter, text string, body graph.Rect, size float32, col ui.Color) {
	if text == "" {
		return
	}
	fit := s.fitText(p, text, size, float32(body.W)-2*float32(nodeBodyPadding), 0)
	if fit == "" {
		return
	}
	w := s.measureText(p, fit, size, 0)
	s.addText(nodeTextOp{x: float32(body.Center().X) - w/2, y: float32(body.Center().Y) - size*0.62, size: size, text: fit, col: col})
}

func (s *NodeEditorState) dot(p *ui.Painter, at graph.Point, radius float32, col ui.Color, k float32) {
	r := ui.Rect{X: float32(at.X) - radius, Y: float32(at.Y) - radius, W: radius * 2, H: radius * 2}
	p.Fill(r, col, radius)
}

func (s *NodeEditorState) portColor(p *graph.Port) ui.Color {
	if p == nil {
		return s.tk.TextTertiary
	}
	if c, ok := s.props.TypeColors[p.DataType]; ok {
		return c
	}
	if p.DataType == "" || p.DataType == graph.AnyType {
		return s.tk.TextTertiary
	}
	return s.tk.Accent
}

func (s *NodeEditorState) isTyped(p *graph.Port) bool {
	return p != nil && p.DataType != "" && p.DataType != graph.AnyType
}

func (s *NodeEditorState) measureText(p *ui.Painter, text string, size float32, weight int) float32 {
	if text == "" {
		return 0
	}
	key := nodeEditorTextKey{text: text, size: size, weight: weight, font: s.tk.Font}
	if w, ok := s.textWidths[key]; ok {
		return w
	}
	w, _ := p.MeasureText(0, ui.Span{Text: text, Size: size, Weight: weight})
	if len(s.textWidths) > 4096 {
		s.textWidths = map[nodeEditorTextKey]float32{}
	}
	s.textWidths[key] = w
	return w
}

func (s *NodeEditorState) fitText(p *ui.Painter, text string, size, max float32, weight int) string {
	if text == "" || max <= 0 {
		return ""
	}
	if s.measureText(p, text, size, weight) <= max {
		return text
	}
	runes := []rune(text)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		candidate := string(runes[:mid]) + "…"
		if s.measureText(p, candidate, size, weight) <= max {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	if lo == 0 {
		return ""
	}
	return string(runes[:lo]) + "…"
}

func formatNodeValue(v any, max int) string {
	var s string
	switch x := v.(type) {
	case nil:
		return "—"
	case string:
		s = x
	case bool:
		s = strconv.FormatBool(x)
	case float64:
		s = strconv.FormatFloat(x, 'g', -1, 64)
	case float32:
		s = strconv.FormatFloat(float64(x), 'g', -1, 32)
	case int:
		s = strconv.Itoa(x)
	case int64:
		s = strconv.FormatInt(x, 10)
	default:
		s = fmt.Sprint(v)
	}
	runes := []rune(s)
	if len(runes) > max {
		return string(runes[:max]) + "…"
	}
	return s
}

// drawOverlay paints everything that must track a pointer at full frame rate:
// hover, selection outlines, the link preview, guides and the marquee.
func (s *NodeEditorState) drawOverlay(p *ui.Painter, r ui.Rect) {
	tk := s.tk
	g := s.active
	if tk == nil || g == nil {
		return
	}
	ox, oy := r.X, r.Y
	zoom := s.View.Normalized().Zoom

	// Selected entity outlines sit above node and group fills.
	if !s.Selection.Empty() {
		for _, id := range s.Selection.NodeIDs() {
			gm := s.geom[id]
			if gm == nil || gm.hidden {
				continue
			}
			s.outlineRect(p, gm.rect, ox, oy, tk.Accent, 2, tk.RadiusLG)
		}
		for _, id := range s.Selection.GroupIDs() {
			if gr := g.Groups[id]; gr != nil {
				s.outlineRect(p, groupFrame(gr), ox, oy, tk.Accent, 2, tk.RadiusLG)
			}
		}
		for _, id := range s.Selection.AnnotationIDs() {
			if an := g.Annotations[id]; an != nil {
				s.outlineRect(p, an.Rect, ox, oy, tk.Accent, 2, tk.RadiusSM)
			}
		}
	}
	switch s.hover.kind {
	case hitNode:
		if gm := s.geom[s.hover.node]; gm != nil && !gm.hidden {
			s.outlineRect(p, gm.rect, ox, oy, tk.AccentBorder, 1.5, tk.RadiusLG)
		}
	case hitPort:
		if gm := s.geom[s.hover.node]; gm != nil {
			if at, ok := gm.ports[s.hover.port]; ok {
				sp := s.worldToScreen(at, ox, oy)
				radius := float32(nodePortRadius)*float32(zoom) + 2
				if radius < 5 {
					radius = 5
				}
				box := ui.Rect{X: float32(sp.X) - radius, Y: float32(sp.Y) - radius, W: radius * 2, H: radius * 2}
				p.Stroke(box, tk.Accent, radius, 1.5)
			}
		}
	case hitEdge:
		if c, ok := s.curves[s.hover.edge]; ok {
			s.strokeCurveScreen(p, c, ox, oy, tk.AccentHover, 3, false)
		}
	}
	s.drawResizeHandles(p, ox, oy)
	s.drawGroupResizeHandles(p, ox, oy)
	if s.mode == modeNodeDrag && s.dropChangesMembership() {
		// The frame a release would join is outlined before the drop, so a
		// drag across several frames shows the one it will land in.
		if gr := g.Groups[s.drag.drop]; gr != nil {
			s.outlineRect(p, groupFrame(gr), ox, oy, tk.AccentBorder, 2, tk.RadiusLG)
		}
	}
	if s.mode == modeLink {
		if c, ok := s.curves[s.link.edge]; ok && s.link.edge != 0 {
			s.strokeCurveScreen(p, c, ox, oy, tk.TextTertiary.Alpha(0.35), 2, true)
		}
		from := s.link.anchor
		to := s.link.pointer
		if s.link.target != 0 {
			if gm := s.geom[s.link.targetNode]; gm != nil {
				if at, ok := gm.ports[s.link.target]; ok {
					to = at
				}
			}
		}
		col := tk.AccentBorder
		if s.link.target != 0 {
			if s.link.valid {
				col = tk.Success
			} else {
				col = tk.Error
			}
		}
		c := graph.CubicBetween(from, to)
		s.strokeCurveScreen(p, c, ox, oy, col, 2.2, false)
		if s.link.target != 0 {
			if gm := s.geom[s.link.targetNode]; gm != nil {
				if at, ok := gm.ports[s.link.target]; ok {
					sp := s.worldToScreen(at, ox, oy)
					radius := float32(nodePortRadius)*float32(zoom) + 3
					if radius < 6 {
						radius = 6
					}
					box := ui.Rect{X: float32(sp.X) - radius, Y: float32(sp.Y) - radius, W: radius * 2, H: radius * 2}
					p.Stroke(box, col, radius, 2)
				}
			}
		}
	}
	for _, gd := range s.guides {
		if gd.vertical {
			a := s.worldToScreen(graph.Point{X: gd.pos, Y: gd.from}, ox, oy)
			b := s.worldToScreen(graph.Point{X: gd.pos, Y: gd.to}, ox, oy)
			p.Line(float32(a.X), float32(a.Y), float32(b.X), float32(b.Y), 1, tk.AccentBorder)
		} else {
			a := s.worldToScreen(graph.Point{X: gd.from, Y: gd.pos}, ox, oy)
			b := s.worldToScreen(graph.Point{X: gd.to, Y: gd.pos}, ox, oy)
			p.Line(float32(a.X), float32(a.Y), float32(b.X), float32(b.Y), 1, tk.AccentBorder)
		}
	}
	if s.mode == modeMarquee {
		a := s.lastLocal
		b := s.drag.localStart
		ax, ay := float32(a.X), float32(a.Y)
		bx, by := float32(b.X), float32(b.Y)
		mr := ui.Rect{X: nodeMin32(r.X+ax, r.X+bx), Y: nodeMin32(r.Y+ay, r.Y+by), W: nodeAbs32(ax - bx), H: nodeAbs32(ay - by)}
		p.Fill(mr, tk.AccentSubtle, 2)
		p.Stroke(mr, tk.AccentBorder, 2, 1)
	}
	if s.mode == modeGroupRegion {
		a := s.lastLocal
		b := s.gregion.local
		ax, ay := float32(a.X), float32(a.Y)
		bx, by := float32(b.X), float32(b.Y)
		rr := ui.Rect{X: nodeMin32(r.X+ax, r.X+bx), Y: nodeMin32(r.Y+ay, r.Y+by), W: nodeAbs32(ax - bx), H: nodeAbs32(ay - by)}
		p.Fill(rr, tk.AccentSubtle, 2)
		p.Stroke(rr, tk.AccentBorder, 2, 1)
	}
}

func (s *NodeEditorState) outlineRect(p *ui.Painter, r graph.Rect, ox, oy float32, col ui.Color, width float32, radius float32) {
	sr := s.worldRectToScreen(r, ox, oy)
	p.Stroke(sr, col, radius*float32(s.View.Normalized().Zoom), width)
}

func (s *NodeEditorState) strokeCurveScreen(p *ui.Painter, c graph.Curve, ox, oy float32, col ui.Color, width float32, dashed bool) {
	a := s.worldToScreen(c.P0, ox, oy)
	b := s.worldToScreen(c.P1, ox, oy)
	cc := s.worldToScreen(c.P2, ox, oy)
	d := s.worldToScreen(c.P3, ox, oy)
	var path ui.Path
	path.MoveTo(float32(a.X), float32(a.Y))
	path.CubeTo(float32(b.X), float32(b.Y), float32(cc.X), float32(cc.Y), float32(d.X), float32(d.Y))
	if dashed {
		path.Dash(0, 6, 4)
	}
	p.StrokePath(&path, width, col)
}

func (s *NodeEditorState) worldToScreen(at graph.Point, ox, oy float32) graph.Point {
	sp := s.View.WorldToScreen(at)
	return graph.Point{X: float64(ox) + sp.X, Y: float64(oy) + sp.Y}
}

func (s *NodeEditorState) worldRectToScreen(r graph.Rect, ox, oy float32) ui.Rect {
	sr := s.View.WorldRectToScreen(r)
	return ui.Rect{X: ox + float32(sr.X), Y: oy + float32(sr.Y), W: float32(sr.W), H: float32(sr.H)}
}

func uiRect(r graph.Rect) ui.Rect {
	return ui.Rect{X: float32(r.X), Y: float32(r.Y), W: float32(r.W), H: float32(r.H)}
}

func nodeMin32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func nodeAbs32(a float32) float32 {
	if a < 0 {
		return -a
	}
	return a
}
