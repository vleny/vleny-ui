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
	active    dockSelection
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
	active    *DockActive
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
		base := "b:" + string(h.border.Edge)
		if h.group == nil {
			return base
		}
		if h.group.ID != "" {
			return base + "#" + h.group.ID
		}
		return fmt.Sprintf("%s#%d", base, h.groupIndex)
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

	if tr.active.ident != s.activeSel.ident {
		s.events.active = s.activeOut
	}
	tr.active = s.activeSel
}

// fire runs the events the build left, in the order a program sees them:
// bodies come and go, the choice moves, the active host changes, a tab
// changes its home. A drag's end is reported after them, by finish.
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
	if s.events.active != nil && p.OnActiveChange != nil {
		p.OnActiveChange(*s.events.active)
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
		b := &l.Borders[i]
		if len(b.Groups) == 0 {
			add(dockHostOfBorder(b), DockInBorder)
			continue
		}
		for j := range b.Groups {
			add(dockHostOfBorderGroup(b, j), DockInBorder)
		}
	}
	for i := range l.Floating {
		add(dockHostOfFloat(&l.Floating[i], l), DockFloating)
	}
	return out
}

// dockActivePast is how many hosts the active one remembers behind it, so a
// closed or emptied host hands the place back to one the pointer was in
// before it.
const dockActivePast = 16

// setActive makes h the host a command acts on without naming a tab,
// remembering the one before it for when h can no longer be active. It
// reports a changed active host or tab at once: nothing about the drawing
// changes, so no build waits for it, and a press that rebuilds the dock
// would take the click or the drag it started.
func (s *dockRenderState) setActive(h dockHost) {
	if h.node == nil && h.border == nil && h.float == nil {
		return
	}
	sel, out := dockActiveOf(h)
	if out == nil {
		return
	}
	k := dockHostKey(h)
	if k == s.active && sel.ident == s.activeSel.ident {
		return
	}
	if s.active != k {
		if s.active != "" {
			s.history = append(s.history, s.active)
			if len(s.history) > dockActivePast {
				s.history = s.history[len(s.history)-dockActivePast:]
			}
		}
		s.active = k
	}
	s.activeSel, s.activeOut = sel, out
	if s.track != nil {
		s.track.active = sel
	}
	if s.props.OnActiveChange != nil {
		s.props.OnActiveChange(*out)
	}
}

// hostTakesActive reports whether h can be the active host: it still has a
// chosen tab worth acting on, and a border is open.
func hostTakesActive(h dockHost) bool {
	switch h.kind {
	case dockHostBorder:
		if h.border == nil {
			return false
		}
		return *h.openPtr() && len(h.tabs()) > 0
	case dockHostFloat:
		return h.float != nil && len(h.float.Tabs) > 0
	default:
		return h.node != nil && len(h.node.Tabs) > 0
	}
}

// hostFor finds the host a key names, if it still takes the active place.
func (s *dockRenderState) hostFor(key string) (dockHost, bool) {
	l := s.layout
	if l == nil || key == "" {
		return dockHost{}, false
	}
	switch key[0] {
	case 'b':
		for i := range l.Borders {
			b := &l.Borders[i]
			for _, g := range dockGroups(b) {
				if h := g.host(); dockHostKey(h) == key && hostTakesActive(h) {
					return h, true
				}
			}
		}
	case 'f':
		for i := range l.Floating {
			h := dockHostOfFloat(&l.Floating[i], l)
			if dockHostKey(h) == key && hostTakesActive(h) {
				return h, true
			}
		}
	default:
		var found dockHost
		ok := false
		var walk func(*DockNode)
		walk = func(n *DockNode) {
			if n == nil || ok {
				return
			}
			if n.Type == DockSplitNode {
				walk(n.First)
				walk(n.Second)
				return
			}
			h := dockHostOfNode(n)
			if dockHostKey(h) == key && hostTakesActive(h) {
				found, ok = h, true
			}
		}
		walk(l.Root)
		return found, ok
	}
	return dockHost{}, false
}

// firstHost returns the first host with tabs the layout draws: the tree's
// first tabset, then a border, then a floating panel.
func (s *dockRenderState) firstHost() (dockHost, bool) {
	l := s.layout
	if l == nil {
		return dockHost{}, false
	}
	var found dockHost
	ok := false
	var walk func(*DockNode)
	walk = func(n *DockNode) {
		if n == nil || ok {
			return
		}
		if n.Type == DockSplitNode {
			walk(n.First)
			walk(n.Second)
			return
		}
		if h := dockHostOfNode(n); hostTakesActive(h) {
			found, ok = h, true
		}
	}
	walk(l.Root)
	if ok {
		return found, true
	}
	for open := true; ; open = false {
		for i := range l.Borders {
			b := &l.Borders[i]
			for _, g := range dockGroups(b) {
				h := g.host()
				if hostTakesActive(h) && (*g.open() == open) {
					return h, true
				}
			}
		}
		if !open {
			break
		}
	}
	for i := range l.Floating {
		if h := dockHostOfFloat(&l.Floating[i], l); hostTakesActive(h) {
			return h, true
		}
	}
	return dockHost{}, false
}

// resolveActive finds this build's active host: the one the pointer or a
// choice made, or the best of those before it that still takes the place,
// or the first host with tabs.
func (s *dockRenderState) resolveActive() (dockHost, bool) {
	if h, ok := s.hostFor(s.active); ok {
		return h, true
	}
	for len(s.history) > 0 {
		k := s.history[len(s.history)-1]
		s.history = s.history[:len(s.history)-1]
		if h, ok := s.hostFor(k); ok {
			s.active = k
			return h, true
		}
	}
	if h, ok := s.firstHost(); ok {
		s.active = dockHostKey(h)
		return h, true
	}
	s.active = ""
	return dockHost{}, false
}

// noteActive records the host a command acts on in this build, and the tab
// it shows, for the events and the operations.
func (s *dockRenderState) noteActive() {
	h, ok := s.resolveActive()
	if !ok {
		s.activeSel, s.activeOut = dockSelection{}, nil
		return
	}
	s.activeSel, s.activeOut = dockActiveOf(h)
}

// dockActiveOf returns the record of h as the active host, and the tab it
// shows, or nil when it has no chosen tab to act on.
func dockActiveOf(h dockHost) (dockSelection, *DockActive) {
	tabs := h.tabs()
	i := dockClampIndex(*h.selectedPtr(), len(tabs))
	if i < 0 || i >= len(tabs) {
		return dockSelection{}, nil
	}
	t := tabs[i]
	sel := dockSelection{ident: dockHostKey(h) + "/" + dockTabIdentity(h, t, i), tab: t}
	a := DockActive{Tab: t}
	switch h.kind {
	case dockHostBorder:
		a.Border = h.border
	case dockHostFloat:
		a.Float = h.float
	default:
		a.Node = h.node
	}
	return sel, &a
}
