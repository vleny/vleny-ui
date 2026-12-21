package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// studioFile is one file of the dock page's workspace: the text as it was
// opened, and the editor state that edits it across frames. A state outlives
// its tab, so closing and reopening a file keeps its carets and folds.
type studioFile struct {
	id   string
	name string
	icon string
	// original is the buffer as it was opened, which DiffBase marks changes
	// against.
	original *editor.Buffer
	state    *editor.State
}

// studioSources are the workspace's files. The text is small, but the editor
// is the real one: highlighting, folding, finding and completion all work.
var studioSources = []struct {
	name, icon, text string
}{
	{"main.go", "file-check", `package main

import (
	"fmt"
	"log"
	"net/http"
)

// main starts the workspace's little HTTP server.
func main() {
	http.HandleFunc("/", index)
	http.HandleFunc("/health", health)
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func index(w http.ResponseWriter, r *http.Request) {
	// TODO 接入真实的页面渲染
	fmt.Fprintln(w, "hello from the workspace")
}
`},
	{"server.go", "file", `package main

import (
	"encoding/json"
	"net/http"
)

// health answers the probe the deployment asks for.
func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// routes lists the endpoints of this workspace.
func routes() []string {
	return []string{"/", "/health"}
}
`},
	{"theme.css", "file", `:root {
  --surface: #17181c;
  --text: #e6e7ea;
  --accent: #4f8cff;
}

.workspace {
  display: grid;
  grid-template-columns: 240px 1fr;
  gap: 12px;
  color: var(--text);
}

.workspace > aside {
  background: var(--surface);
  border-right: 1px solid var(--accent);
}
`},
	{"package.json", "file", `{
  "name": "workspace",
  "private": true,
  "scripts": {
    "dev": "go run ./cmd/app",
    "test": "go test ./..."
  }
}
`},
	{"go.mod", "file", `module example.com/workspace

go 1.27
`},
	{"README.md", "book-open", `# 轻量工作区

这是一份停靠布局的示例工作区：左侧是文件树，中间是编辑器，底部是终端。

## 可以试试

- 拖动标签换位，拖到正文边缘就地分栏
- 双击标签只显示该分组，再次双击还原
- 把标签拖出窗口，它会在新窗口打开
- 点击左侧的图标切换工具面板
- 右侧大纲是浮层，指针移开就收回

## 快捷键

- Ctrl+F 在文件中查找
- Ctrl+Space 打开补全
`},
}

// newStudioFiles builds the workspace's files and their editor states, in the
// order the explorer lists them.
func newStudioFiles() (map[string]*studioFile, []string) {
	files := make(map[string]*studioFile, len(studioSources))
	order := make([]string, 0, len(studioSources))
	for _, src := range studioSources {
		files[src.name] = newStudioFile(src.name, src.icon, src.text)
		order = append(order, src.name)
	}
	return files, order
}

// newStudioFile makes one file's buffers and editor state. Completion and
// hover are the workspace's own: words of the file, and a count of them.
func newStudioFile(name, icon, text string) *studioFile {
	original := editor.NewBuffer(text)
	buf := editor.NewBuffer(text)
	lang := editor.LanguageFor(name)
	original.SetLanguage(lang)
	buf.SetLanguage(lang)
	f := &studioFile{id: name, name: name, icon: icon, original: original}
	st := &editor.State{
		Buffer:          buf,
		DiffBase:        original,
		WrapGuides:      []int{100},
		KeepScrollbars:  true,
		KeepFoldMarkers: true,
		BracketColors:   true,
		Label:           name,
	}
	st.OnCompletion = func(r editor.CompletionRequest) {
		st.ShowCompletions(r.Offset-len(r.Prefix), studioCompletions(buf, r.Prefix))
	}
	st.OnHover = func(r editor.HoverRequest) {
		word, start, end := studioWordAt(buf, r.Offset)
		if word == "" {
			return
		}
		st.ShowHover(start, end, fmt.Sprintf("%s · 出现 %d 次", word, strings.Count(buf.String(), word)), nil)
	}
	f.state = st
	return f
}

// studioCompletions completes a prefix with the words of the file, its
// language's keywords, and two Go snippets.
func studioCompletions(b *editor.Buffer, prefix string) []editor.Completion {
	seen := map[string]bool{}
	var out []editor.Completion
	words := strings.FieldsFunc(b.String(), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_'
	})
	for _, w := range words {
		if len(w) < 3 || seen[w] || w == prefix {
			continue
		}
		seen[w] = true
		out = append(out, editor.Completion{Label: w, Kind: editor.CompletionText, Detail: "工作区"})
	}
	if l := b.Language(); l != nil {
		for _, k := range []string{"func", "return", "import", "package", "const", "struct", "interface", "type", "range"} {
			if !seen[k] {
				out = append(out, editor.Completion{Label: k, Kind: editor.CompletionKeyword, Detail: "关键字"})
			}
		}
		if l.Name == "Go" {
			out = append(out, studioGoSnippets...)
		}
	}
	slices.SortFunc(out, func(a, b editor.Completion) int { return strings.Compare(a.Label, b.Label) })
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}

// studioGoSnippets are parsed once and shared by every file's completions.
var studioGoSnippets = []editor.Completion{
	studioSnippet("funcdef", "func ${1:name}(${2:args}) ${3:error} {\n\t$0\n}"),
	studioSnippet("forrange", "for ${1:index}, ${2:value} := range ${3:items} {\n\t$0\n}"),
}

func studioSnippet(label, source string) editor.Completion {
	snip, err := editor.ParseSnippet(source)
	if err != nil {
		panic(err)
	}
	return editor.Completion{Label: label, Kind: editor.CompletionSnippet, Detail: "代码片段 · Tab 切换字段", Snippet: snip}
}

// studioWordAt returns the word around offset and the range it covers.
func studioWordAt(b *editor.Buffer, off int) (string, int, int) {
	p := b.Pos(off)
	line := b.Line(p.Line)
	isWord := func(r byte) bool {
		return r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
	}
	a, z := p.Col, p.Col
	for a > 0 && isWord(line[a-1]) {
		a--
	}
	for z < len(line) && isWord(line[z]) {
		z++
	}
	start := off - (p.Col - a)
	return line[a:z], start, start + z - a
}

// studioDiagnostics marks TODO and FIXME comments, as an analyzer would.
func studioDiagnostics(b *editor.Buffer) []editor.Diagnostic {
	marks := []struct {
		word     string
		severity editor.Severity
		message  string
	}{
		{"FIXME", editor.SeverityError, "需要修复"},
		{"TODO", editor.SeverityWarning, "待办"},
	}
	var out []editor.Diagnostic
	for i := 0; i < b.LineCount(); i++ {
		line := b.Line(i)
		for _, mark := range marks {
			from := 0
			for {
				at := strings.Index(line[from:], mark.word)
				if at < 0 {
					break
				}
				at += from
				start := b.Offset(editor.Pos{Line: i, Col: at})
				out = append(out, editor.Diagnostic{
					Start: start, End: start + len(mark.word),
					Severity: mark.severity,
					Message:  mark.message + "：" + strings.TrimSpace(line[at+len(mark.word):]),
					Source:   "示例",
				})
				from = at + len(mark.word)
			}
		}
	}
	return out
}

// drawStudioWindow is the workspace's own window frame: a product title band
// with the window controls, then the menu bar, dock and status band. It is
// the frame the gallery shows for an immersive page, instead of its own title
// bar, navigation and toolbar.
func (g *gallery) drawStudioWindow() {
	p := g.currentPage()
	bar := ui.Current().TitleBar()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// The band is drawn from the window's metrics, which a headless
		// render learns after the view is built; following them here also
		// drops the band in full screen and brings it back.
		ui.Dynamic(func() {
			if bar.Get().Height == 0 {
				return
			}
			context := "workspace"
			if f := g.studioCurrentFile(); f != nil {
				context = f.name
			}
			vui.TitleBar(vui.TitleBarProps{
				Mark:    vui.Icon("code"),
				Title:   "轻量工作区",
				Context: context,
				Actions: func() {
					studioBarIcon("search", "命令面板", g.openPalette)
					g.drawThemeToggle()
				},
			})
		})
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			if p.draw != nil {
				p.draw(g)
			}
		})
	})
}

// drawStudio is the workspace's window body: its menu bar, the dock that takes
// the rest, and its status band.
func (g *gallery) drawStudio() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Canvas)).Children(func() {
		g.drawStudioBar()
		ui.Dynamic(func() {
			// The reset command replaces the tree; this Dynamic draws the new
			// one without rebuilding the page around it.
			g.dockRevision.Get()
			vui.Dock(g.dockLayout, g.galleryDockProps(g.dockLayout))
		})
		g.drawStudioStatus()
	})
}

// drawStudioBar is the workspace's menu bar: its menus, the workbench it has
// open, and the commands that restart it.
func (g *gallery) drawStudioBar() {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(34), s.NoShrink(true), s.Padding(0, 8), s.Gap(2),
		s.Align(s.Center), s.Background(theme.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.Border),
	).Children(func() {
		studioBarIcon("arrow-left", "返回画廊", func() { g.page.Set("overview") })
		ui.Box().Style(s.Width(4))
		ui.Dynamic(func() { g.drawStudioMenus() })
		ui.Box().Style(s.Grow(1))
		studioBarIcon("refresh-cw", "重置布局", g.resetStudioLayout)
		studioBarIcon("external-link", "第二个窗口", g.showDockWindow)
	})
}

// drawStudioMenus is the menu bar's three menus. Reading the options keeps
// their check marks in step with the settings tab and the title band.
func (g *gallery) drawStudioMenus() {
	g.dockWrap.Get()
	g.light.Get()
	studioMenu(g.dockMenus["file"], "文件", g.studioFileMenu())
	studioMenu(g.dockMenus["view"], "视图", g.studioViewMenu())
	studioMenu(g.dockMenus["go"], "转到", g.studioGoMenu())
}

// studioMenu is one text trigger of the menu bar; the base closes the menu
// when a row is chosen.
func studioMenu(open *ui.Signal[bool], label string, items []vui.MenuItemProps) {
	vui.StyleButton(vui.Menu(open, items, nil), label, vui.ButtonProps{
		Variant: vui.Text,
		Size:    vui.Small,
	}).Style(s.PaddingX(9), s.TextColor(theme.TextPrimary))
}

// studioBarIcon is one command of the menu bar, as an icon button.
func studioBarIcon(icon, title string, onClick func()) {
	vui.ActionIcon(vui.Icon(icon), vui.ActionIconProps{Size: vui.Small, Title: title}).OnClick(onClick)
}

// studioFileMenu is the File menu: the files the workspace opens readily,
// saving and closing the file in front, and the way back to the gallery.
func (g *gallery) studioFileMenu() []vui.MenuItemProps {
	return []vui.MenuItemProps{
		{Label: "打开 main.go", Icon: vui.Icon("file-check"), Action: func() { g.openStudioFile("main.go", -1) }},
		{Label: "打开 README.md", Icon: vui.Icon("book-open"), Action: func() { g.openStudioFile("README.md", -1) }},
		{Separator: true},
		{Label: "保存当前文件", Icon: vui.Icon("save"), Action: g.saveStudioFile},
		{Label: "关闭当前文件", Icon: vui.Icon("x"), Action: g.closeStudioFile},
		{Separator: true},
		{Label: "返回画廊", Icon: vui.Icon("arrow-left"), Action: func() { g.page.Set("overview") }},
	}
}

// studioViewMenu is the View menu: the tool panels, the commands that restart
// the workspace, and its two options.
func (g *gallery) studioViewMenu() []vui.MenuItemProps {
	return []vui.MenuItemProps{
		{Label: "资源管理器", Icon: vui.Icon("files"), Action: func() { g.openStudioPanel("explorer") }},
		{Label: "搜索", Icon: vui.Icon("search"), Action: func() { g.openStudioPanel("search") }},
		{Label: "源代码管理", Icon: vui.Icon("git-branch"), Action: func() { g.openStudioPanel("source") }},
		{Label: "扩展", Icon: vui.Icon("puzzle"), Action: func() { g.openStudioPanel("extensions") }},
		{Label: "大纲", Icon: vui.Icon("panel-right"), Action: func() { g.openStudioPanel("outline") }},
		{Label: "问题", Icon: vui.Icon("circle-alert"), Action: func() { g.openStudioPanel("problems") }},
		{Separator: true},
		{Label: "重置布局", Icon: vui.Icon("refresh-cw"), Action: g.resetStudioLayout},
		{Label: "第二个窗口", Icon: vui.Icon("external-link"), Action: g.showDockWindow},
		{Separator: true},
		{Label: "软换行", Checkbox: true, Checked: g.dockWrap.Peek(), Action: func() { g.dockWrap.Set(!g.dockWrap.Peek()) }},
		{Label: "浅色主题", Checkbox: true, Checked: g.light.Peek(), Action: func() { g.light.Set(!g.light.Peek()) }},
	}
}

// studioGoMenu is the Go menu: every file of the workspace, in explorer order.
func (g *gallery) studioGoMenu() []vui.MenuItemProps {
	items := make([]vui.MenuItemProps, 0, len(g.dockFileOrder))
	for _, id := range g.dockFileOrder {
		f := g.dockFiles[id]
		items = append(items, vui.MenuItemProps{Label: id, Icon: vui.Icon(f.icon), Action: func() { g.openStudioFile(id, -1) }})
	}
	return items
}

// openStudioPanel shows a tool panel or a panel tab wherever the layout holds
// it: a closed edge group opens its panel, a tree tabset chooses the tab.
func (g *gallery) openStudioPanel(id string) {
	vui.DockShow(g.dockLayout, id)
}

// closeStudioFile closes the editor tabset's chosen file, leaving a pinned
// settings tab and the other tools alone.
func (g *gallery) closeStudioFile() {
	n := studioTabset(g.dockLayout.Root, "editor")
	if n == nil || len(n.Tabs) == 0 {
		return
	}
	i := n.Selected
	if i < 0 || i >= len(n.Tabs) {
		i = 0
	}
	id := n.Tabs[i].ID
	if g.dockFiles[id] == nil {
		return
	}
	if g.dockTreeSel.Peek() == id {
		g.dockTreeSel.Set("")
	}
	vui.DockRemoveTab(g.dockLayout, id)
}

// resetStudioLayout puts the workspace back to its first tree.
func (g *gallery) resetStudioLayout() {
	g.dockLayout = galleryDock()
	// The new tree selects main.go; the tree's choice follows it so a row
	// clicked again still opens its file.
	g.dockTreeSel.Set("main.go")
	g.dockActive.Set("main.go")
	g.dockRevision.Update(func(n int) int { return n + 1 })
}

// showDockWindow opens the workspace's second window, or raises it.
func (g *gallery) showDockWindow() {
	if g.dockWindow != nil {
		g.dockWindow.Show()
		return
	}
	openDockWindow(g)
}

// drawStudioStatus is the workspace's status band: the branch and the problems
// the demo found at the leading edge, the caret and language of the file in
// front at the trailing edge. It uses the kit's band, so the workspace keeps
// the same frame as every other window.
func (g *gallery) drawStudioStatus() {
	vui.StatusBar(vui.StatusBarProps{Label: "工作区状态"}, func() {
		vui.StatusLeading(func() {
			vui.StatusItem("main", vui.StatusItemProps{Icon: vui.Icon("git-branch"), Tooltip: "当前分支"})
			vui.StatusItem(func() string {
				n := 0
				for _, id := range g.dockFileOrder {
					f := g.dockFiles[id]
					f.state.Version()
					n += len(studioDiagnostics(f.state.Buffer))
				}
				return fmt.Sprintf("%d 个问题", n)
			}, vui.StatusItemProps{Icon: vui.Icon("circle-alert")})
		})
		vui.StatusTrailing(func() {
			ui.Dynamic(func() {
				f := g.studioCurrentFile()
				if f == nil {
					vui.StatusItem("就绪", vui.StatusItemProps{})
					return
				}
				st := f.state
				vui.StatusItem(func() string {
					st.Version()
					p := st.CursorPos()
					return fmt.Sprintf("行 %d，列 %d", p.Line+1, p.Col+1)
				}, vui.StatusItemProps{})
				vui.StatusItem(func() string {
					st.Version()
					return fmt.Sprintf("%d 行", st.Buffer.LineCount())
				}, vui.StatusItemProps{})
				vui.StatusItem("缩进: 4", vui.StatusItemProps{})
				vui.StatusItem("UTF-8", vui.StatusItemProps{})
				vui.StatusItem(func() string {
					if l := st.Buffer.Language(); l != nil {
						return l.Name
					}
					return "纯文本"
				}, vui.StatusItemProps{})
				vui.StatusItem(f.name, vui.StatusItemProps{})
			})
		})
	})
}

// studioCurrentFile is the file the status and outline describe: the active
// file, or the editor tabset's chosen file when another host is active.
func (g *gallery) studioCurrentFile() *studioFile {
	if f := g.dockFiles[g.dockActive.Get()]; f != nil {
		return f
	}
	n := studioTabset(g.dockLayout.Root, "editor")
	if n == nil || len(n.Tabs) == 0 {
		return nil
	}
	i := n.Selected
	if i < 0 || i >= len(n.Tabs) {
		i = 0
	}
	return g.dockFiles[n.Tabs[i].ID]
}

// studioFocused follows the chosen tab of a host, so the tree, the status band
// and the outline name the file in front. A file in the second window is not
// a file of this layout, so the tree keeps its row there; opening it would
// add a second tab for the same file and pull the focus back.
func (g *gallery) studioFocused(tab vui.DockTab) {
	g.dockActive.Set(tab.ID)
	if _, ok := g.dockFiles[tab.ID]; !ok || g.dockTreeSel.Peek() == tab.ID {
		return
	}
	if studioTabHosted(g.dockLayout, tab.ID) {
		g.dockTreeSel.Set(tab.ID)
	}
}

// studioTabHosted reports whether the layout holds the tab with id anywhere:
// the split tree, an edge group, or a floating panel.
func studioTabHosted(l *vui.DockLayout, id string) bool {
	if l == nil {
		return false
	}
	var walk func(*vui.DockNode) bool
	walk = func(n *vui.DockNode) bool {
		if n == nil {
			return false
		}
		if n.Type == vui.DockSplitNode {
			return walk(n.First) || walk(n.Second)
		}
		for _, t := range n.Tabs {
			if t.ID == id {
				return true
			}
		}
		return false
	}
	if walk(l.Root) {
		return true
	}
	for i := range l.Borders {
		b := &l.Borders[i]
		for _, t := range b.Tabs {
			if t.ID == id {
				return true
			}
		}
		for j := range b.Groups {
			for _, t := range b.Groups[j].Tabs {
				if t.ID == id {
					return true
				}
			}
		}
	}
	for i := range l.Floating {
		for _, t := range l.Floating[i].Tabs {
			if t.ID == id {
				return true
			}
		}
	}
	return false
}

// studioTabTrailing marks a file tab with a dot while its buffer has edits
// that are not saved.
func (g *gallery) studioTabTrailing(tab vui.DockTab) {
	f := g.dockFiles[tab.ID]
	if f == nil {
		return
	}
	ui.Show(func() bool {
		f.state.Version()
		return f.state.Buffer.Modified()
	}, func() {
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(theme.Primary), s.NoShrink(true))
	})
}

// studioHeaderActions draws the workspace's own command at the end of the
// editor strip: saving the chosen file clears its mark and its diff bars.
func (g *gallery) studioHeaderActions(target vui.DockDropTarget) {
	if target.Node == nil || target.Node.ID != "editor" {
		return
	}
	vui.ActionIcon(vui.Icon("save"), vui.ActionIconProps{Size: vui.Small, Title: "保存当前文件"}).OnClick(func() {
		g.saveStudioFile()
	})
}

// saveStudioFile marks the editor tabset's chosen file saved, and takes its
// text as the version the gutter's change bars compare against.
func (g *gallery) saveStudioFile() {
	n := studioTabset(g.dockLayout.Root, "editor")
	if n == nil || len(n.Tabs) == 0 {
		return
	}
	i := n.Selected
	if i < 0 || i >= len(n.Tabs) {
		i = 0
	}
	f := g.dockFiles[n.Tabs[i].ID]
	if f == nil {
		return
	}
	text := f.state.Buffer.String()
	f.state.Buffer.MarkSaved()
	f.original.Reset(text)
	f.state.Refresh()
	// The tab strip and the change bars are built with the file, so a save
	// makes the dock build again once the mark is gone.
	g.dockRevision.Update(func(n int) int { return n + 1 })
}

// openStudioFile shows the file with id, adding it to the editor tabset when
// the layout does not have it yet, and puts the caret on line when line is
// not negative.
func (g *gallery) openStudioFile(id string, line int) {
	f := g.dockFiles[id]
	if f == nil {
		return
	}
	shown := vui.DockShow(g.dockLayout, id)
	if !shown {
		for _, layout := range g.dockWindows {
			if vui.DockShow(layout, id) {
				shown = true
				if w := g.windowOfDock(layout); w != nil {
					w.Focus()
				}
				break
			}
		}
	}
	if !shown {
		if n := studioTabset(g.dockLayout.Root, "editor"); n != nil {
			n.Tabs = append(n.Tabs, vui.DockTab{ID: f.id, Title: f.name, Icon: f.icon, Group: "editing"})
			vui.DockShow(g.dockLayout, id)
		}
	}
	if line >= 0 {
		f.state.GoTo(editor.Pos{Line: line})
	}
	if g.dockTreeSel.Peek() != id {
		g.dockTreeSel.Set(id)
	}
}

// studioTabset finds the tabset node with id in the tree.
func studioTabset(n *vui.DockNode, id string) *vui.DockNode {
	if n == nil {
		return nil
	}
	if n.Type == vui.DockSplitNode {
		if found := studioTabset(n.First, id); found != nil {
			return found
		}
		return studioTabset(n.Second, id)
	}
	if n.ID == id {
		return n
	}
	return nil
}

// studioEmpty fills a tabset whose last tab was closed. For the editor it
// offers a file to open; any other tabset asks for a tab dragged in.
func (g *gallery) studioEmpty(n *vui.DockNode) {
	file := n != nil && n.ID == "editor"
	title := "没有打开的标签"
	if file {
		title = "没有打开的文件"
	}
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(10),
		s.Align(s.Center), s.Justify(s.Center), s.Background(theme.SurfaceRaised),
	).Children(func() {
		ui.Icon(vui.Icon("code")).Style(s.Width(28), s.Height(28), s.TextColor(theme.TextSecondary)).AccessHidden(true)
		ui.Text(title).Style(
			s.FontSize(vui.BodySize), s.FixedLineHeight(vui.BodyLine),
			s.FontWeight(600), s.TextColor(theme.TextPrimary))
		if !file {
			demoui.NoteLine("把标签拖到这块空白上，它会加入这一组。")
			return
		}
		demoui.NoteLine("从左侧文件树打开一个文件，或从下面选一个。")
		ui.Row().Style(s.Gap(8), s.Justify(s.Center)).Children(func() {
			vui.SecondaryButton("打开 main.go").OnClick(func() { g.openStudioFile("main.go", -1) })
			vui.GhostButton("打开 README.md").OnClick(func() { g.openStudioFile("README.md", -1) })
		})
	})
}

// drawStudioTab draws one tab of the dock: a file, or one of the workspace's
// tool panels.
func (g *gallery) drawStudioTab(tab vui.DockTab) {
	if f := g.dockFiles[tab.ID]; f != nil {
		g.drawStudioFile(f)
		return
	}
	switch tab.ID {
	case "explorer":
		g.drawStudioExplorer()
	case "search":
		g.drawStudioSearch()
	case "source":
		g.drawStudioSource()
	case "extensions":
		g.drawStudioExtensions()
	case "outline":
		g.drawStudioOutline()
	case "settings":
		g.drawStudioSettings()
	case "terminal", "second/terminal":
		g.drawStudioTerminal()
	case "output":
		g.drawStudioOutput()
	case "problems":
		g.drawStudioProblems()
	case "debug":
		g.drawStudioDebug()
	case "second/welcome":
		g.drawStudioWelcome()
	default:
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(6), s.Background(theme.SurfaceRaised)).Children(func() {
			ui.Text(tab.Title).Style(
				s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine),
				s.TextColor(theme.TextPrimary))
			demoui.NoteLine("这个标签还没有内容。")
		})
	}
}

// studioMinimapWidth is the minimap's width beside the editor, matching the
// width the minimap lays its rows out for.
const studioMinimapWidth = 86

// drawStudioFile draws one file with MyGo's code editor and its minimap.
func (g *gallery) drawStudioFile(f *studioFile) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
		ui.Effect(func() {
			// The TODO and FIXME marks follow the text, as an analyzer's
			// diagnostics would.
			v := f.state.Version()
			ui.Untrack(func() struct{} {
				f.state.SetDiagnostics(v, studioDiagnostics(f.state.Buffer))
				return struct{}{}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			editor.View(f.state).Style(s.Grow(1), s.Height(s.Fill))
			editor.Minimap(f.state).Style(s.Width(studioMinimapWidth), s.Height(s.Fill))
		})
	})
}

// studioPanelHeader is one tool panel's title row, parted from the body by a
// rule.
func studioPanelHeader(title string, actions func()) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(34), s.NoShrink(true), s.Padding(0, 12), s.Gap(6),
		s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.Border),
	).Children(func() {
		ui.Text(title).Style(
			s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine),
			s.FontWeight(600), s.TextColor(theme.TextSecondary))
		ui.Box().Style(s.Grow(1))
		if actions != nil {
			actions()
		}
	})
}

// drawStudioExplorer is the file tree panel.
func (g *gallery) drawStudioExplorer() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.SurfaceRaised)).Children(func() {
		studioPanelHeader("资源管理器", nil)
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(4, 0)).Children(func() {
				vui.Tree(studioTree(), nil, nil, nil).
					Select(g.dockTreeSel).Expanded(g.dockTreeOpen).
					Label("工作区文件").Style(s.Width(s.Fill))
			})
		})
		ui.Column().Style(
			s.Width(s.Fill), s.NoShrink(true), s.Padding(8, 12), s.Gap(2),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(theme.Border),
		).Children(func() {
			demoui.NoteLine("单击文件在编辑器中打开，标签可以拖到任意位置。")
		})
	})
}

// studioTree is the workspace's file tree.
func studioTree() []vui.TreeItem {
	return []vui.TreeItem{
		{ID: "workspace", Label: "workspace", Icon: "folder-open", Children: []vui.TreeItem{
			{ID: "cmd", Label: "cmd", Icon: "folder", Children: []vui.TreeItem{
				{ID: "main.go", Label: "main.go", Icon: "file-check"},
				{ID: "server.go", Label: "server.go", Icon: "file"},
			}},
			{ID: "theme.css", Label: "theme.css", Icon: "file"},
			{ID: "package.json", Label: "package.json", Icon: "file"},
			{ID: "go.mod", Label: "go.mod", Icon: "file"},
			{ID: "README.md", Label: "README.md", Icon: "book-open"},
		}},
	}
}

// drawStudioSearch is the search panel: a query field over the matches of
// every file in the workspace.
func (g *gallery) drawStudioSearch() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.SurfaceRaised)).Children(func() {
		studioPanelHeader("搜索", nil)
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(12, 12, 8, 12)).Children(func() {
			vui.SearchField(g.dockSearch, vui.SearchFieldProps{
				Placeholder: "在工作区中搜索",
				Label:       "搜索工作区",
			}).Style(s.Width(s.Fill))
		})
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() { g.drawStudioSearchResults() })
		})
	})
}

// drawStudioSearchResults lists the matches of the query. Reading each
// file's version keeps the list in step with the edits.
func (g *gallery) drawStudioSearchResults() {
	hits := g.studioHits(g.dockSearch.Get())
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, 6, 8, 6)).Children(func() {
		if len(hits) == 0 {
			ui.Column().Style(s.Padding(8, 6)).Children(func() {
				demoui.NoteLine("没有匹配的结果。")
			})
			return
		}
		for _, hit := range hits {
			studioResultRow("file", hit.file.name+":"+strconv.Itoa(hit.line+1), hit.text, func() {
				g.openStudioFile(hit.file.id, hit.line)
			})
		}
	})
}

// studioHit is one line a search matched.
type studioHit struct {
	file *studioFile
	line int
	text string
}

// studioHits finds the first forty lines holding the query, ignoring case.
func (g *gallery) studioHits(query string) []studioHit {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	var out []studioHit
	for _, id := range g.dockFileOrder {
		f := g.dockFiles[id]
		f.state.Version()
		for i := 0; i < f.state.Buffer.LineCount(); i++ {
			line := f.state.Buffer.Line(i)
			if !strings.Contains(strings.ToLower(line), q) {
				continue
			}
			text := strings.TrimSpace(line)
			if runes := []rune(text); len(runes) > 90 {
				text = string(runes[:90]) + "…"
			}
			out = append(out, studioHit{file: f, line: i, text: text})
			if len(out) >= 40 {
				return out
			}
		}
	}
	return out
}

// studioResultRow is one clickable line of a tool panel.
func studioResultRow(icon, title, detail string, onClick func()) {
	row := ui.ButtonBase().Style(
		s.Width(s.Fill), s.NoShrink(true), s.Direction(s.Vertical), s.Align(s.Stretch),
		s.Padding(6, 10), s.Gap(2), s.Radius(theme.RadiusSM),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(theme.FillSubtle)),
	).OnClick(onClick)
	row.Label(title + " " + detail)
	row.Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Icon(vui.Icon(icon)).Style(s.Width(13), s.Height(13), s.TextColor(theme.TextSecondary), s.NoShrink(true)).AccessHidden(true)
			ui.Text(title).Style(
				s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine),
				s.TextColor(theme.TextPrimary), s.SingleLine(true))
		})
		ui.Text(detail).Style(
			s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine),
			s.TextColor(theme.TextSecondary), s.SingleLine(true))
	})
}

// drawStudioSource lists the files with edits that are not saved.
func (g *gallery) drawStudioSource() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.SurfaceRaised)).Children(func() {
		studioPanelHeader("源代码管理", nil)
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				changed := 0
				ui.Column().Style(s.Width(s.Fill), s.Padding(10, 8), s.Gap(2)).Children(func() {
					for _, id := range g.dockFileOrder {
						f := g.dockFiles[id]
						f.state.Version()
						if !f.state.Buffer.Modified() {
							continue
						}
						changed++
						studioResultRow("file", f.name, "M · 已修改", func() { g.openStudioFile(f.id, -1) })
					}
					if changed == 0 {
						demoui.NoteLine("没有未保存的更改。在编辑器里改动文字后，文件会出现在这里。")
					}
				})
			})
		})
	})
}

// drawStudioExtensions lists the workspace's tooling, as an extensions panel
// would.
func (g *gallery) drawStudioExtensions() {
	items := []struct{ name, note, icon string }{
		{"Go", "语法高亮、折叠与代码片段", "code"},
		{"Markdown", "标题与强调的高亮", "book-open"},
		{"主题", "跟随窗口的深色与浅色", "palette"},
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.SurfaceRaised)).Children(func() {
		studioPanelHeader("扩展", nil)
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(10, 8), s.Gap(2)).Children(func() {
				for _, item := range items {
					studioInfoRow(item.icon, item.name, item.note, "已安装")
				}
				ui.Column().Style(s.Padding(8, 2)).Children(func() {
					demoui.NoteLine("扩展列表是演示数据：停靠布局只提供面板，内容由调用方决定。")
				})
			})
		})
	})
}

// studioInfoRow is one quiet row of a tool panel.
func studioInfoRow(icon, title, detail, trailing string) {
	ui.Row().Style(
		s.Width(s.Fill), s.NoShrink(true), s.Padding(6, 10), s.Gap(8),
		s.Align(s.Center), s.Radius(theme.RadiusSM),
	).Children(func() {
		ui.Icon(vui.Icon(icon)).Style(s.Width(16), s.Height(16), s.TextColor(theme.TextSecondary), s.NoShrink(true)).AccessHidden(true)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine),
				s.TextColor(theme.TextPrimary), s.SingleLine(true))
			ui.Text(detail).Style(
				s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine),
				s.TextColor(theme.TextSecondary), s.SingleLine(true))
		})
		if trailing != "" {
			ui.Text(trailing).Style(
				s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine),
				s.TextColor(theme.TextSecondary), s.SingleLine(true), s.NoShrink(true))
		}
	})
}

// drawStudioOutline lists the symbols of the file in front; a click puts the
// caret on the symbol's line.
func (g *gallery) drawStudioOutline() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.SurfaceRaised)).Children(func() {
		studioPanelHeader("大纲", nil)
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				f := g.studioCurrentFile()
				if f == nil {
					ui.Column().Style(s.Padding(12)).Children(func() { demoui.NoteLine("没有打开的文件。") })
					return
				}
				f.state.Version()
				symbols := studioSymbols(f)
				ui.Column().Style(s.Width(s.Fill), s.Padding(10, 8), s.Gap(1)).Children(func() {
					if len(symbols) == 0 {
						demoui.NoteLine("这个文件没有可列出的符号。")
						return
					}
					for _, sym := range symbols {
						studioResultRow(sym.icon, sym.label, fmt.Sprintf("第 %d 行", sym.line+1), func() {
							g.openStudioFile(f.id, sym.line)
						})
					}
				})
			})
		})
	})
}

// studioSymbol is one symbol the outline lists.
type studioSymbol struct {
	label string
	line  int
	icon  string
}

// studioSymbols reads a file's top-level symbols from its lines, the way a
// lightweight outline does without a parser.
func studioSymbols(f *studioFile) []studioSymbol {
	lang := ""
	if l := f.state.Buffer.Language(); l != nil {
		lang = l.Name
	}
	var out []studioSymbol
	for i := 0; i < f.state.Buffer.LineCount() && len(out) < 40; i++ {
		trim := strings.TrimSpace(f.state.Buffer.Line(i))
		switch lang {
		case "Go":
			for _, kind := range []struct{ prefix, icon string }{
				{"func ", "code"},
				{"type ", "square"},
				{"const ", "bookmark"},
				{"var ", "bookmark"},
			} {
				if !strings.HasPrefix(trim, kind.prefix) {
					continue
				}
				name := strings.TrimSpace(trim[len(kind.prefix):])
				name = strings.TrimSuffix(name, "{")
				if strings.HasPrefix(name, "(") {
					if at := strings.Index(name, ")"); at >= 0 {
						name = strings.TrimSpace(name[at+1:])
					} else {
						// A grouped declaration ("const (", "var ("):
						// its members are not top-level symbols.
						name = ""
					}
				}
				if at := strings.IndexAny(name, "( "); at > 0 {
					name = name[:at]
				}
				if name != "" {
					out = append(out, studioSymbol{label: name, line: i, icon: kind.icon})
				}
				break
			}
		case "Markdown":
			if strings.HasPrefix(trim, "#") {
				if label := strings.TrimSpace(strings.TrimLeft(trim, "#")); label != "" {
					out = append(out, studioSymbol{label: label, line: i, icon: "book-open"})
				}
			}
		case "CSS":
			if strings.HasSuffix(trim, "{") && !strings.HasPrefix(trim, "@") {
				label := strings.TrimSpace(strings.TrimSuffix(trim, "{"))
				if label != "" {
					out = append(out, studioSymbol{label: label, line: i, icon: "square"})
				}
			}
		case "JSON":
			if strings.HasPrefix(f.state.Buffer.Line(i), "  \"") && strings.Contains(trim, ":") {
				label := strings.Trim(strings.SplitN(trim, ":", 2)[0], "\" ")
				if label != "" {
					out = append(out, studioSymbol{label: label, line: i, icon: "bookmark"})
				}
			}
		}
	}
	return out
}

// drawStudioSettings is the pinned settings tab: the options that apply to
// every editor of the workspace.
func (g *gallery) drawStudioSettings() {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.SurfaceRaised),
		s.Padding(28), s.Gap(16),
	).Children(func() {
		ui.Text("工作区设置").Style(
			s.FontSize(vui.PageTitleSize), s.FixedLineHeight(vui.PageTitleLine),
			s.FontWeight(600), s.TextColor(theme.TextPrimary))
		demoui.NoteLine("这些选项作用在这个示例工作区的所有编辑器上。")
		ui.Column().Style(
			s.Width(560), s.MaxWidth(s.Percent(100)), s.Gap(1),
			s.Background(theme.Surface), s.Radius(theme.RadiusMD),
			s.BorderWidth(1), s.BorderColor(theme.Border), s.Padding(4, 16),
		).Children(func() {
			studioSettingRow("软换行", "在编辑器的宽度处折行", "", func() {
				vui.Switch(g.dockWrap).Label("软换行").Style(s.NoShrink(true))
			})
			studioSettingRow("缩进", "Go 文件使用制表符", "空格: 4", nil)
			studioSettingRow("字号", "编辑器的默认等宽字体", "13 DIP", nil)
			studioSettingRow("主题", "跟随窗口的深色与浅色", "", nil)
		})
		demoui.NoteLine("Ctrl+F 在文件中查找，Ctrl+Space 打开补全，Tab 在代码片段里切换字段。")
	})
}

// studioSettingRow is one row of the settings tab: its name and description
// on the leading side, a control or a value on the trailing side.
func studioSettingRow(title, note, value string, control func()) {
	ui.Row().Style(
		s.Width(s.Fill), s.NoShrink(true), s.Padding(10, 0), s.Gap(16), s.Align(s.Center),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine),
				s.TextColor(theme.TextPrimary))
			ui.Text(note).Style(
				s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine),
				s.TextColor(theme.TextSecondary), s.SingleLine(true))
		})
		if control != nil {
			control()
			return
		}
		ui.Text(value).Style(
			s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine),
			s.TextColor(theme.TextSecondary), s.SingleLine(true))
	})
}

// drawStudioTerminal is the integrated terminal.
func (g *gallery) drawStudioTerminal() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.SurfaceRaised)).Children(func() {
		studioPanelHeader("终端", nil)
		studioLog(studioTerminalLines)
	})
}

// studioTerminalLines is the terminal's sample session.
var studioTerminalLines = []studioLogLine{
	{"$ go run ./cmd/app", studioLogPrompt},
	{"2026/12/10 10:30:00 工作区已启动", studioLogPlain},
	{"正在监听 http://localhost:8080", studioLogPlain},
	{"$ go test ./...", studioLogPrompt},
	{"ok  	example.com/workspace	0.42s", studioLogSuccess},
	{"$ ", studioLogPrompt},
}

// drawStudioOutput is the output panel.
func (g *gallery) drawStudioOutput() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.SurfaceRaised)).Children(func() {
		studioPanelHeader("输出", nil)
		studioLog([]studioLogLine{
			{"[10:30:01] 工作区已启动", studioLogPlain},
			{"[10:30:02] 正在监听 :8080", studioLogPlain},
			{"[10:30:04] GET / 200 3ms", studioLogSuccess},
			{"[10:30:11] GET /health 200 1ms", studioLogSuccess},
			{"[10:31:02] 文件已保存：main.go", studioLogPlain},
		})
	})
}

// drawStudioDebug is the debug console panel.
func (g *gallery) drawStudioDebug() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.SurfaceRaised)).Children(func() {
		studioPanelHeader("调试控制台", nil)
		studioLog([]studioLogLine{
			{"$ dlv debug ./cmd/app", studioLogPrompt},
			{"正在编译工作区…", studioLogPlain},
			{"已连接调试器，监听 :2345", studioLogSuccess},
			{"$ print(len(routes()))", studioLogPrompt},
			{"2", studioLogPlain},
		})
	})
}

// drawStudioProblems lists the TODO and FIXME marks of every file; a click
// opens the file on the line.
func (g *gallery) drawStudioProblems() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.SurfaceRaised)).Children(func() {
		studioPanelHeader("问题", nil)
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				var rows int
				ui.Column().Style(s.Width(s.Fill), s.Padding(10, 8), s.Gap(2)).Children(func() {
					for _, id := range g.dockFileOrder {
						f := g.dockFiles[id]
						f.state.Version()
						for _, d := range studioDiagnostics(f.state.Buffer) {
							line := f.state.Buffer.Pos(d.Start).Line
							icon := "circle-alert"
							if d.Severity == editor.SeverityError {
								icon = "circle-x"
							}
							rows++
							studioResultRow(icon, f.name+":"+strconv.Itoa(line+1), d.Message, func() {
								g.openStudioFile(f.id, line)
							})
						}
					}
					if rows == 0 {
						ui.Column().Style(s.Padding(2)).Children(func() {
							demoui.NoteLine("没有发现问题。在文件里写 TODO 或 FIXME，它们会出现在这里。")
						})
					}
				})
			})
		})
	})
}

// studioLogTone colors a line of a console panel.
type studioLogTone int

const (
	studioLogPlain studioLogTone = iota
	studioLogPrompt
	studioLogSuccess
)

// studioLogLine is one line of a console panel.
type studioLogLine struct {
	text string
	tone studioLogTone
}

// studioLog draws console lines in the monospaced font.
func studioLog(lines []studioLogLine) {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(10, 12), s.Gap(2)).Children(func() {
			for _, line := range lines {
				color := theme.TextSecondary
				switch line.tone {
				case studioLogPrompt:
					color = theme.Primary
				case studioLogSuccess:
					color = theme.Success
				}
				ui.Text(line.text).Style(
					s.Font("monospace"), s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine+4),
					s.TextColor(color), s.SingleLine(true))
			}
		})
	})
}

// drawStudioWelcome is the second window's welcome tab: it says how a tab
// crosses from one dock to the other.
func (g *gallery) drawStudioWelcome() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center), s.Padding(24)).Children(func() {
		ui.Column().Style(s.Width(420), s.MaxWidth(s.Percent(100)), s.Gap(12)).Children(func() {
			ui.Icon(vui.Icon("code")).Style(s.Width(36), s.Height(36), s.TextColor(theme.Primary)).AccessHidden(true)
			ui.Text("第二个窗口").Style(
				s.FontSize(vui.PageTitleSize), s.FixedLineHeight(vui.PageTitleLine),
				s.FontWeight(600), s.TextColor(theme.TextPrimary))
			demoui.NoteLine("这个窗口有自己的停靠树。把一个标签从主窗口拖出来，放到这里的标签条或空白处，它会成为这个窗口的标签；再拖回去，它回到主窗口。")
			demoui.NoteLine("编辑器状态跟着文件走：同一份文件在哪个窗口打开，都是同一份光标与折叠。")
		})
	})
}
