package vlenyui

import (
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
	// Work from a snapshot: OnClose runs while this row is built, and a
	// caller that removes the tab may rewrite the model midsentence.
	data := append([]DockTab(nil), host.tabs()...)
	order := dockVisualOrder(data)
	row := ui.Row(s.c).Shrink(0).Gap(dockTabStripGap).
		PaddingX(dockTabStripInset).AlignItems(ui.Center).
		Role(ui.RoleTabList)
	if wrap {
		row.Wrap().PaddingY(dockTabStripInset)
	} else {
		row.Height(dockTabStripHeight)
	}
	res := dockStripRow{order: order, data: data}
	row.Children(func() {
		pinned, parted := false, false
		for pos, model := range order {
			t := data[model]
			if t.Pinned {
				pinned = true
			} else if pinned && !parted {
				// A rule parts the pinned tabs from the rest, once.
				ui.Box(s.c).Width(ruleHeight).Height(dockTabHeight - 2*dockTabStripInset).
					Background(tk.Border).MarginX(dockTabStripGap).Shrink(0)
				parted = true
			}
			res.tabs = append(res.tabs, s.tabElement(host, model, t, data, pos, order, wrap))
		}
	})
	if !wrap {
		visualSelected := dockVisualIndex(order, *host.selectedPtr())
		slideChoicePill(row, res.tabs, visualSelected, tk.FillStrong,
			func(pl *ui.Painter, r ui.Rect, x, w float32) {
				// The row centers its tabs in the strip, so the pill takes the
				// same offset instead of hugging the row's top edge.
				y := r.Y + (r.H-dockTabHeight)/2
				pl.Fill(ui.Rect{X: r.X + x, Y: y, W: w, H: dockTabHeight},
					tk.FillStrong, tk.RadiusSM)
			})
	}
	s.stripDropTarget(host, row, res)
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
// the row's snapshot of the tab, so a caller closing it while the frame is
// built does not shift the tabs built after it.
func (s *dockRenderState) tabElement(host dockHost, model int, t DockTab, data []DockTab, pos int, order []int, wrap bool) ui.Element {
	c, tk, p := s.c, s.tk, s.props
	on := *host.selectedPtr() == model
	// The icon name comes from the caller's model and may have been saved by
	// another build, so an unknown name drops the glyph instead of panicking.
	glyph := iconNamed(t.Icon)

	key := dockBodyKey(t, model)
	// AccessSelected, not Selected: the strip marks the chosen tab with its
	// own pill and label tones, and Selected would also paint MyGo's accent
	// fill, which the strip's text colors then hide.
	tab := ui.Row(c).Key(key).Height(dockTabHeight).MinWidth(dockTabMinWidth).
		Shrink(0).PaddingX(dockTabPaddingX).Gap(dockTabGap).
		AlignItems(ui.Center).Radius(tk.RadiusSM).
		Cursor(ui.CursorPointer).Focusable().Role(ui.RoleTab).
		Label(t.Title).AccessSelected(on).PositionInSet(pos+1, len(order)).
		Transition(RowTransition).Disabled(t.Disabled)
	compactPinned := t.Pinned && glyph != nil
	if compactPinned {
		// A pinned tab takes the pinned width alone; the least width of a
		// labeled tab would otherwise widen it into a mostly empty pill.
		tab.Width(dockTabPinnedWidth).MinWidth(dockTabPinnedWidth).
			PaddingX(0).Justify(ui.Center)
	}
	tab.Children(func() {
		if g, ok := p.Groups[t.Group]; ok && g.Color.A > 0 {
			ui.Box(c).Size(dockGroupDotSize, dockGroupDotSize).
				Radius(dockGroupDotSize / 2).Background(g.Color).Shrink(0)
		}
		if glyph != nil {
			lucide(c, glyph, dockTabGlyphSize,
				choiceTextColor(tk, on, tab.Hovered(), false)).Shrink(0)
		}
		if !compactPinned {
			ui.Text(c, t.Title).FontSize(tk.FontSize).
				FixedLineHeight(BodyLine).SingleLine().
				MaxWidth(dockTabMaxWidth).
				TextColor(choiceTextColor(tk, on, tab.Hovered(), false))
		}
		if s.showsClose(host, t) {
			close := StyleActionIcon(c, ui.ButtonBase(c), Icon("x"), ActionIconProps{
				Size:      Small,
				BlockSize: dockTabCloseSize,
				GlyphSize: dockTabCloseGlyph,
				Title:     p.Labels.CloseTab(t),
			}).TabStop(false).Shrink(0)
			if !on && !tab.Hovered() {
				close.Opacity(0).IgnoreInput(true)
			}
			if close.Clicked() {
				p.OnClose(t)
			}
		}
	})
	if wrap && on {
		// A wrapping row has no pill to slide, so the chosen tab keeps a
		// plain fill.
		tab.Background(tk.FillStrong)
	}
	if !on && tab.Hovered() {
		tab.Background(tk.FillSubtle)
	}
	if on {
		tab.FontWeight(fontWeightMedium)
	}
	if compactPinned {
		// The pinned tab shows its icon alone, so the tip names it.
		Tooltip(c, tab, t.Title)
	}

	disabledAt := func(p int) bool {
		return p >= 0 && p < len(order) && data[order[p]].Disabled
	}
	choose := func(target int) {
		if *host.selectedPtr() != target {
			*host.selectedPtr() = target
			s.changed = true
		}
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
	switch {
	case tab.Shortcut(0, ui.KeyRight):
		step(1)
	case tab.Shortcut(0, ui.KeyLeft):
		step(-1)
	case tab.Shortcut(0, ui.KeyHome):
		edge(false)
	case tab.Shortcut(0, ui.KeyEnd):
		edge(true)
	}
	if s.showsClose(host, t) && tab.Shortcut(0, ui.KeyDelete) {
		p.OnClose(t)
	}
	if tab.Clicked() && *host.selectedPtr() != model {
		*host.selectedPtr() = model
		s.changed = true
	}
	if tab.DoubleClicked() && !t.Pinned && !s.props.Locked {
		s.toggleMaximize(host)
	}
	if s.takesFocus(host, model) {
		tab.Focus()
	}
	if s.takesScroll(host, model) {
		tab.ScrollIntoView()
	}
	if s.canDragTab(host, t) {
		tab.Drag(dockDrag{host: host, indexes: []int{model}})
		s.noteDrag(host, t, model, tab)
		if at, ok := tab.DragMissed(); ok {
			if pt, outside := s.dockFloatPoint(at); outside {
				d := dockDrag{host: host, indexes: []int{model}}
				if s.allowsDrop(d, dockNewFloatTarget()) {
					s.queue(dockAction{kind: dockActFloat, host: host, point: pt, drag: d})
				}
			}
		}
	}
	if items := s.tabMenu(host, model, t); len(items) > 0 {
		tab = ContextMenu(c, tab, items, nil)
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
			MenuItemProps{Label: p.Labels.CloseTab(t), Action: func() { p.OnClose(t) }})
	}
	if s.showsPopout(host, t) {
		items = append(items,
			MenuItemProps{Label: p.Labels.PopoutTab(t), Action: func() { p.OnPopout(t) }})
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
	return items
}

// dockFocusKey keys the tab a strip should focus.
type dockFocusKey struct{}

// dockScrollKey keys the tab a strip should scroll into view.
type dockScrollKey struct{}

// focusTab asks the next frame to move the keyboard focus to tab.
func (s *dockRenderState) focusTab(host dockHost, tab int) {
	m := ui.Local(s.dock, dockFocusKey{}, func() map[dockHost]int {
		return map[dockHost]int{}
	})
	(*m)[host] = tab
}

// takesFocus reports whether tab should take the focus this frame, and
// clears the request.
func (s *dockRenderState) takesFocus(host dockHost, tab int) bool {
	m := ui.Local(s.dock, dockFocusKey{}, func() map[dockHost]int {
		return map[dockHost]int{}
	})
	if v, ok := (*m)[host]; ok && v == tab {
		delete(*m, host)
		return true
	}
	return false
}

// scrollTab asks the next frame to scroll tab into view.
func (s *dockRenderState) scrollTab(host dockHost, tab int) {
	m := ui.Local(s.dock, dockScrollKey{}, func() map[dockHost]int {
		return map[dockHost]int{}
	})
	(*m)[host] = tab
}

// takesScroll reports whether tab was asked to come into view.
func (s *dockRenderState) takesScroll(host dockHost, tab int) bool {
	m := ui.Local(s.dock, dockScrollKey{}, func() map[dockHost]int {
		return map[dockHost]int{}
	})
	if v, ok := (*m)[host]; ok && v == tab {
		delete(*m, host)
		return true
	}
	return false
}

// stripDropTarget makes row take a dragged tab, and paints where it would
// land.
func (s *dockRenderState) stripDropTarget(host dockHost, row ui.Element, res dockStripRow) {
	target := dockTargetFor(host, dockZoneCenter, 0)
	if v, ok := ui.Drop[dockDrag](row); ok {
		at := dockInsertSlot(res.data, v, s.stripInsertIndex(row, res))
		if s.allowsDrop(v, target) {
			s.queue(dockAction{kind: dockActDrop, host: host, drag: v, zone: dockZoneCenter, at: at})
		}
		return
	}
	v, ok := ui.DragOver[dockDrag](row)
	if !ok || !s.allowsDrop(v, target) {
		return
	}
	s.drawInsertBar(row, res, dockInsertSlot(res.data, v, s.stripInsertIndex(row, res)))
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
	dragged := -1
	for _, i := range d.indexes {
		if i >= 0 && i < len(tabs) {
			dragged = i
			break
		}
	}
	if dragged < 0 {
		return at
	}
	if tabs[dragged].Pinned {
		return min(at, pinned)
	}
	return max(at, pinned)
}

// stripInsertIndex returns where a pointer over a strip would insert: the
// place of the first tab whose middle the pointer is before. A wrapping row
// chooses the row under the pointer first, then the place in it.
func (s *dockRenderState) stripInsertIndex(row ui.Element, res dockStripRow) int {
	x, y, _ := row.PointerPosition()
	rb := row.LayoutBounds()
	if rb.W <= 0 {
		return len(res.tabs)
	}
	if rb.H > dockTabStripHeight {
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
				return i
			}
			after = i + 1
		}
		if after >= 0 {
			return after
		}
	}
	for i, e := range res.tabs {
		b := e.LayoutBounds()
		if b.W <= 0 {
			continue
		}
		if x < b.X-rb.X+b.W/2 {
			return i
		}
	}
	return len(res.tabs)
}

// drawInsertBar paints a line where the dragged tab would land.
func (s *dockRenderState) drawInsertBar(row ui.Element, res dockStripRow, at int) {
	rb := row.LayoutBounds()
	if rb.W <= 0 {
		return
	}
	x := float32(dockTabStripInset)
	if at < len(res.tabs) && res.tabs[at].LayoutBounds().W > 0 {
		x = res.tabs[at].LayoutBounds().X - rb.X
	} else if len(res.tabs) > 0 {
		b := res.tabs[len(res.tabs)-1].LayoutBounds()
		if b.W > 0 {
			x = b.X - rb.X + b.W
		}
	}
	row.Children(func() {
		ui.Box(s.c).Absolute().Left(x - dockDropBar/2).Top(dockTabStripInset - dockDropBar/2).
			Width(dockDropBar).Bottom(dockTabStripInset - dockDropBar/2).Radius(dockDropBar / 2).
			Background(s.tk.Primary).IgnoreInput(true)
	})
}

// dockDrag is the value a tab or a whole tabset drags. Indexes name the
// tabs by their place in the host's Tabs; whole drags every one of them.
type dockDrag struct {
	host    dockHost
	indexes []int
	whole   bool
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

// dropIndicator paints where a drop on body would land.
func (s *dockRenderState) dropIndicator(body ui.Element, zone dockZone) {
	b := body.LayoutBounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	const inset = dockDropInset
	var x, y, w, h float32
	switch zone {
	case dockZoneLeft:
		x, y, w, h = inset, inset, b.W/2-inset, b.H-2*inset
	case dockZoneRight:
		w, h = b.W/2-inset, b.H-2*inset
		x, y = b.W-inset-w, inset
	case dockZoneTop:
		x, y, w, h = inset, inset, b.W-2*inset, b.H/2-inset
	case dockZoneBottom:
		w, h = b.W-2*inset, b.H/2-inset
		x, y = inset, b.H-inset-h
	default:
		x, y, w, h = inset, inset, b.W-2*inset, b.H-2*inset
	}
	body.Children(func() {
		ui.Box(s.c).Absolute().Left(x).Top(y).Width(w).Height(h).
			Radius(theme.Of(s.c).RadiusSM).
			Background(s.tk.Primary.Alpha(dockDropFillAlpha)).
			Border(ruleHeight, s.tk.Primary).IgnoreInput(true)
	})
}
