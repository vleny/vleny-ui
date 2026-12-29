package vlenyui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// dockStripRow is a row of tabs: the tab elements in visual order, the model
// index behind each one, and the tab snapshot they were built from. Pinned
// tabs come first, each group keeping the model's order.
type dockStripRow struct {
	tabs  []ui.Element
	order []int
	data  []DockTab
}

// stripRow builds the tab row of host. wrap lets the row wrap instead of
// scrolling. The caller wraps the row in a scroller, or in a column when
// wrap is set.
func (s *dockRenderState) stripRow(host dockHost, wrap bool) dockStripRow {
	tk := s.tk
	// Work from a snapshot: a close the caller applies may rewrite the model
	// while this row is made.
	data := append([]DockTab(nil), host.tabs()...)
	order := dockVisualOrder(data)
	row := ui.Row().Style(style.NoShrink(true), style.Gap(s.m.tabStripGap), style.Padding(0, s.m.tabStripInset, 0, s.m.tabStripInset), style.Align(style.Center)).
		Role(ui.RoleTabList)
	if wrap {
		row.Style(style.Wrap(true), style.PaddingY(s.m.tabStripInset))
	} else {
		row.Style(style.Height(s.m.tabStripHeight))
	}
	res := dockStripRow{order: order, data: data}
	if s.tabEls != nil {
		s.tabEls[dockHostKey(host)] = make([]ui.Element, len(data))
	}
	row.Children(func() {
		pinned, parted := false, false
		for pos, model := range order {
			t := data[model]
			if t.Pinned {
				pinned = true
			} else if pinned && !parted {
				// A rule parts the pinned tabs from the rest, once.
				ui.Box().Style(style.Width(ruleHeight), style.Height(s.m.tabHeight-2*s.m.tabStripInset), style.Background(tk.Border), style.Margin(0, s.m.tabStripGap, 0, s.m.tabStripGap), style.NoShrink(true))
				parted = true
			}
			res.tabs = append(res.tabs, s.tabElement(host, model, t, data, pos, order))
		}
	})
	if !wrap {
		visualSelected := dockVisualIndex(order, *host.selectedPtr())
		slideChoicePill(row, res.tabs, func() int { return visualSelected },
			func(pl *ui.Painter, r ui.Rect, x, w float32) {
				// The row centers its tabs in the strip, so the pill takes the
				// same offset instead of hugging the row's top edge.
				y := r.Y + (r.H-s.m.tabHeight)/2
				pl.Fill(ui.Rect{X: r.X + x, Y: y, W: w, H: s.m.tabHeight},
					tk.FillStrong, tk.RadiusSM)
			})
	}
	s.bindStripDrop(host, row, res)
	return res
}

// dockVisualOrder returns the model indexes in visual order: pinned tabs
// first, then the rest, each keeping the model's order.
func dockVisualOrder(tabs []DockTab) []int {
	order := make([]int, 0, len(tabs))
	for i, t := range tabs {
		if t.Pinned {
			order = append(order, i)
		}
	}
	for i, t := range tabs {
		if !t.Pinned {
			order = append(order, i)
		}
	}
	return order
}

// dockVisualIndex returns the place of model index i in order, or -1.
func dockVisualIndex(order []int, i int) int {
	for pos, model := range order {
		if model == i {
			return pos
		}
	}
	return -1
}

// tabElement builds one tab, its close button, its drag and its menu. t is
// the row's snapshot of the tab, so a caller closing it while the row is
// built does not shift the tabs built after it.
func (s *dockRenderState) tabElement(host dockHost, model int, t DockTab, data []DockTab, pos int, order []int) ui.Element {
	tk, p := s.tk, s.props
	on := *host.selectedPtr() == model
	// The icon name comes from the caller's model and may have been saved by
	// another build, so an unknown name drops the glyph instead of panicking.
	glyph := iconNamed(t.Icon)

	key := dockBodyKey(t, model)
	// AccessSelected, not Selected: the strip marks the chosen tab with its
	// own pill and label tones, and Selected would also paint MyGo's accent
	// fill, which the strip's text colors then hide.
	tab := ui.Row().Key(key).Style(
		style.Height(s.m.tabHeight), style.MinWidth(s.m.tabMinWidth),
		style.NoShrink(true), style.Padding(0, s.m.tabPaddingX, 0, s.m.tabPaddingX),
		style.Gap(s.m.tabGap), style.Align(style.Center), style.Radius(tk.RadiusSM),
	).Focusable().Role(ui.RoleTab).
		Label(t.Title).AccessSelected(on).PositionInSet(pos+1, len(order)).
		Style(RowTransition).Disabled(t.Disabled)
	// The row is the hover group its label and close button follow.
	tab.Group()
	hostKey := dockHostKey(host)
	tabFocusKey := "tab:" + dockTabIdentity(host, t, model)
	if t.ID != "" {
		tabFocusKey = "tab:" + t.ID
	}
	s.noteFocus(tabFocusKey, tab, hostKey, model)
	if els := s.tabEls[hostKey]; s.tabEls != nil && model >= 0 && model < len(els) {
		els[model] = tab
	}
	compactPinned := t.Pinned && glyph != nil
	if compactPinned {
		// A pinned tab takes the pinned width alone; the least width of a
		// labeled tab would otherwise widen it into a mostly empty pill.
		tab.Style(
			style.Width(s.m.tabPinnedWidth), style.MinWidth(s.m.tabPinnedWidth),
			style.PaddingX(0), style.Justify(style.Center),
		)
	}
	if on && s.props.WrapTabs {
		// A wrapping row has no pill to slide, so the chosen tab keeps a
		// plain fill.
		tab.Style(style.Background(tk.FillStrong))
	} else if !on {
		tab.Style(style.Hover(style.Background(tk.FillSubtle)))
	}
	if on {
		tab.Style(style.FontWeight(fontWeightMedium))
	}
	tab.Children(func() {
		if g, ok := p.Groups[t.Group]; ok && g.Color.A > 0 {
			ui.Box().Style(
				style.Width(s.m.groupDot), style.Height(s.m.groupDot),
				style.Radius(s.m.groupDot/2), style.Background(g.Color),
				style.NoShrink(true),
			)
		}
		if glyph != nil {
			lucide(glyph, s.m.tabGlyph, choiceTextColor(on, false, false)).
				Style(style.NoShrink(true), style.GroupHover(style.TextColor(tk.TextPrimary)))
		}
		if !compactPinned {
			ui.Text(t.Title).Style(
				style.FontSize(tk.FontSize),
				style.FixedLineHeight(BodyLine),
				style.SingleLine(true),
				style.MaxWidth(dockTabMaxWidth),
				style.TextColor(choiceTextColor(on, false, false)),
				style.GroupHover(style.TextColor(tk.TextPrimary)),
			)
		}
		if p.TabTrailing != nil {
			p.TabTrailing(t)
		}
		if s.showsClose(host, t) {
			close := StyleActionIcon(ui.ButtonBase(), Icon("x"), ActionIconProps{
				Size:      Small,
				BlockSize: s.m.tabCloseSize,
				GlyphSize: s.m.tabCloseGlyph,
				HitSlop:   tabCloseHitSlop,
				Title:     p.Labels.CloseTab(t),
			}).TabStop(false).Style(style.NoShrink(true))
			closeKey := "close:" + dockTabIdentity(host, t, model)
			if t.ID != "" {
				closeKey = "close:" + t.ID
			}
			s.noteFocus(closeKey, close, hostKey, model)
			if !on {
				// The close button shows as the row is hovered or the focus
				// reaches it, as with the strip's own actions.
				close.Style(
					style.Opacity(0),
					style.GroupHover(style.Opacity(1)),
					style.FocusWithin(style.Opacity(1)),
				)
			}
			close.OnClick(func() {
				p.OnClose(t)
				s.bump()
			})
		}
	})
	if compactPinned {
		// The pinned tab shows its icon alone, so the tip names it.
		Tooltip(tab, t.Title)
	}

	disabledAt := func(p int) bool {
		return p >= 0 && p < len(order) && data[order[p]].Disabled
	}
	choose := func(target int) {
		if *host.selectedPtr() != target {
			*host.selectedPtr() = target
			s.changed = true
			s.bump()
		}
		s.setActive(host)
		s.focusTab(host, target)
		s.scrollTab(host, target)
	}
	step := func(dir int) {
		for p := pos + dir; p >= 0 && p < len(order); p += dir {
			if !disabledAt(p) {
				choose(order[p])
				return
			}
		}
	}
	edge := func(last bool) {
		from, to := 0, len(order)
		stepBy := 1
		if last {
			from, to, stepBy = len(order)-1, -1, -1
		}
		for p := from; p != to; p += stepBy {
			if !disabledAt(p) {
				choose(order[p])
				return
			}
		}
	}
	tab.OnShortcut(0, ui.KeyRight, func() { step(1) })
	tab.OnShortcut(0, ui.KeyLeft, func() { step(-1) })
	tab.OnShortcut(0, ui.KeyHome, func() { edge(false) })
	tab.OnShortcut(0, ui.KeyEnd, func() { edge(true) })
	if s.showsClose(host, t) {
		tab.OnShortcut(0, ui.KeyDelete, func() {
			p.OnClose(t)
			s.bump()
		})
	}
	tab.OnClick(func() { choose(model) })
	// A double press on the tab shows its tabset alone. The tab's own value
	// drag still starts, since its source is found before pointer handlers.
	tab.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Clicks == 2 && !t.Pinned && !s.props.Locked {
			s.toggleMaximize(host)
		}
	})
	if s.takesFocus(host, model) {
		// The view gives the focus as the tab appears; a handler's Focus
		// would run against the element before the build that replaces it.
		tab.AutoFocus()
	}
	if s.takesScroll(host, model) {
		tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
	if s.canDragTab(host, t) {
		d := dockDrag{host: host, indexes: []int{model}, owner: s, session: &dockDragSession{}}
		tab = s.withTabData(tab.Drag(d).DragStartDistance(dragStartDistance).
			DragLook(tabDragLook(tk.RadiusSM)...).OnDragging(func(in bool) {
			if in {
				s.beginDrag(d)
				return
			}
			s.endDrag()
		}).
			OnDragMissed(func(at ui.Point) { s.dragMissed(d, at) }), d, []DockTab{t})
	}
	if items := s.tabMenu(host, model, t); len(items) > 0 {
		tab = ContextMenu(tab, items, nil)
	}
	return tab
}

func (s *dockRenderState) showsClose(host dockHost, t DockTab) bool {
	return s.props.OnClose != nil && s.props.Labels.CloseTab != nil &&
		!t.Pinned && !t.NoClose && !t.Disabled && !s.locksLayout(host)
}

func (s *dockRenderState) showsPopout(host dockHost, t DockTab) bool {
	return s.props.OnPopout != nil && s.props.Labels.PopoutTab != nil &&
		!t.Pinned && !t.NoPopout && !t.Disabled && !s.locksLayout(host)
}

// tabMenu is a tab's right-click menu: closing, popping out, floating, and
// docking against an edge. It gives the keyboard the moves drag gives the
// pointer.
func (s *dockRenderState) tabMenu(host dockHost, model int, t DockTab) []MenuItemProps {
	p := s.props
	if s.locksLayout(host) || t.Disabled {
		return nil
	}
	var items []MenuItemProps
	if s.showsClose(host, t) {
		items = append(items,
			MenuItemProps{Label: p.Labels.CloseTab(t), Action: func() {
				p.OnClose(t)
				s.bump()
			}})
	}
	if s.showsPopout(host, t) {
		items = append(items,
			MenuItemProps{Label: p.Labels.PopoutTab(t), Action: func() {
				p.OnPopout(t)
				s.bump()
			}})
	}
	if t.Pinned {
		if p.Labels.UnpinTab != "" {
			items = append(items, MenuItemProps{Label: p.Labels.UnpinTab, Action: func() {
				s.queue(dockAction{kind: dockActPin, host: host, model: model})
			}})
		}
	} else if p.Labels.PinTab != "" {
		items = append(items, MenuItemProps{Label: p.Labels.PinTab, Action: func() {
			s.queue(dockAction{kind: dockActPin, host: host, model: model, pin: true})
		}})
	}
	drag := dockDrag{host: host, indexes: []int{model}}
	if p.Labels.FloatTab != nil && s.allowsDrop(drag, dockNewFloatTarget()) {
		items = append(items, MenuItemProps{Label: p.Labels.FloatTab(t), Action: func() {
			s.queue(dockAction{kind: dockActFloatTab, host: host, model: model})
		}})
	}
	var moves []MenuItemProps
	add := func(label string, edge DockEdge) {
		target := DockDropTarget{Node: s.layout.Root, Edge: edge, Split: true}
		if label != "" && s.allowsDrop(drag, target) {
			moves = append(moves, MenuItemProps{Label: label, Action: func() {
				s.queue(dockAction{kind: dockActEdge, host: host, model: model, edge: edge})
			}})
		}
	}
	add(p.Labels.MoveLeft, DockLeft)
	add(p.Labels.MoveRight, DockRight)
	add(p.Labels.MoveTop, DockTop)
	add(p.Labels.MoveBottom, DockBottom)
	if p.Labels.MoveTo != "" && len(moves) > 0 {
		items = append(items, MenuItemProps{Separator: true},
			MenuItemProps{Label: p.Labels.MoveTo, Submenu: moves})
	}
	if label := s.maximizedLabel(host); label != "" {
		items = append(items, MenuItemProps{Label: label, Action: func() {
			s.toggleMaximize(host)
		}})
	}
	return items
}

// focusTab asks the next build to move the keyboard focus to tab.
func (s *dockRenderState) focusTab(host dockHost, tab int) {
	if s.focus == nil {
		s.focus = map[string]int{}
	}
	s.focus[dockHostKey(host)] = tab
}

// takesFocus reports whether tab should take the focus this build, and
// clears the request.
func (s *dockRenderState) takesFocus(host dockHost, tab int) bool {
	key := dockHostKey(host)
	if v, ok := s.focus[key]; ok && v == tab {
		delete(s.focus, key)
		s.focusTaken = true
		return true
	}
	return false
}

// scrollTab asks the next build to scroll tab into view.
func (s *dockRenderState) scrollTab(host dockHost, tab int) {
	if s.scroll == nil {
		s.scroll = map[string]int{}
	}
	s.scroll[dockHostKey(host)] = tab
}

// takesScroll reports whether tab was asked to come into view.
func (s *dockRenderState) takesScroll(host dockHost, tab int) bool {
	key := dockHostKey(host)
	if v, ok := s.scroll[key]; ok && v == tab {
		delete(s.scroll, key)
		return true
	}
	return false
}

// bindStripDrop makes row take a dragged tab, and paints where it would
// land. The bar follows a signal, so a drag does not rebuild the strip.
func (s *dockRenderState) bindStripDrop(host dockHost, row ui.Element, res dockStripRow) {
	ov := s.stripOver(host)
	row.OnDrop(func(v dockDrag, at ui.Point) {
		idx, _ := s.stripInsertionAt(row, res, at)
		if s.foreignDrag(v) {
			// Another window's tab takes the place the pointer shows, before
			// this strip's own pinned rule, which reads the source's model.
			s.adopt(host, v, dockZoneCenter, idx)
			return
		}
		slot := dockInsertSlot(res.data, v, idx)
		target := dockTargetFor(host, dockZoneCenter, 0)
		if !s.allowsDrop(v, target) {
			return
		}
		s.queue(dockAction{kind: dockActDrop, host: host, drag: v, zone: dockZoneCenter, at: slot})
	})
	row.OnDragMove(func(v dockDrag, at ui.Point) {
		if !s.overOK(v, dockTargetFor(host, dockZoneCenter, 0)) {
			ov.over.Set(false)
			return
		}
		_, x := s.stripInsertionAt(row, res, at)
		ov.at.Set(x)
		ov.over.Set(true)
	})
	row.OnDragOver(func(v dockDrag, in bool) {
		if !in {
			ov.over.Set(false)
			return
		}
		if s.overOK(v, dockTargetFor(host, dockZoneCenter, 0)) {
			ov.over.Set(true)
		}
	})
	if s.props.CrossWindow {
		// Data from another window carries no value of this one, so the tab
		// joins at the end of the strip rather than where the pointer was.
		row.OnDataDrop(dockDataOptions(), func(drop transfer.Drop) {
			s.adoptData(host, drop, dockZoneCenter, len(host.tabs()))
		})
	}
	row.Children(func() {
		ui.Show(ov.over, func() {
			ui.Box().IgnoreInput(true).Style(
				style.Position(style.Absolute),
				style.Left(func() style.Length { return style.Px(ov.at.Get() - dockDropBar/2) }),
				style.Top(s.m.tabStripInset-dockDropBar/2),
				style.Width(dockDropBar),
				style.Bottom(s.m.tabStripInset-dockDropBar/2),
				style.Radius(dockDropBar/2),
				style.Background(theme.Primary),
			)
		})
	})
}

// dockInsertSlot keeps a strip insertion where the dragged tab may land:
// pinned tabs stay at the leading edge, so an unpinned tab goes after them
// and a pinned one before the rest.
func dockInsertSlot(tabs []DockTab, d dockDrag, at int) int {
	if d.whole {
		return at
	}
	pinned := 0
	for _, t := range tabs {
		if t.Pinned {
			pinned++
		}
	}
	// Read the dragged tab from its source host; an index into the source
	// model does not name the same tab in the destination.
	var src []DockTab
	if d.host.node != nil || d.host.border != nil || d.host.float != nil {
		src = d.host.tabs()
	}
	draggedPinned, found := false, false
	for _, i := range d.indexes {
		if len(src) > 0 {
			if i >= 0 && i < len(src) {
				draggedPinned = src[i].Pinned
				found = true
				break
			}
			continue
		}
		if i >= 0 && i < len(tabs) {
			draggedPinned = tabs[i].Pinned
			found = true
			break
		}
	}
	if !found {
		return at
	}
	if draggedPinned {
		return min(at, pinned)
	}
	return max(at, pinned)
}

// stripInsertionAt returns where a pointer at a window point over a strip
// would insert, and the x of that place in the row: the place of the first
// tab whose middle the pointer is before. A wrapping row chooses the row
// under the pointer first, then the place in it.
func (s *dockRenderState) stripInsertionAt(row ui.Element, res dockStripRow, at ui.Point) (int, float32) {
	x, y, ok := row.WindowToLocal(at.X, at.Y)
	rb := row.LayoutBounds()
	if !ok || rb.W <= 0 {
		return len(res.tabs), s.m.tabStripInset
	}
	index := len(res.tabs)
	if rb.H > s.m.tabStripHeight {
		after := -1
		for i, e := range res.tabs {
			b := e.LayoutBounds()
			if b.W <= 0 {
				continue
			}
			top := b.Y - rb.Y
			if y < top || y > top+b.H {
				continue
			}
			if x < b.X-rb.X+b.W/2 {
				index = i
				after = -1
				break
			}
			after = i + 1
		}
		if after >= 0 {
			index = after
		}
	} else {
		for i, e := range res.tabs {
			b := e.LayoutBounds()
			if b.W <= 0 {
				continue
			}
			if x < b.X-rb.X+b.W/2 {
				index = i
				break
			}
		}
	}
	return index, dockInsertX(res, rb, index, s.m.tabStripInset)
}

// dockInsertX returns the x in the row where the insert bar at index sits.
// inset is the row's starting inset, used when no tab gives the place.
func dockInsertX(res dockStripRow, rb ui.Rect, at int, inset float32) float32 {
	if at < len(res.tabs) {
		if b := res.tabs[at].LayoutBounds(); b.W > 0 {
			return b.X - rb.X
		}
	}
	if len(res.tabs) > 0 {
		if b := res.tabs[len(res.tabs)-1].LayoutBounds(); b.W > 0 {
			return b.X - rb.X + b.W
		}
	}
	return inset
}

// dockDrag is the value a tab or a whole tabset drags. Indexes name the
// tabs by their place in the host's Tabs; whole drags every one of them.
// Owner is the dock the tabs live in, so a dock of another window that
// takes the value knows it is not its own, and session is shared by both
// windows for as long as the drag lasts.
type dockDrag struct {
	host    dockHost
	indexes []int
	whole   bool
	owner   *dockRenderState
	session *dockDragSession
}

// dockZone is where a dragged tab is dropped on a tabset body.
type dockZone uint8

const (
	dockZoneCenter dockZone = iota
	dockZoneLeft
	dockZoneRight
	dockZoneTop
	dockZoneBottom
)

// dockZoneAt returns where (x, y) inside a box of w by h lies: the center,
// or the edge band its point is in. A corner takes the nearer side.
func dockZoneAt(x, y, w, h float32) dockZone {
	const band = 0.25
	if w <= 0 || h <= 0 {
		return dockZoneCenter
	}
	l := x < w*band
	r := x > w*(1-band)
	t := y < h*band
	b := y > h*(1-band)
	switch {
	case l && !t && !b:
		return dockZoneLeft
	case r && !t && !b:
		return dockZoneRight
	case t && !l && !r:
		return dockZoneTop
	case b && !l && !r:
		return dockZoneBottom
	}
	if l || r || t || b {
		if min(x, w-x) < min(y, h-y) {
			if l {
				return dockZoneLeft
			}
			return dockZoneRight
		}
		if t {
			return dockZoneTop
		}
		return dockZoneBottom
	}
	return dockZoneCenter
}
