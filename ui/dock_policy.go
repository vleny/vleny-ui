package vlenyui

// dockTabs returns the tabs a drag would move, in model order.
func (d dockDrag) tabs() []DockTab {
	tabs := d.host.tabs()
	if d.whole {
		return append([]DockTab(nil), tabs...)
	}
	out := make([]DockTab, 0, len(d.indexes))
	for _, i := range d.indexes {
		if i >= 0 && i < len(tabs) {
			out = append(out, tabs[i])
		}
	}
	return out
}

// identities names the tabs a drag carries by the identity the track uses,
// in the order they appear in the source. It reads the source as it is now,
// so call it before the move detaches them.
func (d dockDrag) identities() []string {
	tabs := d.host.tabs()
	if d.whole {
		out := make([]string, len(tabs))
		for i, t := range tabs {
			out[i] = dockTabIdentity(d.host, t, i)
		}
		return out
	}
	out := make([]string, 0, len(d.indexes))
	for _, i := range d.indexes {
		if i >= 0 && i < len(tabs) {
			out = append(out, dockTabIdentity(d.host, tabs[i], i))
		}
	}
	return out
}

// dockAnyKeepAlive reports whether a host must build the bodies of its
// unchosen tabs too.
func dockAnyKeepAlive(tabs []DockTab) bool {
	for _, t := range tabs {
		if t.KeepAlive {
			return true
		}
	}
	return false
}

// protected reports whether the host is a tree tabset the caller pinned in
// place.
func (h dockHost) protected() bool {
	return h.kind == dockHostNode && h.node != nil && h.node.Protected
}

// dockZoneEdge names the edge a body zone splits off, empty for the center.
func dockZoneEdge(z dockZone) DockEdge {
	switch z {
	case dockZoneLeft:
		return DockLeft
	case dockZoneRight:
		return DockRight
	case dockZoneTop:
		return DockTop
	case dockZoneBottom:
		return DockBottom
	default:
		return ""
	}
}

// dockTargetFor names the drop a host and a zone would take. at is the strip
// insertion place, or -1 for a body drop.
func dockTargetFor(h dockHost, zone dockZone, at int) DockDropTarget {
	h = h.live()
	t := DockDropTarget{Edge: dockZoneEdge(zone)}
	switch h.kind {
	case dockHostBorder:
		t.Border = h.border
	case dockHostFloat:
		t.Float = h.float
	default:
		t.Node = h.node
	}
	t.Split = at < 0 && zone != dockZoneCenter && h.kind == dockHostNode
	return t
}

// dockNewFloatTarget names the floating panel a drag out of the dock makes.
func dockNewFloatTarget() DockDropTarget {
	return DockDropTarget{NewFloat: true}
}

// allowsDrop reports whether the kit may take a drop of d on target. A
// locked dock takes none; a protected tabset takes joins but not splits;
// the caller's DropAllowed must agree for every tab the drag carries.
func (s *dockRenderState) allowsDrop(d dockDrag, target DockDropTarget) bool {
	if s.props.Locked {
		return false
	}
	if d.host.protected() {
		return false
	}
	if target.Node != nil && target.Node.Protected && target.Split {
		return false
	}
	if s.props.DropAllowed == nil {
		return true
	}
	for _, t := range d.tabs() {
		if t.Disabled || !s.props.DropAllowed(t, target) {
			return false
		}
	}
	return true
}

// canDragTab reports whether a tab itself may be dragged.
func (s *dockRenderState) canDragTab(h dockHost, t DockTab) bool {
	return !s.props.Locked && !h.protected() && !t.Disabled
}

// canDragHost reports whether a header or rail may drag its whole tabset.
func (s *dockRenderState) canDragHost(h dockHost) bool {
	if s.props.Locked || h.protected() {
		return false
	}
	for _, t := range h.tabs() {
		if t.Disabled {
			return false
		}
	}
	return true
}

// locksLayout reports whether the kit may change the layout by pointer or
// keyboard at all.
func (s *dockRenderState) locksLayout(h dockHost) bool {
	return s.props.Locked || h.protected()
}
