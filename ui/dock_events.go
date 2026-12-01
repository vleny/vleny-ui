package vlenyui

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// dockTrackKey keys what the frame before built, chose and dragged, so this
// frame can report the changes.
type dockTrackKey struct{}

// dockSelection is a host's chosen tab and the identity it is tracked by.
type dockSelection struct {
	ident string
	tab   DockTab
}

// dockTrack is the state one frame leaves for the next to compare against.
type dockTrack struct {
	live      map[string]DockTab
	selected  map[string]dockSelection
	dragging  map[string]DockTab
	dropped   map[string]bool
	sizes     map[string]ui.Point
	placement map[string]dockPlaced
}

func newDockTrack() dockTrack {
	return dockTrack{
		live:      map[string]DockTab{},
		selected:  map[string]dockSelection{},
		dragging:  map[string]DockTab{},
		dropped:   map[string]bool{},
		sizes:     map[string]ui.Point{},
		placement: map[string]dockPlaced{},
	}
}

// dockEvents are the changes one frame reports after it is built.
type dockEvents struct {
	mounted   []DockTab
	unmounted []DockTab
	focused   []DockTab
	blurred   []DockTab
	started   []DockTab
	ended     []dockDragEnd
	resized   []dockResize
	moved     []dockStateChange
}

type dockDragEnd struct {
	tab     DockTab
	dropped bool
}

type dockResize struct {
	tab  DockTab
	w, h float32
}

type dockStateChange struct {
	tab       DockTab
	placement DockPlacement
}

// dockPlaced is a tab and where it lives, for the placement events.
type dockPlaced struct {
	tab       DockTab
	placement DockPlacement
}

// dockHostKey names a host across frames: a tabset by ID or address, a
// border by edge, a floating panel by ID.
func dockHostKey(h dockHost) string {
	switch h.kind {
	case dockHostBorder:
		return "b:" + string(h.border.Edge)
	case dockHostFloat:
		return "f:" + h.float.ID
	default:
		if h.node.ID != "" {
			return "n:" + h.node.ID
		}
		return fmt.Sprintf("n:%p", h.node)
	}
}

// dockTabIdentity names a tab across frames by its ID, or by its host and
// place when it has none.
func dockTabIdentity(h dockHost, t DockTab, i int) string {
	if t.ID != "" {
		return "t:" + t.ID
	}
	return fmt.Sprintf("%s#%d", dockHostKey(h), i)
}

// noteSelected records host's chosen tab for the focus events.
func (s *dockRenderState) noteSelected(h dockHost, t DockTab) {
	if s.selectedNow == nil {
		return
	}
	s.selectedNow[dockHostKey(h)] = dockSelection{
		ident: dockTabIdentity(h, t, *h.selectedPtr()),
		tab:   t,
	}
}

// dockBodyIdentity names one built body: a tab in the host it lives in. A
// tab that moves to another host builds a new body, so it unmounts and
// mounts even though its tab ID did not change.
func dockBodyIdentity(h dockHost, t DockTab, i int) string {
	return dockHostKey(h) + "/" + dockTabIdentity(h, t, i)
}

// noteBody records a tab body this frame built, and its size when it showed.
func (s *dockRenderState) noteBody(h dockHost, t DockTab, i int, e ui.Element, visible bool) {
	key := dockBodyIdentity(h, t, i)
	if s.built != nil {
		s.built[key] = t
	}
	if !visible || s.sizesNow == nil {
		return
	}
	b := e.LayoutBounds()
	if b.W > 0 && b.H > 0 {
		s.sizesNow[key] = ui.Point{X: b.W, Y: b.H}
	}
}

// noteDrag records a tab whose element is dragging its value.
func (s *dockRenderState) noteDrag(h dockHost, t DockTab, i int, e ui.Element) {
	if s.draggingNow == nil || !e.Dragging() {
		return
	}
	s.draggingNow[dockTabIdentity(h, t, i)] = t
}

// noteWholeDrag records every tab of a host whose header is dragging.
func (s *dockRenderState) noteWholeDrag(h dockHost, e ui.Element) {
	if s.draggingNow == nil || !e.Dragging() {
		return
	}
	for i, t := range h.tabs() {
		s.draggingNow[dockTabIdentity(h, t, i)] = t
	}
}

// noteDropped marks the tabs a move took, by the identity the drag carried
// them at, so the drag reports as dropped rather than cancelled. Take the
// identities before detaching: afterwards the source no longer holds them.
func (s *dockRenderState) noteDropped(ids []string) {
	if s.track == nil {
		return
	}
	for _, id := range ids {
		s.track.dropped[id] = true
	}
}

// settle compares this frame with the frame before and records the events
// they differ by. It runs after the queued moves land, so a drop reports as
// the placement it left, not the one it started from.
func (s *dockRenderState) settle() {
	tr := s.track
	if tr == nil {
		return
	}
	for k, t := range tr.live {
		if _, ok := s.built[k]; !ok {
			s.events.unmounted = append(s.events.unmounted, t)
		}
	}
	for k, t := range s.built {
		if _, ok := tr.live[k]; !ok {
			s.events.mounted = append(s.events.mounted, t)
		}
	}
	tr.live = s.built

	for hk, sel := range s.selectedNow {
		if prev, ok := tr.selected[hk]; ok && prev.ident != sel.ident {
			s.events.blurred = append(s.events.blurred, prev.tab)
			s.events.focused = append(s.events.focused, sel.tab)
		}
	}
	tr.selected = s.selectedNow

	for k, t := range s.draggingNow {
		if _, ok := tr.dragging[k]; !ok {
			s.events.started = append(s.events.started, t)
		}
	}
	// A drop only counts for a drag that was running last frame. A move
	// from the menu or the keyboard leaves a flag but no drag, and dropping
	// it here keeps a later cancelled drag from reporting as dropped.
	for k := range tr.dropped {
		if _, ok := tr.dragging[k]; !ok {
			delete(tr.dropped, k)
		}
	}
	for k, t := range tr.dragging {
		if _, ok := s.draggingNow[k]; !ok {
			s.events.ended = append(s.events.ended,
				dockDragEnd{tab: t, dropped: tr.dropped[k]})
			delete(tr.dropped, k)
		}
	}
	tr.dragging = s.draggingNow

	for k, sz := range s.sizesNow {
		if prev, ok := tr.sizes[k]; ok && (prev.X != sz.X || prev.Y != sz.Y) {
			s.events.resized = append(s.events.resized,
				dockResize{tab: s.built[k], w: sz.X, h: sz.Y})
		}
	}
	tr.sizes = s.sizesNow

	now := dockPlacements(s.layout)
	for k, p := range now {
		if prev, ok := tr.placement[k]; ok && prev.placement != p.placement {
			s.events.moved = append(s.events.moved,
				dockStateChange{tab: p.tab, placement: p.placement})
		}
	}
	tr.placement = now
}

// fire runs the events the frame left, in the order a program sees them:
// bodies come and go, the choice moves, drags start and end, sizes settle,
// and a tab changes its home.
func (s *dockRenderState) fire() {
	p := s.props
	for _, t := range s.events.unmounted {
		if p.OnUnmount != nil {
			p.OnUnmount(t)
		}
	}
	for _, t := range s.events.mounted {
		if p.OnMount != nil {
			p.OnMount(t)
		}
	}
	for _, t := range s.events.blurred {
		if p.OnBlur != nil {
			p.OnBlur(t)
		}
	}
	for _, t := range s.events.focused {
		if p.OnFocus != nil {
			p.OnFocus(t)
		}
	}
	for _, t := range s.events.started {
		if p.OnDragStart != nil {
			p.OnDragStart(t)
		}
	}
	for _, d := range s.events.ended {
		if p.OnDragEnd != nil {
			p.OnDragEnd(d.tab, d.dropped)
		}
	}
	for _, r := range s.events.resized {
		if p.OnResize != nil {
			p.OnResize(r.tab, r.w, r.h)
		}
	}
	for _, m := range s.events.moved {
		if p.OnDockStateChange != nil {
			p.OnDockStateChange(m.tab, m.placement)
		}
	}
}

// dockPlacements names where every tab lives, for the placement events.
func dockPlacements(l *DockLayout) map[string]dockPlaced {
	out := map[string]dockPlaced{}
	add := func(h dockHost, placement DockPlacement) {
		for i, t := range h.tabs() {
			out[dockTabIdentity(h, t, i)] = dockPlaced{tab: t, placement: placement}
		}
	}
	var walk func(*DockNode)
	walk = func(n *DockNode) {
		if n == nil {
			return
		}
		if n.Type == DockSplitNode {
			walk(n.First)
			walk(n.Second)
			return
		}
		add(dockHostOfNode(n), DockInTree)
	}
	walk(l.Root)
	for i := range l.Borders {
		add(dockHostOfBorder(&l.Borders[i]), DockInBorder)
	}
	for i := range l.Floating {
		add(dockHostOfFloat(&l.Floating[i]), DockFloating)
	}
	return out
}
