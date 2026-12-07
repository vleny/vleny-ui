package vlenyui

import (
	"github.com/egoist/mygo/style"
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
	col := ui.Column(s.c).Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip)).Key(dockNodeKey(n))
	col.Children(func() {
		s.tabsetHeader(n, host)
		s.tabsetBody(n, host)
	})
}

// tabsetHeader draws the strip and its trailing actions.
func (s *dockRenderState) tabsetHeader(n *DockNode, host dockHost) {
	tk := s.tk
	if s.props.WrapTabs {
		// TODO(mygo 1.0): .Background(tk.Surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		header := ui.Column(s.c).Style(style.NoShrink(true), style.Width(style.Fill), style.Background(tk.Surface))
		header.Children(func() {
			// Every tab shows when they wrap, so only the maximize action
			// has a place here.
			s.stripRow(host, true)
			ui.Row(s.c).Style(style.NoShrink(true), style.Width(style.Fill), style.Padding(0, dockTabStripInset, 0, dockTabStripInset), style.Gap(dockTabStripGap), style.Justify(style.End)).Children(func() {
				s.maximizeAction(n)
			})
		})
		s.headerDrag(header, host)
		s.headerRule(header)
		return
	}
	// TODO(mygo 1.0): .Background(tk.Surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	header := ui.Row(s.c).Style(style.Height(dockTabStripHeight), style.NoShrink(true), style.Width(style.Fill), style.Background(tk.Surface), style.Align(style.Center))
	var res dockStripRow
	var view ui.Element
	header.Children(func() {
		// TODO(mygo 1.0): ui.ScrollHorizontal is gone: ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX))
		view = ui.ScrollHorizontal(s.c).Style(style.Grow(1), style.Height(dockTabStripHeight))
		view.Children(func() {
			res = s.stripRow(host, false)
		})
		// The trailing actions keep their room while the strip scrolls.
		ui.Row(s.c).Style(style.NoShrink(true), style.Padding(0, dockTabStripInset, 0, dockTabStripInset), style.Gap(dockTabStripGap), style.Align(style.Center)).Children(func() {
			s.overflowAction(header, host, view, res)
			s.maximizeAction(n)
		})
	})
	s.headerDrag(header, host)
	s.headerRule(header)
}

// headerDrag lets the empty room of a header drag the whole tabset, and
// floats it when let go where nothing takes it.
func (s *dockRenderState) headerDrag(header ui.Element, host dockHost) {
	if len(host.tabs()) == 0 || !s.canDragHost(host) {
		return
	}
	header.Drag(dockDrag{host: host, whole: true})
	s.noteWholeDrag(host, header)
	if at, ok := header.DragMissed(); ok {
		if pt, outside := s.dockFloatPoint(at); outside {
			d := dockDrag{host: host, whole: true}
			if s.allowsDrop(d, dockNewFloatTarget()) {
				s.queue(dockAction{kind: dockActFloat, host: host, point: pt})
			}
		}
	}
}

// headerRule draws the hairline under a tabset header.
func (s *dockRenderState) headerRule(header ui.Element) {
	header.Draw(func(pl *ui.Painter, r ui.Rect) {
		pl.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - ruleHeight, W: r.W, H: ruleHeight}, s.tk.Border, 0)
	})
}

// overflowAction draws the button that lists tabs the strip cannot show.
func (s *dockRenderState) overflowAction(header ui.Element, host dockHost, view ui.Element, res dockStripRow) {
	if s.props.Labels.Overflow == "" || len(res.tabs) == 0 {
		return
	}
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
		}})
	}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(header, dockOverflowKey{}, func() bool { return false })
	trig := Menu(s.c, open, items, nil)
	StyleActionIcon(s.c, trig, Icon("ellipsis"), ActionIconProps{
		BlockSize: dockHeaderActionSize,
		GlyphSize: dockHeaderActionGlyph,
		Title:     s.props.Labels.Overflow,
	})
}

// dockOverflowKey keys a tabset header's overflow menu.
type dockOverflowKey struct{}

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
	b := ActionIcon(s.c, Icon(icon), ActionIconProps{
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
		return
	}
	if n.ID == "" {
		n.ID = dockNextID(s.layout, "dock-tabset-")
	}
	s.layout.Maximized = n.ID
	s.changed = true
}

// tabsetBody draws the chosen tab's body, or the placeholder of an empty
// tabset.
func (s *dockRenderState) tabsetBody(n *DockNode, host dockHost) {
	tk := s.tk
	// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	body := ui.Column(s.c).Style(style.Grow(1), style.Width(style.Fill), style.Overflow(style.Clip), style.Background(tk.SurfaceRaised))
	if len(n.Tabs) == 0 {
		body.Children(func() {
			if s.props.Empty != nil {
				before := len(n.Tabs)
				s.props.Empty(s.c, n)
				if len(n.Tabs) != before {
					s.changed = true
					s.c.Invalidate()
				}
			}
		})
	} else {
		tabs := append([]DockTab(nil), n.Tabs...)
		n.Selected = dockClampIndex(n.Selected, len(tabs))
		s.noteSelected(host, tabs[n.Selected])
		body.Children(func() { s.tabBodies(host, tabs, n.Selected, true) })
	}
	s.bodyDropTarget(host, body)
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
	panel := ui.Column(s.c).Key(dockBodyKey(t, i)).Role(ui.RoleTabPanel).
		Label(t.Title)
	if fill {
		// TODO(mygo 1.0): .Fill is an attribute now: put s.Fill(…) in the element's Style, given a signal or a function of the state
		panel.Fill()
	} else {
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
		panel.FillWidth()
	}
	panel.Children(func() {
		if s.props.Content != nil {
			s.props.Content(s.c, t)
		}
	})
	return panel
}

// bodyDropTarget makes body take a dragged tab: its center adds the tab to
// the tabset, an edge splits the tabset there. bodyZone is the zone the
// pointer is in now.
func (s *dockRenderState) bodyDropTarget(host dockHost, body ui.Element) {
	zone := s.bodyZone(body)
	target := dockTargetFor(host, zone, -1)
	// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
	if v, ok := ui.Drop[dockDrag](body); ok {
		if s.allowsDrop(v, target) {
			s.queue(dockAction{kind: dockActDrop, host: host, drag: v, zone: zone, at: -1})
		}
		return
	}
	// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
	v, ok := ui.DragOver[dockDrag](body)
	if !ok || !s.allowsDrop(v, target) {
		return
	}
	s.dropIndicator(body, zone)
}

// bodyZone returns where the pointer is in body, or the center when it is
// not over it.
func (s *dockRenderState) bodyZone(body ui.Element) dockZone {
	b := body.LayoutBounds()
	x, y, over := body.PointerPosition()
	if !over {
		return dockZoneCenter
	}
	return dockZoneAt(x, y, b.W, b.H)
}

// border draws an edge border: its rail, and its open panel when it does
// not overlay the layout.
func (s *dockRenderState) border(b *DockBorder, vertical bool) {
	if b == nil || len(b.Tabs) == 0 {
		return
	}
	b.Selected = dockClampIndex(b.Selected, len(b.Tabs))
	if b.AutoHide && b.Open {
		s.borderAutoHide(b)
	}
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
		box := ui.Row(s.c).Style(style.Width(w), style.Height(style.Fill), style.NoShrink(true), style.Align(style.Stretch))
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
	box := ui.Column(s.c).Style(style.Height(h), style.NoShrink(true), style.Width(style.Fill))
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

// borderAutoHide puts an open border back to its rail when the pointer is
// outside it.
func (s *dockRenderState) borderAutoHide(b *DockBorder) {
	db := s.dock.LayoutBounds()
	x, y, over := s.dock.PointerPosition()
	if db.W <= 0 || db.H <= 0 {
		return
	}
	rail, size := dockBorderRail, b.Size
	if b.Edge == DockTop || b.Edge == DockBottom {
		rail = dockBorderBar
	}
	var inside bool
	if over {
		switch b.Edge {
		case DockLeft:
			inside = x < rail+size
		case DockRight:
			inside = x > db.W-rail-size
		case DockTop:
			inside = y < rail+size
		case DockBottom:
			inside = y > db.H-rail-size
		}
	}
	if !inside {
		b.Open = false
		s.changed = true
	}
}

// borderRail returns a builder for the strip of tab buttons along an edge.
func (s *dockRenderState) borderRail(b *DockBorder, vertical bool) func() {
	return func() {
		host := dockHostOfBorder(b)
		tk := s.tk
		var rail ui.Element
		if vertical {
			// TODO(mygo 1.0): .Background(tk.Surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			rail = ui.Column(s.c).Style(style.Width(dockBorderRail), style.Height(style.Fill), style.NoShrink(true), style.Padding(dockTabStripInset), style.Gap(dockTabStripGap), style.Align(style.Center), style.Background(tk.Surface))
		} else {
			// TODO(mygo 1.0): .Background(tk.Surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			rail = ui.Row(s.c).Style(style.Height(dockBorderBar), style.Width(style.Fill), style.NoShrink(true), style.Padding(0, dockTabStripInset, 0, dockTabStripInset), style.Gap(dockTabStripGap), style.Align(style.Center), style.Background(tk.Surface))
		}
		rail.Role(ui.RoleTabList)
		rail.Children(func() {
			for i, t := range b.Tabs {
				s.borderTab(host, i, t, vertical)
			}
		})
		rail.Draw(func(pl *ui.Painter, r ui.Rect) {
			// The rail meets the content on its inner edge.
			if vertical {
				x := r.X + r.W - 1
				if b.Edge == DockRight {
					x = r.X
				}
				pl.Fill(ui.Rect{X: x, Y: r.Y, W: ruleHeight, H: r.H}, tk.Border, 0)
			} else {
				y := r.Y + r.H - ruleHeight
				if b.Edge == DockBottom {
					y = r.Y
				}
				pl.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: ruleHeight}, tk.Border, 0)
			}
		})
		s.borderDrop(host, rail)
	}
}

// borderTab draws one button of a border rail.
func (s *dockRenderState) borderTab(host dockHost, i int, t DockTab, vertical bool) {
	c, tk := s.c, s.tk
	on := host.border.Selected == i && host.border.Open
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	btn := ui.ButtonBase(c).Focusable().Role(ui.RoleTab).Label(t.Title).
		Selected(on).PositionInSet(i+1, len(host.tabs())).
		Transition(RowTransition).Style(style.NoShrink(true)).Disabled(t.Disabled)
	if vertical {
		btn.Size(dockBorderRail-2*dockTabStripInset, dockBorderRail-2*dockTabStripInset)
	} else {
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .PaddingX is an attribute now: put s.PaddingX(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		btn.Height(dockBorderBar - 2*dockTabStripInset).
			PaddingX(dockTabPaddingX).Gap(dockTabGap)
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if on {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		btn.Background(tk.FillStrong)
	} else if btn.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		btn.Background(tk.FillSubtle)
	}
	btn.Children(func() {
		// A saved tab's icon name may come from another build, so an unknown
		// one drops the glyph instead of panicking.
		if glyph := iconNamed(t.Icon); glyph != nil {
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			lucide(c, glyph, dockTabGlyphSize, choiceTextColor(tk, on, btn.Hovered(), false)).Style(style.NoShrink(true))
		}
		if !vertical {
			// TODO(mygo 1.0): .FontSize(tk.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .FixedLineHeight(tk.FontSize * 1.5) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FixedLineHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(choiceTextColor(tk, on, btn.Hovered(), false)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			ui.Text(c, t.Title).Style(style.FontSize(tk.FontSize), style.FixedLineHeight(tk.FontSize*1.5), style.SingleLine(true), style.MaxWidth(dockTabMaxWidth), style.TextColor(choiceTextColor(tk, on, btn.Hovered(), false)))
		}
	})
	// TODO(mygo 1.0): this handler changes host.border.Open, host.border.Selected, s.changed, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	btn.OnClick(func() {
		// The open tab closes its panel; another one opens the panel on it.
		if on {
			host.border.Open = false
		} else {
			host.border.Selected = i
			host.border.Open = true
		}
		s.changed = true
	})
	if vertical {
		// A rail tab shows its icon alone, so the tip names it.
		Tooltip(c, btn, t.Title)
	}
	if s.canDragTab(host, t) {
		btn.Drag(dockDrag{host: host, indexes: []int{i}})
		s.noteDrag(host, t, i, btn)
		// TODO(mygo 1.0): DragMissed() is gone: use .OnDragMissed(func(at ui.Point) { … })
		if at, ok := btn.DragMissed(); ok {
			if pt, outside := s.dockFloatPoint(at); outside {
				d := dockDrag{host: host, indexes: []int{i}}
				if s.allowsDrop(d, dockNewFloatTarget()) {
					s.queue(dockAction{kind: dockActFloat, host: host, point: pt, drag: d})
				}
			}
		}
	}
	if items := s.tabMenu(host, i, t); len(items) > 0 {
		ContextMenu(c, btn, items, nil)
	}
}

// borderBody draws an open border's panel.
func (s *dockRenderState) borderBody(b *DockBorder, size float32) ui.Element {
	tk := s.tk
	host := dockHostOfBorder(b)
	body := ui.Column(s.c).Style(style.Overflow(style.Clip))
	if b.Edge == DockLeft || b.Edge == DockRight {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .FillHeight is an attribute now: put s.FillHeight(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		body.Width(size).FillHeight().Background(tk.SurfaceRaised)
	} else {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		body.Height(size).FillWidth().Background(tk.SurfaceRaised)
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
	// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(tk.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	panel := ui.Column(s.c).Style(style.Overflow(style.Clip), style.Background(tk.SurfaceRaised), style.BorderWidth(ruleHeight), style.BorderColor(tk.Border))
	switch b.Edge {
	case DockRight:
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Absolute is an attribute now: put s.Absolute(…) in the element's Style, given a signal or a function of the state
		panel.Absolute().Right(0).Top(0).Bottom(0).Width(b.Size)
	case DockTop:
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Absolute is an attribute now: put s.Absolute(…) in the element's Style, given a signal or a function of the state
		panel.Absolute().Left(0).Right(0).Top(0).Height(b.Size)
	case DockBottom:
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Absolute is an attribute now: put s.Absolute(…) in the element's Style, given a signal or a function of the state
		panel.Absolute().Left(0).Right(0).Bottom(0).Height(b.Size)
	default:
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Absolute is an attribute now: put s.Absolute(…) in the element's Style, given a signal or a function of the state
		panel.Absolute().Left(0).Top(0).Bottom(0).Width(b.Size)
	}
	tk.Elevate(panel, theme.ElevationOverlay)
	if !open {
		panel.Hidden(true)
	}
	tabs := append([]DockTab(nil), b.Tabs...)
	s.noteSelected(host, tabs[b.Selected])
	panel.Children(func() { s.tabBodies(host, tabs, b.Selected, true) })
	s.borderDrop(host, panel)
}

// borderDrop makes a border rail or panel take a dragged tab.
func (s *dockRenderState) borderDrop(host dockHost, e ui.Element) {
	target := dockTargetFor(host, dockZoneCenter, 0)
	// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
	if v, ok := ui.Drop[dockDrag](e); ok {
		if s.allowsDrop(v, target) {
			s.queue(dockAction{kind: dockActDrop, host: host, drag: v,
				zone: dockZoneCenter, at: len(host.tabs())})
		}
		return
	}
	// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
	v, ok := ui.DragOver[dockDrag](e)
	if !ok || !s.allowsDrop(v, target) {
		return
	}
	s.dropOver(e)
}

// dropOver tints the body a dragged tab would enter, without moving what is
// inside it.
func (s *dockRenderState) dropOver(e ui.Element) {
	e.Draw(func(pl *ui.Painter, r ui.Rect) {
		pl.Fill(r, s.tk.Primary.Alpha(dockDropTintAlpha), 0)
	})
}

// floatIndex returns the place of the floating panel with id, or -1. A close
// runs while the panels are built, and the caller's DockRemoveTab compacts the
// slice the frame walks, so a panel found before it must be looked up again.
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
	raise := ""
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
		if s.floatPanel(f, i) {
			raise = id
		}
	}
	if dockRaiseFloat(s.layout, raise) {
		s.changed = true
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
	l.Floating = next
	return changed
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

// floatPanel draws one floating panel and reports whether the pointer
// pressed it, so the caller may raise it.
func (s *dockRenderState) floatPanel(f *DockFloat, i int) bool {
	c, tk := s.c, s.tk
	host := dockHostOfFloat(f)
	key := any(f.ID)
	if f.ID == "" {
		key = i
	}
	// The dock may be narrower than the stored panel; draw the part that
	// fits without changing the caller's size.
	w, h := f.W, f.H
	db := s.dock.LayoutBounds()
	if db.W > 0 {
		w = min(w, db.W)
	}
	if db.H > 0 {
		h = min(h, db.H)
	}
	// TODO(mygo 1.0): .Left(f.X) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Top(f.Y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(tk.RadiusLG) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(tk.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	panel := ui.Column(c).Key(key).Style(style.Position(style.Absolute), style.Left(f.X), style.Top(f.Y), style.Width(w), style.Height(h), style.Overflow(style.Clip), style.Radius(tk.RadiusLG), style.Background(tk.SurfaceRaised), style.BorderWidth(ruleHeight), style.BorderColor(tk.Border))
	tk.Elevate(panel, theme.ElevationOverlay)
	panel.Children(func() {
		s.floatHeader(f, host)
		// The header's actions may close or pop out the chosen tab while
		// the frame is built; a close may have taken the whole panel out or
		// shuffled the slice, so find the panel again before using it.
		at := s.floatIndex(f.ID)
		if at < 0 {
			return
		}
		f = &s.layout.Floating[at]
		host = dockHostOfFloat(f)
		if len(f.Tabs) == 0 {
			return
		}
		tabs := append([]DockTab(nil), f.Tabs...)
		f.Selected = dockClampIndex(f.Selected, len(tabs))
		s.noteSelected(host, tabs[f.Selected])
		// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.Column(c).Style(style.Grow(1), style.Width(style.Fill), style.Overflow(style.Clip), style.Background(tk.SurfaceRaised))
		body.Children(func() { s.tabBodies(host, tabs, f.Selected, true) })
		target := dockTargetFor(host, dockZoneCenter, 0)
		// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
		// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
		if v, ok := ui.Drop[dockDrag](body); ok {
			if s.allowsDrop(v, target) {
				s.queue(dockAction{kind: dockActDrop, host: host, drag: v,
					zone: dockZoneCenter, at: len(f.Tabs)})
			}
		} else if v, ok := ui.DragOver[dockDrag](body); ok && s.allowsDrop(v, target) {
			s.dropOver(body)
		}
		if !s.props.Locked {
			s.floatHandles(f, w, h)
		}
	})
	// TODO(mygo 1.0): PressedInside() is gone: run the code in .OnPressInside(func() { … })
	return panel.PressedInside()
}

// floatHeader draws a floating panel's tab strip and the drag that moves
// the panel.
func (s *dockRenderState) floatHeader(f *DockFloat, host dockHost) {
	c, tk := s.c, s.tk
	// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	header := ui.Row(c).Style(style.Height(dockTabStripHeight), style.NoShrink(true), style.Width(style.Fill), style.Background(tk.SurfaceRaised), style.Align(style.Center), style.Cursor(style.CursorDefault))
	gone := false
	header.Children(func() {
		// TODO(mygo 1.0): ui.ScrollHorizontal is gone: ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX))
		ui.ScrollHorizontal(c).Style(style.Grow(1), style.Height(dockTabStripHeight)).Children(func() {
			s.stripRow(host, false)
		})
		// The strip's close runs the caller's OnClose while the row is
		// built, and DockRemoveTab may empty this panel or move it in the
		// slice; find it again before reading its tabs.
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
			b := ActionIcon(c, Icon("external-link"), ActionIconProps{
				BlockSize: dockHeaderActionSize,
				GlyphSize: dockHeaderActionGlyph,
				Title:     s.props.Labels.PopoutTab(t),
			})
			b.OnClick(func() {
				s.props.OnPopout(t)
			})
		}
	})
	header.Draw(func(pl *ui.Painter, r ui.Rect) {
		pl.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - ruleHeight, W: r.W, H: ruleHeight}, tk.Border, 0)
	})
	if gone || s.props.Locked {
		return
	}
	// Dragging the header moves the panel. Dragged reports this frame's
	// movement, so the box moves by it each frame.
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	if dx, dy, held := header.Dragged(); held && (dx != 0 || dy != 0) {
		f.X += dx
		f.Y += dy
		s.changed = true
	}
}

// floatHandles draws the eight resize grips around a floating panel.
func (s *dockRenderState) floatHandles(f *DockFloat, w, h float32) {
	g := dockFloatHandle
	handles := []dockFloatGrip{
		{x: 0, y: g, w: g, h: h - 2*g, cursor: style.CursorResizeW, left: true},
		{x: w - g, y: g, w: g, h: h - 2*g, cursor: style.CursorResizeE, right: true},
		{x: g, y: 0, w: w - 2*g, h: g, cursor: style.CursorResizeN, top: true},
		{x: g, y: h - g, w: w - 2*g, h: g, cursor: style.CursorResizeS, bottom: true},
		{x: 0, y: 0, w: g, h: g, cursor: style.CursorResizeNWSE, left: true, top: true},
		{x: w - g, y: 0, w: g, h: g, cursor: style.CursorResizeNESW, right: true, top: true},
		{x: 0, y: h - g, w: g, h: g, cursor: style.CursorResizeNESW, left: true, bottom: true},
		{x: w - g, y: h - g, w: g, h: g, cursor: style.CursorResizeNWSE, right: true, bottom: true},
	}
	for _, g := range handles {
		// TODO(mygo 1.0): .Left(g.x) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Top(g.y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Width(g.w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Height(g.h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Cursor(g.cursor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Cursor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		handle := ui.Box(s.c).Style(style.Position(style.Absolute), style.Left(g.x), style.Top(g.y), style.Width(g.w), style.Height(g.h), style.Cursor(g.cursor))
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		dx, dy, held := handle.Dragged()
		if !held || (dx == 0 && dy == 0) {
			continue
		}
		// The grip moves its edge; the edge opposite stays put, the float
		// keeps its least size, and a leading edge stops at the dock's.
		if g.left {
			dx = max(dx, -f.X)
			if f.W-dx >= dockFloatMinWidth {
				f.X += dx
				f.W -= dx
			}
		}
		if g.right {
			f.W = max(dockFloatMinWidth, f.W+dx)
		}
		if g.top {
			dy = max(dy, -f.Y)
			if f.H-dy >= dockFloatMinHeight {
				f.Y += dy
				f.H -= dy
			}
		}
		if g.bottom {
			f.H = max(dockFloatMinHeight, f.H+dy)
		}
		s.changed = true
	}
}

// emptyRoot is the room of a layout with no tree: a drop target, so a tab
// dragged from a border or a floating panel can start one.
func (s *dockRenderState) emptyRoot() {
	body := ui.Column(s.c).Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch), style.Justify(style.Center))
	body.Children(func() {
		if s.props.Empty != nil {
			// The empty workspace offers what a tabset without tabs does,
			// and a tab it adds starts the tree.
			n := &DockNode{Type: DockTabsetNode}
			s.props.Empty(s.c, n)
			if len(n.Tabs) > 0 {
				s.layout.Root = n
				s.changed = true
				s.c.Invalidate()
				return
			}
		}
		target := DockDropTarget{}
		// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
		if v, ok := ui.Drop[dockDrag](body); ok {
			if s.allowsDrop(v, target) {
				s.queue(dockAction{kind: dockActEmpty, drag: v})
			}
			return
		}
		// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
		if v, ok := ui.DragOver[dockDrag](body); ok && s.allowsDrop(v, target) {
			s.dropIndicator(body, dockZoneCenter)
		}
	})
}
