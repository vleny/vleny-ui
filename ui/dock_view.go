package vlenyui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// tabset draws one leaf of the tree: its header strip and the chosen tab's
// body.
func (s *dockRenderState) tabset(n *DockNode) {
	if n == nil {
		return
	}
	host := dockHostOfNode(n)
	col := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip)).Key(dockNodeKey(n))
	col.Children(func() {
		s.tabsetHeader(host)
		s.tabsetBody(n, host)
	})
}

// tabsetHeader draws the strip and its trailing actions.
func (s *dockRenderState) tabsetHeader(host dockHost) {
	tk := s.tk
	if s.props.WrapTabs {
		header := ui.Column().Style(style.NoShrink(true), style.Width(style.Fill), style.Background(tk.Surface))
		header.Children(func() {
			// Every tab shows when they wrap, so only the maximize action
			// has a place here.
			s.stripRow(host, true)
			ui.Row().Style(style.NoShrink(true), style.Width(style.Fill), style.Padding(0, s.m.tabStripInset, 0, s.m.tabStripInset), style.Gap(s.m.tabStripGap), style.Justify(style.End)).Children(func() {
				s.headerActions(host, "wrap")
				s.maximizeAction(host)
			})
		})
		header.OnPressInside(func() { s.setActive(host) })
		s.headerDrag(header, host)
		s.headerRule(header)
		return
	}
	header := ui.Row().Style(style.Height(s.m.tabStripHeight), style.NoShrink(true), style.Width(style.Fill), style.Background(tk.Surface), style.Align(style.Center))
	var res dockStripRow
	var view ui.Element
	header.Children(func() {
		view = ui.ScrollView().Style(style.Grow(1), style.Height(s.m.tabStripHeight), style.Direction(style.Horizontal), style.Overflow(style.ScrollX))
		view.Children(func() {
			res = s.stripRow(host, false)
		})
		// The trailing actions keep their room while the strip scrolls.
		ui.Row().Style(style.NoShrink(true), style.Padding(0, s.m.tabStripInset, 0, s.m.tabStripInset), style.Gap(s.m.tabStripGap), style.Align(style.Center)).Children(func() {
			s.headerActions(host, "tabset")
			s.overflowAction(host, view, res)
			s.maximizeAction(host)
		})
	})
	header.OnPressInside(func() { s.setActive(host) })
	s.headerDrag(header, host)
	s.headerRule(header)
}

// headerDrag lets the empty room of a header drag the whole tabset, and
// floats it when let go where nothing takes it.
func (s *dockRenderState) headerDrag(header ui.Element, host dockHost) {
	if len(host.tabs()) == 0 || !s.canDragHost(host) {
		return
	}
	d := dockDrag{host: host, whole: true, owner: s, session: &dockDragSession{}}
	s.withTabData(header.Drag(d).DragStartDistance(dragStartDistance).
		DragLook(tabDragLook(theme.RadiusSM)...).
		OnDragging(func(in bool) {
			if in {
				s.beginDrag(d)
				return
			}
			s.endDrag()
		}).
		OnDragMissed(func(at ui.Point) { s.dragMissed(d, at) }), d, host.tabs())
}

// dragMissed floats a drag let go outside the dock, or cancels one let go
// inside where no host took it.
func (s *dockRenderState) dragMissed(d dockDrag, at ui.Point) {
	pt, outside := s.dockFloatPoint(at)
	if !outside {
		return
	}
	if !s.allowsDrop(d, dockNewFloatTarget()) {
		return
	}
	s.queue(dockAction{kind: dockActFloat, host: d.host, point: pt, drag: d})
}

// headerRule draws the hairline under a tabset header.
func (s *dockRenderState) headerRule(header ui.Element) {
	header.Draw(func(pl *ui.Painter, r ui.Rect) {
		pl.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - ruleHeight, W: r.W, H: ruleHeight}, theme.Border, 0)
	})
}

// overflowAction draws the button that lists tabs the strip cannot show.
func (s *dockRenderState) overflowAction(host dockHost, view ui.Element, res dockStripRow) {
	if s.props.Labels.Overflow == "" || len(res.tabs) == 0 {
		return
	}
	// The strip's boxes are the frame before's, so the list is made again as
	// the scroller's size changes; it is kept while the same tabs stay hidden.
	ui.DynamicOnFunc(func() []int {
		view.Size().Get()
		return s.hiddenTabs(view, res)
	}, func(hidden []int) {
		if len(hidden) == 0 {
			return
		}
		items := make([]MenuItemProps, 0, len(hidden))
		for _, model := range hidden {
			if model < 0 || model >= len(res.data) {
				continue
			}
			// The strip's snapshot names the tab; its place is looked up when
			// the row is chosen, since a close may have shifted the model.
			t := res.data[model]
			items = append(items, MenuItemProps{Label: t.Title, Action: func() {
				at := model
				if t.ID != "" {
					at = dockTabIndex(host.tabs(), t.ID)
				}
				if at < 0 || at >= len(host.tabs()) {
					return
				}
				if *host.selectedPtr() != at {
					*host.selectedPtr() = at
					s.changed = true
				}
				s.scrollTab(host, at)
				s.bump()
			}})
		}
		// The dock is laid out in the window, not inside a zoomed node, so its
		// menu keeps the window's scale.
		scale := popupScale(ui.Current())
		mb := ui.MenuBase(s.menuOpen(host))
		mb.Popup(func(panel ui.Element) {
			scalePopup(panel, scale)
			applyPanel(panel, popupMetrics(s.tk))
			menuRows(s.tk, mb, items, nil, scale)
		}, ui.Placement{Offset: popoverGap})
		StyleActionIcon(mb.Trigger, Icon("ellipsis"), ActionIconProps{
			BlockSize: s.m.headerActionSize,
			GlyphSize: s.m.headerActionGlyph,
			Title:     s.props.Labels.Overflow,
		})
		s.noteFocus("overflow:"+dockHostKey(host), mb.Trigger, "", -1)
	}, slices.Equal)
}

// hiddenTabs returns the model indexes of tabs that fall outside the
// scroller's view.
func (s *dockRenderState) hiddenTabs(view ui.Element, res dockStripRow) []int {
	vb := view.LayoutBounds()
	if vb.W <= 0 {
		return nil
	}
	var hidden []int
	for i, e := range res.tabs {
		b := e.LayoutBounds()
		if b.W <= 0 {
			continue
		}
		if b.X+b.W <= vb.X || b.X >= vb.X+vb.W {
			hidden = append(hidden, res.order[i])
		}
	}
	return hidden
}

// maximizeAction draws the button that shows one tabset alone.
// maximizedLabel names the action host offers: Restore while it is
// maximized, Maximize otherwise; empty hides the action. A tree of one
// tabset has nothing to maximize against, so it offers none.
func (s *dockRenderState) maximizedLabel(host dockHost) string {
	if s.props.Locked {
		return ""
	}
	if host.kind == dockHostNode && dockTabsets(s.layout.Root) < 2 {
		return ""
	}
	if id := host.id(); id != "" && s.layout.Maximized == id {
		// A program that names only Maximize still gets a way back.
		if s.props.Labels.Restore != "" {
			return s.props.Labels.Restore
		}
	}
	return s.props.Labels.Maximize
}

func (s *dockRenderState) maximizeAction(host dockHost) {
	label := s.maximizedLabel(host)
	if label == "" {
		return
	}
	icon := "maximize"
	if id := host.id(); id != "" && s.layout.Maximized == id {
		icon = "minimize"
	}
	b := ActionIcon(Icon(icon), ActionIconProps{
		BlockSize: s.m.headerActionSize,
		GlyphSize: s.m.headerActionGlyph,
		Title:     label,
	})
	s.noteFocus("maximize:"+dockHostKey(host), b, "", -1)
	b.OnClick(func() {
		s.toggleMaximize(host)
	})
}

// toggleMaximize shows host alone, or puts the layout back. A tree tabset
// needs another tabset to reveal; a tool group or floating panel fills the
// work area on its own.
func (s *dockRenderState) toggleMaximize(host dockHost) {
	if s.props.Locked {
		return
	}
	if host.kind == dockHostNode && dockTabsets(s.layout.Root) < 2 {
		return
	}
	host = host.live()
	if id := host.id(); id != "" && s.layout.Maximized == id {
		s.layout.Maximized = ""
		s.changed = true
		s.bump()
		return
	}
	id := host.ensureID(s.layout)
	if id == "" {
		return
	}
	if h, ok := dockMaxHost(s.layout, id); ok {
		host = h
	}
	// A tool group shows nothing until its panel opens.
	if p := host.openPtr(); p != nil {
		*p = true
	}
	s.layout.Maximized = id
	s.changed = true
	s.bump()
}

// tabsetBody draws the chosen tab's body, or the placeholder of an empty
// tabset.
func (s *dockRenderState) tabsetBody(n *DockNode, host dockHost) {
	tk := s.tk
	body := ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.Overflow(style.Clip), style.Background(tk.SurfaceRaised))
	if len(n.Tabs) == 0 {
		// The empty slot may add a tab to the tabset. Draw what it made in a
		// holder that goes when it did, and build the new tab's body in this
		// same pass.
		body.Children(func() {
			holder := ui.Column().Style(style.Grow(1), style.Width(style.Fill))
			holder.Children(func() {
				if s.props.Empty != nil {
					s.props.Empty(n)
				}
			})
			if len(n.Tabs) > 0 {
				holder.Hidden(true)
				s.changed = true
				// The header was drawn before this slot ran, with the tabset
				// empty. A rebuild after the handler gives it the new tab;
				// the next build finds tabs, so it does not ask again.
				s.c.Post(s.bump)
			}
		})
	}
	if len(n.Tabs) > 0 {
		tabs := append([]DockTab(nil), n.Tabs...)
		n.Selected = dockClampIndex(n.Selected, len(tabs))
		s.noteSelected(host, tabs[n.Selected])
		body.Children(func() { s.tabBodies(host, body, tabs, n.Selected) })
	}
	s.bindBodyDrop(host, body)
}

// maximizedHost draws a border tool group or floating panel alone in the
// work area while it is maximized: its strip, so its tabs stay reachable,
// and its chosen body, with the restore action at the strip's end.
func (s *dockRenderState) maximizedHost(host dockHost) {
	host = host.live()
	tabs := append([]DockTab(nil), host.tabs()...)
	selected := dockClampIndex(*host.selectedPtr(), len(tabs))
	*host.selectedPtr() = selected
	tk := s.tk
	col := ui.Column().Style(
		style.Width(style.Fill), style.Height(style.Fill),
		style.Overflow(style.Clip), style.Background(tk.Canvas),
	)
	col.Children(func() {
		header := ui.Row().Style(
			style.Height(s.m.tabStripHeight), style.NoShrink(true),
			style.Width(style.Fill), style.Background(tk.Surface), style.Align(style.Center),
		)
		var res dockStripRow
		var view ui.Element
		header.Children(func() {
			view = ui.ScrollView().Style(
				style.Grow(1), style.Height(s.m.tabStripHeight),
				style.Direction(style.Horizontal), style.Overflow(style.ScrollX),
			)
			view.Children(func() {
				res = s.stripRow(host, false)
			})
			ui.Row().Style(
				style.NoShrink(true), style.Padding(0, s.m.tabStripInset, 0, s.m.tabStripInset),
				style.Gap(s.m.tabStripGap), style.Align(style.Center),
			).Children(func() {
				s.headerActions(host, "max")
				s.overflowAction(host, view, res)
				s.maximizeAction(host)
			})
		})
		header.OnPressInside(func() { s.setActive(host) })
		s.headerRule(header)

		body := ui.Column().Style(
			style.Grow(1), style.Width(style.Fill),
			style.Overflow(style.Clip), style.Background(tk.SurfaceRaised),
		)
		if len(tabs) > 0 {
			s.noteSelected(host, tabs[selected])
			body.Children(func() { s.tabBodies(host, body, tabs, selected) })
		}
		s.bindBodyDrop(host, body)
	})
}

// dockBodySpec is the tab data a body panel is built from.
type dockBodySpec struct {
	key string
	tab DockTab
}

// dockLiveBody names one body the persistent layer keeps: key finds its
// tab and gen makes a new row when a body must be made again.
type dockLiveBody struct {
	key string
	gen uint64
}

// Equal reports whether b names the same body as o: the same tab and the
// same generation.
func (b dockLiveBody) Equal(o dockLiveBody) bool {
	return b.key == o.key && b.gen == o.gen
}

// equalLiveBodies reports whether two live-body lists name the same bodies in
// the same order.
func equalLiveBodies(a, b []dockLiveBody) bool {
	return slices.EqualFunc(a, b, dockLiveBody.Equal)
}

// dockBodyWant is one body this build wants in a host's body slot.
type dockBodyWant struct {
	tab     DockTab
	parent  ui.Element
	visible bool
}

// dockBodyKeyFor names a tab's body across hosts: by tab ID when it has
// one, so a move keeps the mounted body; a tab without an ID keeps its
// place in its host and loses its body when it moves, as before.
func dockBodyKeyFor(h dockHost, t DockTab, i int) string {
	if t.ID != "" {
		return "t:" + t.ID
	}
	return "u:" + dockHostKey(h) + "#" + fmt.Sprint(i)
}

// tabBodies asks this build for the chosen tab's body and the bodies of
// the tabs kept alive, hidden in place so their state survives the switch.
// The bodies themselves live in the persistent layer; attachBodies moves
// the ones already made into the slots built here.
func (s *dockRenderState) tabBodies(host dockHost, body ui.Element, tabs []DockTab, selected int) {
	for i, t := range tabs {
		if i != selected && !t.KeepAlive {
			continue
		}
		key := dockBodyKeyFor(host, t, i)
		ident := dockBodyIdentity(host, t, i)
		on := i == selected
		if s.built != nil {
			s.built[ident] = t
		}
		s.specs[key] = dockBodySpec{key: key, tab: t}
		s.want[key] = dockBodyWant{tab: t, parent: body, visible: on}
		if _, seen := s.wantSeen[key]; !seen {
			s.wantSeen[key] = true
			s.wantOrder = append(s.wantOrder, key)
		}
	}
}

// makeBody builds a tab's body panel in the persistent layer. Its row
// owner keeps the panel and its bindings while the tab stays mounted; the
// panel is parented by parking so it can move between hosts.
func (s *dockRenderState) makeBody(b dockLiveBody) {
	spec, ok := s.specs[b.key]
	if !ok {
		return
	}
	t := spec.tab
	var panel ui.Element
	s.parking.Children(func() {
		panel = ui.Column().Key(b.key).Role(ui.RoleTabPanel).Label(t.Title)
		panel.Style(style.Width(style.Fill), style.Height(style.Fill))
		panel.Children(func() {
			if s.props.Content != nil {
				s.props.Content(t)
			}
		})
	})
	if !panel.Valid() {
		return
	}
	s.panels[b.key] = panel
	s.watchBodySize(b.key, panel)
	ui.OnCleanup(func() {
		if cur, ok := s.panels[b.key]; ok && cur.ID() == panel.ID() {
			delete(s.panels, b.key)
			delete(s.mountedTabs, b.key)
			if panel.Valid() {
				panel.Remove()
			}
		}
	})
	s.attachBody(b.key, panel)
}

// watchBodySize reports a mounted body's new size while the tab stays
// mounted; the first size is not a resize.
func (s *dockRenderState) watchBodySize(key string, panel ui.Element) {
	size := panel.Size()
	ui.Watch(size.Get, func(v, prev ui.Size) {
		if prev.Width <= 0 && prev.Height <= 0 {
			return
		}
		if v.Width == prev.Width && v.Height == prev.Height {
			return
		}
		if s.props.OnResize == nil {
			return
		}
		if spec, ok := s.specs[key]; ok {
			s.props.OnResize(spec.tab, v.Width, v.Height)
		}
	})
}

// attachBody moves a freshly made body panel from the parking layer into
// the slot this build asked for.
func (s *dockRenderState) attachBody(key string, panel ui.Element) {
	w, ok := s.want[key]
	if !ok {
		panel.Hidden(true)
		return
	}
	if !panel.ReparentTo(w.parent) {
		s.dropCachedBody(key, panel)
		return
	}
	panel.Label(w.tab.Title)
	panel.Hidden(!w.visible)
	s.mountedTabs[key] = w.tab
}

// attachBodies moves the bodies already made into the slots of this
// build. A body that cannot move is dropped and made again by its row.
func (s *dockRenderState) attachBodies() {
	for _, key := range s.wantOrder {
		panel, ok := s.panels[key]
		if !ok || !panel.Valid() {
			delete(s.panels, key)
			delete(s.mountedTabs, key)
			continue
		}
		w := s.want[key]
		// A tab without an ID is known by its place, so a different tab
		// taking that place must not inherit the body left there.
		if prev, seen := s.mountedTabs[key]; seen && !strings.HasPrefix(key, "t:") && prev != w.tab {
			s.dropCachedBody(key, panel)
			continue
		}
		if !panel.ReparentTo(w.parent) {
			s.dropCachedBody(key, panel)
			continue
		}
		panel.Label(w.tab.Title)
		panel.Hidden(!w.visible)
		s.mountedTabs[key] = w.tab
	}
	s.pruneSlots()
}

// dropCachedBody discards a body that could not be moved and asks for its row
// to make a new one.
func (s *dockRenderState) dropCachedBody(key string, panel ui.Element) {
	if cur, ok := s.panels[key]; ok && cur.ID() == panel.ID() {
		delete(s.panels, key)
		delete(s.mountedTabs, key)
	}
	if panel.Valid() {
		panel.Remove()
	}
	s.bodyGen[key]++
	s.c.Post(func() { s.liveBodies.Set(s.liveTokens()) })
}

// headerActions puts the caller's trailing header controls in a persistent
// slot keyed by site and host, so a rebuild moves the same element and the
// focus inside it stays.
func (s *dockRenderState) headerActions(host dockHost, site string) {
	if s.props.HeaderActions == nil {
		return
	}
	key := "header:" + site + ":" + dockHostKey(host)
	slot := ui.Row().Style(style.Gap(s.m.tabStripGap), style.Align(style.Center))
	if content, ok := s.slots[key]; ok && content.Valid() {
		content.ReparentTo(slot)
		return
	}
	var content ui.Element
	slot.Children(func() {
		content = ui.Row().Style(style.Gap(s.m.tabStripGap), style.Align(style.Center))
		content.Children(func() {
			s.props.HeaderActions(dockTargetFor(host, dockZoneCenter, -1))
		})
	})
	if content.Valid() {
		s.slots[key] = content
	}
}

// pruneSlots forgets chrome slots whose content left with an old build.
func (s *dockRenderState) pruneSlots() {
	for key, el := range s.slots {
		if !el.Valid() {
			delete(s.slots, key)
		}
	}
}

// noteFocus records a focusable chrome control of this build under key.
func (s *dockRenderState) noteFocus(key string, el ui.Element, hostKey string, model int) {
	if !el.Valid() {
		return
	}
	for i := range s.focusEls {
		if s.focusEls[i].key == key {
			s.focusEls[i] = dockFocusEl{key: key, el: el, hostKey: hostKey, model: model}
			return
		}
	}
	s.focusEls = append(s.focusEls, dockFocusEl{key: key, el: el, hostKey: hostKey, model: model})
}

// noteFocusBeforeBuild finds the chrome control that had the focus before
// this build removes it, so restoreFocus can give the focus back to the
// control that replaces it.
func (s *dockRenderState) noteFocusBeforeBuild() {
	s.prevFocus = slices.Clone(s.focusEls)
	s.focusEls = s.focusEls[:0]
	s.focusSaved, s.hasSaved = dockFocusEl{}, false
	s.focusTaken = false
	ui.Untrack(func() bool {
		for _, f := range s.prevFocus {
			if f.el.Valid() && f.el.Focused() {
				s.focusSaved, s.hasSaved = f, true
				return true
			}
		}
		for _, f := range s.prevFocus {
			if f.el.Valid() && f.el.FocusWithin() {
				s.focusSaved, s.hasSaved = f, true
				return true
			}
		}
		return false
	})
}

// restoreFocus gives the focus to the control replacing the one that had
// it before the build. A tab or its close button that left hands it to the
// tab at the same place, or the last one left in that host.
func (s *dockRenderState) restoreFocus() {
	saved, ok := s.focusSaved, s.hasSaved
	s.prevFocus = nil
	s.focusSaved, s.hasSaved = dockFocusEl{}, false
	if !ok || s.focusTaken {
		return
	}
	for _, f := range s.focusEls {
		if f.key == saved.key {
			f.el.AutoFocus()
			return
		}
	}
	if saved.hostKey != "" {
		if tabs := s.tabEls[saved.hostKey]; len(tabs) > 0 {
			i := min(saved.model, len(tabs)-1)
			if i >= 0 && tabs[i].Valid() {
				tabs[i].AutoFocus()
			}
		}
	}
}

// liveTokens returns the bodies this build wants, each with the
// generation of the panel that stands for it.
func (s *dockRenderState) liveTokens() []dockLiveBody {
	tokens := make([]dockLiveBody, 0, len(s.wantOrder))
	for _, key := range s.wantOrder {
		tokens = append(tokens, dockLiveBody{key: key, gen: s.bodyGen[key]})
	}
	return tokens
}

// syncLiveBodies updates the persistent rows to the bodies this build
// wants: rows for tabs that left go, rows for new tabs are made.
func (s *dockRenderState) syncLiveBodies() {
	tokens := s.liveTokens()
	if equalLiveBodies(tokens, s.liveBodies.Peek()) {
		return
	}
	// A Dynamic's body only reads; Watch's apply is where a write belongs.
	// Reading rev keeps the watch non-static while it runs once per build.
	ui.WatchFunc(func() []dockLiveBody {
		s.rev.Get()
		return tokens
	}, func(v, _ []dockLiveBody) {
		s.liveBodies.Set(v)
	}, nil)
}

// bindBodyDrop makes body take a dragged tab: its center adds the tab to
// the tabset, an edge splits the tabset there. The decoration follows the
// pointer with signals, so a drag does not rebuild the dock.
func (s *dockRenderState) bindBodyDrop(host dockHost, body ui.Element) {
	ov := s.bodyOver(host)
	size := body.Size()
	body.OnPressInside(func() { s.setActive(host) })
	body.OnDrop(func(v dockDrag, at ui.Point) {
		if s.foreignDrag(v) {
			s.adopt(host, v, dockZoneAtPoint(body, at), -1)
			return
		}
		s.dropBody(host, body, v, at)
	})
	body.OnDragMove(func(v dockDrag, at ui.Point) {
		zone := dockZoneAtPoint(body, at)
		if !s.overOK(v, dockTargetFor(host, zone, -1)) {
			ov.over.Set(false)
			return
		}
		ov.zone.Set(zone)
		ov.over.Set(true)
	})
	body.OnDragOver(func(v dockDrag, in bool) {
		if !in {
			ov.over.Set(false)
			return
		}
		if !s.overOK(v, dockTargetFor(host, ov.zone.Peek(), -1)) {
			return
		}
		ov.over.Set(true)
	})
	if s.props.CrossWindow {
		// Data from another window carries no value of this one, so the tab
		// joins the tabset at its center.
		body.OnDataDrop(dockDataOptions(), func(drop transfer.Drop) {
			s.adoptData(host, drop, dockZoneCenter, -1)
		})
	}
	body.Children(func() {
		ui.Show(ov.over, func() {
			ui.Box().IgnoreInput(true).Style(
				style.Position(style.Absolute),
				style.Radius(theme.RadiusSM),
				style.ZIndex(1),
				style.BorderWidth(ruleHeight),
				style.BorderColor(theme.Primary),
				style.Background(theme.Primary.Alpha(dockDropFillAlpha)),
				style.Left(func() style.Length {
					x, _, _, _ := dockDropBox(ov.zone.Get(), size.Get().Width, size.Get().Height)
					return style.Px(x)
				}),
				style.Top(func() style.Length {
					_, y, _, _ := dockDropBox(ov.zone.Get(), size.Get().Width, size.Get().Height)
					return style.Px(y)
				}),
				style.Width(func() style.Length {
					_, _, w, _ := dockDropBox(ov.zone.Get(), size.Get().Width, size.Get().Height)
					return style.Px(w)
				}),
				style.Height(func() style.Length {
					_, _, _, h := dockDropBox(ov.zone.Get(), size.Get().Width, size.Get().Height)
					return style.Px(h)
				}),
			)
		})
	})
}

// dropBody queues the drop of a tab on body, the element that took it, so
// its zone is read from where the pointer let go.
func (s *dockRenderState) dropBody(host dockHost, body ui.Element, v dockDrag, at ui.Point) {
	zone := dockZoneAtPoint(body, at)
	target := dockTargetFor(host, zone, -1)
	if !s.allowsDrop(v, target) {
		return
	}
	s.queue(dockAction{kind: dockActDrop, host: host, drag: v, zone: zone, at: -1})
}

// dockZoneAtPoint returns the zone of e at a window point.
func dockZoneAtPoint(e ui.Element, at ui.Point) dockZone {
	x, y, ok := e.WindowToLocal(at.X, at.Y)
	if !ok {
		return dockZoneCenter
	}
	b := e.LayoutBounds()
	return dockZoneAt(x, y, b.W, b.H)
}

// dockDropBox returns the rectangle a drop on a body of w by h shows.
func dockDropBox(zone dockZone, w, h float32) (x, y, rw, rh float32) {
	if w <= 0 || h <= 0 {
		return 0, 0, 0, 0
	}
	const inset = dockDropInset
	switch zone {
	case dockZoneLeft:
		x, y, rw, rh = inset, inset, w/2-inset, h-2*inset
	case dockZoneRight:
		rw, rh = w/2-inset, h-2*inset
		x, y = w-inset-rw, inset
	case dockZoneTop:
		x, y, rw, rh = inset, inset, w-2*inset, h/2-inset
	case dockZoneBottom:
		rw, rh = w-2*inset, h/2-inset
		x, y = inset, h-inset-rh
	default:
		x, y, rw, rh = inset, inset, w-2*inset, h-2*inset
	}
	return x, y, rw, rh
}

// borderDrop makes a border rail or panel take a dragged tab.
func (s *dockRenderState) borderDrop(host dockHost, e ui.Element, panel bool) {
	ov := s.borderOver(host)
	at := len(host.tabs())
	if panel {
		at = -1
	}
	e.OnPressInside(func() { s.setActive(host) })
	e.OnDrop(func(v dockDrag, _ ui.Point) {
		if s.foreignDrag(v) {
			s.adopt(host, v, dockZoneCenter, at)
			return
		}
		if !s.allowsDrop(v, dockTargetFor(host, dockZoneCenter, at)) {
			return
		}
		s.queue(dockAction{kind: dockActDrop, host: host, drag: v,
			zone: dockZoneCenter, at: at})
	})
	e.OnDragMove(func(v dockDrag, _ ui.Point) {
		if !s.overOK(v, dockTargetFor(host, dockZoneCenter, 0)) {
			ov.over.Set(false)
			return
		}
		ov.over.Set(true)
	})
	e.OnDragOver(func(v dockDrag, in bool) {
		if !in {
			ov.over.Set(false)
			return
		}
		if s.overOK(v, dockTargetFor(host, dockZoneCenter, 0)) {
			ov.over.Set(true)
		}
	})
	if s.props.CrossWindow {
		e.OnDataDrop(dockDataOptions(), func(drop transfer.Drop) {
			s.adoptData(host, drop, dockZoneCenter, len(host.tabs()))
		})
	}
	e.Children(func() {
		ui.Show(ov.over, func() {
			ui.Box().IgnoreInput(true).Style(
				style.Position(style.Absolute),
				style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
				style.Background(theme.Primary.Alpha(dockDropTintAlpha)),
			)
		})
	})
}

// floatIndex returns the place of the floating panel with id, or -1. A close
// runs while the panels are built, and the caller's DockRemoveTab compacts the
// slice the build walks, so a panel found before it must be looked up again.
func (s *dockRenderState) floatIndex(id string) int {
	if id == "" {
		return -1
	}
	for i := range s.layout.Floating {
		if s.layout.Floating[i].ID == id {
			return i
		}
	}
	return -1
}

// floats draws the floating panels above the tree.
func (s *dockRenderState) floats() {
	db := s.dock.LayoutBounds()
	// A close runs while a panel is built, and the caller may remove that
	// panel, which compacts the slice this loop walks. Keep the IDs read now
	// and find each panel again before drawing it.
	ids := make([]string, 0, len(s.layout.Floating))
	for _, i := range s.floatOrder() {
		ids = append(ids, s.layout.Floating[i].ID)
	}
	normal, top := 0, 0
	for _, id := range ids {
		i := s.floatIndex(id)
		if i < 0 {
			continue
		}
		f := &s.layout.Floating[i]
		if len(f.Tabs) == 0 || f.ID == s.layout.Maximized {
			continue
		}
		// Keep the panel reachable without shrinking the size the caller
		// stored: a narrow window must not flatten it for good.
		if db.W > 0 {
			f.X = max(0, min(f.X, db.W-min(f.W, db.W)))
		}
		if db.H > 0 {
			f.Y = max(0, min(f.Y, db.H-min(f.H, db.H)))
		}
		f.Selected = dockClampIndex(f.Selected, len(f.Tabs))
		order := normal
		tier := 0
		if f.AlwaysOnTop {
			order = top
			tier = 1
			top++
		} else {
			normal++
		}
		s.floatPanel(f, i, s.floatSignals(f, tier, order))
	}
}

// floatOrder returns the panel indexes in drawing order: the ordinary ones
// first, then those kept always on top, each in model order.
func (s *dockRenderState) floatOrder() []int {
	out := make([]int, 0, len(s.layout.Floating))
	for i := range s.layout.Floating {
		if !s.layout.Floating[i].AlwaysOnTop {
			out = append(out, i)
		}
	}
	for i := range s.layout.Floating {
		if s.layout.Floating[i].AlwaysOnTop {
			out = append(out, i)
		}
	}
	return out
}

// dockRaiseFloat puts the panel with id last among the panels of its tier,
// so it draws above them, and reports whether the order changed.
func dockRaiseFloat(l *DockLayout, id string) bool {
	if id == "" {
		return false
	}
	at := -1
	for i := range l.Floating {
		if l.Floating[i].ID == id {
			at = i
			break
		}
	}
	if at < 0 {
		return false
	}
	f := l.Floating[at]
	var normal, top []DockFloat
	for i, x := range l.Floating {
		if i == at {
			continue
		}
		if x.AlwaysOnTop {
			top = append(top, x)
		} else {
			normal = append(normal, x)
		}
	}
	if f.AlwaysOnTop {
		top = append(top, f)
	} else {
		normal = append(normal, f)
	}
	next := append(normal, top...)
	changed := false
	for i := range next {
		if next[i].ID != l.Floating[i].ID {
			changed = true
			break
		}
	}
	if !changed {
		return false
	}
	l.Floating = next
	return true
}

// raiseFloat puts a floating panel above the others of its tier when it is
// pressed. It changes the model order for the next build and the panel's
// z-index now, so the press does not remake what it pressed.
func (s *dockRenderState) raiseFloat(id string) {
	at := s.floatIndex(id)
	if at < 0 {
		return
	}
	f := &s.layout.Floating[at]
	fs := s.floatStates[id]
	tier := 0
	if f.AlwaysOnTop {
		tier = 1
	}
	if fs != nil {
		base := dockFloatZBase + tier*dockFloatZTop
		greatest := base
		for i := range s.layout.Floating {
			other := &s.layout.Floating[i]
			if other.AlwaysOnTop != f.AlwaysOnTop {
				continue
			}
			if o := s.floatStates[other.ID]; o != nil && o.z.Peek() > greatest {
				greatest = o.z.Peek()
			}
		}
		fs.z.OwnedWrite().Set(greatest + 1)
	}
	if dockRaiseFloat(s.layout, id) {
		// The order changed; report it now, since the press must not rebuild
		// what it pressed.
		if s.props.OnChange != nil {
			s.props.OnChange(s.layout)
		}
	}
}

// dockFloatGrip names one resize grip of a floating panel.
type dockFloatGrip struct {
	x, y, w, h float32
	cursor     style.CursorShape
	left       bool
	right      bool
	top        bool
	bottom     bool
}

// floatPanel draws one floating panel.
func (s *dockRenderState) floatPanel(f *DockFloat, i int, fs *dockFloatSignals) {
	tk := s.tk
	id := f.ID
	host := dockHostOfFloat(f, s.layout)
	key := any(id)
	if id == "" {
		key = i
	}
	panel := ui.Column().Key(key).Style(
		style.Position(style.Absolute),
		style.Left(func() style.Length { return style.Px(s.floatX(fs)) }),
		style.Top(func() style.Length { return style.Px(s.floatY(fs)) }),
		style.Width(func() style.Length { return style.Px(s.floatW(fs)) }),
		style.Height(func() style.Length { return style.Px(s.floatH(fs)) }),
		style.Overflow(style.Clip),
		style.Radius(tk.RadiusLG),
		style.Background(tk.SurfaceRaised),
		style.BorderWidth(ruleHeight),
		style.BorderColor(tk.Border),
		style.ZIndex(fs.z),
	)
	panel = tk.Elevate(panel, theme.ElevationOverlay)
	panel.OnPressInside(func() {
		s.raiseFloat(id)
		s.setActive(host)
	})
	panel.Children(func() {
		s.floatHeader(f, host, fs)
		// The header's actions may close or pop out the chosen tab while the
		// panel is made; a close may have taken the whole panel out or
		// shuffled the slice, so find the panel again before using it.
		at := s.floatIndex(id)
		if at < 0 {
			return
		}
		f = &s.layout.Floating[at]
		host = dockHostOfFloat(f, s.layout)
		if len(f.Tabs) == 0 {
			return
		}
		tabs := append([]DockTab(nil), f.Tabs...)
		f.Selected = dockClampIndex(f.Selected, len(tabs))
		s.noteSelected(host, tabs[f.Selected])
		body := ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.Overflow(style.Clip), style.Background(tk.SurfaceRaised))
		body.Children(func() { s.tabBodies(host, body, tabs, f.Selected) })
		s.bindBodyDrop(host, body)
		if !s.props.Locked {
			s.floatHandles(f, fs)
		}
	})
}

// syncFloatBounds copies the model's boxes into the signals the panel styles
// read, so a build after the caller moved a panel or the dock clamped it
// shows the new box. The build is a binding and only reads, so a Watch's
// apply calls this after the model is settled.
func (s *dockRenderState) syncFloatBounds() {
	present := make(map[string]bool, len(s.layout.Floating))
	normal, top := 0, 0
	for _, i := range s.floatOrder() {
		f := &s.layout.Floating[i]
		present[f.ID] = true
		tier, order := 0, normal
		if f.AlwaysOnTop {
			tier, order = 1, top
			top++
		} else {
			normal++
		}
		fs := s.floatStates[f.ID]
		if fs == nil {
			continue
		}
		fs.x.Set(f.X)
		fs.y.Set(f.Y)
		fs.w.Set(f.W)
		fs.h.Set(f.H)
		// The panel the signals belonged to may have closed and a new one
		// taken its ID; the stacking follows the new panel's tier and place.
		if z := dockFloatZBase + tier*dockFloatZTop + order; fs.z.Peek() != z {
			fs.z.Set(z)
		}
	}
	// A panel that left the layout keeps no state: its ID may be given to a
	// panel made later, which must start from its own model.
	for id := range s.floatStates {
		if !present[id] {
			delete(s.floatStates, id)
		}
	}
}

// floatX and its siblings return a floating panel's box within the dock,
// clipped to the room the dock has now.
func (s *dockRenderState) floatX(fs *dockFloatSignals) float32 {
	db := s.dockSize.Get()
	x := fs.x.Get()
	if db.Width > 0 {
		x = max(0, min(x, db.Width-s.floatW(fs)))
	}
	return x
}

func (s *dockRenderState) floatY(fs *dockFloatSignals) float32 {
	db := s.dockSize.Get()
	y := fs.y.Get()
	if db.Height > 0 {
		y = max(0, min(y, db.Height-s.floatH(fs)))
	}
	return y
}

func (s *dockRenderState) floatW(fs *dockFloatSignals) float32 {
	w := fs.w.Get()
	if db := s.dockSize.Get(); db.Width > 0 {
		w = min(w, db.Width)
	}
	return w
}

func (s *dockRenderState) floatH(fs *dockFloatSignals) float32 {
	h := fs.h.Get()
	if db := s.dockSize.Get(); db.Height > 0 {
		h = min(h, db.Height)
	}
	return h
}

// floatHeader draws a floating panel's tab strip and the drag that moves
// the panel.
func (s *dockRenderState) floatHeader(f *DockFloat, host dockHost, fs *dockFloatSignals) {
	tk := s.tk
	id := f.ID
	header := ui.Row().Style(style.Height(s.m.tabStripHeight), style.NoShrink(true), style.Width(style.Fill), style.Background(tk.SurfaceRaised), style.Align(style.Center), style.Cursor(style.CursorDefault))
	gone := false
	var res dockStripRow
	var popout ui.Element
	header.Children(func() {
		ui.ScrollView().Style(style.Grow(1), style.Height(s.m.tabStripHeight), style.Direction(style.Horizontal), style.Overflow(style.ScrollX)).Children(func() {
			res = s.stripRow(host, false)
		})
		// The caller may close or pop out the chosen tab from a handler
		// while this panel is made; find it again before reading its tabs.
		at := s.floatIndex(id)
		if at < 0 {
			gone = true
			return
		}
		f = &s.layout.Floating[at]
		if len(f.Tabs) == 0 {
			return
		}
		f.Selected = dockClampIndex(f.Selected, len(f.Tabs))
		if t := f.Tabs[f.Selected]; s.showsPopout(host, t) {
			popout = ActionIcon(Icon("external-link"), ActionIconProps{
				BlockSize: s.m.headerActionSize,
				GlyphSize: s.m.headerActionGlyph,
				Title:     s.props.Labels.PopoutTab(t),
			})
			s.noteFocus("popout:"+dockHostKey(host), popout, "", -1)
			popout.OnClick(func() {
				s.props.OnPopout(t)
				s.bump()
			})
		}
		s.headerActions(host, "float")
	})
	header.Draw(func(pl *ui.Painter, r ui.Rect) {
		pl.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - ruleHeight, W: r.W, H: ruleHeight}, theme.Border, 0)
	})
	if gone || s.props.Locked {
		return
	}
	// Dragging the empty room of the header moves the panel. A press on a
	// tab or an action is left to it, since a value drag follows the tab.
	barriers := append([]ui.Element(nil), res.tabs...)
	if popout.Valid() {
		barriers = append(barriers, popout)
	}
	press := false
	moved := false
	var from ui.Point
	var startX, startY float32
	header.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 || dockPointOn(ev.Window, barriers) {
				return
			}
			press = true
			moved = false
			from = ev.Window
			startX, startY = fs.x.Peek(), fs.y.Peek()
		case ui.PointerMove:
			if !press {
				return
			}
			db := s.dock.LayoutBounds()
			w, h := min(fs.w.Peek(), db.W), min(fs.h.Peek(), db.H)
			x := startX + ev.Window.X - from.X
			y := startY + ev.Window.Y - from.Y
			if db.W > 0 {
				x = max(0, min(x, db.W-w))
			}
			if db.H > 0 {
				y = max(0, min(y, db.H-h))
			}
			if x == startX && y == startY {
				return
			}
			moved = true
			fs.x.Set(x)
			fs.y.Set(y)
			if at := s.floatIndex(f.ID); at >= 0 {
				s.layout.Floating[at].X, s.layout.Floating[at].Y = x, y
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !press {
				return
			}
			press = false
			if moved && s.props.OnChange != nil {
				s.props.OnChange(s.layout)
			}
			moved = false
		}
	})
}

// dockPointOn reports whether p, in the window, is on one of the elements.
func dockPointOn(p ui.Point, elements []ui.Element) bool {
	for _, e := range elements {
		if !e.Valid() {
			continue
		}
		b := e.Bounds()
		if p.X >= b.X && p.X <= b.X+b.W && p.Y >= b.Y && p.Y <= b.Y+b.H {
			return true
		}
	}
	return false
}

// floatMinimum returns the smallest box a floating panel takes, raised by
// the chosen view's own minimum.
func floatMinimum(f *DockFloat, w, h float32) (float32, float32) {
	if f != nil && len(f.Tabs) > 0 {
		t := f.Tabs[dockClampIndex(f.Selected, len(f.Tabs))]
		w, h = max(w, t.MinWidth), max(h, t.MinHeight)
	}
	return w, h
}

// floatHandles draws the eight resize grips around a floating panel.
func (s *dockRenderState) floatHandles(f *DockFloat, fs *dockFloatSignals) {
	g := dockFloatHandle
	handles := []dockFloatGrip{
		{x: 0, y: g, w: g, h: 0, cursor: style.CursorResizeW, left: true},
		{x: 0, y: g, w: g, h: 0, cursor: style.CursorResizeE, right: true},
		{x: g, y: 0, w: 0, h: g, cursor: style.CursorResizeN, top: true},
		{x: g, y: 0, w: 0, h: g, cursor: style.CursorResizeS, bottom: true},
		{x: 0, y: 0, w: g, h: g, cursor: style.CursorResizeNWSE, left: true, top: true},
		{x: 0, y: 0, w: g, h: g, cursor: style.CursorResizeNESW, right: true, top: true},
		{x: 0, y: 0, w: g, h: g, cursor: style.CursorResizeNESW, left: true, bottom: true},
		{x: 0, y: 0, w: g, h: g, cursor: style.CursorResizeNWSE, right: true, bottom: true},
	}
	for _, g := range handles {
		grip := g
		// The grips follow the box the panel draws, not the model's size it
		// may exceed when the dock is smaller, or the panel's clip would hide
		// its right and bottom ones.
		handle := ui.Box().Style(
			style.Position(style.Absolute),
			style.Cursor(grip.cursor),
			style.Left(func() style.Length {
				if grip.left {
					return style.Px(0)
				}
				if grip.right {
					return style.Px(s.floatW(fs) - grip.w)
				}
				return style.Px(grip.x)
			}),
			style.Top(func() style.Length {
				if grip.top {
					return style.Px(0)
				}
				if grip.bottom {
					return style.Px(s.floatH(fs) - grip.h)
				}
				return style.Px(grip.y)
			}),
			style.Width(func() style.Length {
				if grip.left || grip.right {
					return style.Px(grip.w)
				}
				return style.Px(max(s.floatW(fs)-2*grip.x, 0))
			}),
			style.Height(func() style.Length {
				if grip.top || grip.bottom {
					return style.Px(grip.h)
				}
				return style.Px(max(s.floatH(fs)-2*grip.y, 0))
			}),
		)
		s.gripPointer(handle, f, fs, grip)
	}
}

// gripPointer moves and resizes a floating panel from one of its grips.
// The box follows signals, so the pointer does not remake the dock.
func (s *dockRenderState) gripPointer(handle ui.Element, f *DockFloat, fs *dockFloatSignals, g dockFloatGrip) {
	press := false
	moved := false
	var from ui.Point
	var x, y, w, h float32
	handle.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			press = true
			moved = false
			from = ev.Window
			// Resize from the box the panel shows: a panel wider than the
			// dock is drawn clipped, and its grip must move the edge the user
			// sees, not one beyond the dock.
			x, y, w, h = fs.x.Peek(), fs.y.Peek(), fs.w.Peek(), fs.h.Peek()
			db := s.dock.LayoutBounds()
			if db.W > 0 {
				w = min(w, db.W)
				x = max(0, min(x, db.W-w))
			}
			if db.H > 0 {
				h = min(h, db.H)
				y = max(0, min(y, db.H-h))
			}
		case ui.PointerMove:
			if !press {
				return
			}
			dx := ev.Window.X - from.X
			dy := ev.Window.Y - from.Y
			nx, ny, nw, nh := x, y, w, h
			// The grip moves its edge; the edge opposite stays put, the
			// float keeps its least size, and a leading edge stops at the
			// dock's. The chosen view may ask for more than the kit's floor.
			minW, minH := floatMinimum(f, dockFloatMinWidth, dockFloatMinHeight)
			if g.left {
				dx = max(dx, -nx)
				if nw-dx >= minW {
					nx += dx
					nw -= dx
				}
			}
			if g.right {
				nw = max(minW, nw+dx)
			}
			if g.top {
				dy = max(dy, -ny)
				if nh-dy >= minH {
					ny += dy
					nh -= dy
				}
			}
			if g.bottom {
				nh = max(minH, nh+dy)
			}
			if nx == x && ny == y && nw == w && nh == h {
				return
			}
			moved = true
			fs.x.Set(nx)
			fs.y.Set(ny)
			fs.w.Set(nw)
			fs.h.Set(nh)
			if at := s.floatIndex(f.ID); at >= 0 {
				ff := &s.layout.Floating[at]
				ff.X, ff.Y, ff.W, ff.H = nx, ny, nw, nh
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !press {
				return
			}
			press = false
			if moved && s.props.OnChange != nil {
				s.props.OnChange(s.layout)
			}
			moved = false
		}
	})
}

// emptyRoot is the room of a layout with no tree: a drop target, so a tab
// dragged from a border or a floating panel can start one.
func (s *dockRenderState) emptyRoot() {
	body := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch), style.Justify(style.Center))
	var started *DockNode
	var holder ui.Element
	body.Children(func() {
		holder = ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.Align(style.Stretch), style.Justify(style.Center))
		holder.Children(func() {
			if s.props.Empty != nil {
				// The empty workspace offers what a tabset without tabs does,
				// and a tab it adds starts the tree.
				n := &DockNode{Type: DockTabsetNode}
				s.props.Empty(n)
				if len(n.Tabs) > 0 {
					started = n
				}
			}
		})
	})
	if started != nil {
		holder.Hidden(true)
		s.layout.Root = started
		s.changed = true
		body.Children(func() { s.node(started) })
		return
	}
	ov := s.emptyOverState()
	body.OnDrop(func(v dockDrag, _ ui.Point) {
		if s.foreignDrag(v) {
			s.adoptRoot(v)
			return
		}
		if !s.allowsDrop(v, DockDropTarget{}) {
			return
		}
		s.queue(dockAction{kind: dockActEmpty, drag: v})
	})
	if s.props.CrossWindow {
		body.OnDataDrop(dockDataOptions(), func(drop transfer.Drop) {
			s.adoptDataRoot(drop)
		})
	}
	body.OnDragMove(func(v dockDrag, _ ui.Point) {
		ov.over.Set(s.overOK(v, DockDropTarget{}))
	})
	body.OnDragOver(func(v dockDrag, in bool) {
		if !in {
			ov.over.Set(false)
			return
		}
		if s.overOK(v, DockDropTarget{}) {
			ov.over.Set(true)
		}
	})
	body.Children(func() {
		ui.Show(ov.over, func() {
			ui.Box().IgnoreInput(true).Style(
				style.Position(style.Absolute),
				style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
				style.Background(theme.Primary.Alpha(dockDropTintAlpha)),
			)
		})
	})
}
