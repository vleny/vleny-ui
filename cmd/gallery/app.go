package main

import (
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
	"github.com/vleny/vleny-ui/ui/industrial"
)

// compactWidth is the window width under which the gallery drops the pieces it
// cannot fit at phone width: the status bar, the toolbar's secondary entries,
// the page header's guidance line and the four-across metric row. It is the
// program's breakpoint, not a kit token: every control keeps the size the kit
// gives it, and the page column wraps what is left.
const compactWidth float32 = 720

// compact reports whether the window is narrow enough to use the compact
// layout. It reads the window size every frame, so a resize reflows at once.
func compact(c *ui.Context) bool {
	w, _ := c.Size()
	return w < compactWidth
}

// gallery is the program's state. The kit holds none of it: every
// flag below belongs to this demonstration program.
type gallery struct {
	// page is the sidebar row chosen: a component ID, or a page ID for a
	// page that has no parts.
	page string
	// shown is page as of the last frame, so a new choice scrolls to its
	// block once rather than pinning the view there.
	shown string
	// jump is the component the content scrolls to once, when the pane chose
	// a component that is not already on screen.
	jump string
	// part is the component a family page shows in the compact layout. The
	// folded rail lists families only, so the page keeps this choice itself;
	// a wide window lists the components in the sidebar and leaves it unused.
	part   string
	folded bool
	// navQuery is the sidebar's search field, empty while the pane lists every
	// family. A non-empty query narrows the pane to the rows matching it.
	navQuery string
	// open holds each section's toggle state, which MyGo writes into, keyed
	// by page ID; seen is the same state as of the last frame, so opening a
	// family can be told from a section that was already open. Sections stay
	// as the user left them until the bulk toggles change every one.
	open     map[string]*bool
	seen     map[string]bool
	lastFold bool
	// nodeDemos holds each node editor sample's graph, registry and view
	// state, keyed by the sample's part ID and built on its first frame.
	nodeDemos map[string]*nodeDemo
	// light draws the light palette instead of the dark one.
	light bool

	// Inputs.
	name, email, readonly, bio, search, locked string
	quantity, step                             float64
	// The theme roles page's native MyGo samples, kept apart from the kit's
	// own so two controls never edit one value.
	nativeText, nativeQuery             string
	nativeNumber, nativeStep            float64
	opacity, blur                       float64
	tokens                              []string
	color                               ui.Color
	date, clock, calendar               time.Time
	shortcut, shortcutChord             vui.Shortcut
	shortcutRecording, shortcutOverride bool

	// Choices.
	check, disabledCheck bool
	checks               []string
	radio, radioRow      string
	sync                 bool
	volume, low, high    float64
	chips                map[string]bool

	// WinUI gap controls. Each keeps its own value so two samples never edit
	// one.
	toggleBold, toggleItalic, toggleWrap bool
	selectAll                            ui.CheckState
	menuSort                             string
	ticks                                float64
	secret, amount, city                 string
	rating                               int
	grid                                 ui.GridState
	gridSel                              int

	// Pickers.
	fruit, combo string

	// Navigation.
	tab, segment                  int
	crumb                         int
	disclosure                    bool
	treeSrc, treeDocs, treeAssets bool
	treeSel                       string
	demoNav, railNav              string
	demoFolded                    bool

	// Overlays. The dialog and the drawer's open flags live on play, since
	// their benches own the window-level frame. The popover and the teaching
	// tip anchor to an element in the page, so the page and its bench each
	// keep their own open flag; a shared one would open both at once.
	confirmOpen               bool
	popoverOpen, tipOpen      bool
	menuOpen                  bool
	menuChecked               bool
	paletteOpen               bool
	paletteQuery              string
	paletteCursor             int
	confirmResult, lastAction string

	// Page frame.
	commandPin, commandGrid bool

	// Data.
	tags     []string
	table    ui.ListState
	tableRow int
	list     ui.ListState
	listRow  int

	// Industrial.
	pressure, temperature, level, flow *bind.Tag[float64]
	setpoint                           *bind.Tag[float64]
	pump                               *bind.Tag[bool]
	industrialQuality                  bind.Quality
	industrialTick                     int
	alarms                             []industrial.Alarm

	// Layout.
	splitSize float32
	iconQuery string
	// iconShown is how many icon tiles the compact layout builds, and
	// iconShownQuery the search it counts: a new search starts over.
	iconShown      int
	iconShownQuery string
	dockLayout     *vui.DockLayout

	// Play is every parameter bench's draft. The benches live on this
	// demonstration program, not in the kit.
	play playState

	// Settings.
	settingsSync, settingsWifi, settingsBackup bool
	settingsOpen                               bool

	// paletteCommands is the palette's list, built once: it changes only with
	// the window width class, and a scroll rebuilds every frame.
	paletteCommands []vui.Command
	paletteNarrow   bool
	paletteBuilt    bool
}

// newGallery starts the tour at the overview with representative values, so
// every control opens showing something rather than an empty state.
func newGallery() *gallery {
	now := time.Date(2026, time.November, 29, 10, 30, 0, 0, time.Local)
	g := &gallery{
		page:          "overview",
		shown:         "overview",
		open:          sectionToggles(),
		seen:          map[string]bool{},
		name:          "Vleny",
		email:         "hello@example.com",
		readonly:      "只读内容",
		bio:           "一套基于 MyGo 的 Go 原生界面库。",
		locked:        "由管理员设置",
		quantity:      12,
		step:          3,
		nativeText:    "Vleny",
		nativeNumber:  12,
		nativeStep:    3,
		opacity:       68,
		blur:          4,
		tokens:        []string{"design", "go"},
		color:         ui.Hex("#4F8CFF"),
		shortcut:      vui.Shortcut{{Mods: ui.Ctrl | ui.Shift, Code: ui.CodeKeyP}},
		shortcutChord: vui.Shortcut{{Mods: ui.Ctrl, Code: ui.CodeKeyK}, {Mods: ui.Ctrl, Code: ui.CodeKeyC}},
		date:          now,
		clock:         now,
		calendar:      now,

		check:    true,
		checks:   []string{"sync"},
		radio:    "daily",
		radioRow: "daily",
		sync:     true,
		volume:   60,
		low:      20,
		high:     80,
		chips:    map[string]bool{"设计": true, "工程": true},

		combo: "上海",

		toggleBold: true,
		selectAll:  ui.CheckMixed,
		menuSort:   "name",
		ticks:      40,
		amount:     "1234.50",
		rating:     3,
		gridSel:    -1,

		tab:      0,
		segment:  1,
		crumb:    -1,
		treeSrc:  true,
		treeDocs: true,
		treeSel:  "readme",
		demoNav:  "home",
		railNav:  "home",

		menuChecked: true,

		tags: []string{"设计", "Go", "Fluent"},

		pressure:    bind.Local(4.2),
		temperature: bind.Local(86.0),
		level:       bind.Local(62.0),
		flow:        bind.Local(12.4),
		setpoint:    bind.Local(90.0),
		pump:        bind.Local(true),

		tableRow:   -1,
		listRow:    -1,
		splitSize:  240,
		dockLayout: galleryDock(),
		play:       newPlayState(),
	}
	g.alarms = []industrial.Alarm{{
		ID: "startup", Level: industrial.AlarmWarning,
		Title: "过滤器压差偏高", Detail: "建议在下一批次前检查滤芯。",
		At: time.Date(2026, time.November, 29, 10, 12, 0, 0, time.Local),
	}}
	g.table.Selected = &g.tableRow
	g.list.Selected = &g.listRow
	g.grid.Selected = &g.gridSel
	return g
}

// sectionToggles gives every family with components a section toggle, closed
// at first. The pointers are stable across frames because MyGo writes the
// user's open and close into them; the gallery keeps the state, as the kit
// keeps no fold state.
func sectionToggles() map[string]*bool {
	open := make(map[string]*bool, len(pages))
	for _, p := range pages {
		if len(p.parts) > 0 {
			v := false
			open[p.id] = &v
		}
	}
	return open
}

// syncFamily keeps the page and the pane in step after the user opens a
// section. MyGo wrote the toggles into the section pointers last frame; a
// family that went from closed to open chooses its first component, unless
// the page already sits in that family. Sections keep their own state, so the
// user can open several families and close them one by one.
func (g *gallery) syncFamily() {
	for id, open := range g.open {
		now := *open
		if now && !g.seen[id] {
			if p, _ := selection(id); len(p.parts) > 0 {
				if cur, _ := selection(g.page); cur.id != p.id {
					g.page = p.parts[0].id
				}
			}
		}
		g.seen[id] = now
	}
}

// selectPage moves to id. A component opens on itself; a family opens on its
// first component; an unknown ID falls back to the overview, as a stale link
// should.
func (g *gallery) selectPage(id string) {
	p, part := selection(id)
	if part != nil {
		g.page = part.id
		// The page draws its whole family; jump to the chosen component so a
		// deep link opens on it rather than at the family's top. The compact
		// layout draws one component at a time, so it keeps the same choice.
		g.jump = part.id
		g.part = part.id
		return
	}
	g.page = firstSelection(p)
}

// currentPage returns the page the chosen row belongs to.
func (g *gallery) currentPage() pageDef {
	p, _ := selection(g.page)
	return p
}

// syncFold keeps the choice in the level the pane shows. A folded pane is a
// rail of families, since a rail cannot show the section headings that would
// group its components; the family page then draws one component at a time and
// keeps the one a link named in g.part. Unfolding returns to the family's first
// component.
func (g *gallery) syncFold(folded bool) {
	if folded {
		if p, part := selection(g.page); part != nil {
			g.part = part.id
			g.page = p.id
		}
		g.lastFold = true
		return
	}
	if g.lastFold {
		g.lastFold = false
		if p, _ := selection(g.page); len(p.parts) > 0 {
			g.page = p.parts[0].id
			g.revealFamily(g.page)
		}
	}
}

// revealFamily opens the family that holds id, so a row picked from the
// command palette shows up in the sidebar at once. The other families keep
// their state: the user's folds are not undone by a jump. The opened family is
// recorded as seen, so the next frame does not read it as the user's click and
// move the page off the row that was picked.
func (g *gallery) revealFamily(id string) {
	if p, _ := selection(id); len(p.parts) > 0 {
		if open := g.open[p.id]; open != nil {
			*open = true
			g.seen[p.id] = true
		}
	}
}

// expandAll opens every family, and collapseAll closes them. Both write the
// same pointers MyGo writes, so the next frame draws the new state. Each also
// records the state it set, so the bulk change is not read as the user
// opening one family and does not move the page.
func (g *gallery) expandAll() {
	for id, open := range g.open {
		*open = true
		g.seen[id] = true
	}
}

func (g *gallery) collapseAll() {
	for id, open := range g.open {
		*open = false
		g.seen[id] = false
	}
}

// openPalette starts a command session with a clean query and cursor.
func (g *gallery) openPalette() {
	g.paletteOpen = true
	g.paletteQuery = ""
	g.paletteCursor = 0
}

// palette returns the palette the gallery draws with.
func (g *gallery) palette() theme.Tokens {
	if g.light {
		return theme.Light()
	}
	return theme.Dark()
}

// theme returns the compiled theme for the chosen palette.
func (g *gallery) theme() *ui.Theme {
	if g.light {
		return vui.LightTheme()
	}
	return vui.Theme()
}

// drawThemeToggle switches between the dark and light palettes. The glyph shows
// the palette a click moves to.
func (g *gallery) drawThemeToggle(c *ui.Context) {
	name, tip := "sun", "切换到浅色"
	if g.light {
		name, tip = "moon", "切换到深色"
	}
	if vui.ActionIcon(c, vui.Icon(name), vui.ActionIconProps{Title: tip}).Clicked() {
		g.light = !g.light
	}
}

// view builds one frame: the shell, the chosen page and the window-level
// overlays the page opens.
func (g *gallery) view(c *ui.Context) {
	c.SetTheme(g.theme())
	g.syncFamily()
	if c.Shortcut(ui.Cmd, ui.KeyK) {
		g.openPalette()
	}
	// Only the compact layout forces the pane folded: below 720 the page has
	// no room beside it, so the pane stays a rail and offers no unfold. At
	// 720 and wider the pane follows the user's manual choice.
	folded := g.folded || compact(c)
	g.syncFold(folded)
	props := vui.ShellProps{
		TitleBar: &vui.TitleBarProps{
			Mark:    vui.Icon("package"),
			Title:   "Vleny UI",
			Context: "组件画廊",
			Actions: func() {
				g.drawThemeToggle(c)
				if !compact(c) {
					vui.NavFoldButton(c, &g.folded, "折叠导航栏", "展开导航栏")
				}
			},
		},
		Nav:     func() { g.drawNav(c, folded) },
		Toolbar: func() { g.drawToolbar(c) },
	}
	if !compact(c) {
		props.Status = func() { g.drawStatus(c) }
	}
	vui.Shell(c, props, func() {
		g.drawPage(c)
	})
	g.drawOverlays(c)
	// Keep toasts above the status bar rather than over it.
	vui.ToastViewport(c, vui.ToastViewportProps{CloseLabel: "关闭通知"}).
		Bottom(vui.StatusBarHeight)
}

// drawPage builds the header and body of the chosen page.
func (g *gallery) drawPage(c *ui.Context) {
	p := g.currentPage()
	if g.page != g.shown {
		// A new row scrolls to its block once, and the pane opens the
		// family that holds it.
		g.shown = g.page
		g.jump = g.page
		g.revealFamily(g.page)
	}
	var action func()
	if p.action != nil {
		action = func() { p.action(g, c) }
	}
	subtitle := p.subtitle
	if compact(c) {
		// The guidance line and the primary action cannot share the header
		// at phone width; the action stays because it opens the palette.
		subtitle = ""
	}
	// A phone draws one component of the family, because a scroll rebuilds the
	// page every frame and a whole family is too much to build that often. The
	// rail cannot offer the components, so the page carries a picker of its own.
	narrow := compact(c) && len(p.parts) > 0
	var part partDef
	if narrow {
		part = g.compactPart(p)
	}
	demoui.PageHeader(c, vui.PageColumnWidth, p.title, subtitle, action)
	if narrow {
		g.drawPartBar(c, p)
	}
	// A key per page gives each one its own scroll element, so switching
	// pages starts at the top instead of inheriting the last offset. A narrow
	// page keys its component too, so switching components also starts there.
	key := "page:" + p.id
	if narrow {
		key += "/" + part.id
	}
	c.Key(key)
	demoui.PageColumn(c, func() {
		if len(p.parts) == 0 {
			if p.draw != nil {
				p.draw(g, c)
			}
			return
		}
		if narrow {
			g.drawPart(c, part)
			return
		}
		for _, part := range p.parts {
			g.drawPart(c, part)
		}
	})
	// A row for another page consumes its jump there; dropping what is left
	// keeps a stale target from firing on a later frame.
	g.jump = ""
}

// specimenPad is the inset around a sample. It is the gallery's presentation
// choice, not a kit metric: every control inside keeps its own size.
const specimenPad float32 = 16

// contentRoom is the width the compact layout leaves for a block inset by pad
// on each side, after the folded rail and the page padding.
func contentRoom(c *ui.Context, pad float32) float32 {
	w, _ := c.Size()
	return w - vui.SidebarRailWidth - 2*vui.PageSidePadding - 2*pad
}

// sampleWidth caps a fixed-width control to the room inside a sample, so a
// wide field folds to the phone column instead of running past the sample's
// surface.
func sampleWidth(c *ui.Context, want float32) float32 {
	if !compact(c) {
		return want
	}
	if avail := contentRoom(c, specimenPad); want > avail {
		return avail
	}
	return want
}

// specimen sets a sample on the page's quiet surface, so one component reads
// as one block without a stroke. Surface sits above the canvas and below the
// raised cards some samples already draw.
func specimen(c *ui.Context, body func()) {
	tk := theme.Of(c)
	ui.Column(c).FillWidth().Padding(specimenPad).Radius(tk.RadiusLG).
		Background(tk.Surface).Children(body)
}

// drawPart draws one component: its title and note, then the sample, and
// scrolls it into view when the pane chose it.
func (g *gallery) drawPart(c *ui.Context, part partDef) {
	block := ui.Column(c).FillWidth()
	if g.jump == part.id {
		block.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
	}
	block.Children(func() {
		demoui.Section(c, part.label, part.note, func() {
			ui.Column(c).FillWidth().Gap(16).Children(func() {
				if part.plain {
					part.body(g, c)
				} else {
					specimen(c, func() { part.body(g, c) })
				}
				g.playground(c, part.id)
			})
		})
	})
}

// compactPart returns the component a family page shows in the compact layout:
// the one the page's picker holds, or the family's first when a link or a
// sidebar row moved to another family.
func (g *gallery) compactPart(p pageDef) partDef {
	for _, part := range p.parts {
		if part.id == g.part {
			return part
		}
	}
	g.part = p.parts[0].id
	return p.parts[0]
}

// drawPartBar is the compact page's component picker. The folded rail lists
// families, not the components a family holds, so the page offers them itself;
// the bar sits above the page's scroll, so the choice stays in reach while the
// component scrolls under it.
func (g *gallery) drawPartBar(c *ui.Context, p pageDef) {
	if len(p.parts) < 2 {
		// A family with one component has nothing to pick.
		return
	}
	options := make([]vui.SelectOption[string], len(p.parts))
	for i, part := range p.parts {
		options[i] = vui.SelectOption[string]{Value: part.id, Label: part.label}
	}
	ui.Row(c).FillWidth().Shrink(0).Justify(ui.Center).Children(func() {
		ui.Column(c).Width(vui.PageColumnWidth).MaxWidthPercent(100).
			Padding(0, vui.PageSidePadding, 8, vui.PageSidePadding).Children(func() {
			ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
				demoui.InlineLabel(c, "组件")
				c.Key("compact-part:" + p.id)
				vui.Select(c, &g.part, options, vui.SelectProps{Placeholder: "选择组件"}).
					Label("选择组件").Grow(1)
			})
		})
	})
}

// drawNav builds the sidebar: a search field, one section per family and one
// row per component. A page without components is a row of its own. A query
// narrows the pane to the rows matching it. A folded pane is a rail, so it
// leaves out the search field and the section headings the rows no longer
// show. folded is the effective flag: the user's choice or the narrow window's
// fold.
func (g *gallery) drawNav(c *ui.Context, folded bool) {
	vui.NavPane(c, &g.page, vui.NavPaneProps{Label: "组件导航", Folded: folded}, func() {
		if folded {
			for _, p := range pages {
				g.navRow(c, p.id, p.label, p.icon, true)
			}
			return
		}
		vui.SearchField(c, &g.navQuery, vui.SearchFieldProps{
			Placeholder: "搜索组件",
			Label:       "搜索组件",
		}).FillWidth()
		if results := searchNav(g.navQuery); results != nil {
			g.drawNavResults(c, results)
			return
		}
		g.drawSectionActions(c)
		for _, p := range pages {
			if len(p.parts) == 0 {
				g.navRow(c, p.id, p.label, p.icon, false)
				continue
			}
			vui.NavSection(c, p.label, g.open[p.id], func() {
				for _, part := range p.parts {
					g.navRow(c, part.id, part.label, part.icon, false)
				}
			})
		}
	})
}

// drawSectionActions puts the bulk toggles under the search field: every
// family opens or closes at once. An action with nothing left to do stays
// disabled, so the row shows at a glance which way the pane already is. The
// buttons write the section pointers directly, the same ones MyGo writes.
func (g *gallery) drawSectionActions(c *ui.Context) {
	anyClosed, anyOpen := false, false
	for _, p := range pages {
		open := g.open[p.id]
		if open == nil {
			continue
		}
		if *open {
			anyOpen = true
		} else {
			anyClosed = true
		}
	}
	ui.Row(c).FillWidth().Gap(4).PaddingY(2).AlignItems(ui.Center).Children(func() {
		if vui.SmallGhostButton(c, "全部展开").Disabled(!anyClosed).Clicked() {
			g.expandAll()
		}
		if vui.SmallGhostButton(c, "全部折叠").Disabled(!anyOpen).Clicked() {
			g.collapseAll()
		}
	})
}

// drawNavResults draws the ranked matches, each family open without a toggle:
// a search should not hide its hits behind a section the user has to open. The
// ranking, the loose matching and the associated words live in search.go.
func (g *gallery) drawNavResults(c *ui.Context, results []navResult) {
	if len(results) == 0 {
		ui.Box(c).Padding(vui.NavPanePadding).Children(func() {
			vui.Hint(c, "没有匹配的组件")
		})
		return
	}
	for _, r := range results {
		p := pages[r.page]
		if len(r.parts) == 0 {
			g.navRow(c, p.id, p.label, p.icon, false)
			continue
		}
		vui.NavSection(c, p.label, nil, func() {
			for _, j := range r.parts {
				g.navRow(c, p.parts[j].id, p.parts[j].label, p.parts[j].icon, false)
			}
		})
	}
}

// navRow is one sidebar row. A click asks the content to show the row's
// block, even when the row was already the chosen one.
func (g *gallery) navRow(c *ui.Context, id, label, icon string, folded bool) {
	row := vui.NavItem(c, id, label, vui.NavItemProps{
		Icon: vui.Icon(icon), Selected: &g.page, Folded: folded,
	})
	if row.Clicked() {
		g.jump = id
	}
}

// drawToolbar builds the command band above the page. Its controls stay 32
// high, as the band expects.
func (g *gallery) drawToolbar(c *ui.Context) {
	vui.Toolbar(c, vui.ToolbarProps{Label: "画廊工具栏"}, func() {
		// A browser window has no title bar to hold the fold button, so the
		// toolbar carries it. The compact layout has no room to unfold into,
		// so it offers no toggle.
		if vui.TitleBarRoom(c) == 0 && !compact(c) {
			vui.NavFoldButton(c, &g.folded, "折叠导航栏", "展开导航栏")
		}
		if vui.SecondaryButton(c, "命令面板").Clicked() {
			g.openPalette()
		}
		if compact(c) {
			// Phone width keeps the one action that reaches every page; the
			// other entries would push it out of the band.
			return
		}
		if vui.SecondaryButton(c, "通知").Clicked() {
			c.AddToast(ui.Toast{
				Title:       "已保存",
				Description: "这是一条四秒后关闭的演示通知。",
				Type:        "success",
				Timeout:     4 * time.Second,
			})
		}
		vui.ColumnRule(c)
		if vui.GhostButton(c, "更多").Clicked() {
			g.lastAction = "工具栏的更多动作"
		}
		ui.Box(c).Grow(1)
		vui.Hint(c, selectedLabel(g.page))
	})
}

// drawStatus builds the bottom band with the current page and the shortcut.
func (g *gallery) drawStatus(c *ui.Context) {
	tk := theme.Of(c)
	vui.StatusBar(c, func() {
		vui.StatusItem(c, "Vleny UI", "组件画廊", nil)
		p, part := selection(g.page)
		vui.StatusItem(c, p.title, "", nil)
		if part != nil {
			vui.StatusItem(c, part.label, "", nil)
		}
		vui.StatusSpacer(c)
		vui.StatusItem(c, shortcutLabel()+" K", "打开命令面板", nil)
		vui.StatusItemColor(c, "MyGo", "底层框架", tk.Success, nil)
	})
}

// drawOverlays builds every window-level overlay once per frame. Each one
// stays closed until its page sets the flag.
func (g *gallery) drawOverlays(c *ui.Context) {
	g.drawDemoDialog(c)
	if vui.Confirm(c, &g.confirmOpen, vui.ConfirmProps{
		Title:        "删除项目？",
		Description:  "此操作无法撤销。",
		ConfirmLabel: "删除",
		CancelLabel:  "取消",
		Danger:       true,
	}) {
		g.confirmResult = "确认框返回 true：项目已删除。"
	}
	g.drawDemoDrawer(c)
	// Called while closed too: the palette leaves with an animation, and the
	// overlay it draws while leaving lives in this call.
	vui.CommandPalette(c, &g.paletteOpen, vui.CommandPaletteProps{
		Label:       "命令面板",
		InputLabel:  "搜索命令",
		Placeholder: "输入页面或命令名",
		EmptyText:   "没有匹配的命令",
		Query:       &g.paletteQuery,
		Cursor:      &g.paletteCursor,
		Commands:    g.commands(c),
		Footer: func() {
			ui.Text(c, "↑↓ 选择 · Enter 运行 · Esc 关闭").FontSize(vui.MetaSize).
				FixedLineHeight(vui.MetaLine).TextColor(theme.Of(c).TextTertiary).SingleLine()
		},
	}, func(id string) {
		g.runCommand(c, id)
	})
}

// drawDemoDialog builds the dialog the overlays page and its bench share. Its
// frame and copy follow the bench, so opening it from either place shows the
// same panel and adjusting the bench's parameters updates it live.
func (g *gallery) drawDemoDialog(c *ui.Context) {
	p := &g.play
	props := vui.DialogProps{
		Title:  p.dialogTitle,
		Width:  dialogWidthDIP[clampInt(p.dialogWidth, 0, len(dialogWidthDIP)-1)],
		Danger: p.dialogDanger,
	}
	if p.dialogDesc {
		props.Description = "对话框演示：按 Escape 或点击遮罩关闭。"
	}
	if p.dialogMaxHeightF > 0 {
		props.MaxHeight = float32(p.dialogMaxHeightF)
	}
	if p.dialogFooter {
		props.Primary = vui.DialogButton{Label: "保存", OnClick: func() {
			g.lastAction = "对话框已保存"
		}}
		if p.dialogSecondary {
			props.Secondary = vui.DialogButton{Label: "稍后再说"}
		}
		props.Close = vui.DialogButton{Label: "取消"}
	}
	vui.Dialog(c, &p.dialogOpen, props, func() {
		vui.DialogSection(c, "字段", func() {
			vui.Field(c, vui.FieldProps{Label: "名称", Description: "显示在标题栏"}, func() {
				vui.Input(c, &g.name, vui.InputProps{Placeholder: "输入名称"})
			})
		})
	})
}

// drawDemoDrawer builds the drawer the overlays page and its bench share, with
// the bench choosing its edge and size.
func (g *gallery) drawDemoDrawer(c *ui.Context) {
	p := &g.play
	vui.Drawer(c, &p.drawerOpen, vui.DrawerProps{
		Side:        drawerSideOf(p.drawerSide),
		Size:        float32(p.drawerSize),
		Title:       "检查器",
		Description: "抽屉复用对话框的遮罩、焦点与 Escape。",
		Footer: func() {
			if vui.SecondaryButton(c, "关闭").Clicked() {
				p.drawerOpen = false
			}
		},
	}, func() {
		vui.Field(c, vui.FieldProps{Label: "名称", Description: "抽屉里的表单"}, func() {
			vui.Input(c, &g.name, vui.InputProps{Placeholder: "输入名称"})
		})
		demoui.NoteLine(c, "抽屉贴边滑入，不设圆角。")
		// Push the footer to the panel's bottom edge.
		ui.Box(c).Grow(1)
	})
}

// commands lists every component plus the window actions for the palette.
// The compact layout has no room to unfold into, so it leaves out the toggle.
// The list is built once per width class: it is the same strings every frame,
// and the palette asks for it on every frame of a scroll.
func (g *gallery) commands(c *ui.Context) []vui.Command {
	narrow := compact(c)
	if g.paletteBuilt && g.paletteNarrow == narrow {
		return g.paletteCommands
	}
	var cmds []vui.Command
	for _, p := range pages {
		if len(p.parts) == 0 {
			cmds = append(cmds, vui.Command{
				ID:       "page:" + p.id,
				Label:    p.label,
				Keywords: strings.Join([]string{p.title, p.subtitle, searchWords(p.id)}, " "),
				Group:    p.title,
				Icon:     vui.Icon(p.icon),
			})
			continue
		}
		for _, part := range p.parts {
			cmds = append(cmds, vui.Command{
				ID:    "page:" + part.id,
				Label: part.label,
				// The family's words ride along, as they do in the sidebar: a
				// family match keeps every component it holds.
				Keywords: strings.Join([]string{
					p.title, searchAliases[p.id], part.label, part.note, searchWords(part.id),
				}, " "),
				Group: p.title,
				Icon:  vui.Icon(part.icon),
			})
		}
	}
	if !narrow {
		cmds = append(cmds, vui.Command{ID: "toggle-nav", Label: "折叠或展开导航栏", Keywords: "侧栏 导航 折叠 nav sidebar fold unfold toggle", Group: "窗口", Icon: vui.Icon("panel-left-close")})
	}
	cmds = append(cmds,
		vui.Command{ID: "toast", Label: "显示示例通知", Keywords: "通知 toast 消息 notification", Group: "窗口", Icon: vui.Icon("info")},
	)
	g.paletteCommands, g.paletteNarrow, g.paletteBuilt = cmds, narrow, true
	return cmds
}

// runCommand executes a palette row.
func (g *gallery) runCommand(c *ui.Context, id string) {
	switch {
	case strings.HasPrefix(id, "page:"):
		g.selectPage(strings.TrimPrefix(id, "page:"))
	case id == "toggle-nav":
		g.folded = !g.folded
	case id == "toast":
		c.AddToast(ui.Toast{
			Title:       "来自命令面板",
			Description: "命令执行成功。",
			Type:        "success",
			Timeout:     4 * time.Second,
		})
	}
}

// shortcutLabel names the platform's shortcut modifier as users see it.
func shortcutLabel() string {
	if runtime.GOOS == "darwin" {
		return "⌘"
	}
	return "Ctrl"
}
