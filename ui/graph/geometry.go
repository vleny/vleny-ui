package graph

import "math"

// Point and Size are in one coordinate space at a time: world, screen or node
// local. Values never change space by assignment; the Viewport and node
// rectangles do the conversion.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Size struct {
	W float64 `json:"w"`
	H float64 `json:"h"`
}

func Pt(x, y float64) Point              { return Point{X: x, Y: y} }
func Sz(w, h float64) Size               { return Size{W: w, H: h} }
func (p Point) Add(q Point) Point        { return Point{X: p.X + q.X, Y: p.Y + q.Y} }
func (p Point) Sub(q Point) Point        { return Point{X: p.X - q.X, Y: p.Y - q.Y} }
func (p Point) Mul(k float64) Point      { return Point{X: p.X * k, Y: p.Y * k} }
func (p Point) Dot(q Point) float64      { return p.X*q.X + p.Y*q.Y }
func (p Point) Length() float64          { return math.Hypot(p.X, p.Y) }
func (p Point) Distance(q Point) float64 { return p.Sub(q).Length() }
func (p Point) Zero() bool               { return p.X == 0 && p.Y == 0 }

// Rect is a top-left anchored axis-aligned rectangle. W or H at or below zero
// means empty.
type Rect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

func RectXY(x, y, w, h float64) Rect { return Rect{X: x, Y: y, W: w, H: h} }

func (r Rect) Right() float64  { return r.X + r.W }
func (r Rect) Bottom() float64 { return r.Y + r.H }
func (r Rect) Empty() bool     { return r.W <= 0 || r.H <= 0 }
func (r Rect) Center() Point   { return Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }
func (r Rect) Contains(p Point) bool {
	return p.X >= r.X && p.Y >= r.Y && p.X < r.Right() && p.Y < r.Bottom()
}
func (r Rect) ContainsRect(o Rect) bool {
	return o.X >= r.X && o.Y >= r.Y && o.Right() <= r.Right() && o.Bottom() <= r.Bottom()
}
func (r Rect) Intersects(o Rect) bool {
	return r.X < o.Right() && o.X < r.Right() && r.Y < o.Bottom() && o.Y < r.Bottom()
}
func (r Rect) Translate(d Point) Rect { return Rect{X: r.X + d.X, Y: r.Y + d.Y, W: r.W, H: r.H} }
func (r Rect) Inflate(d float64) Rect {
	return Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}
}
func (r Rect) Union(o Rect) Rect {
	if r.Empty() {
		return o
	}
	if o.Empty() {
		return r
	}
	x0, y0 := math.Min(r.X, o.X), math.Min(r.Y, o.Y)
	x1, y1 := math.Max(r.Right(), o.Right()), math.Max(r.Bottom(), o.Bottom())
	return Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}
func (r Rect) Expand(p Point) Rect {
	if r.Empty() {
		return Rect{X: p.X, Y: p.Y}
	}
	x0, y0 := math.Min(r.X, p.X), math.Min(r.Y, p.Y)
	x1, y1 := math.Max(r.Right(), p.X), math.Max(r.Bottom(), p.Y)
	return Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}
func RectBetween(a, b Point) Rect {
	x0, y0 := math.Min(a.X, b.X), math.Min(a.Y, b.Y)
	return Rect{X: x0, Y: y0, W: math.Abs(a.X - b.X), H: math.Abs(a.Y - b.Y)}
}

// Viewport is the one world-to-screen transform of an editor:
//
//	screen = (world - Pan) * Zoom
//
// Pan is the world point under the editor's top-left corner, in world units;
// Zoom is screen DIPs per world unit. The zero value means zoom 1, pan 0.
type Viewport struct {
	Pan  Point   `json:"pan"`
	Zoom float64 `json:"zoom"`
}

// Normalized returns v with a usable zoom. A zero, negative or non-finite zoom
// reads as 1, which makes the zero Viewport identity.
func (v Viewport) Normalized() Viewport {
	if math.IsNaN(v.Zoom) || math.IsInf(v.Zoom, 0) || v.Zoom <= 0 {
		v.Zoom = 1
	}
	if math.IsNaN(v.Pan.X) || math.IsInf(v.Pan.X, 0) {
		v.Pan.X = 0
	}
	if math.IsNaN(v.Pan.Y) || math.IsInf(v.Pan.Y, 0) {
		v.Pan.Y = 0
	}
	return v
}

func (v Viewport) WorldToScreen(p Point) Point {
	v = v.Normalized()
	return Point{X: (p.X - v.Pan.X) * v.Zoom, Y: (p.Y - v.Pan.Y) * v.Zoom}
}

func (v Viewport) ScreenToWorld(p Point) Point {
	v = v.Normalized()
	return Point{X: v.Pan.X + p.X/v.Zoom, Y: v.Pan.Y + p.Y/v.Zoom}
}

func (v Viewport) WorldRectToScreen(r Rect) Rect {
	v = v.Normalized()
	a := v.WorldToScreen(Point{X: r.X, Y: r.Y})
	return Rect{X: a.X, Y: a.Y, W: r.W * v.Zoom, H: r.H * v.Zoom}
}

func (v Viewport) ScreenRectToWorld(r Rect) Rect {
	v = v.Normalized()
	a := v.ScreenToWorld(Point{X: r.X, Y: r.Y})
	return Rect{X: a.X, Y: a.Y, W: r.W / v.Zoom, H: r.H / v.Zoom}
}

// Visible is the world rectangle inside a view of size view.
func (v Viewport) Visible(view Size) Rect {
	return v.ScreenRectToWorld(Rect{W: view.W, H: view.H})
}

// PanBy moves the content by a screen-space delta: a drag of the canvas by d
// moves the world under the pointer by -d/Zoom.
func (v Viewport) PanBy(d Point) Viewport {
	v = v.Normalized()
	return Viewport{Pan: Point{X: v.Pan.X - d.X/v.Zoom, Y: v.Pan.Y - d.Y/v.Zoom}, Zoom: v.Zoom}
}

// ZoomAt scales by factor while keeping the world point under anchor screen
// point fixed. The result's zoom stays within [min, max]; a max at or below
// min leaves the zoom unchanged.
func (v Viewport) ZoomAt(anchor Point, factor, min, max float64) Viewport {
	v = v.Normalized()
	if math.IsNaN(factor) || math.IsInf(factor, 0) || factor <= 0 {
		return v
	}
	if max <= min {
		return v
	}
	next := math.Max(min, math.Min(max, v.Zoom*factor))
	if next == v.Zoom {
		return v
	}
	world := v.ScreenToWorld(anchor)
	return Viewport{Pan: Point{X: world.X - anchor.X/next, Y: world.Y - anchor.Y/next}, Zoom: next}
}

// CenterOn puts world point center at the middle of a view of size view,
// keeping the zoom.
func (v Viewport) CenterOn(center Point, view Size) Viewport {
	v = v.Normalized()
	return Viewport{
		Pan:  Point{X: center.X - view.W/(2*v.Zoom), Y: center.Y - view.H/(2*v.Zoom)},
		Zoom: v.Zoom,
	}
}

// Fit returns a viewport that shows bounds inside view with padding DIPs on
// every side, with zoom in [min, max].
func Fit(bounds Rect, view Size, padding, min, max float64) Viewport {
	if bounds.Empty() || view.W <= 0 || view.H <= 0 {
		return Viewport{Zoom: 1}
	}
	w := math.Max(1, view.W-2*padding)
	h := math.Max(1, view.H-2*padding)
	zoom := math.Min(w/bounds.W, h/bounds.H)
	if max > min {
		zoom = math.Max(min, math.Min(max, zoom))
	}
	if math.IsNaN(zoom) || zoom <= 0 {
		zoom = 1
	}
	center := bounds.Center()
	return Viewport{
		Pan:  Point{X: center.X - view.W/(2*zoom), Y: center.Y - view.H/(2*zoom)},
		Zoom: zoom,
	}
}

// Curve is a cubic Bezier from an output port to an input port in world space.
type Curve struct {
	P0, P1, P2, P3 Point
}

// CubicBetween builds the edge curve between two port centers. Its handles
// leave and enter horizontally, so an edge keeps a readable S shape when its
// endpoints are close, far, or behind each other.
func CubicBetween(from, to Point) Curve {
	dx := math.Abs(to.X - from.X)
	reach := math.Max(48, dx*0.5)
	if to.X < from.X {
		reach = math.Max(72, dx*0.5)
	}
	return Curve{
		P0: from,
		P1: Point{X: from.X + reach, Y: from.Y},
		P2: Point{X: to.X - reach, Y: to.Y},
		P3: to,
	}
}

// CubicJoin builds the cubic from a to b whose tangent at a points along ta
// and whose tangent at b points along tb (unit vectors). Both handles sit a
// third of the chord away, so a short hop bends gently and a long one keeps a
// readable sweep. The caller reverses tb when the wire arrives against it.
func CubicJoin(a, b, ta, tb Point) Curve {
	h := a.Distance(b) / 3
	if h < 1 {
		h = 1
	}
	return Curve{
		P0: a,
		P1: a.Add(ta.Mul(h)),
		P2: b.Sub(tb.Mul(h)),
		P3: b,
	}
}

// Path is a wire's route: one or more cubics joined end to end. An untied
// edge is one cubic; a tied edge is a curve into the tie and another out of
// it, so the bundle can bend at the tie without the overshoot a single cubic
// needs to pass through an off-axis point.
type Path []Curve

// At returns the point at t along the path, split evenly across its segments.
func (p Path) At(t float64) Point {
	if len(p) == 0 {
		return Point{}
	}
	if t <= 0 {
		return p[0].P0
	}
	if t >= 1 {
		return p[len(p)-1].P3
	}
	x := t * float64(len(p))
	i := int(x)
	if i >= len(p) {
		i = len(p) - 1
	}
	return p[i].At(x - float64(i))
}

// Bounds returns a rectangle that contains every segment.
func (p Path) Bounds() Rect {
	if len(p) == 0 {
		return Rect{}
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	// Union drops a rect with zero width or height, which a straight
	// horizontal segment has; take the extents directly instead.
	for _, c := range p {
		r := c.Bounds()
		minX, minY = math.Min(minX, r.X), math.Min(minY, r.Y)
		maxX, maxY = math.Max(maxX, r.Right()), math.Max(maxY, r.Bottom())
	}
	return Rect{X: minX, Y: minY, W: maxX - minX, H: maxY - minY}
}

// Distance returns the distance from q to the nearest segment.
func (p Path) Distance(q Point) float64 {
	best := math.Inf(1)
	for _, c := range p {
		if d := c.Distance(q); d < best {
			best = d
		}
	}
	return best
}

// IntersectsRect reports whether any segment passes through r.
func (p Path) IntersectsRect(r Rect) bool {
	for _, c := range p {
		if c.IntersectsRect(r) {
			return true
		}
	}
	return false
}

// Last returns the final segment, or the zero curve for an empty path.
func (p Path) Last() Curve {
	if len(p) == 0 {
		return Curve{}
	}
	return p[len(p)-1]
}

func (c Curve) At(t float64) Point {
	u := 1 - t
	a, b, d, e := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
	return Point{
		X: a*c.P0.X + b*c.P1.X + d*c.P2.X + e*c.P3.X,
		Y: a*c.P0.Y + b*c.P1.Y + d*c.P2.Y + e*c.P3.Y,
	}
}

// Bounds returns a rectangle that contains the curve.
func (c Curve) Bounds() Rect {
	minX, minY := c.P0.X, c.P0.Y
	maxX, maxY := minX, minY
	add := func(p Point) {
		minX, maxX = math.Min(minX, p.X), math.Max(maxX, p.X)
		minY, maxY = math.Min(minY, p.Y), math.Max(maxY, p.Y)
	}
	add(c.P3)
	for i := 1; i < 16; i++ {
		add(c.At(float64(i) / 16))
	}
	return Rect{X: minX, Y: minY, W: maxX - minX, H: maxY - minY}
}

// Distance returns the distance from p to the curve, sampled along its length.
// It is used to hit-test edges, where a few world units of error are below a
// pixel at normal zoom.
func (c Curve) Distance(p Point) float64 {
	best := math.Inf(1)
	prev := c.P0
	for i := 1; i <= 32; i++ {
		cur := c.At(float64(i) / 32)
		if d := pointSegmentDistance(p, prev, cur); d < best {
			best = d
		}
		prev = cur
	}
	return best
}

// IntersectsRect reports whether the curve passes through r, within an
// approximation fine enough for marquee selection.
func (c Curve) IntersectsRect(r Rect) bool {
	if !c.Bounds().Intersects(r) {
		return false
	}
	if r.Contains(c.P0) || r.Contains(c.P3) {
		return true
	}
	prev := c.P0
	for i := 1; i <= 24; i++ {
		cur := c.At(float64(i) / 24)
		if segmentIntersectsRect(prev, cur, r) {
			return true
		}
		prev = cur
	}
	return false
}

func pointSegmentDistance(p, a, b Point) float64 {
	ab := b.Sub(a)
	den := ab.Dot(ab)
	if den == 0 {
		return p.Distance(a)
	}
	t := math.Max(0, math.Min(1, p.Sub(a).Dot(ab)/den))
	return p.Distance(a.Add(ab.Mul(t)))
}

func segmentIntersectsRect(a, b Point, r Rect) bool {
	if r.Contains(a) || r.Contains(b) {
		return true
	}
	// Liang-Barsky clipping of the segment against the rectangle.
	t0, t1 := 0.0, 1.0
	dx, dy := b.X-a.X, b.Y-a.Y
	clip := func(p, q float64) bool {
		if p == 0 {
			return q >= 0
		}
		t := q / p
		if p < 0 {
			if t > t1 {
				return false
			}
			if t > t0 {
				t0 = t
			}
		} else {
			if t < t0 {
				return false
			}
			if t < t1 {
				t1 = t
			}
		}
		return true
	}
	return clip(-dx, a.X-r.X) && clip(dx, r.Right()-a.X) &&
		clip(-dy, a.Y-r.Y) && clip(dy, r.Bottom()-a.Y)
}
