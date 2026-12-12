package vlenyui

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeAutoPanTick is how long one auto-pan step waits. It matches a frame, so
// a held pointer scrolls the canvas at the rate it is painted.
const nodeAutoPanTick = 16 * time.Millisecond

// nodeEditorAutoPan is the scheduled edge scroll of a drag. cancel stops the
// pending step; the tick re-arms itself while the pointer stays in the margin.
type nodeEditorAutoPan struct {
	cancel func()
}

// autoPanRuns reports whether the gesture under way can scroll the canvas: a
// drag of content, a wire, a marquee or a resize. Panning itself and a pinch
// already move the view, and an idle pointer must not.
func (s *NodeEditorState) autoPanRuns() bool {
	if s == nil || s.ctx == nil || s.active == nil || s.input.pinch.active {
		return false
	}
	if !s.props.Behavior.AutoPan {
		return false
	}
	switch s.input.mode {
	case modeDrag, modeRerouteDrag, modeLink, modeMarquee, modeGroupRegion,
		modeResize, modeGroupResize, modeAnnotationResize:
		return true
	case modePush:
		// A push only scrolls once it carries items: a press that has not
		// picked an axis yet is not a drag.
		return s.input.push.axis != pushAxisNone
	}
	return false
}

// autoPanDelta is the world shift one step scrolls toward the edge the pointer
// is near, zero when it is outside every margin. The step grows with the depth
// into the margin so a pointer just inside moves slowly.
func (s *NodeEditorState) autoPanDelta() graph.Point {
	size := s.size
	if size.W <= 0 || size.H <= 0 {
		return graph.Point{}
	}
	margin := float64(nodeAutoPanMargin)
	// A canvas narrower than twice the margin shrinks it, so the two edges
	// never overlap and fight over the same pointer.
	if half := size.W / 2; margin > half {
		margin = half
	}
	if half := size.H / 2; margin > half {
		margin = half
	}
	if margin <= 0 {
		return graph.Point{}
	}
	ramp := func(depth float64) float64 {
		if depth <= 0 {
			return 0
		}
		return math.Min(depth, margin) / margin * float64(nodeAutoPanMaxStep)
	}
	l := s.input.lastLocal
	var dx, dy float64
	if l.X < margin {
		dx = -ramp(margin - l.X)
	} else if l.X > size.W-margin {
		dx = ramp(l.X - (size.W - margin))
	}
	if l.Y < margin {
		dy = -ramp(margin - l.Y)
	} else if l.Y > size.H-margin {
		dy = ramp(l.Y - (size.H - margin))
	}
	if dx == 0 && dy == 0 {
		return graph.Point{}
	}
	zoom := s.View.Normalized().Zoom
	return graph.Point{X: dx / zoom, Y: dy / zoom}
}

// syncAutoPan arms the next step while the pointer sits in a margin of a
// gesture that can scroll, and stops it otherwise. The pointer's own moves
// call it, so a gesture that ends or leaves the margin leaves no tick behind.
func (s *NodeEditorState) syncAutoPan() {
	if !s.autoPanRuns() || s.autoPanDelta() == (graph.Point{}) {
		s.stopAutoPan()
		return
	}
	s.armAutoPan()
}

func (s *NodeEditorState) armAutoPan() {
	if s.input.autoPan.cancel != nil || !s.autoPanRuns() {
		return
	}
	s.input.autoPan.cancel = s.ctx.After(nodeAutoPanTick, s.autoPanStep)
}

func (s *NodeEditorState) stopAutoPan() {
	if s.input.autoPan.cancel != nil {
		s.input.autoPan.cancel()
		s.input.autoPan.cancel = nil
	}
}

// autoPanStep scrolls once and replays the gesture at the pointer's new world
// place, then re-arms while it should keep going. The pointer itself did not
// move, so the world under it did: the drag keeps up with the canvas.
func (s *NodeEditorState) autoPanStep() {
	s.input.autoPan.cancel = nil
	if !s.autoPanRuns() {
		return
	}
	d := s.autoPanDelta()
	if d == (graph.Point{}) {
		return
	}
	view := s.View.Normalized()
	// The marquee and the group region keep their anchor in screen space; it
	// must stay over the same world point while the canvas scrolls under it,
	// so the box grows instead of sliding.
	screen := d.Mul(view.Zoom)
	s.input.drag.localStart = s.input.drag.localStart.Sub(screen)
	s.input.gregion.local = s.input.gregion.local.Sub(screen)
	s.View = graph.Viewport{Pan: view.Pan.Add(d), Zoom: view.Zoom}
	s.notifyView()
	s.autoPanReplay()
	s.armAutoPan()
}

// autoPanReplay hands the gesture the moved world, the way the pointer's next
// move would have.
func (s *NodeEditorState) autoPanReplay() {
	world := s.View.ScreenToWorld(s.input.lastLocal)
	s.input.lastWorld = world
	switch s.input.mode {
	case modeDrag:
		s.applySelectionDrag(world)
	case modeRerouteDrag:
		s.applyPointDrag(world)
	case modeLink:
		s.updateLink(world)
	case modeMarquee:
		s.updateMarquee(world)
	case modeGroupRegion:
		s.input.gregion.rect = graph.RectBetween(s.input.gregion.start, world)
		s.invalidate()
	case modeResize:
		s.applyNodeResize(world, s.input.lastMods&ui.Shift != 0)
	case modeGroupResize:
		s.applyGroupResize(world)
	case modeAnnotationResize:
		s.applyAnnotationResize(world)
	case modePush:
		s.applyPush(world)
	}
}
