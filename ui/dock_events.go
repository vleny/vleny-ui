package vlenyui

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// dockSelection is a host's chosen tab and the identity it is tracked by.
type dockSelection struct {
	ident string
	tab   DockTab
}

// dockTrack is the state one build leaves for the next to compare against.
type dockTrack struct {
	live      map[string]DockTab
	selected  map[string]dockSelection
	dropped   map[string]bool
	placement map[string]dockPlaced
}

func newDockTrack() *dockTrack {
	return &dockTrack{
		live:      map[string]DockTab{},
		selected:  map[string]dockSelection{},
		dropped:   map[string]bool{},
		placement: map[string]dockPlaced{},
	}
}

// dockEvents are the changes one build reports after it is made.
type dockEvents struct {
	mounted   []DockTab
	unmounted []DockTab
	focused   []DockTab
	blurred   []DockTab
	moved     []dockStateChange
}

// dockDragSession is one drag of a tab or a whole tabset, named by the
// identities it carries so its end can tell whether a move took it, and
// shared with a dock of another window that takes the drag's value.
type dockDragSession struct {
	tabs []DockTab
	ids  []string
	// tabIDs are the IDs the tabs had in the source, for taking them out
	// after another window took the drag.
	tabIDs []string
	// dragID names the drag in the payload it carries out of the window,
	// empty until the drag starts.
	dragID string
	// moved says this dock took the drop itself, so the source keeps the
	// tabs it already placed instead of taking them out.
	moved bool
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
	h = h.live()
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

// noteBody records a tab body this build made, and reports the new size of
// one that shows when the layout gives it a different one. Size follows the
// element as a signal, so a window resize reaches the caller without a
// rebuild; the first size is not a resize.
func (s *dockRenderState) noteBody(h dockHost, t DockTab, i int, e ui.Element, visible bool) {
	key := dockBodyIdentity(h, t, i)
	if s.built != nil {
		s.built[key] = t
	}
	if !visible {
		return
	}
	size := e.Size()
	ui.Watch(size.Get, func(v, prev ui.Size) {
		if prev.Width <= 0 && prev.Height <= 0 {
			return
		}
		if v.Width == prev.Width && v.Height == prev.Height {
			return
		}
		if s.props.OnResize != nil {
			s.props.OnResize(t, v.Width, v.Height)
		}
	})
}

// noteDropped marks the tabs a move took, by the identity the drag carried
// them at, so the drag reports as dropped rather than cancelled. Take the
// identities before detaching: afterwards the source no longer holds them.
func (s *dockRenderState) noteDropped(ids []string) {
	if s.dragDropped == nil {
		return
	}
	for _, id := range ids {
		s.dragDropped[id] = true
	}
}

// beginDrag starts a drag of a tab or a whole tabset, reporting it at once,
// since no build is reading the model in a handler. The session is the drag
// value's own, so a drop in another window marks the same one.
func (s *dockRenderState) beginDrag(d dockDrag) {
	sess := d.session
	if sess == nil {
		sess = &dockDragSession{}
	}
	sess.tabs, sess.ids, sess.moved = d.tabs(), d.identities(), false
	sess.dragID = ""
	sess.tabIDs = make([]string, 0, len(sess.tabs))
	for _, t := range sess.tabs {
		sess.tabIDs = append(sess.tabIDs, t.ID)
	}
	s.dragSession = sess
	if s.props.OnDragStart != nil {
		for _, t := range sess.tabs {
			s.props.OnDragStart(t)
		}
	}
}

// endDrag leaves the drag that ended for the next build to report, after
// the drop or the miss that may still be on its way. The drop or the miss
// asks for that build first; this request covers a drag let go with
// nothing under it.
func (s *dockRenderState) endDrag() {
	if s.dragSession == nil {
		return
	}
	s.endingDrag = s.dragSession
	s.dragSession = nil
	s.c.Post(s.bump)
}

// settle compares this build with the build before and records the events
// they differ by.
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

	now := dockPlacements(s.layout)
	for k, p := range now {
		if prev, ok := tr.placement[k]; ok && prev.placement != p.placement {
			s.events.moved = append(s.events.moved,
				dockStateChange{tab: p.tab, placement: p.placement})
		}
	}
	tr.placement = now
}

// fire runs the events the build left, in the order a program sees them:
// bodies come and go, the choice moves, a tab changes its home. A drag's
// end is reported after them, by finish.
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
		add(dockHostOfFloat(&l.Floating[i], l), DockFloating)
	}
	return out
}
