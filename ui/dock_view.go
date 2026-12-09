package vlenyui

import (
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
		s.tabsetHeader(n, host)
		s.tabsetBody(n, host)
	})
}

// tabsetHeader draws the strip and its trailing actions.
func (s *dockRenderState) tabsetHeader(n *DockNode, host dockHost) {
	tk := s.tk
	if s.props.WrapTabs {
		header := ui.Column().Style(style.NoShrink(true), style.Width(style.Fill), style.Background(tk.Surface))
		header.Children(func() {
			// Every tab shows when they wrap, so only the maximize action
			// has a place here.
			s.stripRow(host, true)
			ui.Row().Style(style.NoShrink(true), style.Width(style.Fill), style.Padding(0, dockTabStripInset, 0, dockTabStripInset), style.Gap(dockTabStripGap), style.Justify(style.End)).Children(func() {
				s.maximizeAction(n)
			})
		})
		header.OnPressInside(func() { s.setActive(host) })
		s.headerDrag(header, host)
		s.headerRule(header)
		return
	}
	header := ui.Row().Style(style.Height(dockTabStripHeight), style.NoShrink(true), style.Width(style.Fill), style.Background(tk.Surface), style.Align(style.Center))
	var res dockStripRow
	var view ui.Element
	header.Children(func() {
		view = ui.ScrollView().Style(style.Grow(1), style.Height(dockTabStripHeight), style.Direction(style.Horizontal), style.Overflow(style.ScrollX))
		view.Children(func() {
			res = s.stripRow(host, false)
		})
		// The trailing actions keep their room while the strip scrolls.
		ui.Row().Style(style.NoShrink(true), style.Padding(0, dockTabStripInset, 0, dockTabStripInset), style.Gap(dockTabStripGap), style.Align(style.Center)).Children(func() {
			s.overflowAction(host, view, res)
			s.maximizeAction(n)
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
	s.withTabData(header.Drag(d).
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
	// the scroller's size changes.
	ui.Dynamic(func() {
		view.Size().Get()
		hidden := s.hiddenTabs(view, res)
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
		mb := ui.MenuBase(s.menuOpen(host))
		mb.Popup(func(panel ui.Element) {
			panel.Style(style.Margin(popoverGap, 0, 0, 0))
			applyPanel(panel, popupMetrics(s.tk))
			menuRows(s.tk, mb, items, nil)
		})
		StyleActionIcon(mb.Trigger, Icon("ellipsis"), ActionIconProps{
			BlockSize: dockHeaderActionSize,
			GlyphSize: dockHeaderActionGlyph,
			Title:     s.props.Labels.Overflow,
		})
	})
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
func (s *dockRenderState) maximizeAction(n *DockNode) {
	if s.props.Locked || dockTabsets(s.layout.Root) < 2 {
		return
	}
	on := n.ID != "" && s.layout.Maximized == n.ID
	label := s.props.Labels.Maximize
	icon := "maximize"
	if on {
		// A program that names only Maximize still gets a way back.
		label = s.props.Labels.Restore
		if label == "" {
			label = s.props.Labels.Maximize
		}
		icon = "minimize"
	}
	if label == "" {
		return
	}
	b := ActionIcon(Icon(icon), ActionIconProps{
		BlockSize: dockHeaderActionSize,
		GlyphSize: dockHeaderActionGlyph,
		Title:     label,
	})
	b.OnClick(func() {
		s.toggleMaximize(dockHostOfNode(n))
	})
}

// toggleMaximize shows host's tabset alone, or puts the layout back.
func (s *dockRenderState) toggleMaximize(host dockHost) {
	if s.props.Locked || host.kind != dockHostNode || host.node == nil ||
		dockTabsets(s.layout.Root) < 2 {
		return
	}
	n := host.node
	if n.ID != "" && s.layout.Maximized == n.ID {
		s.layout.Maximized = ""
		s.changed = true
		s.bump()
		return
	}
	if n.ID == "" {
		n.ID = dockNextID(s.layout, "dock-tabset-")
	}
	s.layout.Maximized = n.ID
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
		body.Children(func() { s.tabBodies(host, tabs, n.Selected, true) })
	}
	s.bindBodyDrop(host, body)
}

// tabBodies builds the chosen tab's body, and the bodies of the tabs kept
// alive, hidden in place so their state survives the switch.
func (s *dockRenderState) tabBodies(host dockHost, tabs []DockTab, selected int, fill bool) {
	for i, t := range tabs {
		if i != selected && !t.KeepAlive {
			continue
		}
		e := s.tabBody(t, i, fill)
		on := i == selected
		if !on {
			e.Hidden(true)
		}
		s.noteBody(host, t, i, e, on)
	}
}

// tabBody draws a tab's content as the accessible panel.
func (s *dockRenderState) tabBody(t DockTab, i int, fill bool) ui.Element {
	panel := ui.Column().Key(dockBodyKey(t, i)).Role(ui.RoleTabPanel).
		Label(t.Title)
	if fill {
		panel.Style(style.Width(style.Fill), style.Height(style.Fill))
	} else {
		panel.Style(style.Width(style.Fill))
	}
	panel.Children(func() {
		if s.props.Content != nil {
			s.props.Content(t)
		}
	})
	return panel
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

// border draws an edge border: its rail, and its open panel when it does
// not overlay the layout.
func (s *dockRenderState) border(b *DockBorder, vertical bool) {
	if b == nil || len(b.Tabs) == 0 {
		return
	}
	b.Selected = dockClampIndex(b.Selected, len(b.Tabs))
	open := b.Open && !b.Overlay
	// A closed border keeps the bodies of its KeepAlive tabs built, hidden,
	// in the place they would take when it opens.
	showBody := open || (!b.Overlay && dockAnyKeepAlive(b.Tabs))
	body := func() {
		if !showBody {
			return
		}
		e := s.borderBody(b, b.Size)
		if !open {
			e.Hidden(true)
		}
	}
	if vertical {
		w := dockBorderRail
		if open {
			w += b.Size
		}
		box := ui.Row().Style(style.Width(w), style.Height(style.Fill), style.NoShrink(true), style.Align(style.Stretch))
		if b.AutoHide && b.Open {
			box.OnHover(func(in bool) { s.borderHover(b, in) })
		}
		box.Children(func() {
			// The rail sits on the window's edge, the panel inside it.
			if b.Edge == DockRight {
				body()
				s.borderRail(b, true)()
				return
			}
			s.borderRail(b, true)()
			body()
		})
		return
	}
	// A top or bottom border stacks its rail and its panel.
	h := dockBorderBar
	if open {
		h += b.Size
	}
	box := ui.Column().Style(style.Height(h), style.NoShrink(true), style.Width(style.Fill))
	if b.AutoHide && b.Open {
		box.OnHover(func(in bool) { s.borderHover(b, in) })
	}
	box.Children(func() {
		if b.Edge == DockTop {
			s.borderRail(b, false)()
			body()
		} else {
			body()
			s.borderRail(b, false)()
		}
	})
}

// borderHover follows the pointer across an auto-hide border's regions. An
// overlay border's panel sits outside the box that holds its rail, so the
// pointer leaves the box on its way into the panel; a leave closes the
// border after the pointer moves finish, and an enter cancels it. Without
// that, reaching for the open panel would close the border first.
func (s *dockRenderState) borderHover(b *DockBorder, in bool) {
	if b == nil || !b.AutoHide {
		return
	}
	if s.borderHovered == nil {
		s.borderHovered = map[string]bool{}
	}
	if s.borderLeaves == nil {
		s.borderLeaves = map[string]uint64{}
	}
	key := string(b.Edge)
	if in {
		s.borderHovered[key] = true
		s.borderLeaves[key]++
		return
	}
	s.borderHovered[key] = false
	s.borderLeaves[key]++
	seq := s.borderLeaves[key]
	s.c.Post(func() {
		if s.borderLeaves[key] != seq || s.borderHovered[key] {
			return
		}
		b := s.borderAt(DockEdge(key))
		if b == nil || !b.Open || !b.AutoHide {
			return
		}
		b.Open = false
		s.changed = true
		s.bump()
	})
}

// borderRail returns a builder for the strip of tab buttons along an edge.
func (s *dockRenderState) borderRail(b *DockBorder, vertical bool) func() {
	return func() {
		host := dockHostOfBorder(b)
		tk := s.tk
		var rail ui.Element
		if vertical {
			rail = ui.Column().Style(style.Width(dockBorderRail), style.Height(style.Fill), style.NoShrink(true), style.Padding(dockTabStripInset), style.Gap(dockTabStripGap), style.Align(style.Center), style.Background(tk.Surface))
		} else {
			rail = ui.Row().Style(style.Height(dockBorderBar), style.Width(style.Fill), style.NoShrink(true), style.Padding(0, dockTabStripInset, 0, dockTabStripInset), style.Gap(dockTabStripGap), style.Align(style.Center), style.Background(tk.Surface))
		}
		rail.Role(ui.RoleTabList)
		rail.Children(func() {
			for i, t := range b.Tabs {
				s.borderTab(host, i, t, vertical)
			}
		})
		rail.Draw(func(pl *ui.Painter, r ui.Rect) {
			// The rail meets the content on its inner edge.
			col := theme.Border
			if vertical {
				x := r.X + r.W - 1
				if b.Edge == DockRight {
					x = r.X
				}
				pl.Fill(ui.Rect{X: x, Y: r.Y, W: ruleHeight, H: r.H}, col, 0)
			} else {
				y := r.Y + r.H - ruleHeight
				if b.Edge == DockBottom {
					y = r.Y
				}
				pl.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: ruleHeight}, col, 0)
			}
		})
		s.borderDrop(host, rail)
	}
}

// borderTab draws one button of a border rail.
func (s *dockRenderState) borderTab(host dockHost, i int, t DockTab, vertical bool) {
	tk := s.tk
	on := host.border.Selected == i && host.border.Open
	btn := ui.ButtonBase().Focusable().Role(ui.RoleTab).Label(t.Title).
		Selected(on).PositionInSet(i+1, len(host.tabs())).
		Style(RowTransition, style.NoShrink(true)).Disabled(t.Disabled)
	if vertical {
		btn.Style(style.Width(dockBorderRail-2*dockTabStripInset), style.Height(dockBorderRail-2*dockTabStripInset))
	} else {
		btn.Style(
			style.Height(dockBorderBar-2*dockTabStripInset),
			style.PaddingX(dockTabPaddingX),
			style.Gap(dockTabGap),
		)
	}
	btn.Group()
	if on {
		btn.Style(style.Background(tk.FillStrong))
	} else {
		btn.Style(style.Hover(style.Background(tk.FillSubtle)))
	}
	btn.Children(func() {
		// A saved tab's icon name may come from another build, so an unknown
		// one drops the glyph instead of panicking.
		if glyph := iconNamed(t.Icon); glyph != nil {
			lucide(glyph, dockTabGlyphSize, choiceTextColor(on, false, false)).
				Style(style.NoShrink(true), style.GroupHover(style.TextColor(tk.TextPrimary)))
		}
		if !vertical {
			ui.Text(t.Title).Style(
				style.FontSize(tk.FontSize),
				style.FixedLineHeight(tk.FontSize*1.5),
				style.SingleLine(true),
				style.MaxWidth(dockTabMaxWidth),
				style.TextColor(choiceTextColor(on, false, false)),
				style.GroupHover(style.TextColor(tk.TextPrimary)),
			)
		}
	})
	btn.OnClick(func() {
		// The open tab closes its panel; another one opens the panel on it.
		if on {
			host.border.Open = false
		} else {
			host.border.Selected = i
			host.border.Open = true
			s.setActive(host)
		}
		s.changed = true
		s.bump()
	})
	if vertical {
		// A rail tab shows its icon alone, so the tip names it.
		Tooltip(btn, t.Title)
	}
	if s.canDragTab(host, t) {
		d := dockDrag{host: host, indexes: []int{i}, owner: s, session: &dockDragSession{}}
		s.withTabData(btn.Drag(d).
			OnDragging(func(in bool) {
				if in {
					s.beginDrag(d)
					return
				}
				s.endDrag()
			}).
			OnDragMissed(func(at ui.Point) { s.dragMissed(d, at) }), d, []DockTab{t})
	}
	if items := s.tabMenu(host, i, t); len(items) > 0 {
		ContextMenu(btn, items, nil)
	}
}

// borderBody draws an open border's panel.
func (s *dockRenderState) borderBody(b *DockBorder, size float32) ui.Element {
	tk := s.tk
	host := dockHostOfBorder(b)
	body := ui.Column().Style(style.Overflow(style.Clip))
	if b.Edge == DockLeft || b.Edge == DockRight {
		body.Style(style.Width(size), style.Height(style.Fill), style.Background(tk.SurfaceRaised))
	} else {
		body.Style(style.Height(size), style.Width(style.Fill), style.Background(tk.SurfaceRaised))
	}
	if len(b.Tabs) > 0 {
		tabs := append([]DockTab(nil), b.Tabs...)
		b.Selected = dockClampIndex(b.Selected, len(tabs))
		s.noteSelected(host, tabs[b.Selected])
		body.Children(func() { s.tabBodies(host, tabs, b.Selected, true) })
	}
	s.borderDrop(host, body)
	return body
}

// borderPanel draws an overlay border's panel, or keeps it built and hidden
// while it is closed if its tabs are kept alive.
func (s *dockRenderState) borderPanel(b *DockBorder) {
	if b == nil || !b.Overlay || len(b.Tabs) == 0 {
		return
	}
	open := b.Open
	if !open && !dockAnyKeepAlive(b.Tabs) {
		return
	}
	tk := s.tk
	host := dockHostOfBorder(b)
	b.Selected = dockClampIndex(b.Selected, len(b.Tabs))
	panel := ui.Column().Style(
		style.Overflow(style.Clip),
		style.Background(tk.SurfaceRaised),
		style.BorderWidth(ruleHeight),
		style.BorderColor(tk.Border),
		style.Position(style.Absolute),
	)
	switch b.Edge {
	case DockRight:
		panel.Style(style.Right(0), style.Top(0), style.Bottom(0), style.Width(b.Size))
	case DockTop:
		panel.Style(style.Left(0), style.Right(0), style.Top(0), style.Height(b.Size))
	case DockBottom:
		panel.Style(style.Left(0), style.Right(0), style.Bottom(0), style.Height(b.Size))
	default:
		panel.Style(style.Left(0), style.Top(0), style.Bottom(0), style.Width(b.Size))
	}
	panel = tk.Elevate(panel, theme.ElevationOverlay)
	if !open {
		panel.Hidden(true)
	} else if b.AutoHide {
		// The panel is outside the rail's box; the two share one hover, so
		// moving between them does not close the border.
		panel.OnHover(func(in bool) { s.borderHover(b, in) })
	}
	tabs := append([]DockTab(nil), b.Tabs...)
	s.noteSelected(host, tabs[b.Selected])
	panel.Children(func() { s.tabBodies(host, tabs, b.Selected, true) })
	s.borderDrop(host, panel)
}

// borderDrop makes a border rail or panel take a dragged tab.
func (s *dockRenderState) borderDrop(host dockHost, e ui.Element) {
	ov := s.borderOver(host)
	e.OnPressInside(func() { s.setActive(host) })
	e.OnDrop(func(v dockDrag, _ ui.Point) {
		if s.foreignDrag(v) {
			s.adopt(host, v, dockZoneCenter, len(host.tabs()))
			return
		}
		if !s.allowsDrop(v, dockTargetFor(host, dockZoneCenter, 0)) {
			return
		}
		s.queue(dockAction{kind: dockActDrop, host: host, drag: v,
			zone: dockZoneCenter, at: len(host.tabs())})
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
		if len(f.Tabs) == 0 {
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
	host := dockHostOfFloat(f, s.layout)
	key := any(f.ID)
	if f.ID == "" {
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
		s.raiseFloat(f.ID)
		s.setActive(host)
	})
	panel.Children(func() {
		s.floatHeader(f, host, fs)
		// The header's actions may close or pop out the chosen tab while the
		// panel is made; a close may have taken the whole panel out or
		// shuffled the slice, so find the panel again before using it.
		at := s.floatIndex(f.ID)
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
		body.Children(func() { s.tabBodies(host, tabs, f.Selected, true) })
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
	header := ui.Row().Style(style.Height(dockTabStripHeight), style.NoShrink(true), style.Width(style.Fill), style.Background(tk.SurfaceRaised), style.Align(style.Center), style.Cursor(style.CursorDefault))
	gone := false
	var res dockStripRow
	var popout ui.Element
	header.Children(func() {
		ui.ScrollView().Style(style.Grow(1), style.Height(dockTabStripHeight), style.Direction(style.Horizontal), style.Overflow(style.ScrollX)).Children(func() {
			res = s.stripRow(host, false)
		})
		// The caller may close or pop out the chosen tab from a handler
		// while this panel is made; find it again before reading its tabs.
		at := s.floatIndex(f.ID)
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
				BlockSize: dockHeaderActionSize,
				GlyphSize: dockHeaderActionGlyph,
				Title:     s.props.Labels.PopoutTab(t),
			})
			popout.OnClick(func() {
				s.props.OnPopout(t)
				s.bump()
			})
		}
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
			// dock's.
			if g.left {
				dx = max(dx, -nx)
				if nw-dx >= dockFloatMinWidth {
					nx += dx
					nw -= dx
				}
			}
			if g.right {
				nw = max(dockFloatMinWidth, nw+dx)
			}
			if g.top {
				dy = max(dy, -ny)
				if nh-dy >= dockFloatMinHeight {
					ny += dy
					nh -= dy
				}
			}
			if g.bottom {
				nh = max(dockFloatMinHeight, nh+dy)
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
