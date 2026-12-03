package vlenyui

import (
	"sync"
	"time"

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
	// Folded draws the pane as a rail of icons. The rows follow the flag
	// through NavItemProps.Folded; the caller keeps the flag, toggles it and
	// passes it to each row.
	Folded bool
	// BeforeSelect decides a choice the pane would otherwise take, given the
	// ID the user chose by click or by key. Returning false keeps the current
	// choice, so a caller can refuse to leave a page whose data is in a bad
	// state, for example after an operation failed. nil allows every choice.
	BeforeSelect func(id string) bool
}

// NavPane is a navigation sidebar of the sections and items body builds, of
// which *selected is the ID of the chosen one. The kit fixes only the frame:
// the width, an 8 inset, a 2 gap, the container surface and the full height
// its parent leaves room for. MyGo owns the click and key choices, the
// first-letter jump, the tree role, the hover fill and the focus ring; the kit
// owns the chosen row's look: the accent bar the pane draws over the rows, the
// heavier label and no fill of its own, as Fluent 2's nav marks the active
// page, with WinUI 3's travel between rows when the choice moves. The caller
// decides the sections, the items, their icons and their order: the kit keeps
// no page list, navigation model or ordering (L-004, L-012).
//
// A folded pane is a rail: SidebarRailWidth wide, one centered icon per row,
// with the label as the row's tip and accessible name. A folded pane shows no
// section heading; pass an empty title to NavSection while it is folded, or
// leave the sections out. The kit keeps no fold state: the caller owns the
// flag, draws a toggle with NavFoldButton when it wants one, and may fold on a
// narrow window with NavAutoFolded.
//
// BeforeSelect can refuse a choice the user made by click or key: the pane
// asks it with the target ID and keeps the current choice when it returns
// false.
//
// A nil selected is a programming error and panics, because a pane always shows
// a choice. A nil body draws an empty pane.
func NavPane(c *ui.Context, selected *string, p NavPaneProps, body func()) ui.Element {
	if selected == nil {
		panic("vlenyui: NavPane needs a non-nil selected pointer")
	}
	if body == nil {
		body = func() {}
	}
	tk := theme.Of(c)
	width := p.Width
	if p.Folded {
		width = SidebarRailWidth
	} else if width <= 0 {
		width = SidebarWidth
	}
	// The rows register themselves as they build, and the pane draws the one
	// bar over them from where the layout put each, so the list starts empty
	// each frame.
	rows := navRowsOf(c, selected)
	if rows != nil {
		rows.list = rows.list[:0]
		rows.open = true
	}
	// MyGo writes a click or key choice while it builds the rows, before the
	// pane can refuse it, so a guarded pane hands the sidebar a pending choice
	// of its own and commits that to selected once BeforeSelect allows it.
	choice := selected
	if p.BeforeSelect != nil {
		choice = navChoiceOf(c, selected)
		*choice = *selected
	}
	// FillHeight only resolves against a known parent height, so the pane
	// fills a sized region and stays content-high where its parent sizes to
	// the content, which is the "fill when there is room" contract.
	pane := ui.Sidebar(c, choice, body).Width(width).
		Padding(NavPanePadding).Gap(navPaneGap).
		Background(tk.Surface).Label(p.Label).FillHeight()
	if choice != selected && *choice != *selected {
		if p.BeforeSelect(*choice) {
			*selected = *choice
		}
		*choice = *selected
	}
	navPill(c, tk, pane, rows, selected)
	return pane
}

// navRow is one row a pane built this frame, by the ID its click writes.
type navRow struct {
	id string
	el ui.Element
}

// navRows are the rows a pane built this frame, so the pane can place the one
// choice bar over them. A row cannot reach its pane, so the two meet at the
// registry the selected pointer keys on the window's root, the one value they
// share.
type navRows struct {
	// open is set while a pane is building, and only then does a row join: a
	// row built outside a pane leaves the list alone.
	open bool
	list []navRow
}

// navRowsKey keys a pane's row registry on the root, one per selected pointer.
type navRowsKey struct{ selected *string }

// navRowsOf returns the registry of the pane choosing through selected.
func navRowsOf(c *ui.Context, selected *string) *navRows {
	return ui.Local(c.Root(), navRowsKey{selected}, func() navRows { return navRows{} })
}

// navChoiceKey keys a guarded pane's pending choice on the root, one per
// selected pointer.
type navChoiceKey struct{ selected *string }

// navChoiceOf returns where a guarded pane's sidebar writes the choice the
// user made, before the pane commits it to the caller's pointer. The value
// lives on the root because the sidebar writes it deep in the body it builds.
func navChoiceOf(c *ui.Context, selected *string) *string {
	return ui.Local(c.Root(), navChoiceKey{selected}, func() string { return *selected })
}

// find returns the row choosing id, if this frame built it.
func (r *navRows) find(id string) (ui.Element, bool) {
	for _, row := range r.list {
		if row.id == id {
			return row.el, true
		}
	}
	return ui.Element{}, false
}

// NavSection is a group of items under title, shown while *open is true; a nil
// open keeps the section open. A non-nil open makes the group foldable and
// gives its heading a chevron that stays visible, turning as the group opens,
// as Fluent 2's navigation groups show one. A nil body draws an empty group, so
// a section can appear before its items exist. MyGo owns the heading's toggle,
// its level for assistive technology and the gap above a section after the
// first.
func NavSection(c *ui.Context, title string, open *bool, body func()) ui.Element {
	if body == nil {
		body = func() {}
	}
	sec := ui.SidebarSection(c, title, open, body)
	if open != nil {
		navSectionChevron(c, sec, open)
	}
	return sec
}

// navSectionOpen keys a section chevron's turn among its cover's animations.
type navSectionOpen struct{}

// navSectionChevron keeps the disclosure chevron of a foldable section shown at
// rest. MyGo's SidebarSection paints its own arrow only while the pointer rests
// on the heading, so a group that folds reads as a plain label. The kit covers
// the base's square with the pane surface and draws the chevron there, turning
// it as the group opens; the cover takes no pointer input, so the heading still
// gets the click. The heading's toggle and expanded state stay MyGo's.
func navSectionChevron(c *ui.Context, sec ui.Element, open *bool) {
	tk := theme.Of(c)
	target := float32(0)
	if *open {
		target = 1
	}
	rtl := c.Direction() == ui.RightToLeft
	sec.Children(func() {
		cover := ui.Box(c).Absolute().
			Width(navSectionArrowSlot).Height(navSectionArrowTall).
			Top(navSectionArrowTop).Background(tk.Surface).
			AlignItems(ui.Center).Justify(ui.Center).
			IgnoreInput(true).AccessHidden(true)
		if rtl {
			cover.Left(navSectionArrowInset)
		} else {
			cover.Right(navSectionArrowInset)
		}
		progress := cover.Animate(navSectionOpen{}, target, MotionFast)
		cover.Children(func() {
			ui.Icon(c, Icon("chevron-right")).
				Size(selectGlyphSize, selectGlyphSize).
				TextColor(tk.TextSecondary).AccessHidden(true).
				Rotate(chevronTurn(progress, rtl))
		})
	})
}

// NavItemProps is what a navigation row shows beyond its ID and label.
type NavItemProps struct {
	// Icon is the row's leading icon, nil for none.
	Icon *ui.SVG
	// Badge is the count drawn at the row's trailing edge, empty for none. It
	// is a visual hint hidden from assistive technology, so a count that
	// matters belongs in the label.
	Badge string
	// Selected is the pane's selected pointer, the same one handed to NavPane.
	// When it points at id the row draws the moving choice indicator; nil
	// draws none.
	Selected *string
	// Folded draws the pane's rail row: the icon alone, centered, with label
	// as its tip and accessible name. A folded row shows no badge and takes
	// no part in the first-letter jump, since its text is not drawn. Pass the
	// pane's flag; a row without an icon shows nothing while folded.
	Folded bool
}

// navItemChosen reports whether selected marks id as the chosen row.
func navItemChosen(selected *string, id string) bool {
	return selected != nil && *selected == id
}

// navRowThemes caches the theme variant the rows draw with, so a frame reuses
// one compile per palette.
var navRowThemes sync.Map // *ui.Theme -> *ui.Theme

// navRowTheme is the theme a navigation row draws with: the window's, with the
// accent set to the row's text color. MyGo draws a sidebar item's leading icon
// in the accent and fills a chosen row that has the focus with the accent,
// writing the inverted text color over the label and the icon. The kit marks
// the chosen row with the bar and the heavier label instead, and Fluent's nav
// keeps the icon on the text color: WinUI 3's selected foreground is the same
// text fill as the resting one, and only the selection indicator takes the
// accent. The variant leaves no accent inside the row, so the icon matches the
// label in every state, while the pane draws the bar and the row's focus ring
// from the real tokens.
func navRowTheme(c *ui.Context, tk *theme.Tokens) *ui.Theme {
	base := c.Theme()
	if v, ok := navRowThemes.Load(base); ok {
		return v.(*ui.Theme)
	}
	variant := *tk
	variant.Accent = tk.TextPrimary
	variant.AccentForeground = tk.TextPrimary
	v := theme.Compile(variant)
	navRowThemes.Store(base, v)
	return v
}

// NavItem is one item of a NavPane choosing id, showing label after Icon. The
// row takes the inline height, the small corner and the 8 gap a row of
// controls shares. MyGo owns the hover fill and the click that writes id into
// the pane's selected pointer. The kit marks the chosen row as Fluent 2's nav
// marks the active page: the accent bar at the leading edge and a heavier
// label, with no fill of its own, so the bar reads against the pane instead of
// dissolving into an accent fill; the icon stays in the text color, as WinUI
// 3's NavigationViewItem keeps its selected foreground the same as its resting
// one. Hovering the row still fills it like any other, and the choice looks the
// same whether or not the pane has the focus.
//
// Pass NavPane's selected pointer as Selected to mark the chosen row: the pane
// finds it through that pointer and draws the bar over it.
func NavItem(c *ui.Context, id, label string, p NavItemProps) ui.Element {
	tk := theme.Of(c)
	shown := label
	if p.Folded {
		shown = ""
	}
	// The row is built under the row theme so MyGo draws its icon and label in
	// the text color and never inverts them, and the chosen look is set after
	// MyGo's own, which follows the focus.
	wrap := ui.Themed(c, navRowTheme(c, tk)).Shrink(0).Background(ui.Transparent)
	var item ui.Element
	wrap.Children(func() {
		item = ui.SidebarItem(c, id, p.Icon, shown).
			MinHeight(InlineHeight).Radius(tk.RadiusSM).Gap(navItemGap)
	})
	badged := p.Badge != "" && !p.Folded
	if p.Folded {
		// SidebarItem always adds its label text, which grows; a folded row
		// takes no gap and pads the icon into the rail's middle instead, and
		// the name and the tip carry the label the text no longer shows.
		item.Gap(0).PaddingX(NavRailItemPadX).Label(label)
		Tooltip(c, item, label)
	} else if badged {
		// A badge would otherwise join the row's accessible name, so a badged
		// row takes its label as the name and the badge stays a visual hint, as
		// Tree's badged rows do.
		item.Label(label)
	}
	chosen := navItemChosen(p.Selected, id)
	if chosen {
		// The chosen row takes no fill of its own: the bar and the heavier label
		// say it is chosen. Hovering it fills it as MyGo fills any other row. The
		// row theme carries no accent, so the focus ring MyGo draws around the
		// chosen row takes the pane's accent here.
		item.TextColor(tk.TextPrimary).FontWeight(FontWeightSemibold).
			FocusRingColor(tk.Accent.Alpha(0.9))
		if item.Hovered() {
			item.Background(tk.Fill)
		} else {
			item.Background(ui.Transparent)
		}
	}
	if badged {
		item.Children(func() { rowBadge(c, p.Badge) })
	}
	// Every row of a building pane registers, so the pane can find the row the
	// choice points at and draw the bar over it.
	if p.Selected != nil {
		if rows := navRowsOf(c, p.Selected); rows != nil && rows.open {
			rows.list = append(rows.list, navRow{id: id, el: item})
		}
	}
	return item
}

// navPillKey names the pane's bar state among the pane's locals.
type navPillKey struct{}

// navPillState is one trip of the choice bar: the row it marks, the bar top it
// left and the top it heads for, and when the trip began.
type navPillState struct {
	seeded bool
	id     string
	from   float32
	to     float32
	start  time.Time
	moving bool
}

// navPillTop is where the bar's top edge is at now, mid-trip or once settled.
func navPillTop(s navPillState, now time.Time) float32 {
	if !s.moving {
		return s.to
	}
	f := float32(now.Sub(s.start)) / float32(NavigationDistance)
	top, _ := navPillSpan(s.from, s.to, rowIndicatorHeight, f)
	return top
}

// navPillSpan returns the bar's top and height partway through a trip, as
// WinUI 3's NavigationView plays it: over the first NavigationPivot of the
// trip the edge heading for the new row crosses the gap while the other edge
// holds its place, then that edge stays put while the held one catches up and
// the bar settles into the row. The halves meet where the pivot is, so the bar
// keeps its size across it, and it is the row's own bar when the trip is over.
func navPillSpan(from, to, height, f float32) (top, tall float32) {
	gap := to - from
	switch {
	case f <= 0:
		return from, height
	case f >= 1:
		return to, height
	case f < NavigationPivot:
		e := NavigationStretch(f / NavigationPivot)
		if gap >= 0 {
			return from, height + gap*e
		}
		return from + gap*e, height - gap*e
	}
	e := NavigationSettle((f - NavigationPivot) / (1 - NavigationPivot))
	if gap >= 0 {
		lo, hi := from+gap*e, to+height
		return lo, hi - lo
	}
	hi := from + height + gap*e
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
func navPill(c *ui.Context, tk *theme.Tokens, pane ui.Element, rows *navRows, selected *string) {
	if rows == nil {
		return
	}
	rows.open = false
	state := ui.Local(pane, navPillKey{}, func() navPillState { return navPillState{} })
	if state == nil {
		return
	}
	still := c.Preferences().ReduceMotion || c.Instant()
	pane.DrawOver(func(pl *ui.Painter, r ui.Rect) {
		row, ok := rows.find(*selected)
		if !ok || !live(row) {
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
			*state = navPillState{seeded: true, id: *selected, from: top, to: top}
		}
		if state.moving && now.Sub(state.start) >= NavigationDistance {
			state.moving = false
		}
		if state.id != *selected {
			// A choice made mid-trip starts from where the bar is then.
			state.from = navPillTop(*state, now)
			state.id = *selected
			state.start = now
			state.moving = !still && state.from != top
		}
		if !state.moving {
			state.from = top
		}
		state.to = top
		y, h := top, float32(rowIndicatorHeight)
		if state.moving {
			f := float32(now.Sub(state.start)) / float32(NavigationDistance)
			if f < 1 {
				y, h = navPillSpan(state.from, top, rowIndicatorHeight, f)
				pl.AnimationFrame()
			} else {
				state.moving = false
			}
		}
		pl.Clip(r, 0, func() {
			pl.Fill(ui.Rect{X: b.X, Y: y, W: rowIndicatorWidth, H: h}, tk.Accent, tk.RadiusXS)
		})
	})
}

// NavFoldButton is the icon button that folds and unfolds a pane, for a
// toolbar or a status bar: it shows the fold icon while *folded is false and
// the unfold icon while it is true, and a click flips the flag. The kit chooses
// the icons; the caller supplies both accessible names (L-008).
//
// A nil folded pointer is a programming error and panics.
func NavFoldButton(c *ui.Context, folded *bool, foldLabel, unfoldLabel string) ui.Element {
	if folded == nil {
		panic("vlenyui: NavFoldButton needs a non-nil folded pointer")
	}
	name, label := "panel-left-close", foldLabel
	if *folded {
		name, label = "panel-left-open", unfoldLabel
	}
	b := ActionIcon(c, Icon(name), ActionIconProps{
		GlyphSize: iconButtonGlyphSize,
		BlockSize: iconButtonSize,
		Title:     label,
	})
	if b.Clicked() {
		*folded = !*folded
	}
	return b
}

// NavAutoFolded reports whether the window is narrow enough for a pane to fold
// on its own: narrower than NavFoldWidth. The caller combines it with its own
// flag, because a pane the user unfolded by hand should stay open; the kit
// keeps neither the flag nor that choice.
func NavAutoFolded(c *ui.Context) bool {
	w, _ := c.Size()
	return w < NavFoldWidth
}
