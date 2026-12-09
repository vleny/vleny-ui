package graph

import "math"

// Grid is a uniform spatial index over rectangles, keyed by any comparable ID.
// The editor keeps one for nodes and one for edges; queries return candidates
// whose stored rectangle overlaps the query rectangle, so a view only touches
// what it shows and a marquee only tests nearby entities.
//
// The zero value is not usable; call NewGrid. It is not safe for concurrent
// use.
type Grid[K comparable] struct {
	cell     float64
	cells    map[cellKey][]K
	rects    map[K]Rect
	overflow map[K]struct{}
	seen     map[K]uint32
	stamp    uint32
}

type cellKey struct{ X, Y int }

// NewGrid returns a grid whose cells are cell world units square. A cell at or
// below zero takes 128.
func NewGrid[K comparable](cell float64) *Grid[K] {
	if cell <= 0 || math.IsNaN(cell) || math.IsInf(cell, 0) {
		cell = 128
	}
	return &Grid[K]{cell: cell, cells: map[cellKey][]K{}, rects: map[K]Rect{}}
}

func (g *Grid[K]) Cell() float64 { return g.cell }

func (g *Grid[K]) key(x, y float64) cellKey {
	return cellKey{X: int(math.Floor(x / g.cell)), Y: int(math.Floor(y / g.cell))}
}

// Insert indexes id at r, replacing any previous rectangle.
func (g *Grid[K]) Insert(id K, r Rect) {
	if g == nil {
		return
	}
	if g.cells == nil {
		g.cells = map[cellKey][]K{}
	}
	if g.rects == nil {
		g.rects = map[K]Rect{}
	}
	old, had := g.rects[id]
	if had {
		g.unlink(id, old)
	}
	g.rects[id] = r
	if r.Empty() {
		g.rects[id] = r
		return
	}
	cells := g.cellsOf(r)
	if len(cells) == 0 {
		if g.overflow == nil {
			g.overflow = map[K]struct{}{}
		}
		g.overflow[id] = struct{}{}
		return
	}
	for _, k := range cells {
		g.cells[k] = append(g.cells[k], id)
	}
}

// Update is Insert under another name, for a mover that keeps the same ID.
func (g *Grid[K]) Update(id K, r Rect) { g.Insert(id, r) }

// Remove drops id.
func (g *Grid[K]) Remove(id K) {
	if g == nil {
		return
	}
	r, ok := g.rects[id]
	if !ok {
		return
	}
	g.unlink(id, r)
	delete(g.rects, id)
}

func (g *Grid[K]) unlink(id K, r Rect) {
	if r.Empty() {
		return
	}
	if g.overflow != nil {
		delete(g.overflow, id)
	}
	for _, k := range g.cellsOf(r) {
		list := g.cells[k]
		for i, v := range list {
			if v == id {
				list = append(list[:i], list[i+1:]...)
				break
			}
		}
		if len(list) == 0 {
			delete(g.cells, k)
		} else {
			g.cells[k] = list
		}
	}
}

// cellsOf returns the cells r covers. A rectangle that would cover more than
// 4096 cells returns nil and is kept in the overflow set, which Query scans;
// that keeps a pathologically large annotation from bloating the index.
func (g *Grid[K]) cellsOf(r Rect) []cellKey {
	lo := g.key(r.X, r.Y)
	hi := g.key(r.Right(), r.Bottom())
	w := hi.X - lo.X + 1
	h := hi.Y - lo.Y + 1
	if w <= 0 || h <= 0 || w*h > 4096 {
		return nil
	}
	out := make([]cellKey, 0, w*h)
	for y := lo.Y; y <= hi.Y; y++ {
		for x := lo.X; x <= hi.X; x++ {
			out = append(out, cellKey{X: x, Y: y})
		}
	}
	return out
}

// Query returns the IDs whose rectangles intersect r, without duplicates. The
// order follows the cells and is not sorted; a caller that cares sorts by its
// own rule.
func (g *Grid[K]) Query(r Rect) []K {
	return g.QueryInto(nil, r)
}

// QueryInto is Query appending into dst, so a frame can reuse one buffer.
func (g *Grid[K]) QueryInto(dst []K, r Rect) []K {
	dst = dst[:0]
	if g == nil || r.Empty() || len(g.rects) == 0 {
		return dst
	}
	g.nextStamp()
	lo := g.key(r.X, r.Y)
	hi := g.key(r.Right(), r.Bottom())
	w := hi.X - lo.X + 1
	h := hi.Y - lo.Y + 1
	// A very large query is cheaper as a linear pass than as millions of
	// empty cell lookups.
	if w <= 0 || h <= 0 || w*h > 4096 || w*h > len(g.cells)*4 {
		for id, rect := range g.rects {
			if rect.Intersects(r) {
				dst = append(dst, id)
			}
		}
		return dst
	}
	for y := lo.Y; y <= hi.Y; y++ {
		for x := lo.X; x <= hi.X; x++ {
			for _, id := range g.cells[cellKey{X: x, Y: y}] {
				if g.seen[id] == g.stamp {
					continue
				}
				if g.rects[id].Intersects(r) {
					g.seen[id] = g.stamp
					dst = append(dst, id)
				}
			}
		}
	}
	for id := range g.overflow {
		if g.seen[id] == g.stamp {
			continue
		}
		if g.rects[id].Intersects(r) {
			g.seen[id] = g.stamp
			dst = append(dst, id)
		}
	}
	return dst
}

func (g *Grid[K]) nextStamp() {
	if g.seen == nil {
		g.seen = map[K]uint32{}
	}
	g.stamp++
	if g.stamp == 0 {
		clear(g.seen)
		g.stamp = 1
	}
}

// At returns the IDs whose rectangles contain p.
func (g *Grid[K]) At(p Point) []K {
	return g.AtInto(nil, p)
}

// AtInto is At appending into dst, so a frame can reuse one buffer.
func (g *Grid[K]) AtInto(dst []K, p Point) []K {
	dst = dst[:0]
	if g == nil {
		return dst
	}
	g.nextStamp()
	for _, id := range g.cells[g.key(p.X, p.Y)] {
		if g.seen[id] != g.stamp && g.rects[id].Contains(p) {
			g.seen[id] = g.stamp
			dst = append(dst, id)
		}
	}
	for id := range g.overflow {
		if g.seen[id] != g.stamp && g.rects[id].Contains(p) {
			g.seen[id] = g.stamp
			dst = append(dst, id)
		}
	}
	return dst
}

// Len is how many rectangles are indexed.
func (g *Grid[K]) Len() int {
	if g == nil {
		return 0
	}
	return len(g.rects)
}

// Clear empties the grid, keeping its cell size.
func (g *Grid[K]) Clear() {
	if g == nil {
		return
	}
	g.cells = map[cellKey][]K{}
	g.rects = map[K]Rect{}
	g.overflow = nil
	g.seen = nil
	g.stamp = 0
}

// Bounds returns the union of indexed rectangles.
func (g *Grid[K]) Bounds() Rect {
	if g == nil {
		return Rect{}
	}
	var r Rect
	for _, v := range g.rects {
		r = r.Union(v)
	}
	return r
}
