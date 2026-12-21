package vlenyui

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeLongPressDelay is how long a finger rests before the press counts as a
// right click. It is long enough that a deliberate tap never reaches it and
// short enough that a held press feels immediate.
const nodeLongPressDelay = 500 * time.Millisecond

// nodeEditorPinch is the two-finger gesture in progress, measured against the
// view it began on: the midpoint and the span between the fingers then, both
// in the canvas's local DIPs, and that view. Every frame maps the world under
// the starting midpoint onto the current one at the span's ratio, so fingers
// that move apart and back leave the view exactly where it was, however many
// frames the moves arrive in.
type nodeEditorPinch struct {
	active bool
	start  graph.Point
	span   float64
	view   graph.Viewport
}

// nodeEditorLongPress is a finger held still on the canvas.
type nodeEditorLongPress struct {
	armed  bool
	world  graph.Point
	screen graph.Point
	from   graph.Point
	cancel func()
}

// touchSized reports whether the pointer wants finger-sized targets: either
// the window says its primary pointer is coarse, as on a phone, or the press
// in progress came from a finger on a hybrid device.
func (s *NodeEditorState) touchSized() bool {
	return s.input.coarse || s.input.touch
}

func (s *NodeEditorState) portHitRadius() float64 {
	if s.touchSized() {
		return float64(nodeTouchPortHitRadius)
	}
	return float64(nodePortHitRadius)
}

func (s *NodeEditorState) portSnapRadius() float64 {
	if s.touchSized() {
		return float64(nodeTouchPortSnapRadius)
	}
	return float64(nodePortSnapRadius)
}

func (s *NodeEditorState) edgeHitWidth() float64 {
	if s.touchSized() {
		return float64(nodeTouchEdgeHitWidth)
	}
	return float64(nodeEdgeHitWidth)
}

func (s *NodeEditorState) rerouteHitRadius() float64 {
	if s.touchSized() {
		return float64(nodeTouchPortHitRadius)
	}
	return float64(nodeRerouteHitRadius)
}

func (s *NodeEditorState) bundleHitRadius() float64 {
	if s.touchSized() {
		return float64(nodeTouchBundleRadius)
	}
	return float64(nodeBundleHitRadius)
}

func (s *NodeEditorState) bodySlop() float64 {
	if s.touchSized() {
		return float64(nodeTouchBodySlop)
	}
	return 0
}

// dragThreshold is how far the pointer travels before a press becomes a drag.
// A finger needs more than a mouse: skin moves a few DIPs while a tap holds.
func (s *NodeEditorState) dragThreshold() float64 {
	if s.touchSized() {
		return float64(nodeTouchDragThreshold)
	}
	return float64(nodeDragThreshold)
}

// lowDetail reports whether the view is moving under a finger. Titles, ports
// and wires keep their shape then, but labels wait for the gesture to end: a
// phone spends its frame budget on the movement the finger sees, not on text
// that is about to be redrawn.
func (s *NodeEditorState) lowDetail() bool {
	return s.input.touch && (s.input.pinch.active || s.input.mode == modePan || s.input.mode == modeResize)
}

// armLongPress starts watching a finger's press and asks the window to check
// it once the delay is up.
func (s *NodeEditorState) armLongPress(world, screen graph.Point) {
	if !s.input.touch || s.ctx == nil {
		return
	}
	if s.props.Events.OnContextMenu == nil && s.props.Events.OnCreateNodeMenu == nil && !s.props.Behavior.AddSearch {
		return
	}
	if cancel := s.input.longPress.cancel; cancel != nil {
		cancel()
	}
	lp := nodeEditorLongPress{
		armed:  true,
		world:  world,
		screen: screen,
		from:   screen,
	}
	lp.cancel = s.ctx.After(nodeLongPressDelay, s.checkLongPress)
	s.input.longPress = lp
}

func (s *NodeEditorState) disarmLongPress() {
	if cancel := s.input.longPress.cancel; cancel != nil {
		cancel()
	}
	s.input.longPress = nodeEditorLongPress{}
}

// checkLongPress opens the context menu once a resting finger outlives the
// delay. A press that moved or a host that takes the gesture cancels it.
func (s *NodeEditorState) checkLongPress() {
	lp := &s.input.longPress
	if !lp.armed {
		return
	}
	switch s.input.mode {
	case modePressNode, modePressGroup, modePressAnnotation, modePressEdge, modePressEmpty:
	default:
		s.disarmLongPress()
		return
	}
	if s.input.lastLocal.Distance(lp.from) > s.dragThreshold() {
		s.disarmLongPress()
		return
	}
	world, screen := lp.world, lp.screen
	s.disarmLongPress()
	// A long press replaces the press it grew from: the release that follows
	// must not also click, link or double-click.
	s.resetInteraction()
	s.contextMenuAt(world, screen)
}

// touchEvent follows a finger on the canvas and drives the two-finger pinch.
// One finger keeps the pointer path, which gives it the same nodes, ports and
// edges a mouse has; a second finger takes over so a pinch never drags the
// node under the first one.
func (s *NodeEditorState) touchEvent(t ui.Touch) {
	if s == nil || s.active == nil {
		return
	}
	switch t.Phase {
	case ui.TouchBegan, ui.TouchMoved:
		if s.input.fingers == nil {
			s.input.fingers = map[uint64]graph.Point{}
		}
		s.input.fingers[t.ID] = graph.Point{X: float64(t.X), Y: float64(t.Y)}
	case ui.TouchEnded, ui.TouchCanceled:
		delete(s.input.fingers, t.ID)
	}
	s.updatePinch()
}

// updatePinch maps the world under the starting midpoint onto the midpoint of
// the fingers down now at their span's ratio.
func (s *NodeEditorState) updatePinch() {
	if s == nil || s.active == nil {
		return
	}
	var points [2]graph.Point
	n := 0
	for _, at := range s.input.fingers {
		if n == 2 {
			break
		}
		points[n] = at
		n++
	}
	if n < 2 {
		s.input.pinch = nodeEditorPinch{}
		return
	}
	mid := graph.Point{
		X: (points[0].X + points[1].X) / 2,
		Y: (points[0].Y + points[1].Y) / 2,
	}
	distance := points[0].Distance(points[1])
	if !s.input.pinch.active {
		// A host gesture owns the press; let it finish before pinch takes over.
		if s.input.mode == modeHost {
			return
		}
		if s.input.mode != modeIdle {
			s.cancelGesture()
		}
		s.disarmLongPress()
		s.input.touch = true
		s.input.pinch = nodeEditorPinch{
			active: true, start: mid, span: distance, view: s.View.Normalized(),
		}
		s.invalidate()
		return
	}
	if s.input.pinch.span >= float64(nodeTouchPinchMin) && distance >= float64(nodeTouchPinchMin) {
		// Cumulative, not per frame: a frame that arrives with one finger
		// already moved must not pan the world on its own.
		zoom := clampf(s.input.pinch.view.Zoom*distance/s.input.pinch.span, s.minZoom(), s.maxZoom())
		world := s.input.pinch.view.ScreenToWorld(s.input.pinch.start)
		next := graph.Viewport{
			Pan:  graph.Point{X: world.X - mid.X/zoom, Y: world.Y - mid.Y/zoom},
			Zoom: zoom,
		}
		if next != s.View {
			s.View = next
			s.notifyView()
		}
	}
}
