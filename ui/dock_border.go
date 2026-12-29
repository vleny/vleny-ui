package vlenyui

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// dockGroupRef is one tool group of a border: the fields holding its tabs,
// its chosen tab and whether it shows. A border from a layout written
// before groups keeps them in its own fields, and reads as its one group.
type dockGroupRef struct {
	border *DockBorder
	group  *DockBorderGroup // nil for the border's own fields
	index  int
}

func (r dockGroupRef) tabs() []DockTab {
	if r.group != nil {
		return r.group.Tabs
	}
	return r.border.Tabs
}

func (r dockGroupRef) setTabs(tabs []DockTab) {
	if r.group != nil {
		r.group.Tabs = tabs
		r.group.Selected = dockClampIndex(r.group.Selected, len(tabs))
		return
	}
	r.border.Tabs = tabs
	r.border.Selected = dockClampIndex(r.border.Selected, len(tabs))
}

func (r dockGroupRef) selected() *int {
	if r.group != nil {
		return &r.group.Selected
	}
	return &r.border.Selected
}

func (r dockGroupRef) open() *bool {
	if r.group != nil {
		return &r.group.Open
	}
	return &r.border.Open
}

func (r dockGroupRef) ratio() *float32 {
	if r.group != nil {
		return &r.group.Ratio
	}
	return nil
}

// host returns the group as a drop host.
func (r dockGroupRef) host() dockHost {
	if r.group != nil {
		return dockHostOfBorderGroup(r.border, r.index)
	}
	return dockHost{kind: dockHostBorder, border: r.border}
}

// key names the group across frames: by ID, or by place when it has none.
func (r dockGroupRef) key() string {
	if r.group != nil && r.group.ID != "" {
		return string(r.border.Edge) + "#" + r.group.ID
	}
	return string(r.border.Edge) + "#" + strconv.Itoa(r.index)
}

// dockGroups returns the tool groups of a border, in stacking order.
func dockGroups(b *DockBorder) []dockGroupRef {
	if b == nil {
		return nil
	}
	if len(b.Groups) > 0 {
		out := make([]dockGroupRef, len(b.Groups))
		for i := range b.Groups {
			out[i] = dockGroupRef{border: b, group: &b.Groups[i], index: i}
		}
		return out
	}
	if len(b.Tabs) > 0 {
		return []dockGroupRef{{border: b}}
	}
	return nil
}

// openGroups returns the places of the groups whose panels show.
func openGroups(groups []dockGroupRef) []int {
	var out []int
	for i, g := range groups {
		if *g.open() && len(g.tabs()) > 0 {
			out = append(out, i)
		}
	}
	return out
}

// dockBorderView returns the tab a border shows when exactly one group is
// open and has tabs. A closed border, one with no groups, or one stacking
// several groups has no single view whose depth it could remember.
func dockBorderView(b *DockBorder) (DockTab, bool) {
	groups := dockGroups(b)
	open := openGroups(groups)
	if len(open) != 1 {
		return DockTab{}, false
	}
	g := groups[open[0]]
	tabs := g.tabs()
	i := *g.selected()
	if i < 0 || i >= len(tabs) {
		return DockTab{}, false
	}
	return tabs[i], true
}

// dockRestoreBorderSizes gives every border that remembers its views the
// depth the chosen view last took, leaving a view without one at the depth
// the border already has.
func dockRestoreBorderSizes(l *DockLayout) {
	if l == nil {
		return
	}
	for i := range l.Borders {
		b := &l.Borders[i]
		if !b.RememberSizes || len(b.ViewSizes) == 0 {
			continue
		}
		t, ok := dockBorderView(b)
		if !ok || t.ID == "" {
			continue
		}
		if size := b.ViewSizes[t.ID]; size > 0 {
			b.Size = max(size, dockBorderMinDepth(b))
		}
	}
}

// dockBorderMinDepth returns the smallest depth the border's chosen view
// accepts: the kit's floor, raised by the view's MinWidth on a side border
// or MinHeight on a bar.
func dockBorderMinDepth(b *DockBorder) float32 {
	minDepth := dockBorderMin
	t, ok := dockBorderView(b)
	if !ok {
		return minDepth
	}
	if b.Edge == DockLeft || b.Edge == DockRight {
		return max(minDepth, t.MinWidth)
	}
	return max(minDepth, t.MinHeight)
}

// borderMaximized reports whether b is the border whose group fills the
// work area, so its panel leaves its usual place and only its rail stays.
func (s *dockRenderState) borderMaximized(b *DockBorder) bool {
	if b == nil || s.layout.Maximized == "" {
		return false
	}
	for i := range b.Groups {
		if b.Groups[i].ID == s.layout.Maximized {
			return true
		}
	}
	return false
}

// borderShows reports whether a border takes room beside the layout for
// its panels, rather than only its rail.
func borderShows(b *DockBorder) bool {
	if b == nil || b.Overlay {
		return false
	}
	groups := dockGroups(b)
	if len(openGroups(groups)) > 0 {
		return true
	}
	for _, g := range groups {
		if dockAnyKeepAlive(g.tabs()) {
			return true
		}
	}
	return false
}

// borderRail returns a builder for the strip of tab buttons along an edge.
// Every group lists its tabs in order, parted by a rule.
func (s *dockRenderState) borderRail(b *DockBorder, vertical bool) func() {
	return func() {
		tk := s.tk
		groups := dockGroups(b)
		var rail ui.Element
		if vertical {
			rail = ui.Column().Style(style.Width(s.m.borderRail), style.Height(style.Fill), style.NoShrink(true), style.Padding(s.m.tabStripInset), style.Gap(s.m.tabStripGap), style.Align(style.Center), style.Background(tk.Surface))
		} else {
			rail = ui.Row().Style(style.Height(s.m.borderBar), style.Width(style.Fill), style.NoShrink(true), style.Padding(0, s.m.tabStripInset, 0, s.m.tabStripInset), style.Gap(s.m.tabStripGap), style.Align(style.Center), style.Background(tk.Surface))
		}
		rail.Role(ui.RoleTabList)
		rail.OnHover(func(in bool) { s.borderHover(b, in) })
		rail.Children(func() {
			for gi, g := range groups {
				if gi > 0 {
					// A rule parts one group's buttons from the next.
					if vertical {
						ui.Box().Style(style.Width(ruleHeight), style.Height(s.m.tabHeight-s.m.tabStripInset), style.Background(tk.Border), style.NoShrink(true))
					} else {
						ui.Box().Style(style.Width(s.m.tabHeight-s.m.tabStripInset), style.Height(ruleHeight), style.Background(tk.Border), style.NoShrink(true))
					}
				}
				for i, t := range g.tabs() {
					s.borderTab(g, i, t, vertical)
				}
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
		s.borderDrop(dockHostOfBorder(b), rail, false)
	}
}

// borderTab draws one button of a border rail.
func (s *dockRenderState) borderTab(g dockGroupRef, i int, t DockTab, vertical bool) {
	tk := s.tk
	host := g.host()
	on := *g.selected() == i && *g.open()
	btn := ui.ButtonBase().Focusable().Role(ui.RoleTab).Label(t.Title).
		AccessSelected(on).PositionInSet(i+1, len(g.tabs())).
		Style(RowTransition, style.NoShrink(true), style.Radius(theme.RadiusSM)).Disabled(t.Disabled)
	s.noteFocus("rail:"+dockHostKey(host)+"/"+dockTabIdentity(host, t, i), btn, "", -1)
	if vertical {
		btn.Style(style.Width(s.m.borderRail-2*s.m.tabStripInset), style.Height(s.m.borderRail-2*s.m.tabStripInset))
	} else {
		btn.Style(
			style.Height(s.m.borderBar-2*s.m.tabStripInset),
			style.PaddingX(s.m.tabPaddingX),
			style.Gap(s.m.tabGap),
		)
	}
	btn.Group()
	// The chosen tab takes a quiet fill; a bar on the rail's inner edge is
	// what marks it as the active view, as an activity bar does. It keeps the
	// accent for the bar alone rather than flooding the whole square.
	if on {
		btn.Style(style.Background(theme.FillStrong))
		edge := g.border.Edge
		btn.Draw(func(pl *ui.Painter, r ui.Rect) {
			const bar, inset = 2, 4
			var rect ui.Rect
			switch {
			case vertical && edge == DockRight:
				rect = ui.Rect{X: r.X + 1, Y: r.Y + inset, W: bar, H: max(r.H-2*inset, 0)}
			case vertical:
				rect = ui.Rect{X: r.X + r.W - 1 - bar, Y: r.Y + inset, W: bar, H: max(r.H-2*inset, 0)}
			case edge == DockBottom:
				rect = ui.Rect{X: r.X + inset, Y: r.Y + 1, W: max(r.W-2*inset, 0), H: bar}
			default:
				rect = ui.Rect{X: r.X + inset, Y: r.Y + r.H - 1 - bar, W: max(r.W-2*inset, 0), H: bar}
			}
			pl.Fill(rect, theme.Primary, bar/2)
		})
	} else {
		btn.Style(style.Hover(style.Background(theme.FillSubtle)))
	}
	btn.Children(func() {
		if glyph := iconNamed(t.Icon); glyph != nil {
			lucide(glyph, s.m.tabGlyph, choiceTextColor(on, false, false)).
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
		// The open tab closes its group's panel; another one opens the panel
		// on it, alone when the border overlays the layout.
		if on {
			*g.open() = false
			if g.group != nil && s.layout != nil && s.layout.Maximized == g.group.ID {
				s.layout.Maximized = ""
			}
		} else {
			*g.selected() = i
			*g.open() = true
			if g.border.Overlay {
				for _, other := range dockGroups(g.border) {
					if other.index != g.index {
						*other.open() = false
					}
				}
			}
			s.setActive(host)
		}
		s.changed = true
		s.bump()
	})
	if vertical {
		Tooltip(btn, t.Title)
	}
	if s.canDragTab(host, t) {
		d := dockDrag{host: host, indexes: []int{i}, owner: s, session: &dockDragSession{}}
		s.withTabData(btn.Drag(d).DragStartDistance(dragStartDistance).
			DragLook(tabDragLook(tk.RadiusSM)...).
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

// borderPanels draws the open groups' panels, stacked along the edge, or
// the hidden bodies of closed groups kept alive.
func (s *dockRenderState) borderPanels(b *DockBorder) func() {
	return func() {
		groups := dockGroups(b)
		if s.borderMaximized(b) {
			s.borderKeepAliveHidden(b, groups, func(_ int, g dockGroupRef) bool {
				return g.group != nil && g.group.ID == s.layout.Maximized
			})
			return
		}
		open := openGroups(groups)
		if len(open) == 0 {
			// Closed groups that keep their bodies build them hidden; the
			// hidden box takes no room.
			hidden := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill))
			hidden.Children(func() {
				for _, g := range groups {
					if !dockAnyKeepAlive(g.tabs()) {
						continue
					}
					e := s.borderBody(b, g)
					e.Hidden(true)
				}
			})
			return
		}
		openSet := make(map[int]bool, len(open))
		for _, i := range open {
			openSet[i] = true
		}
		s.borderStack(b, groups, open)
		s.borderKeepAliveHidden(b, groups, func(i int, _ dockGroupRef) bool { return openSet[i] })
	}
}

// borderKeepAliveHidden builds hidden bodies for the border groups skip
// leaves out, so their KeepAlive state survives another group showing or
// filling the work area.
func (s *dockRenderState) borderKeepAliveHidden(b *DockBorder, groups []dockGroupRef, skip func(int, dockGroupRef) bool) {
	hidden := false
	for i, g := range groups {
		if skip(i, g) || !dockAnyKeepAlive(g.tabs()) {
			continue
		}
		hidden = true
		break
	}
	if !hidden {
		return
	}
	box := ui.Column().Style(
		style.Position(style.Absolute), style.Left(0), style.Top(0),
		style.Width(0), style.Height(0), style.Overflow(style.Clip),
	)
	box.Children(func() {
		for i, g := range groups {
			if skip(i, g) || !dockAnyKeepAlive(g.tabs()) {
				continue
			}
			e := s.borderBody(b, g)
			e.Hidden(true)
		}
	})
}

// borderStack lays the open groups one after another along the edge, each
// split from the rest by a divider. The stack fills the room the split of
// the border gives its panels.
func (s *dockRenderState) borderStack(b *DockBorder, groups []dockGroupRef, open []int) {
	if len(open) == 1 {
		s.borderBody(b, groups[open[0]])
		return
	}
	first := func() { s.borderBody(b, groups[open[0]]) }
	rest := func() { s.borderStack(b, groups, open[1:]) }
	share := s.borderShare(groups, open)
	vertical := b.Edge == DockLeft || b.Edge == DockRight
	var sp *ui.SplitElement
	if vertical {
		sp = ui.SplitVerticalPercent(share, first, rest)
	} else {
		sp = ui.SplitPercent(share, first, rest)
	}
	sp.Style(style.Width(style.Fill), style.Height(style.Fill))
}

// borderShare returns the signal holding the first open group's share of
// the room the remaining open groups take, in percent, and writes a drag of
// the divider back into the groups' ratios.
func (s *dockRenderState) borderShare(groups []dockGroupRef, open []int) *ui.Signal[float32] {
	g := groups[open[0]]
	// The weights of the remaining groups: their ratios, or an even share
	// when none of them chose one.
	weight := func(i int) float32 {
		if r := groups[open[i]].ratio(); r != nil && *r > 0 {
			return *r
		}
		return 100 / float32(len(open))
	}
	var sum float32
	for i := range open {
		sum += weight(i)
	}
	share := weight(0) / sum * 100
	key := "border-share:" + g.key()
	if s.groupShares == nil {
		s.groupShares = map[string]*ui.Signal[float32]{}
	}
	sig := s.groupShares[key]
	if sig == nil {
		sig = ui.NewSignal(share).OwnedWrite()
		s.groupShares[key] = sig
	} else if sig.Peek() != share {
		sig.OwnedWrite().Set(share)
	}
	ui.Watch(sig.Get, func(v, _ float32) {
		if v == share || v <= 0 || sum <= 0 {
			return
		}
		// A group that had no ratio of its own starts sharing the room by
		// the weights the build used, so the drag means what it showed.
		for i := range open {
			if r := groups[open[i]].ratio(); r != nil && *r == 0 {
				*r = weight(i)
			}
		}
		if r := g.ratio(); r != nil {
			*r = v * sum / 100
		}
		s.changed = true
		if s.props.OnChange != nil {
			s.props.OnChange(s.layout)
		}
	})
	return sig
}

// borderBody draws one group's panel.
func (s *dockRenderState) borderBody(b *DockBorder, g dockGroupRef) ui.Element {
	tk := s.tk
	host := g.host()
	body := ui.Column().Style(
		style.Width(style.Fill), style.Height(style.Fill),
		style.Overflow(style.Clip), style.Background(tk.SurfaceRaised),
	)
	if tabs := g.tabs(); len(tabs) > 0 {
		*g.selected() = dockClampIndex(*g.selected(), len(tabs))
		s.noteSelected(host, tabs[*g.selected()])
		body.Children(func() { s.tabBodies(host, body, tabs, *g.selected()) })
	}
	s.borderDrop(host, body, true)
	if b.AutoHide && !b.Overlay {
		body.OnHover(func(in bool) { s.borderHover(b, in) })
	}
	return body
}

// borderPanel draws an overlay border's panels, or keeps them built and
// hidden while no group shows.
func (s *dockRenderState) borderPanel(b *DockBorder) {
	if b == nil || !b.Overlay {
		return
	}
	if s.borderMaximized(b) {
		groups := dockGroups(b)
		s.borderKeepAliveHidden(b, groups, func(_ int, g dockGroupRef) bool {
			return g.group != nil && g.group.ID == s.layout.Maximized
		})
		return
	}
	groups := dockGroups(b)
	open := openGroups(groups)
	if len(open) == 0 {
		hidden := false
		for _, g := range groups {
			if dockAnyKeepAlive(g.tabs()) {
				hidden = true
			}
		}
		if !hidden {
			return
		}
	}
	tk := s.tk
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
	if len(open) == 0 {
		panel.Hidden(true)
	} else if b.AutoHide {
		// The panel is outside the rail's box; the two share one hover, so
		// moving between them does not close the border.
		panel.OnHover(func(in bool) { s.borderHover(b, in) })
	}
	panel.Children(s.borderPanels(b))
}

// borderHover follows the pointer across an auto-hide border's regions. An
// overlay border's panel sits outside the box that holds its rail, so the
// pointer leaves the box on its way into the panel; a leave closes the
// border after the pointer moves finish, and an enter cancels it.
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
		if b == nil {
			return
		}
		closed := false
		for _, g := range dockGroups(b) {
			if *g.open() {
				*g.open() = false
				if g.group != nil && s.layout != nil && s.layout.Maximized == g.group.ID {
					s.layout.Maximized = ""
				}
				closed = true
			}
		}
		if !closed {
			return
		}
		s.changed = true
		s.bump()
	})
}

// edge wraps inner with one side's border: its rail on the window's edge,
// and its panels in a split that takes the border's size. An overlay border
// keeps its rail and puts its panel over the layout instead.
func (s *dockRenderState) edge(e DockEdge, b *DockBorder, inner func()) func() {
	vert := e == DockLeft || e == DockRight
	if b == nil {
		return inner
	}
	return func() {
		var rail func()
		if !b.HideRail {
			rail = s.borderRail(b, vert)
		}
		panels := s.borderPanels(b)
		var box ui.Element
		if vert {
			box = ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch))
		} else {
			box = ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch))
		}
		box.Children(func() {
			if vert && rail != nil && !b.Overlay &&
				(b.Rail == DockRailTop || b.Rail == DockRailBottom) &&
				borderShows(b) && !s.borderMaximized(b) {
				// An embedded rail puts the buttons above or below the panel
				// inside the sidebar, while the sidebar keeps its depth.
				size := s.borderSize(b)
				sidebar := func() {
					col := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch))
					col.Children(func() {
						bar := s.borderRail(b, false)
						if b.Rail == DockRailTop {
							bar()
						}
						panels()
						if b.Rail == DockRailBottom {
							bar()
						}
					})
				}
				var sp *ui.SplitElement
				if e == DockLeft {
					sp = ui.Split(size, sidebar, inner)
				} else {
					sp = ui.Split(size, inner, sidebar).Second()
				}
				sp.Style(style.Width(style.Fill), style.Height(style.Fill))
				return
			}
			// The rail sits on the window's edge, the panels inside it.
			outerFirst := e == DockLeft || e == DockTop
			if outerFirst && rail != nil {
				rail()
			}
			if borderShows(b) && !s.borderMaximized(b) {
				size := s.borderSize(b)
				var sp *ui.SplitElement
				switch e {
				case DockLeft:
					sp = ui.Split(size, panels, inner)
				case DockRight:
					sp = ui.Split(size, inner, panels).Second()
				case DockTop:
					sp = ui.SplitVertical(size, panels, inner)
				default:
					sp = ui.SplitVertical(size, inner, panels).Second()
				}
				sp.Style(style.Width(style.Fill), style.Height(style.Fill))
			} else {
				if !b.Overlay && s.borderMaximized(b) {
					groups := dockGroups(b)
					s.borderKeepAliveHidden(b, groups, func(_ int, g dockGroupRef) bool {
						return g.group != nil && g.group.ID == s.layout.Maximized
					})
				}
				inner()
			}
			if !outerFirst && rail != nil {
				rail()
			}
		})
	}
}

// borderSize returns the signal holding a border's panel depth, and writes
// a drag of its divider back into the model.
func (s *dockRenderState) borderSize(b *DockBorder) *ui.Signal[float32] {
	key := string(b.Edge)
	if s.borderSizes == nil {
		s.borderSizes = map[string]*ui.Signal[float32]{}
	}
	sig := s.borderSizes[key]
	if sig == nil {
		sig = ui.NewSignal(b.Size).OwnedWrite()
		s.borderSizes[key] = sig
	} else if sig.Peek() != b.Size {
		sig.OwnedWrite().Set(b.Size)
	}
	ui.Watch(sig.Get, func(v, _ float32) {
		v = max(v, dockBorderMinDepth(b))
		if v == b.Size {
			return
		}
		b.Size = v
		if b.RememberSizes {
			if t, ok := dockBorderView(b); ok && t.ID != "" {
				if b.ViewSizes == nil {
					b.ViewSizes = map[string]float32{}
				}
				b.ViewSizes[t.ID] = v
			}
		}
		if s.props.OnChange != nil {
			s.props.OnChange(s.layout)
		}
	})
	return sig
}
