package main

import (
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// compactWidth is the window width under which the gallery drops the pieces it
// cannot fit at phone width: the status bar, the toolbar's secondary entries,
// the page header's guidance line and the four-across metric row. It is the
// program's breakpoint, not a kit token: every control keeps the size the kit
// gives it, and the page column wraps what is left.
const compactWidth float32 = 720

// compact reports whether the window is narrow enough to use the compact
// layout. It reads the window's size now; a caller that must follow a resize
// reads gallery.narrow, a signal the view keeps in step with the window.
func compact() bool {
	c := ui.Current()
	return c.Size().Peek().Width < compactWidth
}

// scrollRequest asks the content to bring one block into view. seq makes a
// second click on the same row a new request, so choosing the row already
// shown scrolls back instead of being read as no change.
type scrollRequest struct {
	id  string
	seq int
}

// gallery is the program's state. The kit holds none of it: every
// signal below belongs to this demonstration program. A signal is the one
// value the view and its controls share: the view runs once, so a handler
// changes a signal and the controls bound to it follow.
type gallery struct {
	// page is the sidebar row chosen: a component ID, or a page ID for a
	// page that has no parts.
	page *ui.Signal[string]
	// jump is the block the content scrolls to once, when the pane chose a
	// component that is not already on screen.
	jump *ui.Signal[scrollRequest]
	// jumpServed is the last request the page builder scrolled to, so a
	// rebuild from any other signal does not scroll again.
	jumpServed int
	// part is the component the family page draws. The sidebar and the palette
	// write it through the page; the page's own picker, shown when the
	// navigation is a rail, writes it directly.
	part   *ui.Signal[string]
	folded *ui.Signal[bool]
	// narrow is the compact size tier, kept in step with the window's width.
	narrow *ui.Signal[bool]
	// navQuery is the sidebar's search field, empty while the pane lists every
	// family. A non-empty query narrows the pane to the rows matching it.
	navQuery *ui.Signal[string]
	// open holds each section's toggle state, which MyGo writes into, keyed
	// by page ID; seen is the same state as of the last frame, so opening a
	// family can be told from a section that was already open. Sections stay
	// as the user left them until the bulk toggles change every one.
	open     map[string]*ui.Signal[bool]
	seen     map[string]bool
	lastFold bool
	// nodeDemos holds each node editor sample's graph, registry and view
	// state, keyed by the sample's part ID and built on its first frame.
	nodeDemos map[string]*nodeDemo
	// comfy is the ComfyUI sample's graph plus the widget values and the
	// presentation-only queue state its canvas keeps.
	comfy *comfyDemo
	// compact is the density study's graph plus the row values and the
	// popover state its canvas keeps.
	compact *compactDemo
	// iiot is the IIoT demo's graph plus the simulation state.
	iiot *iiotDemo
	// nodeBg is the background style every node editor sample shows.
	nodeBg *ui.Signal[int]
	// comfyBg is the ComfyUI sample's own background picker; it opens on the
	// dot grid that canvas uses.
	comfyBg *ui.Signal[int]
	// light draws the light palette instead of the dark one.
	light *ui.Signal[bool]

	// Inputs.
	name, email, readonly, bio, search, locked *ui.Signal[string]
	quantity, step                             *ui.Signal[float64]
	// The theme roles page's native MyGo samples, kept apart from the kit's
	// own so two controls never edit one value.
	nativeText, nativeQuery             *ui.Signal[string]
	nativeNumber, nativeStep            *ui.Signal[float64]
	opacity, blur                       *ui.Signal[float64]
	tokens                              *ui.Signal[[]string]
	color                               *ui.Signal[s.Color]
	date, clock, calendar               *ui.Signal[time.Time]
	shortcut, shortcutChord             *ui.Signal[vui.Shortcut]
	shortcutRecording, shortcutOverride *ui.Signal[bool]

	// Choices.
	check, disabledCheck *ui.Signal[bool]
	checks               *ui.Set[string]
	radio, radioRow      *ui.Signal[string]
	sync                 *ui.Signal[bool]
	volume, low, high    *ui.Signal[float64]
	chips                *ui.Signal[map[string]bool]

	// WinUI gap controls. Each keeps its own value so two samples never edit
	// one.
	toggleBold, toggleItalic, toggleWrap  *ui.Signal[bool]
	selectAll                             *ui.Signal[ui.CheckState]
	menuSort                              *ui.Signal[string]
	ticks, coarse                         *ui.Signal[float64]
	secret, confirm, amount, weight, city *ui.Signal[string]
	rating, ratingTen                     *ui.Signal[int]
	gridSel                               *ui.Signal[int]

	// Pickers.
	fruit, combo *ui.Signal[string]

	// Navigation.
	tab, segment *ui.Signal[int]
	fileTabs     *ui.Signal[[]string]
	fileTab      *ui.Signal[int]
	crumb        *ui.Signal[int]
	disclosure   *ui.Signal[bool]
	expander     *ui.Signal[bool]
	expanderUp   *ui.Signal[bool]
	treeSel      *ui.Signal[string]
	demoNav      *ui.Signal[string]
	demoFolded   *ui.Signal[bool]

	// Overlays. The dialog and the drawer's open flags live on play, since
	// their benches own the window-level frame. The popover and the teaching
	// tip anchor to an element in the page, so the page and its bench each
	// keep their own open flag; a shared one would open both at once.
	confirmOpen               *ui.Signal[bool]
	popoverOpen, tipOpen      *ui.Signal[bool]
	menuOpen                  *ui.Signal[bool]
	menuChecked               *ui.Signal[bool]
	paletteOpen               *ui.Signal[bool]
	paletteQuery              *ui.Signal[string]
	paletteCursor             *ui.Signal[int]
	confirmResult, lastAction *ui.Signal[string]

	// Page frame.
	commandPin, commandGrid *ui.Signal[bool]

	// Data.
	tags     *ui.Signal[[]string]
	tableRow *ui.Signal[int]
	listRow  *ui.Signal[int]
	// messageOpen is the message bar a page can dismiss and bring back; it
	// lives here so a page rebuild keeps the dismissal.
	messageOpen *ui.Signal[bool]
	// winuiChecks are the three-state check box sample's rows, kept across
	// rebuilds so a rebuild does not reset them.
	winuiChecks []*ui.Signal[bool]
	// fine is the fine-grained slider sample's own value.
	fine *ui.Signal[float64]

	// Layout.
	splitSize *ui.Signal[float32]
	iconQuery *ui.Signal[string]
	// iconShown is how many icon tiles the compact layout builds, and
	// iconShownQuery the search it counts: a new search starts over.
	iconShown      *ui.Signal[int]
	iconShownQuery *ui.Signal[string]
	dockLayout     *vui.DockLayout
	// dockRevision rebuilds the dock after the reset button replaces its
	// tree.
	dockRevision *ui.Signal[int]
	// The dock page's workspace: its files by tab ID, their explorer order,
	// and the choices the panels follow. The editor states live with the
	// files, so closing and reopening a tab keeps its carets and folds.
	dockFiles     map[string]*studioFile
	dockFileOrder []string
	dockTreeSel   *ui.Signal[string]
	dockTreeOpen  *ui.Set[string]
	dockSearch    *ui.Signal[string]
	dockActive    *ui.Signal[string]
	dockWrap      *ui.Signal[bool]
	dockMenus     map[string]*ui.Signal[bool]
	// immersive says the chosen page carries its own window frame, so the
	// gallery's title band, navigation and toolbar give way to it.
	immersive *ui.Signal[bool]

	// window is the window the program opened, when it has one. The palette
	// toggle repaints its pre-paint background to match the chosen side; a
	// headless render leaves it nil.
	window *mygo.Window
	// dockWindow is the second window the dock page opens, so a tab can be
	// dragged from one window's dock into the other's.
	dockWindow *mygo.Window
	// dockWindows are the page's other windows, by the layout each draws, so
	// a tab torn out of one opens beside it and a drag can find its window.
	dockWindows map[*mygo.Window]*vui.DockLayout
	// pageTotal and familyTotal count the tour for the overview's figures.
	// They are filled once from pages, so the overview does not close an
	// initialization cycle by reading the page list itself.
	pageTotal, familyTotal int

	// Play is every parameter bench's draft. The benches live on this
	// demonstration program, not in the kit.
	play playState

	// Settings.
	settingsSync, settingsWifi, settingsBackup *ui.Signal[bool]
	settingsOpen                               *ui.Signal[bool]

	// paletteCommands is the palette's list, built once per width class: it
	// changes only with the window width class, and the palette asks for it
	// on every frame of a scroll.
	paletteCommands []vui.Command
	paletteNarrow   bool
	paletteBuilt    bool
}

// newGallery starts the tour at the overview with representative values, so
// every control opens showing something rather than an empty state.
func newGallery() *gallery {
	now := time.Date(2026, time.November, 29, 10, 30, 0, 0, time.Local)
	g := &gallery{
		page:     ui.NewSignal("overview"),
		jump:     ui.NewSignal(scrollRequest{}),
		part:     ui.NewSignal(""),
		folded:   ui.NewSignal(false),
		narrow:   ui.NewSignal(false),
		navQuery: ui.NewSignal(""),
		light:    ui.NewSignal(false),
		nodeBg:   ui.NewSignal(0),
		comfyBg:  ui.NewSignal(1),
		open:     sectionToggles(),
		seen:     map[string]bool{},
		name:     ui.NewSignal("Vleny"),
		email:    ui.NewSignal("hello@example.com"),
		readonly: ui.NewSignal("只读内容"),
		bio:      ui.NewSignal("一套基于 MyGo 的 Go 原生界面库。"),
		search:   ui.NewSignal(""),
		locked:   ui.NewSignal("由管理员设置"),
		quantity: ui.NewSignal(12.0),
		step:     ui.NewSignal(3.0),
		// The values are numbers, so the signal's type is inferred from the
		// constructor's argument and must be explicit for float64.
		nativeText:        ui.NewSignal("Vleny"),
		nativeQuery:       ui.NewSignal(""),
		nativeNumber:      ui.NewSignal(12.0),
		nativeStep:        ui.NewSignal(3.0),
		opacity:           ui.NewSignal(68.0),
		blur:              ui.NewSignal(4.0),
		tokens:            ui.NewSignalFunc([]string{"design", "go"}, slices.Equal),
		color:             ui.NewSignal(s.Hex("#4F8CFF")),
		shortcut:          ui.NewSignalFunc(vui.Shortcut{{Mods: ui.Ctrl | ui.Shift, Code: ui.CodeKeyP}}, slices.Equal),
		shortcutChord:     ui.NewSignalFunc(vui.Shortcut{{Mods: ui.Ctrl, Code: ui.CodeKeyK}, {Mods: ui.Ctrl, Code: ui.CodeKeyC}}, slices.Equal),
		shortcutRecording: ui.NewSignal(false),
		shortcutOverride:  ui.NewSignal(false),
		date:              ui.NewSignal(now),
		clock:             ui.NewSignal(now),
		calendar:          ui.NewSignal(now),

		check:         ui.NewSignal(true),
		disabledCheck: ui.NewSignal(false),
		checks:        ui.NewSet("sync"),
		radio:         ui.NewSignal("daily"),
		radioRow:      ui.NewSignal("daily"),
		sync:          ui.NewSignal(true),
		volume:        ui.NewSignal(60.0),
		low:           ui.NewSignal(20.0),
		high:          ui.NewSignal(80.0),
		chips:         ui.NewSignalFunc(map[string]bool{"设计": true, "工程": true}, nil),

		combo: ui.NewSignal("上海"),

		toggleBold:   ui.NewSignal(true),
		toggleItalic: ui.NewSignal(false),
		toggleWrap:   ui.NewSignal(false),
		selectAll:    ui.NewSignal(ui.CheckMixed),
		menuSort:     ui.NewSignal("name"),
		ticks:        ui.NewSignal(40.0),
		coarse:       ui.NewSignal(75.0),
		secret:       ui.NewSignal(""),
		confirm:      ui.NewSignal(""),
		amount:       ui.NewSignal("1234.50"),
		weight:       ui.NewSignal("12.5"),
		city:         ui.NewSignal(""),
		rating:       ui.NewSignal(3),
		ratingTen:    ui.NewSignal(7),
		gridSel:      ui.NewSignal(-1),

		fruit: ui.NewSignal(""),

		tab:        ui.NewSignal(0),
		segment:    ui.NewSignal(1),
		fileTabs:   ui.NewSignalFunc([]string{"概览.md", "活动.md", "设置.md"}, slices.Equal[[]string]),
		fileTab:    ui.NewSignal(0),
		crumb:      ui.NewSignal(-1),
		disclosure: ui.NewSignal(false),
		expander:   ui.NewSignal(false),
		expanderUp: ui.NewSignal(false),
		treeSel:    ui.NewSignal("readme"),
		demoNav:    ui.NewSignal("home"),
		demoFolded: ui.NewSignal(false),

		confirmOpen: ui.NewSignal(false),
		popoverOpen: ui.NewSignal(false),
		tipOpen:     ui.NewSignal(false),
		menuOpen:    ui.NewSignal(false),
		menuChecked: ui.NewSignal(true),
		paletteOpen: ui.NewSignal(false),

		paletteQuery:  ui.NewSignal(""),
		paletteCursor: ui.NewSignal(0),
		confirmResult: ui.NewSignal(""),
		lastAction:    ui.NewSignal(""),

		commandPin:  ui.NewSignal(false),
		commandGrid: ui.NewSignal(false),

		tags:        ui.NewSignalFunc([]string{"设计", "Go", "Fluent"}, slices.Equal),
		tableRow:    ui.NewSignal(-1),
		listRow:     ui.NewSignal(-1),
		messageOpen: ui.NewSignal(true),
		winuiChecks: []*ui.Signal[bool]{
			ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false),
		},
		fine: ui.NewSignal(60.0),

		splitSize:      ui.NewSignal(float32(240)),
		iconQuery:      ui.NewSignal(""),
		iconShown:      ui.NewSignal(120),
		iconShownQuery: ui.NewSignal(""),
		dockLayout:     galleryDock(),
		dockWindows:    map[*mygo.Window]*vui.DockLayout{},
		dockRevision:   ui.NewSignal(0),
		dockTreeSel:    ui.NewSignal("main.go"),
		dockTreeOpen:   ui.NewSet("workspace", "cmd"),
		dockSearch:     ui.NewSignal(""),
		dockActive:     ui.NewSignal("main.go"),
		dockWrap:       ui.NewSignal(false),
		dockMenus: map[string]*ui.Signal[bool]{
			"file": ui.NewSignal(false),
			"view": ui.NewSignal(false),
			"go":   ui.NewSignal(false),
		},
		immersive: ui.NewSignal(false),

		settingsSync:   ui.NewSignal(false),
		settingsWifi:   ui.NewSignal(true),
		settingsBackup: ui.NewSignal(false),
		settingsOpen:   ui.NewSignal(false),

		play: newPlayState(),
	}
	g.pageTotal = len(pages)
	g.dockFiles, g.dockFileOrder = newStudioFiles()
	for _, p := range pages {
		if len(p.parts) > 0 {
			g.familyTotal++
		}
	}
	return g
}

// sectionToggles gives every family with components a section toggle, closed
// at first. The signals are stable across frames because MyGo writes the
// user's open and close into them; the gallery keeps the state, as the kit
// keeps no fold state.
func sectionToggles() map[string]*ui.Signal[bool] {
	open := make(map[string]*ui.Signal[bool], len(pages))
	for _, p := range pages {
		if len(p.parts) > 0 {
			open[p.id] = ui.NewSignal(false)
		}
	}
	return open
}

// syncFamily keeps the page and the pane in step after the user opens a
// section. MyGo wrote the toggles into the section signals last frame; a
// family that went from closed to open chooses its first component, unless
// the page already sits in that family. Sections keep their own state, so the
// user can open several families and close them one by one.
func (g *gallery) syncFamily() {
	for id, open := range g.open {
		now := open.Get()
		if now && !g.seen[id] {
			if p, _ := selection(id); len(p.parts) > 0 {
				if cur, _ := selection(g.page.Peek()); cur.id != p.id {
					g.page.Set(p.parts[0].id)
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
		g.page.Set(part.id)
		// The page draws its whole family; jump to the chosen component so a
		// deep link opens on it rather than at the family's top. The compact
		// layout draws one component at a time, so it keeps the same choice.
		g.part.Set(part.id)
		g.requestScroll(part.id)
		return
	}
	g.page.Set(firstSelection(p))
}

// requestScroll asks the page builder to bring id's block into view. Each
// request carries a new sequence, so choosing the row already shown scrolls
// back rather than being read as no change.
func (g *gallery) requestScroll(id string) {
	g.jump.Set(scrollRequest{id: id, seq: g.jump.Peek().seq + 1})
}

// currentPage returns the page the chosen row belongs to.
func (g *gallery) currentPage() pageDef {
	p, _ := selection(g.page.Get())
	return p
}

// syncFold keeps the choice in the level the pane shows. A folded pane is a
// rail of families, since a rail cannot show the section headings that would
// group its components; the family page then draws one component at a time and
// keeps the one a link named in part. Unfolding returns to the family's first
// component.
func (g *gallery) syncFold(folded bool) {
	if folded {
		if p, part := selection(g.page.Peek()); part != nil {
			g.part.Set(part.id)
			g.page.Set(p.id)
		}
		g.lastFold = true
		return
	}
	if g.lastFold {
		g.lastFold = false
		if p, _ := selection(g.page.Peek()); len(p.parts) > 0 {
			g.page.Set(p.parts[0].id)
			g.revealFamily(p.parts[0].id)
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
			open.Set(true)
			g.seen[p.id] = true
		}
	}
}

// expandAll opens every family, and collapseAll closes them. Both write the
// same signals MyGo writes, so the next frame draws the new state. Each also
// records the state it set, so the bulk change is not read as the user
// opening one family and does not move the page.
func (g *gallery) expandAll() {
	for id, open := range g.open {
		open.Set(true)
		g.seen[id] = true
	}
}

func (g *gallery) collapseAll() {
	for id, open := range g.open {
		open.Set(false)
		g.seen[id] = false
	}
}

// openPalette starts a command session with a clean query and cursor.
func (g *gallery) openPalette() {
	g.openPaletteQuery("")
}

// openPaletteQuery starts a command session with query already typed, so a
// sample can show filtering without a keystroke.
func (g *gallery) openPaletteQuery(query string) {
	g.paletteOpen.Set(true)
	g.paletteQuery.Set(query)
	g.paletteCursor.Set(0)
}

// palette returns the palette the gallery draws with.
func (g *gallery) palette() theme.Tokens {
	if g.light.Peek() {
		return theme.Light()
	}
	return theme.Dark()
}

// drawThemeToggle switches between the dark and light palettes. The glyph shows
// the palette a click moves to.
func (g *gallery) drawThemeToggle() {
	ui.Dynamic(func() {
		name, tip := "sun", "切换到浅色"
		if g.light.Get() {
			name, tip = "moon", "切换到深色"
		}
		vui.ActionIcon(vui.Icon(name), vui.ActionIconProps{Title: tip}).OnClick(func() {
			g.light.Set(!g.light.Peek())
		})
	})
}

// applyWindowBackground repaints the window behind the page, so the strip a
// resize or an empty frame shows follows the palette too. A headless render
// has no window and leaves it alone.
func (g *gallery) applyWindowBackground() {
	if g.window != nil {
		_ = g.window.SetBackgroundColor(demoui.HexColor(g.palette().Canvas))
	}
}

// view builds the shell, the chosen page and the window-level overlays the
// page opens. It runs once: the signals it reads in a Dynamic, Show or a bound
// property keep what they describe in step.
func (g *gallery) view() {
	c := ui.Current()
	// Follow the window width into the compact tier. The signal is what the
	// page and the pane read; the raw reader is only followed here.
	ui.Watch(func() bool { return c.Size().Get().Width < compactWidth }, func(v, _ bool) {
		g.narrow.Set(v)
	})
	// A new choice opens the family that holds it and gives the family page a
	// component to draw. The apply may write signals; a view body may not.
	// Scrolling is each navigation source's own request, so a rebuild from a
	// later change does not move the page again.
	ui.Watch(func() string { return g.page.Get() }, func(v, prev string) {
		if v == prev {
			return
		}
		p, part := selection(v)
		// A page that carries its own window frame takes the whole window;
		// the gallery's bands come back when the page leaves.
		g.immersive.Set(p.immersive)
		g.revealFamily(v)
		if part != nil {
			// A one-part family draws the component the page names, so the
			// page's choice becomes the picker's state as well.
			g.part.Set(part.id)
		}
		if part == nil && len(p.parts) > 0 {
			cur := g.part.Peek()
			found := false
			for _, q := range p.parts {
				if q.id == cur {
					found = true
					break
				}
			}
			if !found {
				g.part.Set(p.parts[0].id)
			}
		}
	})
	// Opening a family from the pane moves to its first component, unless the
	// page already sits in that family.
	ui.WatchFunc(func() []bool {
		states := make([]bool, len(pages))
		for i, p := range pages {
			if open := g.open[p.id]; open != nil {
				states[i] = open.Get()
			}
		}
		return states
	}, func(_, _ []bool) { g.syncFamily() }, slices.Equal)
	// The effective fold: the user's choice, or the compact tier, which has
	// no room to unfold into.
	ui.Watch(func() bool { return g.folded.Get() || g.narrow.Get() }, func(folded, _ bool) {
		g.syncFold(folded)
	})
	// The workspace tree writes its choice as a signal; a new one opens the
	// file in the dock. Moving and closing tabs are the dock's own operations,
	// which request their rebuild themselves.
	ui.Watch(g.dockTreeSel.Get, func(id, prev string) {
		if id == prev {
			return
		}
		g.openStudioFile(id, -1)
	})
	// The settings tab's switch sets every editor's soft wrap; the states
	// keep the option, so a tab opened later follows it too.
	ui.Watch(g.dockWrap.Get, func(wrap, _ bool) {
		for _, f := range g.dockFiles {
			f.state.SoftWrap = wrap
			f.state.Refresh()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		g.openPalette()
	})
	// Set the initial palette and follow a toggle without rebuilding the shell:
	// the package roles and Palette tokens resolve as the theme paints, and the
	// Dynamic children (nav, toolbar, page, overlays) read the theme signal.
	theme.Apply(g.palette())
	g.applyWindowBackground()
	ui.DynamicOn(func() bool { return g.light.Get() }, func(bool) {
		theme.Apply(g.palette())
		g.applyWindowBackground()
	})
	// The frame itself follows the page's mode: the gallery shell around most
	// pages, or the page's own window frame when it carries one. Immersive
	// changes only at the boundary, so moving among gallery pages still
	// rebuilds just the content.
	ui.Dynamic(func() {
		if g.immersive.Get() {
			g.drawStudioWindow()
		} else {
			g.drawShell()
		}
	})
}

// drawShell builds the window frame and the window-level overlays once. The
// frame's own colors are package roles, so a palette change repaints them; the
// slots that read theme.Of() live in Dynamic children and rebuild themselves.
func (g *gallery) drawShell() {
	props := vui.ShellProps{
		TitleBar: &vui.TitleBarProps{
			Mark:    vui.Icon("package"),
			Title:   "Vleny UI",
			Context: "组件画廊",
			Actions: func() {
				g.drawThemeToggle()
				ui.Show(ui.NewMemo(func() bool { return !g.narrow.Get() }), func() {
					vui.NavFoldButton(g.folded, "折叠导航栏", "展开导航栏")
				})
			},
		},
		Nav: func() {
			ui.Dynamic(func() {
				g.drawNav(g.folded.Get() || g.narrow.Get())
			})
		},
		Toolbar: func() {
			ui.Dynamic(func() { g.drawToolbar() })
		},
	}
	// The status band has no room at phone width.
	props.Status = func() {
		ui.Dynamic(func() {
			if !g.narrow.Get() {
				g.drawStatus()
			}
		})
	}
	vui.Shell(props, func() {
		ui.Dynamic(func() { g.drawPage() })
	})
	g.drawOverlays()
	vui.ToastViewport(vui.ToastViewportProps{CloseLabel: "关闭通知"})
}

// drawPage builds the header and body of the chosen page.
func (g *gallery) drawPage() {
	// Reading the request here makes a new request rebuild the page; the
	// sequence in it tells the block whether that request is still unserved.
	req := g.jump.Get()
	p := g.currentPage()
	var action func()
	if p.action != nil {
		action = func() { p.action(g) }
	}
	subtitle := p.subtitle
	narrow := g.narrow.Get()
	if narrow {
		// The guidance line and the primary action cannot share the header
		// at phone width; the action stays because it opens the palette.
		subtitle = ""
	}
	// A family page draws one component: the sidebar lists the family's
	// components, so stacking them all into the page would push every sample
	// after the first below the fold. A phone or a folded rail cannot offer the
	// components, so the page carries a picker of its own.
	folded := g.folded.Get() || narrow
	var part partDef
	if len(p.parts) > 0 {
		part = g.compactPart(p)
	}
	demoui.PageHeader(p.title, subtitle, action)
	if folded {
		// The rail lists families, not the components a family holds, so the
		// page offers them itself.
		g.drawPartBar(p)
	}
	// A key per page gives each one its own subtree, so switching pages starts
	// at the top instead of inheriting the last offset. A family page keys its
	// component too, so switching components also starts there.
	key := "page:" + p.id
	if len(p.parts) > 0 {
		key += "/" + part.id
	}
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Key(key)
	root.Children(func() {
		demoui.PageColumn(func() {
			if len(p.parts) == 0 {
				if p.draw != nil {
					p.draw(g)
				}
				g.drawRelated(p, p.id, nil)
				return
			}
			g.drawPart(part, req)
			g.drawRelated(p, part.id, &part)
		})
	})
}

// specimenPad is the inset around a sample. It is the gallery's presentation
// choice, not a kit metric: every control inside keeps its own size.
const specimenPad float32 = 16

// contentRoom is the width the compact layout leaves for a block inset by pad
// on each side, after the folded rail and the page padding.
func contentRoom(pad float32) float32 {
	w := ui.Current().Size().Peek().Width
	return w - vui.SidebarRailWidth - 2*vui.PageSidePadding - 2*pad
}

// sampleWidth caps a fixed-width control to the room inside a sample, so a
// wide field folds to the phone column instead of running past the sample's
// surface.
func sampleWidth(want float32) float32 {
	if !compact() {
		return want
	}
	if avail := contentRoom(specimenPad); want > avail {
		return avail
	}
	return want
}

// specimen sets a sample on the page's quiet surface, so one component reads
// as one block without a stroke. Surface sits above the canvas and below the
// raised cards some samples already draw.
func specimen(body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(specimenPad),
		s.Radius(theme.RadiusLG), s.Background(theme.Surface)).Children(body)
}

// drawPart draws one component: its title and note, then the sample, and
// scrolls it into view for an unserved request naming it.
func (g *gallery) drawPart(part partDef, req scrollRequest) {
	block := ui.Column().Style(s.Width(s.Fill))
	if req.id == part.id && req.seq != g.jumpServed {
		block.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
		g.jumpServed = req.seq
	}
	block.Children(func() {
		demoui.Section(part.label, part.note, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
				if part.plain {
					part.body(g)
				} else {
					specimen(func() { part.body(g) })
				}
				g.playground(part.id)
			})
		})
	})
}

// compactPart returns the component a one-part family page draws: the one the
// page's picker holds, or the family's first when a link or a sidebar row moved
// to another family.
func (g *gallery) compactPart(p pageDef) partDef {
	want := g.part.Get()
	for _, part := range p.parts {
		if part.id == want {
			return part
		}
	}
	return p.parts[0]
}

// drawPartBar is the one-part page's component picker, drawn when the
// navigation is a rail. The rail lists families, not the components a family
// holds, so the page offers them itself; the bar sits above the page's scroll,
// so the choice stays in reach while the component scrolls under it.
func (g *gallery) drawPartBar(p pageDef) {
	if len(p.parts) < 2 {
		// A family with one component has nothing to pick.
		return
	}
	options := make([]vui.SelectOption[string], len(p.parts))
	for i, part := range p.parts {
		options[i] = vui.SelectOption[string]{Value: part.id, Label: part.label}
	}
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, vui.PageSidePadding, 8, vui.PageSidePadding)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			demoui.InlineLabel("组件")
			vui.Select(g.part, options, vui.SelectProps{Placeholder: "选择组件"}).
				Label("选择组件").
				Style(s.Grow(1)).
				Key("compact-part:" + p.id)
		})
	})
}

// drawNav builds the sidebar: a search field, one section per family and one
// row per component. A page without components is a row of its own. A query
// narrows the pane to the rows matching it. A folded pane is a rail, so it
// leaves out the search field and the section headings the rows no longer
// show. folded is the effective flag: the user's choice or the narrow window's
// fold.
func (g *gallery) drawNav(folded bool) {
	nav := vui.NavPane(g.page, vui.NavPaneProps{Label: "组件导航", Folded: folded})
	nav.Root.Children(func() {
		if folded {
			for _, p := range pages {
				g.navRow(nav, p.id, p.label, p.icon)
			}
			return
		}
		vui.SearchField(g.navQuery, vui.SearchFieldProps{
			Placeholder: "搜索组件",
			Label:       "搜索组件",
		}).Style(s.Width(s.Fill))
		ui.Dynamic(func() {
			if results := searchNav(g.navQuery.Get()); results != nil {
				g.drawNavResults(nav, results)
				return
			}
			g.drawSectionActions()
			for _, p := range pages {
				if len(p.parts) == 0 {
					g.navRow(nav, p.id, p.label, p.icon)
					continue
				}
				nav.Section(p.label, g.open[p.id], func() {
					for _, part := range p.parts {
						g.navRow(nav, part.id, part.label, part.icon)
					}
				})
			}
		})
	})
}

// drawSectionActions puts the bulk toggles under the search field: every
// family opens or closes at once. An action with nothing left to do stays
// disabled, so the row shows at a glance which way the pane already is. The
// buttons write the section signals directly, the same ones MyGo writes.
func (g *gallery) drawSectionActions() {
	anyClosed, anyOpen := false, false
	for _, p := range pages {
		open := g.open[p.id]
		if open == nil {
			continue
		}
		if open.Get() {
			anyOpen = true
		} else {
			anyClosed = true
		}
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Padding(2, 0, 2, 0), s.Align(s.Center)).Children(func() {
		vui.SmallGhostButton("全部展开").Disabled(!anyClosed).OnClick(g.expandAll)
		vui.SmallGhostButton("全部折叠").Disabled(!anyOpen).OnClick(g.collapseAll)
	})
}

// drawNavResults draws the ranked matches, each family open without a toggle:
// a search should not hide its hits behind a section the user has to open. The
// ranking, the loose matching and the associated words live in search.go.
func (g *gallery) drawNavResults(nav *vui.NavPaneParts, results []navResult) {
	if len(results) == 0 {
		ui.Box().Style(s.Padding(vui.NavPanePadding)).Children(func() {
			vui.Hint("没有匹配的组件")
		})
		return
	}
	for _, r := range results {
		p := pages[r.page]
		if len(r.parts) == 0 {
			g.navRow(nav, p.id, p.label, p.icon)
			continue
		}
		nav.Section(p.label, nil, func() {
			for _, j := range r.parts {
				g.navRow(nav, p.parts[j].id, p.parts[j].label, p.parts[j].icon)
			}
		})
	}
}

// navRow is one sidebar row. MyGo's SidebarItem writes the row's ID into the
// pane's selected signal; Item returns that row, so a click handler here
// replaces that write rather than running beside it. The handler therefore
// makes the same write itself: a part is chosen directly and scrolled to, and
// a folded family row is chosen as the family so the rail keeps a highlighted
// row. Choosing the row already shown still scrolls back to its block. The
// pane supplies the selected signal and the folded flag to the row.
func (g *gallery) navRow(nav *vui.NavPaneParts, id, label, icon string) {
	row := nav.Item(id, label, vui.NavItemProps{Icon: vui.Icon(icon)})
	row.OnClick(func() {
		g.page.Set(id)
		if _, part := selection(id); part != nil {
			g.part.Set(part.id)
			g.requestScroll(part.id)
		}
	})
}

// drawToolbar builds the command band above the page. Its controls stay 32
// high, as the band expects.
func (g *gallery) drawToolbar() {
	c := ui.Current()
	bar := c.TitleBar().Get()
	vui.Toolbar(vui.ToolbarProps{Label: "画廊工具栏"}, func() {
		// A browser window has no title bar to hold the fold button, so the
		// toolbar carries it. The compact layout has no room to unfold into,
		// so it offers no toggle.
		if bar.Height == 0 && !g.narrow.Get() {
			vui.NavFoldButton(g.folded, "折叠导航栏", "展开导航栏")
		}
		vui.SecondaryButton("命令面板").OnClick(g.openPalette)
		if g.narrow.Get() {
			// Phone width keeps the one action that reaches every page; the
			// other entries would push it out of the band.
			return
		}
		vui.SecondaryButton("通知").OnClick(func() {
			c.AddToast(ui.Toast{
				Title:       "已保存",
				Description: "这是一条四秒后关闭的演示通知。",
				Type:        "success",
				Timeout:     4 * time.Second,
			})
		})
		vui.ColumnRule()
		vui.GhostButton("更多").OnClick(func() {
			g.lastAction.Set("工具栏的更多动作")
		})
		ui.Box().Style(s.Grow(1))
		vui.Hint(selectedLabel(g.page.Get()))
	})
}

// drawStatus builds the bottom band with the current page and the shortcut.
func (g *gallery) drawStatus() {
	vui.StatusBar(vui.StatusBarProps{Label: "窗口状态"}, func() {
		vui.StatusLeading(func() {
			vui.StatusItem("Vleny UI", vui.StatusItemProps{Tooltip: "组件画廊"})
			p, part := selection(g.page.Get())
			vui.StatusItem(p.title, vui.StatusItemProps{})
			if part != nil {
				vui.StatusItem(part.label, vui.StatusItemProps{})
			}
		})
		vui.StatusTrailing(func() {
			vui.StatusItem(shortcutLabel()+" K", vui.StatusItemProps{
				Icon:    vui.Icon("terminal"),
				Tooltip: "打开命令面板",
			})
			vui.StatusItem("MyGo", vui.StatusItemProps{Tone: vui.ToneSuccess, Tooltip: "底层框架"})
		})
	})
}

// drawOverlays builds every window-level overlay once. Each one stays closed
// until its page sets the flag.
func (g *gallery) drawOverlays() {
	ui.Dynamic(func() { g.drawDemoDialog() })
	vui.Confirm(g.confirmOpen, vui.ConfirmProps{
		Title:        "删除项目？",
		Description:  "此操作无法撤销。",
		ConfirmLabel: "删除",
		CancelLabel:  "取消",
		Danger:       true,
	}, func() {
		g.confirmResult.Set("确认框返回 true：项目已删除。")
	})
	ui.Dynamic(func() { g.drawDemoDrawer() })
	// Called while closed too: the palette leaves with an animation, and the
	// overlay it draws while leaving lives in this call.
	ui.Dynamic(func() { g.drawCommandPalette() })
}

// drawCommandPalette builds the palette with the commands of the current
// width class.
func (g *gallery) drawCommandPalette() {
	vui.CommandPalette(g.paletteOpen, vui.CommandPaletteProps{
		Label:       "命令面板",
		InputLabel:  "搜索命令",
		Placeholder: "输入页面或命令名",
		EmptyText:   "没有匹配的命令",
		Query:       g.paletteQuery,
		Cursor:      g.paletteCursor,
		Commands:    g.commands(),
		Footer: func() {
			ui.Text("↑↓ 选择 · Enter 运行 · Esc 关闭").Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(theme.TextTertiary), s.SingleLine(true))
		},
	}, func(id string) {
		g.runCommand(id)
	})
}

// drawDemoDialog builds the dialog the overlays page and its bench share. Its
// frame and copy follow the bench, so opening it from either place shows the
// same panel and adjusting the bench's parameters updates it live.
func (g *gallery) drawDemoDialog() {
	p := &g.play
	props := vui.DialogProps{
		Title:  p.dialogTitle.Get(),
		Width:  dialogWidthDIP[clampInt(p.dialogWidth.Get(), 0, len(dialogWidthDIP)-1)],
		Danger: p.dialogDanger.Get(),
	}
	if p.dialogDesc.Get() {
		props.Description = "对话框演示：按 Escape 或点击遮罩关闭。"
	}
	if maxHeight := p.dialogMaxHeightF.Get(); maxHeight > 0 {
		props.MaxHeight = float32(maxHeight)
	}
	if p.dialogFooter.Get() {
		props.Primary = vui.DialogButton{Label: "保存", OnClick: func() {
			g.lastAction.Set("对话框已保存")
		}}
		if p.dialogSecondary.Get() {
			props.Secondary = vui.DialogButton{Label: "稍后再说"}
		}
		props.Close = vui.DialogButton{Label: "取消"}
	}
	vui.Dialog(p.dialogOpen, props, func() {
		vui.DialogSection("字段", func() {
			vui.Field(vui.FieldProps{Label: "名称", Description: "显示在标题栏"}, func() {
				vui.Input(g.name, vui.InputProps{Placeholder: "输入名称"})
			})
		})
	})
}

// drawDemoDrawer builds the drawer the overlays page and its bench share, with
// the bench choosing its edge and size.
func (g *gallery) drawDemoDrawer() {
	p := &g.play
	vui.Drawer(p.drawerOpen, vui.DrawerProps{
		Side:        drawerSideOf(p.drawerSide.Get()),
		Size:        float32(p.drawerSize.Get()),
		Title:       "检查器",
		Description: "抽屉复用对话框的遮罩、焦点与 Escape。",
		Footer: func() {
			vui.SecondaryButton("关闭").OnClick(func() {
				p.drawerOpen.Set(false)
			})
		},
	}, func() {
		vui.Field(vui.FieldProps{Label: "名称", Description: "抽屉里的表单"}, func() {
			vui.Input(g.name, vui.InputProps{Placeholder: "输入名称"})
		})
		demoui.NoteLine("抽屉整块滑入，内侧收圆角；正文过长时在页头与页脚之间滚动。")
	})
}

// commands lists every component plus the window actions for the palette.
// The compact layout has no room to unfold into, so it leaves out the toggle.
// The list is built once per width class: it is the same strings every frame,
// and the palette asks for it on every frame of a scroll.
func (g *gallery) commands() []vui.Command {
	narrow := g.narrow.Get()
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
func (g *gallery) runCommand(id string) {
	switch {
	case strings.HasPrefix(id, "page:"):
		g.selectPage(strings.TrimPrefix(id, "page:"))
	case id == "toggle-nav":
		g.folded.Set(!g.folded.Peek())
	case id == "toast":
		ui.Current().AddToast(ui.Toast{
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
