package vlenyui

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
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
	col     style.Color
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
		// Round to whole DIPs so glyphs land on pixel boundaries and avoid
		// subpixel transforms that force per-glyph rasterization.
		x := float32(math.Round(float64(at.X)))
		y := float32(math.Round(float64(at.Y)))
		if op.rich {
			p.RichText(x, y, op.w*zoom, ui.Span{Text: op.text, Style: style.Of(style.FontSize(size), style.TextColor(op.col))})
			continue
		}
		p.Text(p.ShapeText(op.text, style.Of(style.FontSize(size)), 0), x, y, op.col)
	}
}

// draw paints the scene and then the parts that track the pointer. The graph
// is projected through a world transform, so pan and zoom reach every
// coordinate without rebuilding the model; text is painted outside it.
func (s *NodeEditorState) draw(pl *ui.Painter, r ui.Rect) {
	if next := (graph.Size{W: float64(r.W), H: float64(r.H)}); next != s.size {
		s.size = next
		if s.ctx != nil {
			// The first paint learns the viewport; let the next frame place
			// the inline controls that needed it.
			s.ctx.Post(s.invalidate)
		}
	}
	s.sync()
	// The theme may have changed since the view was made.
	s.tk = theme.OfPainter(pl)
	s.drawBackground(pl, r)
	if s.active == nil {
		if s.focused {
			focusVisual(pl, r, s.tk.RadiusMD)
		}
		return
	}
	zoom := float32(s.View.Normalized().Zoom)
	s.drawScene(pl, r, zoom)
	s.drawOverlay(pl, r)
	if s.focused {
		focusVisual(pl, r, s.tk.RadiusMD)
	}
}

// worldTransform maps world units to painter units: scale, then translate,
// with the pan already scaled so a panned view stays put.
func (s *NodeEditorState) worldTransform(offX, offY, k float32) ui.Matrix {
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
	if g == nil || s.tk == nil {
		return
	}
	vis := s.View.Visible(s.size)
	low := s.lowDetail()
	world := s.worldTransform(area.X, area.Y, k)
	for _, gr := range s.proj.groups {
		s.drawGroup(p, area, gr, k)
	}
	for _, an := range s.proj.annotations {
		if an.Rect.Intersects(vis) {
			s.drawAnnotation(p, area, an, k, low)
		}
	}
	var labels []nodeEdgeLabel
	p.Transform(world.Around(0, 0), func() {
		labels = s.drawEdges(p, vis, k, k, low)
	})
	s.drawNodes(p, area, vis, k, k, low)
	p.Transform(world.Around(0, 0), func() {
		// A tie is a tool, not part of a route: it paints over node bodies
		// the wires run under, so it stays visible and matches the hit test
		// that grabs it before the nodes. The preview follows it for the
		// same reason. Labels stay above both.
		s.drawBundles(p, vis, k, k)
		s.drawBundlePreview(p, vis, k, k)
		// The add-anchor button follows the pointer over a wire, so it paints
		// above the graph instead of under a node the wire crosses.
		s.drawAnchorButton(p, k)
	})
	// Labels sit above nodes so a pill stays readable over a body it crosses.
	for _, l := range labels {
		s.drawEdgeLabel(p, area, l.path, l.text, l.at, k)
	}
	// The add-anchor tip paints last: it is a transient hint over everything
	// else, and a label pill on the same wire would otherwise cover it. Its
	// text is screen-sized, so it paints outside the world transform.
	s.drawAnchorTip(p, area)
}

type nodeEdgeLabel struct {
	path graph.Path
	text string
	// at is the point along the route the label pill sits on. A tied edge
	// moves it past the tie, which owns the route's midpoint.
	at float64
}

// drawBackground paints the canvas under the graph. A host renderer owns the
// whole surface; otherwise the built-in fill and pattern draw.
func (s *NodeEditorState) drawBackground(p *ui.Painter, area ui.Rect) {
	if s.tk == nil || area.W <= 0 || area.H <= 0 {
		return
	}
	size := graph.Size{W: float64(area.W), H: float64(area.H)}
	if s.props.Style.BackgroundRenderer != nil {
		view := NodeEditorBackgroundView{
			Area:     area,
			Visible:  s.View.Visible(size),
			View:     s.View,
			Theme:    s.tk,
			GridSize: s.gridSize(),
			Size:     size,
		}
		p.Clip(area, 0, func() { s.props.Style.BackgroundRenderer(p, view) })
		return
	}
	fill := s.tk.Canvas
	if c := s.props.Style.Background.Colors.Fill; c.IsSet() {
		fill = c
	}
	p.Fill(area, fill, 0)
	style := s.backgroundStyle()
	if style == NodeEditorBackgroundNone {
		return
	}
	k := float32(s.View.Normalized().Zoom)
	vis := s.View.Visible(size)
	s.drawBackgroundPattern(p, area, vis, k, style)
}

// drawBackgroundPattern paints one built-in style. It paints in screen space
// instead of under the world transform: the pattern is axis-aligned, so a
// zoom only scales and shifts it, and painting it in screen DIPs keeps a
// hairline one DIP wide at every zoom. Its marks fill rather than stroke,
// which makes no mask: a stroked path over the canvas made one mask as large
// as the viewport, redrawn every frame of a pan, and crowded the mask atlas
// until the frame fell back to the CPU renderer.
func (s *NodeEditorState) drawBackgroundPattern(p *ui.Painter, area ui.Rect, vis graph.Rect, k float32, style NodeEditorBackgroundStyle) {
	marks := style == NodeEditorBackgroundDots || style == NodeEditorBackgroundCross
	step := s.gridStep(vis, k, marks)
	if step <= 0 {
		return
	}
	r := nodeGridRangeFor(vis, step)
	minor, major := s.backgroundColors(style)
	pan := s.View.Normalized().Pan
	ox, oy := area.X-float32(pan.X)*k, area.Y-float32(pan.Y)*k
	sx := func(v float64) float32 { return ox + float32(v)*k }
	sy := func(v float64) float32 { return oy + float32(v)*k }
	switch style {
	case NodeEditorBackgroundNone:
		return
	case NodeEditorBackgroundDots:
		s.drawDots(p, r, sx, sy, minor)
	case NodeEditorBackgroundCross:
		s.drawCrosses(p, r, sx, sy, minor)
	case NodeEditorBackgroundGraphPaper:
		s.drawGraphPaper(p, r, area, sx, sy, minor, major, s.backgroundMajorEvery())
	default:
		s.drawLines(p, r, area, sx, sy, minor)
	}
}

// gridStep keeps the pattern readable and bounded: the world step doubles until
// the screen spacing reaches nodeGridMinSpacing, then grows by five when a view
// would draw more marks than the style's cap.
func (s *NodeEditorState) gridStep(vis graph.Rect, zoom float32, marks bool) float64 {
	step := s.gridSize()
	if step <= 0 {
		return 0
	}
	for step*float64(zoom) < float64(nodeGridMinSpacing) {
		step *= 2
	}
	limit := nodeGridMaxLines
	if marks {
		limit = nodeGridMaxMarks
	}
	for {
		r := nodeGridRangeFor(vis, step)
		n := r.cols + r.rows
		if marks {
			n = r.cols * r.rows
		}
		if n <= limit {
			return step
		}
		step *= 5
	}
}

type nodeGridRange struct {
	x0, y0, x1, y1 float64
	step           float64
	cols, rows     int
}

// nodeGridRangeFor snaps a visible world rect out to whole grid cells, so a
// pattern is anchored to the world origin and does not drift while panning.
func nodeGridRangeFor(vis graph.Rect, step float64) nodeGridRange {
	if step <= 0 {
		return nodeGridRange{}
	}
	x0 := math.Floor(vis.X/step) * step
	y0 := math.Floor(vis.Y/step) * step
	x1 := math.Ceil(vis.Right()/step) * step
	y1 := math.Ceil(vis.Bottom()/step) * step
	return nodeGridRange{
		x0: x0, y0: y0, x1: x1, y1: y1, step: step,
		cols: int(math.Round((x1-x0)/step)) + 1,
		rows: int(math.Round((y1-y0)/step)) + 1,
	}
}

func (s *NodeEditorState) drawLines(p *ui.Painter, r nodeGridRange, area ui.Rect, sx, sy func(float64) float32, col style.Color) {
	// Grid lines are axis-aligned hairlines, so each is a filled rectangle
	// rather than a stroked path: a fill makes no mask, and the whole-canvas
	// mask of a stroked path that changes every frame of a pan crowded the
	// mask atlas and pushed the frame onto the CPU renderer.
	w := float32(1)
	bottom, right := area.Y+area.H, area.X+area.W
	for x := r.x0; x <= r.x1; x += r.step {
		p.Fill(ui.Rect{X: sx(x), Y: area.Y, W: w, H: bottom - area.Y}, col, 0)
	}
	for y := r.y0; y <= r.y1; y += r.step {
		p.Fill(ui.Rect{X: area.X, Y: sy(y), W: right - area.X, H: w}, col, 0)
	}
}

func (s *NodeEditorState) drawDots(p *ui.Painter, r nodeGridRange, sx, sy func(float64) float32, col style.Color) {
	// A dot fills a rounded square of its diameter: a fill is a rectangle op
	// the renderer draws without a mask, where a path of every dot's circle
	// covers the canvas with one mask that a pan draws anew each frame.
	radius := float32(nodeGridDotRadius)
	for x := r.x0; x <= r.x1; x += r.step {
		for y := r.y0; y <= r.y1; y += r.step {
			fx, fy := sx(x), sy(y)
			p.Fill(ui.Rect{X: fx - radius, Y: fy - radius, W: 2 * radius, H: 2 * radius}, col, radius)
		}
	}
}

func (s *NodeEditorState) drawCrosses(p *ui.Painter, r nodeGridRange, sx, sy func(float64) float32, col style.Color) {
	// Each arm is an axis-aligned hairline, so it fills: fills make no mask,
	// and a stroked path over every mark of the canvas crowds the atlas.
	arm := float32(nodeGridCrossArm)
	w := float32(1)
	for x := r.x0; x <= r.x1; x += r.step {
		for y := r.y0; y <= r.y1; y += r.step {
			fx, fy := sx(x), sy(y)
			p.Fill(ui.Rect{X: fx - arm, Y: fy - w/2, W: 2 * arm, H: w}, col, 0)
			p.Fill(ui.Rect{X: fx - w/2, Y: fy - arm, W: w, H: 2 * arm}, col, 0)
		}
	}
}

func (s *NodeEditorState) drawGraphPaper(p *ui.Painter, r nodeGridRange, area ui.Rect, sx, sy func(float64) float32, minor, major style.Color, every int) {
	if every < 1 {
		every = 1
	}
	// Hairlines fill, as drawLines does: a stroked path across the canvas
	// makes a whole-canvas mask that a pan redraws every frame.
	minorW := float32(1)
	bottom, right := area.Y+area.H, area.X+area.W
	for x := r.x0; x <= r.x1; x += r.step {
		p.Fill(ui.Rect{X: sx(x), Y: area.Y, W: minorW, H: bottom - area.Y}, minor, 0)
	}
	for y := r.y0; y <= r.y1; y += r.step {
		p.Fill(ui.Rect{X: area.X, Y: sy(y), W: right - area.X, H: minorW}, minor, 0)
	}
	majorStep := r.step * float64(every)
	majorW := float32(nodeGridMajorWidth)
	for x := math.Ceil(r.x0/majorStep) * majorStep; x <= r.x1; x += majorStep {
		p.Fill(ui.Rect{X: sx(x), Y: area.Y, W: majorW, H: bottom - area.Y}, major, 0)
	}
	for y := math.Ceil(r.y0/majorStep) * majorStep; y <= r.y1; y += majorStep {
		p.Fill(ui.Rect{X: area.X, Y: sy(y), W: right - area.X, H: majorW}, major, 0)
	}
}

// backgroundColors resolves the style's mark colors. A mark covers less of the
// canvas than a line, so dots and crosses take a slightly stronger role than
// the hairline the line styles use.
func (s *NodeEditorState) backgroundColors(style NodeEditorBackgroundStyle) (minor, major style.Color) {
	minor = s.tk.BorderHairline.Alpha(0.7)
	if style == NodeEditorBackgroundDots || style == NodeEditorBackgroundCross {
		minor = s.tk.BorderStrong.Alpha(0.7)
	}
	if c := s.props.Style.Background.Colors.Minor; c.IsSet() {
		minor = c
	}
	major = s.tk.Border.Alpha(0.85)
	if c := s.props.Style.Background.Colors.Major; c.IsSet() {
		major = c
	}
	return minor, major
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
	// The chevron is wide and shallow with round ends, the shape a Lucide
	// chevron has: a square V reads as the letter beside the title. The short
	// side is a fixed share of the long one, so folding keeps the same angle.
	chev := float32(nodeChevronSize)
	short := chev * 0.6
	cx := float32(frame.X) + chev/2 + 8
	cy := float32(frame.Y + headerH/2)
	var path ui.Path
	if gr.Collapsed {
		path.MoveTo(cx-short/2, cy-chev/2)
		path.LineTo(cx+short/2, cy)
		path.LineTo(cx-short/2, cy+chev/2)
	} else {
		path.MoveTo(cx-chev/2, cy-short/2)
		path.LineTo(cx, cy+short/2)
		path.LineTo(cx+chev/2, cy-short/2)
	}
	p.Transform(s.worldTransform(area.X, area.Y, k).Around(0, 0), func() {
		p.Fill(r, fill, radius)
		p.Border(r, border, 1/k, radius)
		if selected {
			p.Border(r, tk.Accent, 2/k, radius)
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
	if s.groupActionShown(gr) {
		zoom := s.View.Normalized().Zoom
		maxW -= (nodeGroupActionSize + nodeGroupActionInset + nodeGroupActionGap) / float32(zoom)
	}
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
func (s *NodeEditorState) groupTint(gr *graph.Group) (style.Color, bool) {
	if gr == nil || gr.Color == "" || s.props.Style.GroupColors == nil {
		return unsetColor, false
	}
	c, ok := s.props.Style.GroupColors[gr.Color]
	return c, ok
}

func (s *NodeEditorState) drawAnnotation(p *ui.Painter, area ui.Rect, an *graph.Annotation, k float32, low bool) {
	if an == nil || an.Rect.Empty() {
		return
	}
	tk := s.tk
	r := uiRect(an.Rect)
	selected := s.Selection.HasAnnotation(an.ID)
	p.Transform(s.worldTransform(area.X, area.Y, k).Around(0, 0), func() {
		p.Fill(r, tk.WarningSubtle, tk.RadiusSM)
		p.Border(r, tk.WarningBorder, 1/k, tk.RadiusSM)
		if selected {
			p.Border(r, tk.Accent, 2/k, tk.RadiusSM)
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

// nodeEdgeFlowRate is how often a moving edge dash repaints: fast enough for
// the pattern to read as travel, and slow enough that a canvas does not pay the
// display's full refresh for a decoration. The window rounds it to a rate the
// display shows evenly.
const nodeEdgeFlowRate float32 = 30

// drawEdges paints visible wires and returns the default labels to draw after
// nodes. A custom EdgeRenderer replaces the whole edge, labels included.
func (s *NodeEditorState) drawEdges(p *ui.Painter, vis graph.Rect, k, zoom float32, low bool) []nodeEdgeLabel {
	g := s.active
	if g == nil {
		return nil
	}
	ids := s.visibleEdgeIDs(vis)
	var labels []nodeEdgeLabel
	now := p.Now()
	reduce := p.Preferences().ReduceMotion
	moving := false
	for _, id := range ids {
		e := g.Edge(id)
		if e == nil || !s.edgeShown(e) {
			continue
		}
		if s.input.mode == modeLink && s.input.link.edge == id {
			continue
		}
		from, to := g.Port(e.From), g.Port(e.To)
		if from == nil || to == nil {
			continue
		}
		path, ok := s.proj.paths[id]
		if !ok {
			continue
		}
		view := s.edgeView(e, path, from, to, zoom)
		if s.props.Style.EdgeRenderer != nil {
			if s.props.Style.EdgeLabel != nil && !low {
				view.Label = s.props.Style.EdgeLabel(view)
			}
			s.props.Style.EdgeRenderer(p, view)
			s.drawEdgePoints(p, e, k, zoom)
			continue
		}
		dash := s.edgeDash(view)
		if reduce {
			dash.Speed = 0
		}
		if edgeDashMoving(dash) {
			moving = true
		}
		hot := s.bundleHot(id)
		if zoom < float32(nodeEdgeLODZoom) {
			// Far out, one straight hop per segment is below a pixel of error.
			pts := s.routeBuf[:0]
			for _, c := range path {
				pts = append(pts, [2]float32{float32(c.P0.X), float32(c.P0.Y)})
			}
			if len(path) > 0 {
				pts = append(pts, [2]float32{float32(path.Last().P3.X), float32(path.Last().P3.Y)})
			}
			s.routeBuf = pts
			if hot {
				p.StrokePolyline(pts, (view.Width+3)/k, s.tk.Accent.Alpha(0.22))
			}
			s.strokeWire(p, pts, k, view.Width, view.Color, dash, now)
			s.drawEdgePoints(p, e, k, zoom)
			continue
		}
		if hot {
			// A soft halo marks every wire untie would release.
			s.edgeRoute(p, path, k, view.Width+3, s.tk.Accent.Alpha(0.22), EdgeDash{}, now)
		}
		s.edgeRoute(p, path, k, view.Width, view.Color, dash, now)
		s.drawArrow(p, path.Last(), k, zoom, view.Color)
		s.drawEdgePoints(p, e, k, zoom)
		if low {
			continue
		}
		if s.props.Style.EdgeLabel != nil {
			view.Label = s.props.Style.EdgeLabel(view)
		}
		if view.Label != "" {
			at := 0.5
			if view.Bundle != nil {
				at = nodeBundleLabelAt
			}
			labels = append(labels, nodeEdgeLabel{path: path, text: view.Label, at: at})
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
	if s.props.Style.Dash == nil {
		return EdgeDash{}
	}
	return s.props.Style.Dash(view)
}

// edgeView resolves the state the default wire would draw with, so a custom
// renderer inherits the same colors and widths.
func (s *NodeEditorState) edgeView(e *graph.Edge, path graph.Path, from, to *graph.Port, zoom float32) EdgeView {
	g := s.active
	var bundle *graph.Bundle
	if lanes := s.proj.bundleLanes[e.ID]; len(lanes) > 0 {
		bundle = g.Bundle(lanes[0].bundle)
	}
	selected := s.Selection.HasEdge(e.ID)
	hovered := s.input.hover.kind == hitEdge && s.input.hover.edge == e.ID ||
		s.input.hover.kind == hitAddAnchor && s.input.hover.edge == e.ID
	active := s.props.Runtime != nil && s.props.Runtime.ActiveEdges[e.ID]
	disabled := false
	var fromNode, toNode *graph.Node
	if from != nil {
		fromNode = g.Node(from.Node)
		if fromNode != nil && (fromNode.Disabled || fromNode.Bypassed) {
			disabled = true
		}
	}
	if to != nil {
		toNode = g.Node(to.Node)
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
		Edge: e, Path: path, From: from, To: to, FromNode: fromNode, ToNode: toNode,
		Bundle: bundle, Selected: selected, Hovered: hovered, Active: active, Disabled: disabled,
		Color: col, Width: width, Zoom: float64(zoom), Label: e.Label,
		Waypoints: append([]graph.Point(nil), e.Points...),
	}
}

// drawEdgeLabel paints a label on an opaque pill slightly above the curve, so
// the wire stays visible and the text stays readable over nodes.
func (s *NodeEditorState) drawEdgeLabel(p *ui.Painter, area ui.Rect, path graph.Path, text string, at float64, k float32) {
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
	mid := path.At(float64(at))
	tw := s.measureText(p, text, size, 0)
	padX, padY := float32(nodeEdgeLabelPadX), float32(nodeEdgeLabelPadY)
	w := tw + 2*padX
	h := size + 2*padY
	cx := float32(mid.X)
	cy := float32(mid.Y) - float32(nodeEdgeLabelGap) - h/2
	r := ui.Rect{X: cx - w/2, Y: cy - h/2, W: w, H: h}
	p.Transform(s.worldTransform(area.X, area.Y, k).Around(0, 0), func() {
		p.Fill(r, tk.SurfaceOverlay, tk.RadiusSM)
		p.Border(r, tk.Border, 1/k, tk.RadiusSM)
	})
	s.texts = s.texts[:0]
	s.addText(nodeTextOp{x: cx - tw/2, y: cy - size*0.62, size: size, text: text, col: tk.TextSecondary})
	s.paintTexts(p, area, s.texts, k)
}

// edgeRoute strokes a whole wire route with the edge's dash. A tied wire is
// several cubics, so the dash runs across the joints instead of restarting.
// Points are in world units; the dash lengths in screen DIPs divide by k.
func (s *NodeEditorState) edgeRoute(p *ui.Painter, route graph.Path, k, width float32, col style.Color, dash EdgeDash, now time.Time) {
	pts := s.flattenRoute(route, 0.35/float64(k))
	s.strokeWire(p, pts, k, width, col, dash, now)
}

// strokeWire strokes a world-space polyline. Without a dash it goes through
// StrokePolyline, which draws an opaque line as capsules on a GPU without a
// mask: a wire redrawn every frame of a pan or zoom then costs no mask atlas
// room, where a stroked path made a large mask per wire and crowded the
// atlas until the frame fell back to the CPU renderer. A dashed wire needs
// the mask, so it strokes a path built from the points.
func (s *NodeEditorState) strokeWire(p *ui.Painter, pts [][2]float32, k, width float32, col style.Color, dash EdgeDash, now time.Time) {
	phase, lengths := s.edgeDashStroke(dash, k, now)
	if lengths == nil {
		p.StrokePolyline(pts, width/k, col)
		return
	}
	var path ui.Path
	for i, pt := range pts {
		if i == 0 {
			path.MoveTo(pt[0], pt[1])
			continue
		}
		path.LineTo(pt[0], pt[1])
	}
	path.Dash(phase, lengths...)
	p.StrokePath(&path, width/k, col)
}

// flattenRoute returns route as a polyline in world units, each cubic
// subdivided until it strays no more than tol from its chord. routeBuf is
// reused between wires: StrokePolyline copies the points it is given.
func (s *NodeEditorState) flattenRoute(route graph.Path, tol float64) [][2]float32 {
	pts := s.routeBuf[:0]
	for _, c := range route {
		pts = append(pts, [2]float32{float32(c.P0.X), float32(c.P0.Y)})
		pts = appendCubic(pts, c, tol, 0)
	}
	s.routeBuf = pts
	return pts
}

// appendCubic appends the points of c after its start, splitting it in two
// while its control points stray from its chord by more than tol.
func appendCubic(pts [][2]float32, c graph.Curve, tol float64, depth int) [][2]float32 {
	end := [2]float32{float32(c.P3.X), float32(c.P3.Y)}
	if depth >= 10 || cubicFlat(c, tol) {
		return append(pts, end)
	}
	// de Casteljau at t = 1/2.
	a := lerpPoint(c.P0, c.P1)
	b := lerpPoint(c.P1, c.P2)
	cc := lerpPoint(c.P2, c.P3)
	d := lerpPoint(a, b)
	e := lerpPoint(b, cc)
	m := lerpPoint(d, e)
	pts = appendCubic(pts, graph.Curve{P0: c.P0, P1: a, P2: d, P3: m}, tol, depth+1)
	return appendCubic(pts, graph.Curve{P0: m, P1: e, P2: cc, P3: c.P3}, tol, depth+1)
}

func lerpPoint(a, b graph.Point) graph.Point {
	return graph.Point{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
}

// cubicFlat reports whether both control points of c lie within tol of the
// chord from its start to its end.
func cubicFlat(c graph.Curve, tol float64) bool {
	return pointChordDistance(c.P1, c.P0, c.P3) <= tol && pointChordDistance(c.P2, c.P0, c.P3) <= tol
}

// pointChordDistance returns how far p lies from the segment from a to b.
func pointChordDistance(p, a, b graph.Point) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	length := math.Hypot(dx, dy)
	if length == 0 {
		return math.Hypot(p.X-a.X, p.Y-a.Y)
	}
	return math.Abs((p.X-a.X)*dy-(p.Y-a.Y)*dx) / length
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

// drawEdgePoints paints a wire's waypoints as screen-sized diamond handles.
// The diamond reads as a route handle rather than another round port, and its
// opaque fill lifts it off the wire. They are editing handles, so an
// EdgeRenderer does not replace them.
func (s *NodeEditorState) drawEdgePoints(p *ui.Painter, e *graph.Edge, k, zoom float32) {
	if e == nil || len(e.Points) == 0 || s.tk == nil {
		return
	}
	d := float32(nodeRerouteHalf) / zoom
	route, routed := s.proj.paths[e.ID]
	tol := float64(nodeRerouteHalf) / float64(zoom)
	ring := float32(nodeRerouteRingWidth) / k
	var path ui.Path
	for i, at := range e.Points {
		// A custom route may not pass through the stored points; a handle
		// floating off its wire would only offer a drag that changes nothing.
		if routed && !pathPasses(route, at, tol) {
			continue
		}
		active := s.input.mode == modeRerouteDrag && s.input.drag.edge == e.ID && s.input.drag.point == i
		hovered := s.input.hover.kind == hitReroute && s.input.hover.edge == e.ID && s.input.hover.point == i
		fill := s.tk.SurfaceOverlay
		if active || hovered {
			fill = s.tk.Accent
		}
		cx, cy := float32(at.X), float32(at.Y)
		path.Reset()
		path.MoveTo(cx, cy-d)
		path.LineTo(cx+d, cy)
		path.LineTo(cx, cy+d)
		path.LineTo(cx-d, cy)
		path.Close()
		p.FillPath(&path, fill)
		p.StrokePath(&path, ring, s.tk.Accent)
	}
}

func (s *NodeEditorState) drawArrow(p *ui.Painter, c graph.Curve, k, zoom float32, col style.Color) {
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
	for _, n := range s.visibleNodes(vis) {
		s.drawNode(p, area, n, k, zoom, low)
	}
}

// bundleHot reports whether an edge belongs to a tie the user selected, is
// pointing at, or would lose when untie runs on the selected wires.
func (s *NodeEditorState) bundleHot(id graph.EdgeID) bool {
	if s.input.hover.kind == hitBundle {
		for _, lane := range s.proj.bundleLanes[id] {
			if lane.bundle == s.input.hover.bundle {
				return true
			}
		}
	}
	for _, lane := range s.proj.bundleLanes[id] {
		b := s.active.Bundle(lane.bundle)
		if b == nil {
			continue
		}
		if s.Selection.HasBundle(b.ID) || s.bundleWouldUntie(b) {
			return true
		}
	}
	return false
}

// bundleWouldUntie reports whether unbundling the selection would remove b:
// no tie is selected, and a selected wire runs through it.
func (s *NodeEditorState) bundleWouldUntie(b *graph.Bundle) bool {
	if b == nil || s.Selection.Bundles.Len() > 0 {
		return false
	}
	for _, id := range b.Edges {
		if s.Selection.Edges.Has(id) {
			return true
		}
	}
	return false
}

// bundleVisible reports whether any member wire still has a route; a tie on
// hidden wires has nothing to cinch and stays off the canvas.
func (s *NodeEditorState) bundleVisible(b *graph.Bundle) bool {
	for _, id := range b.Edges {
		if _, ok := s.proj.paths[id]; ok {
			return true
		}
	}
	return false
}

// bundleHalfWorld is the band's half length in world units for a tie with n
// members: wide enough for every lane, and at least a few screen pixels at
// this zoom.
func bundleHalfWorld(n int, zoom float64) float64 {
	half := float64(nodeBundleHalf)
	if n > 1 {
		if spread := float64(n-1)*float64(nodeBundleLane)/2 + 1.5; spread > half {
			half = spread
		}
	}
	if half*zoom < 8 {
		half = 8 / zoom
	}
	return half
}

// bundleThickWorld is the band's thickness in world units, with the same
// screen minimum.
func bundleThickWorld(zoom float64) float64 {
	thick := float64(nodeBundleThick)
	if thick*zoom < 4 {
		thick = 4 / zoom
	}
	return thick
}

// bundleTailWorld is how far the head and its trimmed stub reach past the
// band, with a screen minimum; it bounds the hit area, not the drawn tail.
func bundleTailWorld(zoom float64) float64 {
	tail := float64(nodeBundleTail)
	if tail*zoom < 4 {
		tail = 4 / zoom
	}
	return tail
}

// drawBundlePreview shows the tie a shortcut would add for the selected
// wires. Each wire is drawn as the ghost of the route the tie would give it:
// port, the lanes of ties it already crosses, its new lane and its waypoints
// in travel order, port. The band itself is a dashed outline, so the mark reads
// as not yet real while the funnel shows exactly which wires are grouped and in
// what order. A selection that repeats an existing tie at the same anchor gets
// no preview: the shortcut selects that tie instead, and the ties that untie
// would remove are ringed.
func (s *NodeEditorState) drawBundlePreview(p *ui.Painter, vis graph.Rect, k, zoom float32) {
	if s.props.Behavior.ReadOnly || len(s.Selection.BundleIDs()) > 0 {
		return
	}
	ids := s.Selection.EdgeIDs()
	if len(ids) < 2 {
		return
	}
	at, ok := s.bundleAnchor(ids)
	if !ok || !vis.Inflate(24).Contains(at) {
		return
	}
	if s.bundleCoversAt(ids, at) != nil {
		return
	}
	// Lay the new tie out together with the ties these wires already cross, so
	// the ghost takes the lanes and band directions the shortcut will leave
	// behind: a neighbour reads its run from the new anchor, not the old one.
	pending := &graph.Bundle{At: at, Edges: ids}
	touching := make([]*graph.Bundle, 0, 2)
	seen := make(map[graph.BundleID]bool, 2)
	for _, id := range ids {
		for _, b := range s.active.BundlesOfEdge(id) {
			if b == nil || seen[b.ID] {
				continue
			}
			seen[b.ID] = true
			touching = append(touching, b)
		}
	}
	dirs := make(map[graph.BundleID]graph.Point, len(touching)+1)
	lanes := make(map[graph.EdgeID][]nodeLane, len(ids))
	for _, b := range touching {
		s.layoutTie(s.active, b, pending, dirs, lanes)
	}
	s.layoutTie(s.active, pending, nil, dirs, lanes)
	flow := dirs[pending.ID]

	type previewWire struct {
		id       graph.EdgeID
		from, to graph.Point
		points   []graph.Point
	}
	wires := make([]previewWire, 0, len(ids))
	for _, id := range ids {
		e := s.active.Edge(id)
		if e == nil {
			continue
		}
		from, to, ok := s.edgePortPoints(e)
		if !ok {
			continue
		}
		wires = append(wires, previewWire{id: id, from: from, to: to, points: e.Points})
	}
	if len(wires) == 0 {
		return
	}
	col := s.tk.Accent
	straight := s.props.Behavior.EdgeStyle == NodeEditorEdgeStraight
	for _, w := range wires {
		along := graph.Point{X: 1}
		if w.to.X < w.from.X {
			along = graph.Point{X: -1}
		}
		// Route the ghost the way the tie will: its new lane, the lanes of
		// ties it already crosses and its waypoints merge in travel order, so
		// a wire that is tied elsewhere and bent keeps both.
		ghost := s.edgePathThrough(
			w.from, w.to, along, along, w.to.Sub(w.from),
			lanes[w.id], w.points, straight,
		)
		s.strokePathDashed(p, ghost, k, zoom, 1.6, col.Alpha(0.5))
	}

	half := float32(bundleHalfWorld(len(wires), float64(zoom)))
	thick := float32(bundleThickWorld(float64(zoom)))
	angle := math.Atan2(flow.Y, flow.X) + math.Pi/2
	tr := ui.Translation(-float32(at.X), -float32(at.Y)).
		Then(ui.Rotation(float32(angle * 180 / math.Pi))).
		Then(ui.Translation(float32(at.X), float32(at.Y)))
	p.Transform(tr.Around(0, 0), func() {
		cx, cy := float32(at.X), float32(at.Y)
		var band ui.Path
		band.MoveTo(cx-half, cy-thick/2)
		band.LineTo(cx+half, cy-thick/2)
		band.LineTo(cx+half, cy+thick/2)
		band.LineTo(cx-half, cy+thick/2)
		band.Close()
		band.Dash(0, 5/zoom, 3/zoom)
		p.StrokePath(&band, 1.5/k, col.Alpha(0.8))
	})
}

// strokePathDashed draws a world-space route with a dashed stroke. Dash
// lengths shrink with zoom so the pattern keeps its screen size.
func (s *NodeEditorState) strokePathDashed(p *ui.Painter, path graph.Path, k, zoom, width float32, col style.Color) {
	var draw ui.Path
	started := false
	for _, c := range path {
		if !started {
			draw.MoveTo(float32(c.P0.X), float32(c.P0.Y))
			started = true
		}
		draw.CubeTo(float32(c.P1.X), float32(c.P1.Y), float32(c.P2.X), float32(c.P2.Y), float32(c.P3.X), float32(c.P3.Y))
	}
	draw.Dash(0, 5/zoom, 4/zoom)
	p.StrokePath(&draw, width/k, col)
}

// drawBundles paints each tie over the wires it cinches, and over node bodies
// those wires may run under, so the convergence reads as one bundle and a tie
// stays grabbable where the hit test finds it. The band, its head and its tail
// are a zip tie seen from above; the long axis crosses the average flow of the
// member edges.
func (s *NodeEditorState) drawBundles(p *ui.Painter, vis graph.Rect, k, zoom float32) {
	g := s.active
	if g == nil {
		return
	}
	for _, b := range s.proj.bundles {
		if b == nil {
			continue
		}
		if !s.bundleVisible(b) || !s.bundleShown(b) || !vis.Inflate(24).Contains(b.At) {
			continue
		}
		selected := s.Selection.HasBundle(b.ID)
		hovered := s.input.hover.kind == hitBundle && s.input.hover.bundle == b.ID
		s.drawBundle(p, b, k, zoom, selected, hovered, s.bundleWouldUntie(b))
	}
}

func (s *NodeEditorState) drawBundle(p *ui.Painter, b *graph.Bundle, k, zoom float32, selected, hovered, removable bool) {
	tk := s.tk
	half := float32(bundleHalfWorld(len(b.Edges), float64(zoom)))
	thick := float32(bundleThickWorld(float64(zoom)))

	dir := s.proj.bundleDir[b.ID]
	if dir.Length() < 0.001 {
		dir = graph.Point{X: 1}
	}
	angle := math.Atan2(dir.Y, dir.X) + math.Pi/2
	tr := ui.Translation(-float32(b.At.X), -float32(b.At.Y)).
		Then(ui.Rotation(float32(angle * 180 / math.Pi))).
		Then(ui.Translation(float32(b.At.X), float32(b.At.Y)))
	// The band is a tool, not a surface: a neutral fill reads on both
	// appearances where a surface color would melt into the background. The
	// head and tail take the text color as the tie's dark plastic; on the dark
	// appearance one step down keeps the tie from becoming the brightest thing
	// on the canvas. Selection repaints the whole tie in the accent.
	bandColor, headColor := tk.TextSecondary, tk.TextPrimary
	if tk.Dark {
		bandColor, headColor = tk.TextTertiary, tk.TextSecondary
	}
	switch {
	case selected:
		bandColor, headColor = tk.Accent, tk.Accent
	case removable:
		// The tie goes if untie runs, so say so louder than a hover does.
		bandColor, headColor = tk.Accent.Alpha(0.85), tk.Accent.Alpha(0.85)
	case hovered:
		bandColor, headColor = tk.AccentHover, tk.AccentHover
	}
	p.Transform(tr.Around(0, 0), func() {
		cx, cy := float32(b.At.X), float32(b.At.Y)
		band := ui.Rect{X: cx - half, Y: cy - thick/2, W: 2 * half, H: thick}
		p.Fill(band, bandColor, thick/2)
		// The head is the pawl block: about 1.6 strap widths square, raised
		// over the band, with the slot the strap threads through.
		headRect := ui.Rect{X: cx + half - thick*0.8, Y: cy - thick*0.75, W: thick * 1.6, H: thick * 1.5}
		p.Fill(headRect, headColor, thick*0.35)
		var slot ui.Path
		slot.MoveTo(cx+half+thick*0.35, cy-thick*0.45)
		slot.LineTo(cx+half+thick*0.35, cy+thick*0.45)
		p.StrokePath(&slot, 1.2/k, bandColor)
		// A trimmed tail is a short cut stub as wide as the strap and square
		// at the end, not a thin whip: proper trims leave almost nothing.
		stub := ui.Rect{X: cx + half + thick*0.8, Y: cy - thick/2, W: thick * 0.5, H: thick}
		p.Fill(stub, headColor, thick*0.1)
	})
}

func (s *NodeEditorState) drawNode(p *ui.Painter, area ui.Rect, n *graph.Node, k, zoom float32, low bool) {
	tk := s.tk
	gm := s.proj.geom[n.ID]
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
	broken := s.proj.nodeSev[n.ID] == graph.Error
	warn := s.proj.nodeSev[n.ID] == graph.Warning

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
	view := s.nodeView(n, gm, body)
	p.Transform(s.worldTransform(area.X, area.Y, k).Around(0, 0), func() {
		if float32(r.H)*zoom < float32(nodeLODHeight) {
			p.Fill(rect, bodyFill, radius)
			p.Border(rect, tk.Border, 1/k, radius)
			return
		}
		p.Fill(rect, bodyFill, radius)
		header := uiRect(gm.header)
		p.FillRadii(header, [4]float32{radius, radius, 0, 0}, headerFill)
		p.Line(header.X, header.Y+header.H, header.X+header.W, header.Y+header.H, 1/k, tk.BorderHairline)

		if runtime != nil && runtime.Breakpoints[n.ID] {
			s.dot(p, graph.Point{X: r.Right() - 14, Y: gm.header.Center().Y}, 3.5/zoom, tk.Warning, k)
		}
		if s.proj.nodeSev[n.ID] != 0 && s.proj.nodeSev[n.ID] != graph.Info {
			col := tk.Warning
			if s.proj.nodeSev[n.ID] == graph.Error {
				col = tk.Error
			}
			s.dot(p, graph.Point{X: r.Right() - 7, Y: r.Y + 7}, 4/zoom, col, k)
		}

		// The frame goes down before the ports. A port sits on the node's edge,
		// so a frame painted after it draws a hairline through the dot.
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
		p.Border(rect, border, bw/k, radius)

		// Ports before the body, so a custom renderer cannot cover them by
		// accident; their labels are inside the node. A selected node's dots
		// wait for the overlay, whose selection outline runs along the edge
		// they sit on and would cut through them.
		if !n.Collapsed && !low {
			s.drawPortLabels(p, n, gm)
		}
		if !selected {
			s.drawPortShapes(p, n, gm, k, zoom)
		}

		if body.W > 0 && body.H > 0 {
			renderer := s.props.Style.DefaultRenderer
			if r, ok := s.props.Style.Renderers[n.Type]; ok && r != nil {
				renderer = r
			}
			if renderer != nil {
				p.Clip(uiRect(body), 0, func() { renderer(p, view) })
			} else if !n.Collapsed {
				s.drawDefaultBody(p, n, view, k, zoom)
			}
		}

		if runtime != nil && runtime.Current == n.ID {
			bar := ui.Rect{X: rect.X + 1, Y: rect.Y + radius, W: 3 / k, H: rect.H - 2*radius}
			if bar.H > 0 {
				p.Fill(bar, tk.Accent, 1.5/k)
			}
		}
		decorator := s.props.Style.DefaultDecorator
		if d, ok := s.props.Style.Decorators[n.Type]; ok && d != nil {
			decorator = d
		}
		if decorator != nil {
			decorator(p, view)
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
		p := g.Port(pid)
		if p == nil {
			continue
		}
		pv := NodePortView{
			Port: p, Center: gm.ports[pid], Connected: s.proj.connected[pid],
			Color:   s.portColor(p),
			Hovered: s.input.hover.kind == hitPort && s.input.hover.port == pid,
		}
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

// drawPortShapes paints each port's dot and outline, and the hover halo. It
// draws in world units, so radius and stroke divide by the world scale to stay
// constant on screen.
func (s *NodeEditorState) drawPortShapes(p *ui.Painter, n *graph.Node, gm *nodeGeom, k, zoom float32) {
	g := s.active
	tk := s.tk
	radius := float32(nodePortRadius)
	if float32(radius)*zoom < 2.5 {
		radius = 2.5 / zoom
	}
	ring := float32(nodePortRingWidth) / k
	for _, pid := range n.Ports {
		port := g.Port(pid)
		at, ok := gm.ports[pid]
		if port == nil || !ok {
			continue
		}
		col := s.portColor(port)
		connected := s.proj.connected[pid]
		outline := col
		if !connected {
			outline = tk.BorderStrong
			if port.Required && port.Direction == graph.In {
				outline = tk.WarningBorder
			}
		}
		if portSev := s.proj.portSev[pid]; portSev == graph.Error {
			outline = tk.Error
		}
		if s.proj.portSev[pid] == graph.Warning && port.Required {
			outline = tk.WarningBorder
		}
		circle := ui.Rect{X: float32(at.X) - radius, Y: float32(at.Y) - radius, W: radius * 2, H: radius * 2}
		// A hovered port glows, rather than growing a separated ring. A ring's
		// gap shows whatever is behind it — the wire the port already carries,
		// or the node's own edge — so the circle reads as a broken crescent.
		// A filled halo has no gap and stays even on every backdrop.
		if s.input.hover.kind == hitPort && s.input.hover.port == pid && !s.props.Behavior.ReadOnly {
			grow := 3 / zoom
			halo := ui.Rect{X: circle.X - grow, Y: circle.Y - grow, W: circle.W + 2*grow, H: circle.H + 2*grow}
			p.Fill(halo, tk.AccentBorder, radius+grow)
		}
		if connected {
			p.Fill(circle, col, radius)
		} else {
			p.Fill(circle, tk.Surface, radius)
		}
		p.Border(circle, outline, ring, radius)
	}
}

// drawPortLabels places each port's label inside the node, beside its dot.
func (s *NodeEditorState) drawPortLabels(p *ui.Painter, n *graph.Node, gm *nodeGeom) {
	g := s.active
	tk := s.tk
	halfW := float32(gm.rect.W) / 2
	for _, pid := range n.Ports {
		port := g.Port(pid)
		at, ok := gm.ports[pid]
		if port == nil || !ok {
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
	if view.Type != nil && !s.props.Style.HideTypeNames && view.Type.Name != "" && view.Type.Name != n.Title && y+size <= float32(body.Bottom()) {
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

func (s *NodeEditorState) drawCentered(p *ui.Painter, text string, body graph.Rect, size float32, col style.Color) {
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

func (s *NodeEditorState) dot(p *ui.Painter, at graph.Point, radius float32, col style.Color, k float32) {
	r := ui.Rect{X: float32(at.X) - radius, Y: float32(at.Y) - radius, W: radius * 2, H: radius * 2}
	p.Fill(r, col, radius)
}

func (s *NodeEditorState) portColor(p *graph.Port) style.Color {
	if p == nil {
		return s.tk.TextTertiary
	}
	if c, ok := s.props.Style.TypeColors[p.DataType]; ok {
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
	w := p.ShapeText(text, style.Of(style.FontSize(size), style.FontWeight(style.Weight(weight))), 0).Width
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
			gm := s.proj.geom[id]
			if gm == nil || gm.hidden {
				continue
			}
			s.outlineRect(p, gm.rect, ox, oy, tk.Accent, 2, tk.RadiusLG)
		}
		for _, id := range s.Selection.GroupIDs() {
			if gr := g.Group(id); gr != nil {
				s.outlineRect(p, groupFrame(gr), ox, oy, tk.Accent, 2, tk.RadiusLG)
			}
		}
		for _, id := range s.Selection.AnnotationIDs() {
			if an := g.Annotation(id); an != nil {
				s.outlineRect(p, an.Rect, ox, oy, tk.Accent, 2, tk.RadiusSM)
			}
		}
	}
	switch s.input.hover.kind {
	case hitNode:
		if gm := s.proj.geom[s.input.hover.node]; gm != nil && !gm.hidden {
			s.outlineRect(p, gm.rect, ox, oy, tk.AccentBorder, 1.5, tk.RadiusLG)
		}
	case hitEdge, hitAddAnchor:
		if path, ok := s.proj.paths[s.input.hover.edge]; ok {
			s.strokePathScreen(p, path, ox, oy, tk.AccentHover, 3, false)
		}
	}
	// A selected node's dots paint after the outlines above: a port sits on the
	// edge those outlines run along, so drawn with the node it would carry a
	// stripe through its middle. Nodes too small to show their ports skip this
	// pass, as they do the node pass.
	if !s.Selection.Empty() {
		k := float32(zoom)
		p.Transform(s.worldTransform(ox, oy, k).Around(0, 0), func() {
			for _, id := range s.Selection.NodeIDs() {
				gm := s.proj.geom[id]
				n := g.Node(id)
				if gm == nil || gm.hidden || n == nil || float32(gm.rect.H)*k < float32(nodeLODHeight) {
					continue
				}
				s.drawPortShapes(p, n, gm, k, k)
			}
		})
	}
	s.drawResizeHandles(p, ox, oy)
	s.drawGroupResizeHandles(p, ox, oy)
	s.drawAnnotationResizeHandles(p, ox, oy)
	if s.input.mode == modeDrag && len(s.input.drag.groups) == 0 && s.dropChangesMembership() {
		// The frame a release would join is outlined before the drop, so a
		// drag across several frames shows the one it will land in.
		if gr := g.Group(s.input.drag.drop); gr != nil {
			s.outlineRect(p, groupFrame(gr), ox, oy, tk.AccentBorder, 2, tk.RadiusLG)
		}
	}
	if s.input.mode == modeLink {
		if path, ok := s.proj.paths[s.input.link.edge]; ok && s.input.link.edge != 0 {
			s.strokePathScreen(p, path, ox, oy, tk.TextTertiary.Alpha(0.35), 2, true)
		}
		from := s.input.link.anchor
		to := s.input.link.pointer
		if s.input.link.target != 0 {
			if gm := s.proj.geom[s.input.link.targetNode]; gm != nil {
				if at, ok := gm.ports[s.input.link.target]; ok {
					to = at
				}
			}
		}
		col := tk.AccentBorder
		if s.input.link.target != 0 {
			if s.input.link.valid {
				col = tk.Success
			} else {
				col = tk.Error
			}
		}
		c := s.linkPreviewCurve(from, to, s.input.link.target)
		s.strokeCurveScreen(p, c, ox, oy, col, 2.2, false)
		if s.input.link.target != 0 {
			if gm := s.proj.geom[s.input.link.targetNode]; gm != nil {
				if at, ok := gm.ports[s.input.link.target]; ok {
					sp := s.worldToScreen(at, ox, oy)
					radius := float32(nodePortRadius)*float32(zoom) + 3
					if radius < 6 {
						radius = 6
					}
					box := ui.Rect{X: float32(sp.X) - radius, Y: float32(sp.Y) - radius, W: radius * 2, H: radius * 2}
					p.Border(box, col, 2, radius)
				}
			}
		}
	}
	for _, gd := range s.input.guides {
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
	if s.input.mode == modeMarquee {
		a := s.input.lastLocal
		b := s.input.drag.localStart
		ax, ay := float32(a.X), float32(a.Y)
		bx, by := float32(b.X), float32(b.Y)
		mr := ui.Rect{X: nodeMin32(r.X+ax, r.X+bx), Y: nodeMin32(r.Y+ay, r.Y+by), W: nodeAbs32(ax - bx), H: nodeAbs32(ay - by)}
		// The box follows the drag's meaning. Left to right is a window
		// selection that takes only what it encloses, and keeps the accent of
		// every other selection mark. Right to left is a crossing selection
		// that takes what it touches, and turns green and dashed the way CAD
		// tools mark a crossing window, so a glance at the box says which
		// rule the release will use. Local X compares as world X does.
		if a.X < b.X {
			p.Fill(mr, tk.SuccessSubtle, 2)
			p.StrokeDashed(mr, tk.Success, 2, 1)
		} else {
			p.Fill(mr, tk.AccentSubtle, 2)
			p.Border(mr, tk.AccentBorder, 1, 2)
		}
	}
	if s.input.mode == modeGroupRegion {
		a := s.input.lastLocal
		b := s.input.gregion.local
		ax, ay := float32(a.X), float32(a.Y)
		bx, by := float32(b.X), float32(b.Y)
		rr := ui.Rect{X: nodeMin32(r.X+ax, r.X+bx), Y: nodeMin32(r.Y+ay, r.Y+by), W: nodeAbs32(ax - bx), H: nodeAbs32(ay - by)}
		p.Fill(rr, tk.AccentSubtle, 2)
		p.Border(rr, tk.AccentBorder, 1, 2)
	}
	s.drawCutting(p, ox, oy)
	s.drawPush(p, r)
}

func (s *NodeEditorState) outlineRect(p *ui.Painter, r graph.Rect, ox, oy float32, col style.Color, width float32, radius float32) {
	sr := s.worldRectToScreen(r, ox, oy)
	p.Border(sr, col, width, radius*float32(s.View.Normalized().Zoom))
}

func (s *NodeEditorState) strokePathScreen(p *ui.Painter, path graph.Path, ox, oy float32, col style.Color, width float32, dashed bool) {
	var pts [][2]float32
	for i, c := range path {
		if i == 0 {
			a := s.worldToScreen(c.P0, ox, oy)
			pts = append(pts, [2]float32{float32(a.X), float32(a.Y)})
		}
		for _, at := range flattenCurveScreen(c, ox, oy, s) {
			pts = append(pts, at)
		}
	}
	s.strokeScreenPoints(p, pts, width, col, dashed)
}

func (s *NodeEditorState) strokeCurveScreen(p *ui.Painter, c graph.Curve, ox, oy float32, col style.Color, width float32, dashed bool) {
	a := s.worldToScreen(c.P0, ox, oy)
	pts := [][2]float32{{float32(a.X), float32(a.Y)}}
	for _, at := range flattenCurveScreen(c, ox, oy, s) {
		pts = append(pts, at)
	}
	s.strokeScreenPoints(p, pts, width, col, dashed)
}

// flattenCurveScreen appends the points of c after its start, in screen DIPs.
func flattenCurveScreen(c graph.Curve, ox, oy float32, s *NodeEditorState) [][2]float32 {
	tol := 0.35 / s.View.Normalized().Zoom
	var out [][2]float32
	var walk func(c graph.Curve, depth int)
	walk = func(c graph.Curve, depth int) {
		end := s.worldToScreen(c.P3, ox, oy)
		if depth >= 10 || cubicFlat(c, tol) {
			out = append(out, [2]float32{float32(end.X), float32(end.Y)})
			return
		}
		a := lerpPoint(c.P0, c.P1)
		b := lerpPoint(c.P1, c.P2)
		cc := lerpPoint(c.P2, c.P3)
		d := lerpPoint(a, b)
		e := lerpPoint(b, cc)
		m := lerpPoint(d, e)
		walk(graph.Curve{P0: c.P0, P1: a, P2: d, P3: m}, depth+1)
		walk(graph.Curve{P0: m, P1: e, P2: cc, P3: c.P3}, depth+1)
	}
	walk(c, 0)
	return out
}

// strokeScreenPoints strokes screen-space points: a solid line through
// StrokePolyline, which makes no mask for an opaque color on a GPU, and a
// dashed one through a path, which needs the mask for its dashes.
func (s *NodeEditorState) strokeScreenPoints(p *ui.Painter, pts [][2]float32, width float32, col style.Color, dashed bool) {
	if !dashed {
		p.StrokePolyline(pts, width, col)
		return
	}
	var path ui.Path
	for i, pt := range pts {
		if i == 0 {
			path.MoveTo(pt[0], pt[1])
			continue
		}
		path.LineTo(pt[0], pt[1])
	}
	path.Dash(0, 6, 4)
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
