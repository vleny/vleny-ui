package vlenyui

import "sync"

// DockActive names the host a command acts on when it names no tab: the
// tabset in the tree (Node), the edge panel (Border) or the floating panel
// (Float) that last took a press or a chosen tab, and the tab it shows.
type DockActive struct {
	Tab    DockTab
	Node   *DockNode
	Border *DockBorder
	Float  *DockFloat
}

// dockLive maps the layout a dock draws to the state drawing it, so the
// operations below redraw the view their layout is shown in. A layout no
// dock shows has no entry: the operations change the model alone, and the
// program's next rebuild shows it.
var dockLive sync.Map // *DockLayout -> *dockRenderState

// dockRemember records the state drawing l, replacing the one before.
func dockRemember(l *DockLayout, s *dockRenderState) {
	if l != nil {
		dockLive.Store(l, s)
	}
}

// dockShowing returns the state drawing l, nil when no dock shows it.
func dockShowing(l *DockLayout) *dockRenderState {
	if l == nil {
		return nil
	}
	v, ok := dockLive.Load(l)
	if !ok {
		return nil
	}
	return v.(*dockRenderState)
}

// dockBump asks the dock showing l for the frame that draws what changed.
func dockBump(l *DockLayout) {
	if s := dockShowing(l); s != nil {
		s.changed = true
		s.bump()
	}
}

// DockActiveOf returns the host a command would act on, and the tab it
// shows. It reports false while no dock draws the layout, or while it has
// no host with tabs.
func DockActiveOf(l *DockLayout) (DockActive, bool) {
	s := dockShowing(l)
	if s == nil || s.activeOut == nil {
		return DockActive{}, false
	}
	return *s.activeOut, true
}

// DockShow chooses the tab with id wherever it lives, opens the border or
// raises the floating panel around it, and makes its host active. It
// reports whether the layout has the tab.
func DockShow(l *DockLayout, id string) bool {
	host, i, ok := dockTabHost(l, id)
	if !ok {
		return false
	}
	switch host.kind {
	case dockHostBorder:
		*host.selectedPtr() = i
		if p := host.openPtr(); p != nil {
			*p = true
			// An overlay border shows one group at a time, as its rail does.
			if host.border.Overlay {
				for j := range host.border.Groups {
					if j != host.groupIndex {
						if host.border.Groups[j].ID == l.Maximized {
							l.Maximized = ""
						}
						host.border.Groups[j].Open = false
					}
				}
			}
		}
	case dockHostFloat:
		host.float.Selected = i
		dockRaiseFloat(l, host.float.ID)
	default:
		*host.selectedPtr() = i
	}
	if s := dockShowing(l); s != nil {
		s.setActive(host)
		if host.kind == dockHostNode {
			s.focusTab(host, i)
			s.scrollTab(host, i)
		}
		s.changed = true
		s.bump()
	}
	return true
}

// DockMove moves the tab with id into target, taking the same rules a drop
// takes: the dock's Locked and the caller's DropAllowed, a protected
// tabset, and the strip order a pinned tab keeps. Node picks a tree tabset,
// Border an edge panel and Float a floating panel; Edge on a tree tabset
// splits it off that side, and an empty Edge joins the tabset, at the end
// of its strip. It reports whether the tab moved.
func DockMove(l *DockLayout, id string, target DockDropTarget) bool {
	host, i, ok := dockTabHost(l, id)
	if !ok {
		return false
	}
	dst, ok := dockTargetHost(l, target)
	if !ok {
		return false
	}
	zone, at := dockTargetPlace(dst, target)
	target = dockTargetFor(dst, zone, at)
	d := dockDrag{host: host, indexes: []int{i}}
	if s := dockShowing(l); s != nil {
		d.owner = s
		if !s.allowsDrop(d, target) {
			return false
		}
		if !s.run(dockAction{kind: dockActDrop, host: dst, drag: d, zone: zone, at: at}) {
			return false
		}
		s.changed = true
		s.bump()
		return true
	}
	st := &dockRenderState{layout: l}
	if !st.allowsDrop(d, target) {
		return false
	}
	return st.run(dockAction{kind: dockActDrop, host: dst, drag: d, zone: zone, at: at})
}

// DockDuplicate copies the tab with id into target under a fresh ID, and
// reports that ID. A drag moves a view; this is how a view that allows
// several instances, such as a terminal or an editor, opens a second one
// beside the first: the copy keeps the tab's title, icon, group, pin and
// keep-alive flags, and the caller's Content receives it as a new tab.
//
// A zero target copies the tab into its own host; otherwise the copy joins
// the target tabset, edge group or floating panel at the end of its tabs.
// Edge on a tree tabset does not split it off, since a duplicate is a new
// view rather than a move. A locked dock, a disabled tab, and the caller's
// DropAllowed may refuse the copy.
func DockDuplicate(l *DockLayout, id string, target DockDropTarget) (string, bool) {
	if l == nil || id == "" {
		return "", false
	}
	src, i, ok := dockTabHost(l, id)
	if !ok {
		return "", false
	}
	tabs := src.tabs()
	if i < 0 || i >= len(tabs) || tabs[i].Disabled {
		return "", false
	}
	dup := tabs[i]
	dup.ID = dockNextID(l, "dock-tab-")
	dst := src
	if target.Node != nil || target.Border != nil || target.Float != nil {
		dst, ok = dockTargetHost(l, target)
		if !ok {
			return "", false
		}
	}
	if s := dockShowing(l); s != nil {
		if s.props.Locked {
			return "", false
		}
		if s.props.DropAllowed != nil && !s.props.DropAllowed(dup, target) {
			return "", false
		}
		s.changed = true
	}
	dockInsert(dst, len(dst.tabs()), []DockTab{dup})
	dockBump(l)
	return dup.ID, true
}

// DockOpenBorder opens or closes the border on edge, as the border's rail
// does, and reports whether the layout has one. Closing a border makes the
// host it was active fall back to the one before it.
func DockOpenBorder(l *DockLayout, edge DockEdge, open bool) bool {
	if l == nil {
		return false
	}
	for i := range l.Borders {
		b := &l.Borders[i]
		if string(b.Edge) != string(edge) {
			continue
		}
		changed := false
		if len(b.Groups) == 0 {
			if b.Open != open {
				b.Open = open
				changed = true
			}
		} else {
			for j := range b.Groups {
				if b.Groups[j].Open != open {
					b.Groups[j].Open = open
					changed = true
				}
			}
		}
		if !open && l.Maximized != "" {
			for j := range b.Groups {
				if b.Groups[j].ID == l.Maximized {
					l.Maximized = ""
					changed = true
					break
				}
			}
		}
		if changed {
			dockBump(l)
		}
		return true
	}
	return false
}

// DockMoveBorder moves the border on edge to another edge, and reports
// whether the layout had one. An empty edge reads as DockLeft, as an empty
// DockBorder.Edge does. A target edge that already has a border takes the
// moved groups after its own; it keeps its Size, AutoHide, Overlay and
// remembered sizes, and the moved border leaves. Merging two borders adds no
// ID, so it cannot clash with what the layout already holds.
//
// Moving a border to its own edge changes nothing and reports true.
func DockMoveBorder(l *DockLayout, edge, to DockEdge) bool {
	if l == nil {
		return false
	}
	if edge == "" {
		edge = DockLeft
	}
	switch to {
	case DockLeft, DockRight, DockTop, DockBottom:
	default:
		return false
	}
	src, dst := -1, -1
	for i := range l.Borders {
		e := l.Borders[i].Edge
		if e == "" {
			e = DockLeft
		}
		switch e {
		case edge:
			src = i
		case to:
			dst = i
		}
	}
	if src < 0 {
		return false
	}
	if edge == to {
		return true
	}
	if dst < 0 {
		l.Borders[src].Edge = to
		dockBump(l)
		return true
	}
	moved := dockBorderGroupsCopy(&l.Borders[src])
	target := &l.Borders[dst]
	target.Groups = append(dockBorderGroupsCopy(target), moved...)
	target.Tabs, target.Selected, target.Open = nil, 0, false
	if target.RememberSizes {
		for id, size := range l.Borders[src].ViewSizes {
			if _, ok := target.ViewSizes[id]; ok {
				continue
			}
			if target.ViewSizes == nil {
				target.ViewSizes = map[string]float32{}
			}
			target.ViewSizes[id] = size
		}
	}
	l.Borders = append(l.Borders[:src], l.Borders[src+1:]...)
	dockBump(l)
	return true
}

// dockBorderGroupsCopy returns a border's tool groups as Groups, converting
// a border from before Groups and copying each tab slice.
func dockBorderGroupsCopy(b *DockBorder) []DockBorderGroup {
	if len(b.Groups) == 0 {
		if len(b.Tabs) == 0 {
			return nil
		}
		return []DockBorderGroup{{
			Tabs:     append([]DockTab(nil), b.Tabs...),
			Selected: b.Selected,
			Open:     b.Open,
		}}
	}
	out := make([]DockBorderGroup, len(b.Groups))
	for i, g := range b.Groups {
		g.Tabs = append([]DockTab(nil), g.Tabs...)
		out[i] = g
	}
	return out
}

// DockMaximize shows the host with id alone, as its maximize button does,
// and reports whether the layout has it. id names a tree tabset, a border
// tool group or a floating panel; a border group opens its panel too. An
// empty id restores the layout.
func DockMaximize(l *DockLayout, id string) bool {
	if l == nil {
		return false
	}
	if id == "" {
		return DockRestore(l)
	}
	h, ok := dockMaxHost(l, id)
	if !ok {
		return false
	}
	if p := h.openPtr(); p != nil {
		*p = true
	}
	if l.Maximized != id {
		l.Maximized = id
		dockBump(l)
	}
	return true
}

// DockRestore puts a maximized layout back, and reports whether it was
// maximized.
func DockRestore(l *DockLayout) bool {
	if l == nil || l.Maximized == "" {
		return false
	}
	l.Maximized = ""
	dockBump(l)
	return true
}

// dockTabHost finds the tab with id wherever the layout holds it, and the
// place it takes in its host.
func dockTabHost(l *DockLayout, id string) (dockHost, int, bool) {
	if l == nil || id == "" {
		return dockHost{}, 0, false
	}
	var found dockHost
	at := -1
	var walk func(*DockNode) bool
	walk = func(n *DockNode) bool {
		if n == nil {
			return false
		}
		if n.Type == DockSplitNode {
			return walk(n.First) || walk(n.Second)
		}
		if i := dockTabIndex(n.Tabs, id); i >= 0 {
			found, at = dockHostOfNode(n), i
			return true
		}
		return false
	}
	if walk(l.Root) {
		return found, at, true
	}
	for i := range l.Borders {
		b := &l.Borders[i]
		if len(b.Groups) == 0 {
			if j := dockTabIndex(b.Tabs, id); j >= 0 {
				return dockHostOfBorder(b), j, true
			}
			continue
		}
		for k := range b.Groups {
			if j := dockTabIndex(b.Groups[k].Tabs, id); j >= 0 {
				return dockHostOfBorderGroup(b, k), j, true
			}
		}
	}
	for i := range l.Floating {
		f := &l.Floating[i]
		if j := dockTabIndex(f.Tabs, id); j >= 0 {
			return dockHostOfFloat(f, l), j, true
		}
	}
	return dockHost{}, 0, false
}

// dockTargetHost returns the host a drop target names in l. A target that
// asks for a new floating panel has no host yet, so it is not one.
func dockTargetHost(l *DockLayout, t DockDropTarget) (dockHost, bool) {
	switch {
	case t.Node != nil:
		return dockHostOfNode(t.Node), true
	case t.Border != nil:
		return dockHostOfBorder(t.Border), true
	case t.Float != nil:
		return dockHostOfFloat(t.Float, l), true
	}
	return dockHost{}, false
}

// dockTargetPlace turns a drop target into the zone and strip place a drop
// takes: a tree tabset's edge splits, and a join takes the end of the
// strip.
func dockTargetPlace(dst dockHost, t DockDropTarget) (dockZone, int) {
	if t.Node != nil && t.Edge != "" {
		return dockZoneOfEdge(t.Edge), -1
	}
	return dockZoneCenter, len(dst.tabs())
}

// dockZoneOfEdge is dockZoneEdge's reverse: the zone an edge splits off.
func dockZoneOfEdge(e DockEdge) dockZone {
	switch e {
	case DockLeft:
		return dockZoneLeft
	case DockRight:
		return dockZoneRight
	case DockTop:
		return dockZoneTop
	case DockBottom:
		return dockZoneBottom
	}
	return dockZoneCenter
}
