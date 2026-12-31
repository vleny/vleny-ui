package vlenyui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// NavPaneProps is a navigation pane's frame. The zero value takes the kit's
// sidebar width and leaves the pane unnamed.
type NavPaneProps struct {
	// Width is the pane's width. Zero or less takes SidebarWidth. A folded
	// pane ignores it and takes SidebarRailWidth.
	Width float32
	// Label names the pane's tree for assistive technology. An empty label
	// leaves it unnamed.
	Label string
	// Folded draws the pane as a rail of icons. Every row Item makes follows
	// the flag: it shows the icon alone, centered, with its label as the tip
	// and accessible name.
	Folded bool
	// BeforeSelect decides a choice the pane would otherwise take, given the
	// ID the user chose by click or by key. Returning false keeps the current
	// choice, so a caller can refuse to leave a page whose data is in a bad
	// state, for example after an operation failed. nil allows every choice.
	BeforeSelect func(id string) bool
}

// NavPaneParts are the parts of a navigation pane: Root, the sidebar, and the
// rows Item and Section make in it. The parts hold the pane's selected signal
// and folded flag, so a row carries neither.
type NavPaneParts struct {
	// Root is the navigation sidebar. Build the sections and items under it,
	// with Section and Item, as MyGo's parts are filled at the call site.
	Root ui.Element
	// selected is the ID of the chosen row, as NavPane was given it.
	selected *ui.Signal[string]
	// folded draws every Item as a rail row.
	folded bool
	// depth is how many sections the kit is building rows under, so Item can
	// report a row's level to assistive technology.
	depth int
	// rows are the rows built under this pane, which its choice bar places
	// itself over.
	rows *navRows
}

// NavPane returns a navigation sidebar of the sections and items the caller
// makes under Root, of which selected is the ID of the chosen one. The kit
// fixes only the frame: the width, an 8 inset, a 2 gap, the container surface
// and the full height its parent leaves room for. MyGo owns the click and key
// choices, the first-letter jump, the tree role and the focus ring; the kit
// owns the row's look: the pointer's hover and press fills, the quiet fill of
// the chosen row, and the accent bar the pane draws over it, as WinUI 3's
// NavigationView marks the active page, with its travel between rows when the
// choice moves. The caller decides the sections, the items, their icons and
// their order: the kit keeps no page list, navigation model or ordering.
//
// The parts are made at the view, as MyGo's are: Root attaches to the current
// parent, and Item and Section attach their rows wherever they are called. The
// pane owns selected and folded for its rows, so Item takes neither.
//
//	tree := vui.NavPane(selected, vui.NavPaneProps{Label: "Main"})
//	tree.Root.Children(func() {
//		tree.Item("inbox", "Inbox", vui.NavItemProps{Icon: vui.Icon("inbox")})
//		tree.Section("Folders", open, func() {
//			tree.Item("archive", "Archive", vui.NavItemProps{})
//		})
//	})
//
// A folded pane is a rail: SidebarRailWidth wide, one centered icon per row,
// with the label as the row's tip and accessible name. A folded pane shows no
// section heading; pass an empty title to Section while it is folded, or leave
// the sections out. The kit keeps no fold state: the caller owns the flag,
// draws a toggle with NavFoldButton when it wants one, and may fold on a
// narrow window with NavAutoFolded.
//
// BeforeSelect can refuse a choice the user made by click or key: the pane
// asks it with the target ID and keeps the current choice when it returns
// false.
//
// A nil selected is a programming error and panics, because a pane always shows
// a choice. An empty Root draws an empty pane.
func NavPane(selected *ui.Signal[string], p NavPaneProps) *NavPaneParts {
	if selected == nil {
		panic("vlenyui: NavPane needs a non-nil selected signal")
	}
	width := p.Width
	if p.Folded {
		width = SidebarRailWidth
	} else if width <= 0 {
		width = SidebarWidth
	}
	// The rows register with their pane as they build, and the pane draws the
	// one bar over them from where the layout put each.
	rows := &navRows{}
	// MyGo writes a click or key choice while it builds the rows, before the
	// pane can refuse it, so a guarded pane hands the sidebar a pending choice
	// of its own and commits that to selected once BeforeSelect allows it.
	choice := selected
	if p.BeforeSelect != nil {
		// The pending choice starts where the pane is; the Watch below
		// follows it after this one build.
		pending := ui.NewSignal(selected.Peek())
		choice = pending
		// A write from outside the pane is not one of the user's choices, so
		// it moves the pane without asking BeforeSelect; mirror it into the
		// pending choice the sidebar reads.
		ui.Watch(func() string { return selected.Get() }, func(v, _ string) {
			if pending.Peek() != v {
				pending.Set(v)
			}
		})
		ui.Watch(func() string { return pending.Get() }, func(v, _ string) {
			if v == selected.Get() {
				return
			}
			if p.BeforeSelect(v) {
				selected.Set(v)
				return
			}
			pending.Set(selected.Get())
		})
	}
	// FillHeight only resolves against a known parent height, so the pane
	// fills a sized region and stays content-high where its parent sizes to
	// the content, which is the "fill when there is room" contract.
	pane := ui.Sidebar(choice, func() {}).Style(
		s.Width(width), s.Padding(NavPanePadding), s.Gap(navPaneGap),
		materialBackground(theme.MaterialSurface, theme.Surface),
		s.Height(s.Fill),
	).Label(p.Label)
	navPill(pane, rows, selected)
	return &NavPaneParts{Root: pane, selected: selected, folded: p.Folded, rows: rows}
}

// navRow is one row a pane built, by the ID its click writes.
type navRow struct {
	id string
	el ui.Element
}

// navRows are the rows a pane built, so the pane can place the one choice bar
// over them. The pane owns the list, which Item appends to as the rows build.
type navRows struct {
	list []navRow
}

// navRowCompactThreshold is the list length at which append prunes rows whose
// elements have left the window. A pane is rebuilt as its dynamic parts change,
// so the list would otherwise keep every row ever made; the threshold keeps the
// pruning scan off the common path.
const navRowCompactThreshold = 8

// append records row, first dropping entries whose elements are no longer
// live. Compaction keeps the surviving rows in order, so find still returns
// the newest live row choosing an ID.
func (r *navRows) append(row navRow) {
	if len(r.list) >= navRowCompactThreshold {
		kept := r.list[:0]
		for _, old := range r.list {
			if old.el.Valid() {
				kept = append(kept, old)
			}
		}
		r.list = kept
	}
	r.list = append(r.list, row)
}

// find returns the newest live row choosing id, if the pane built it.
func (r *navRows) find(id string) (ui.Element, bool) {
	for i := len(r.list) - 1; i >= 0; i-- {
		if r.list[i].id == id && r.list[i].el.Valid() {
			return r.list[i].el, true
		}
	}
	return ui.Element{}, false
}

// Section makes a group of items under title in the current parent, shown
// while open is true; a nil open keeps the section open under MyGo's plain
// heading. A non-nil open makes the group expandable, as WinUI 3's navigation
// groups are: its heading is a row of the pane, with the title, the chevron and
// the fills a row takes, and a click folds and unfolds the group. The rows sit
// in from the heading under a hairline guide, so the title and the rows it
// holds read as two levels rather than as rows of one list. A nil body draws an
// empty group, so a section can appear before its items exist.
//
// The body makes the items with Item, as the pane's Root does. A foldable
// section is spaced 12 from what precedes it by the kit, so its heading lines
// up with the rows wherever the caller puts the section.
func (n *NavPaneParts) Section(title string, open *ui.Signal[bool], body func()) ui.Element {
	if body == nil {
		body = func() {}
	}
	if open == nil {
		return ui.SidebarSection(title, nil, func() { n.sectionBody(body) })
	}
	// MyGo pads a section 12 above unless it is the first child of the pane;
	// the kit pads a foldable section itself so the gap is the same at every
	// position and the heading keeps the row's own edge.
	root := ui.Box().Style(s.NoShrink(true), s.Padding(navSectionGap, 0, 0, 0))
	root.Children(func() {
		navSectionHead(title, open)
		ui.Show(open, func() { n.sectionBody(body) })
	})
	return root
}

// sectionBody builds a section's rows under its heading: one step in from the
// heading, with a hairline joining the two levels. The guide is drawn over the
// rows so their hover fill cannot cover it, and it spans only the rows, so it
// leaves with them as the section folds. The rows count as one level deeper for
// assistive technology, which MyGo cannot read without its own section heading.
func (n *NavPaneParts) sectionBody(body func()) {
	group := ui.Column().Style(
		s.Width(s.Fill), s.Gap(navPaneGap), s.PaddingStart(navSectionIndent),
	)
	group.DrawOver(func(pl *ui.Painter, r ui.Rect) {
		if r.H <= 0 {
			return
		}
		t := theme.OfPainter(pl)
		pl.Fill(ui.Rect{X: r.X + navSectionGuideInset, Y: r.Y, W: ruleHeight, H: r.H}, t.BorderHairline, 0)
	})
	group.Children(func() {
		n.depth++
		body()
		n.depth--
	})
}

// navSectionHead makes a foldable section's heading a row of the pane, as WinUI
// 3's expandable navigation items are: the title in the row's own text, and the
// disclosure chevron at the trailing edge, pointing down while the group is
// closed and up while it is open. The row takes the same hover and press fills
// as the items under it, and a click on any of it folds the group.
func navSectionHead(title string, open *ui.Signal[bool]) ui.Element {
	turn := ui.AnimateTo(func() float32 {
		if open.Get() {
			return 180
		}
		return 0
	}, ui.Animation{Duration: MotionFast, Ease: EaseOut})
	head := ui.Row().Style(
		s.Width(s.Fill), s.MinHeight(InlineHeight),
		s.Padding(navSectionHeadPadY, navSectionHeadPadX),
		s.Radius(theme.RadiusSM), s.Gap(navItemGap),
		s.Hover(s.Background(theme.FillSubtle)),
		s.Pressed(s.Background(theme.Fill)),
	).Role(ui.RoleTreeItem).Level(1).Label(title).Expanded(open).Focusable()
	head.OnClick(func() { open.Set(!open.Peek()) })
	head.OnKey(func(ke ui.KeyEvent) bool {
		if ke.Mods != 0 || (ke.Key != ui.KeyEnter && ke.Key != ui.KeySpace) {
			return false
		}
		open.Set(!open.Peek())
		return true
	})
	head.Children(func() {
		ui.Text(title).Style(
			s.FontSize(ControlTextSize), s.TextColor(s.Palette.Text),
			s.Grow(1), s.SingleLine(true),
		)
		ui.Icon(Icon("chevron-down")).Style(
			s.Width(navSectionChevronSize), s.Height(navSectionChevronSize),
			s.TextColor(theme.TextSecondary), s.NoShrink(true),
			s.Rotate(func() float32 { return turn.Get() }),
		).AccessHidden(true)
	})
	return doubleFocusRing(head, theme.RadiusSM)
}

// NavItemProps is what a navigation row shows beyond its ID and label.
type NavItemProps struct {
	// Icon is the row's leading icon, nil for none.
	Icon *ui.SVG
	// Badge is the count drawn at the row's trailing edge, empty for none. It
	// is a visual hint hidden from assistive technology, so a count that
	// matters belongs in the label.
	Badge string
}

// Item makes one item of the pane choosing id in the current parent, showing
// label after Icon. The row takes the inline height, the small corner and the
// 8 gap a row of controls shares. MyGo owns the click that writes id into the
// pane's selected signal. Rows follow WinUI 3's navigation items and the kit's
// tree rows: the pointer's hover and press fill the row, the chosen row keeps
// the quiet selected fill with the pane's accent bar at its leading edge, and
// the icon and label stay in the text color whether or not the row is chosen.
//
// The pane supplies the selected signal and the folded flag to every row it
// makes, so the caller passes neither: a row whose id is chosen takes the bar,
// and a folded pane's row shows the icon alone.
func (n *NavPaneParts) Item(id, label string, p NavItemProps) ui.Element {
	shown := label
	if n.folded {
		shown = ""
	}
	// The row is built under the row theme so MyGo draws its icon and label in
	// the text color and never inverts them, and the chosen look is set after
	// MyGo's own, which follows the focus.
	wrap := ui.Themed(func() *ui.Theme { return theme.NavRowTheme() }).
		Style(s.NoShrink(true), s.Background(s.Transparent))
	var item ui.Element
	wrap.Children(func() {
		item = ui.SidebarItem(id, p.Icon, shown).
			Style(s.MinHeight(InlineHeight), s.Radius(theme.RadiusSM), s.Gap(navItemGap))
	})
	badged := p.Badge != "" && !n.folded
	if n.folded {
		// SidebarItem always adds its label text, which grows; a folded row
		// takes no gap and pads the icon into the rail's middle instead, and
		// the name and the tip carry the label the text no longer shows.
		item.Style(s.Gap(0), s.PaddingX(NavRailItemPadX)).Label(label)
		Tooltip(item, label)
	} else if badged {
		// A badge would otherwise join the row's accessible name, so a badged
		// row takes its label as the name and the badge stays a visual hint, as
		// Tree's badged rows do.
		item.Label(label)
	}
	// A chosen row keeps the quiet fill the kit's tree rows keep, which the
	// pane's accent bar marks as the choice; the label keeps its weight, as
	// WinUI 3's selected item does. MyGo fills a chosen row that has the focus
	// with the accent, which the row theme maps to the text color; both states
	// are set here so the chosen row reads like any other row while the pane
	// has the focus.
	item.Style(s.When(func() bool { return n.selected.Get() == id }, s.Of(
		s.TextColor(s.Palette.Text),
		s.Background(theme.FillSubtle),
		s.Hover(s.Background(theme.FillSubtle)),
	)))
	// Rows answer the pointer with the kit's row ladder: a quiet fill, one step
	// stronger while held, as the kit's tree rows do.
	item.Style(
		s.Hover(s.Background(theme.FillSubtle)),
		s.Pressed(s.Background(theme.Fill)),
	)
	// MyGo counts a row's level by the section headings around it, which a
	// foldable section no longer draws; the kit knows the depth it built at.
	if n.depth > 0 {
		item.Level(1 + n.depth)
	}
	if badged {
		item.Children(func() { rowBadge(p.Badge) })
	}
	// Every row registers with its pane, so the pane can find the row the
	// choice points at and draw the bar over it.
	n.rows.append(navRow{id: id, el: item})
	// The row's focus visual is the kit's pair in the window's tones: inside
	// the row theme the canvas role is the text tone, so the strokes are
	// taken here, before the theme wrapper paints.
	tk := theme.Snapshot()
	return doubleFocusRingTones(item, theme.RadiusSM, tk.TextPrimary, tk.Canvas)
}

// navPillState is one trip of the choice bar: the row it marks, the bar top it
// left and the top it heads for, and when the trip began.
type navPillState struct {
	seeded bool
	id     string
	from   float32
	fromH  float32
	to     float32
	start  time.Time
	moving bool
}

// navPillAt is where the bar's edge and height are at now, mid-trip or once
// settled.
func navPillAt(pill navPillState, now time.Time) (top, tall float32) {
	if !pill.moving {
		return pill.to, float32(rowIndicatorHeight)
	}
	f := float32(now.Sub(pill.start)) / float32(NavigationDistance)
	return navPillSpan(pill.from, pill.to, pill.fromH, rowIndicatorHeight, f)
}

// navPillSpan returns the bar's top and height partway through a trip, as
// WinUI 3's NavigationView plays it: over the first NavigationPivot of the
// trip the edge heading for the new row crosses the gap while the other edge
// holds its place, then that edge stays put while the held one catches up and
// the bar settles into the row. The halves meet where the pivot is, so the bar
// keeps its size across it, and it is the row's own bar when the trip is over.
// fromH and toH carry the bar's height at each end, for a trip retargeted
// while the bar is stretched between rows.
func navPillSpan(from, to, fromH, toH, f float32) (top, tall float32) {
	gap := to - from
	bottomGap := (to + toH) - (from + fromH)
	switch {
	case f <= 0:
		return from, fromH
	case f >= 1:
		return to, toH
	case f < NavigationPivot:
		e := NavigationStretch(f / NavigationPivot)
		if gap >= 0 {
			return from, fromH + bottomGap*e
		}
		return from + gap*e, fromH - gap*e
	}
	e := NavigationSettle((f - NavigationPivot) / (1 - NavigationPivot))
	if gap >= 0 {
		lo, hi := from+bottomGap*e, to+toH
		return lo, hi - lo
	}
	hi := from + fromH + bottomGap*e
	return to, hi - to
}

// navPill draws the choice bar over the pane's rows and moves it between them
// as WinUI 3's NavigationView does, rather than sliding it: the bar leans over
// the gap it crosses, so a jump of several rows reads as one bar moving, not
// as one bar leaving and another arriving. It paints above the rows, since a
// hovered or chosen row's fill would otherwise cover it, and the endpoints are
// read from the rows each frame, so it keeps its row's place as the list
// scrolls. Reduced motion and DisableAnimations put the bar on the new row at
// once.
func navPill(pane ui.Element, rows *navRows, selected *ui.Signal[string]) {
	c := ui.Current()
	if rows == nil || selected == nil {
		return
	}
	// The state is only read and written by the Draw callback, below the view,
	// so it needs no signal of its own.
	var state navPillState
	// The bar's motion is read once, at build: a change to the window's motion
	// preference reaches the pane as a rebuild.
	still := ui.Untrack(func() bool { return c.Preferences().ReduceMotion || c.Instant() })
	pane.DrawOver(func(pl *ui.Painter, r ui.Rect) {
		want := selected.Peek()
		row, ok := rows.find(want)
		if !ok {
			return
		}
		b := row.LayoutBounds()
		if b.W <= 0 || b.H <= 0 {
			return // the row is not laid out yet
		}
		now := pl.Now()
		top := b.Y + (b.H-rowIndicatorHeight)/2
		if !state.seeded {
			// The first choice starts settled, not sliding in from nowhere.
			state = navPillState{seeded: true, id: want, from: top, fromH: float32(rowIndicatorHeight), to: top}
		}
		if state.moving && now.Sub(state.start) >= NavigationDistance {
			state.moving = false
		}
		if state.id != want {
			// A choice made mid-trip starts from where the bar is then, keeping
			// its stretched height until it settles into the new row.
			state.from, state.fromH = navPillAt(state, now)
			state.id = want
			state.start = now
			state.moving = !still && (state.from != top || state.fromH != float32(rowIndicatorHeight))
		}
		if !state.moving {
			state.from = top
			state.fromH = float32(rowIndicatorHeight)
		}
		state.to = top
		y, h := top, float32(rowIndicatorHeight)
		if state.moving {
			f := float32(now.Sub(state.start)) / float32(NavigationDistance)
			if f < 1 {
				y, h = navPillSpan(state.from, top, state.fromH, rowIndicatorHeight, f)
				pl.AnimationFrame()
			} else {
				state.moving = false
			}
		}
		pl.Clip(r, 0, func() {
			t := theme.OfPainter(pl)
			pl.Fill(ui.Rect{X: b.X, Y: y, W: rowIndicatorWidth, H: h}, t.Accent, t.RadiusXS)
		})
	})
	// The bar lays out from the rows, which paint once; a new choice repaints
	// it.
	ui.Effect(func() {
		selected.Get()
		pane.Repaint()
	})
}

// NavFoldButton is the icon button that folds and unfolds a pane, for a
// toolbar or a status bar: it shows the fold icon while folded is false and
// the unfold icon while it is true, and a click flips the flag. The kit chooses
// the icons; the caller supplies both accessible names.
//
// A nil folded signal is a programming error and panics.
func NavFoldButton(folded *ui.Signal[bool], foldLabel, unfoldLabel string) ui.Element {
	if folded == nil {
		panic("vlenyui: NavFoldButton needs a non-nil folded signal")
	}
	wrap := ui.Box().Style(s.NoShrink(true))
	// The button swaps its icon and name with the flag, which means the
	// dynamic pass builds it anew. Keep the focus on it across that swap: a
	// button rebuilt under the keyboard would otherwise drop the focus, and
	// the user would have to Tab back to toggle again.
	var button ui.Element
	wrap.Children(func() {
		ui.DynamicOn(folded.Get, func(on bool) {
			name, label, next := "panel-left-close", foldLabel, true
			if on {
				name, label, next = "panel-left-open", unfoldLabel, false
			}
			// Read the focus untracked: this pass follows the flag, not the
			// focus, and a tracked read would rebuild on every focus move.
			wasFocused := button.Valid() && ui.Untrack(button.Focused)
			button = ActionIcon(Icon(name), ActionIconProps{
				GlyphSize: iconButtonGlyphSize,
				BlockSize: iconButtonSize,
				Title:     label,
			}).OnClick(func() { folded.Set(next) })
			if wasFocused {
				button.AutoFocus()
			}
		})
	})
	return wrap
}

// NavAutoFolded reports whether the window is narrow enough for a pane to fold
// on its own: narrower than NavFoldWidth. It reads the size when called, so
// follow it in a binding (ui.Dynamic) to react to a resize. The caller
// combines it with its own flag, because a pane the user unfolded by hand
// should stay open; the kit keeps neither the flag nor that choice.
func NavAutoFolded() bool {
	return ui.Current().Size().Get().Width < NavFoldWidth
}
