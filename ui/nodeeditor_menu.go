package vlenyui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	"github.com/vleny/vleny-ui/ui/graph"
)

// buildContextMenu makes the built-in right-click menu offered when the host
// leaves context menus to the editor. The trigger is a hidden zero-size box at
// the pointer; the canvas opens the menu from a right-click it already handled.
func (s *NodeEditorState) buildContextMenu() {
	if s == nil || s.props.Events.OnContextMenu != nil || s.props.Behavior.ReadOnly ||
		!s.props.Labels.hasMenu() {
		return
	}
	// The menu opens at a screen anchor, not inside a zoomed node, so it keeps
	// the window's scale.
	scale := popupScale(ui.Current())
	m := ui.MenuBase(s.overlay.menuOpen)
	m.Trigger.
		Style(
			style.Position(style.Absolute),
			style.Dynamic(func() style.Attr {
				return style.Of(
					style.Left(s.overlay.menuX.Get()),
					style.Top(s.overlay.menuY.Get()),
					style.Width(0),
					style.Height(0),
					style.Opacity(0),
				)
			}),
			style.Cursor(style.CursorDefault),
		).
		TabStop(false).
		AccessHidden(true)
	m.Popup(func(panel ui.Element) {
		tk := theme.Snapshot()
		scalePopup(panel, scale)
		panel.Style(style.Margin(popoverGap, 0, 0, 0))
		applyPanel(panel, popupMetrics(tk))
		menuRows(tk, m, s.overlay.menuItems, nil, scale)
	})
}

// openContextMenu shows items at the screen anchor the canvas last hit and
// reports whether the menu took the right-click. An open menu cannot rebuild
// its rows in place, so a second right-click closes it and reopens it with the
// new rows once the dismissal has gone through.
func (s *NodeEditorState) openContextMenu(items []MenuItemProps, screen graph.Point) bool {
	if s == nil || len(items) == 0 || s.overlay.menuOpen == nil {
		return false
	}
	s.overlay.menuItems = items
	s.overlay.menuX.Set(float32(screen.X))
	s.overlay.menuY.Set(float32(screen.Y))
	s.resetAnchor()
	if !s.overlay.menuOpen.Peek() {
		s.overlay.menuOpen.Set(true)
		return true
	}
	s.overlay.menuOpen.Set(false)
	open := s.overlay.menuOpen
	if s.ctx != nil {
		s.ctx.Post(func() { open.Set(true) })
	} else {
		s.overlay.menuOpen.Set(true)
	}
	return true
}

// contextMenuItems builds the built-in rows for the entity under the pointer.
// It reads the selection for the entity kinds whose actions work on it, and
// hit and world for the wire's route point. An action that cannot apply, or a
// label the host left empty, adds no row.
func (s *NodeEditorState) contextMenuItems(ref graph.EntityRef, hit nodeEditorHit, world graph.Point) []MenuItemProps {
	var b nodeEditorMenuBuilder
	labels := s.props.Labels
	menu := labels.Menu
	switch ref.Kind {
	case graph.EntityNode, graph.EntityPort:
		ids := s.Selection.NodeIDs()
		if len(ids) == 0 {
			break
		}
		b.add(menu.Copy, false, func() { s.copySelection() })
		b.add(menu.Cut, false, func() {
			if s.copySelection() {
				s.deleteSelection()
			}
		})
		b.rule()
		// One row toggles each pair, labelled with the state the click moves
		// away from: every node disabled offers Enable, a mixed selection
		// offers Disable.
		collapsed, disabled, bypassed := true, true, true
		for _, id := range ids {
			n := s.active.Node(id)
			if n == nil {
				continue
			}
			collapsed = collapsed && n.Collapsed
			disabled = disabled && n.Disabled
			bypassed = bypassed && n.Bypassed
		}
		if collapsed {
			b.add(menu.Expand, false, func() { s.SetSelectionCollapsed(false) })
		} else {
			b.add(menu.Collapse, false, func() { s.SetSelectionCollapsed(true) })
		}
		if disabled {
			b.add(menu.Enable, false, func() { s.SetSelectionDisabled(false) })
		} else {
			b.add(menu.Disable, false, func() { s.SetSelectionDisabled(true) })
		}
		if bypassed {
			b.add(menu.Unbypass, false, func() { s.SetSelectionBypassed(false) })
		} else {
			b.add(menu.Bypass, false, func() { s.SetSelectionBypassed(true) })
		}
		b.rule()
		b.add(menu.Group, false, func() { s.GroupSelection() })
		if len(s.Selection.GroupIDs()) > 0 {
			b.add(menu.Ungroup, false, func() { s.UngroupSelection() })
		}
		b.add(menu.Raise, false, func() { s.RaiseSelection() })
		b.addAlignRows(s, len(ids))
		b.rule()
		b.add(menu.Delete, true, func() { s.deleteSelection() })
	case graph.EntityEdge:
		if !s.props.Behavior.Links.DisableReroute {
			switch hit.kind {
			case hitReroute:
				edge, point := hit.edge, hit.point
				b.add(labels.RemoveAnchor, false, func() { s.RemoveEdgePoint(edge, point) })
			case hitEdge, hitAddAnchor:
				edge, at := hit.edge, world
				b.add(labels.AddAnchor, false, func() { s.AddEdgePoint(edge, at) })
			}
		}
		edges := s.Selection.EdgeIDs()
		if len(edges) == 0 {
			break
		}
		b.rule()
		// A new tie needs two wires; with a tie selected the row adds the
		// wires to it, where one is enough.
		if len(edges) >= 2 || len(s.Selection.BundleIDs()) > 0 {
			b.add(menu.Bundle, false, func() { s.BundleSelection("") })
		}
		if s.selectionTied() {
			b.add(menu.Unbundle, false, func() { s.UnbundleSelection() })
		}
		b.rule()
		b.add(menu.Delete, true, func() { s.deleteSelection() })
	case graph.EntityGroup:
		gr := s.active.Group(hit.group)
		if gr == nil {
			break
		}
		if gr.Collapsed {
			b.add(menu.Expand, false, func() { s.SetGroupCollapsed(hit.group, false) })
		} else {
			b.add(menu.Collapse, false, func() { s.SetGroupCollapsed(hit.group, true) })
		}
		b.add(labels.FitGroup, false, func() { s.FitGroup(hit.group) })
		b.rule()
		b.add(menu.Ungroup, false, func() { s.UngroupSelection() })
		b.rule()
		b.add(menu.Delete, true, func() { s.deleteSelection() })
	case graph.EntityAnnotation:
		b.add(menu.Delete, true, func() { s.deleteSelection() })
	case graph.EntityBundle:
		b.add(menu.Unbundle, false, func() { s.UnbundleSelection() })
		b.rule()
		b.add(menu.Delete, true, func() { s.deleteSelection() })
	}
	return b.finish()
}

// selectionTied reports whether the selection holds a tie, or an edge a tie
// runs through, so the menu can offer Unbundle.
func (s *NodeEditorState) selectionTied() bool {
	if len(s.Selection.BundleIDs()) > 0 {
		return true
	}
	for _, id := range s.Selection.EdgeIDs() {
		if len(s.active.BundlesOfEdge(id)) > 0 {
			return true
		}
	}
	return false
}

// addAlignRows adds the alignment submenu and the two distribution rows for a
// selection of count nodes. Alignment needs two nodes and distribution three,
// so rows that cannot apply are left out; rows with an empty label are skipped
// like every other menu row.
func (b *nodeEditorMenuBuilder) addAlignRows(s *NodeEditorState, count int) {
	menu := s.props.Labels.Menu
	if count >= 2 {
		var align []MenuItemProps
		add := func(label string, action func()) {
			if label != "" {
				align = append(align, MenuItemProps{Label: label, Action: action})
			}
		}
		add(menu.AlignLeft, func() { s.AlignSelection(NodeEditorX, NodeEditorAlignStart) })
		add(menu.AlignCenter, func() { s.AlignSelection(NodeEditorX, NodeEditorAlignCenter) })
		add(menu.AlignRight, func() { s.AlignSelection(NodeEditorX, NodeEditorAlignEnd) })
		if len(align) > 0 {
			align = append(align, MenuItemProps{Separator: true})
		}
		add(menu.AlignTop, func() { s.AlignSelection(NodeEditorY, NodeEditorAlignStart) })
		add(menu.AlignMiddle, func() { s.AlignSelection(NodeEditorY, NodeEditorAlignCenter) })
		add(menu.AlignBottom, func() { s.AlignSelection(NodeEditorY, NodeEditorAlignEnd) })
		for len(align) > 0 && align[len(align)-1].Separator {
			align = align[:len(align)-1]
		}
		if menu.Align != "" && len(align) > 0 {
			b.items = append(b.items, MenuItemProps{Label: menu.Align, Submenu: align})
		}
	}
	if count >= 3 {
		b.add(menu.DistributeHorizontally, false, func() { s.DistributeSelection(NodeEditorX) })
		b.add(menu.DistributeVertically, false, func() { s.DistributeSelection(NodeEditorY) })
	}
}

// nodeEditorMenuBuilder collects rows and keeps one rule between groups of
// rows, without a leading or trailing one.
type nodeEditorMenuBuilder struct {
	items []MenuItemProps
}

func (b *nodeEditorMenuBuilder) add(label string, danger bool, action func()) {
	if label == "" || action == nil {
		return
	}
	b.items = append(b.items, MenuItemProps{Label: label, Danger: danger, Action: action})
}

func (b *nodeEditorMenuBuilder) rule() {
	if len(b.items) == 0 || b.items[len(b.items)-1].Separator {
		return
	}
	b.items = append(b.items, MenuItemProps{Separator: true})
}

func (b *nodeEditorMenuBuilder) finish() []MenuItemProps {
	for len(b.items) > 0 && b.items[len(b.items)-1].Separator {
		b.items = b.items[:len(b.items)-1]
	}
	return b.items
}
