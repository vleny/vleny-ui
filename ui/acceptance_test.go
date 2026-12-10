package vlenyui

import (
	"bytes"
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// The shell lays out in DIPs at every display scale: the content keeps its
// box while the frame grows by the scale, so 125% to 200% changes device
// pixels, not layout.
func TestShellLayoutHoldsAtDisplayScales(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 1.5, 1.75, 2} {
		tr := ui.NewTester(func() {
			followTitleBar(func() {
				Shell(ShellProps{TitleBar: &TitleBarProps{Title: "App"}}, contentRegion)
			})
		}, 800, 600)
		tr.SetTitleBar(ui.TitleBar{Height: titleBarHeight, Left: 72, Right: 138})
		tr.SetScale(scale)
		tr.Frame()
		info, ok := tr.AccessByRole(ui.RoleRegion, "content")
		if !ok {
			t.Fatalf("scale %v: no content region", scale)
		}
		if !near(info.Bounds.X, 0) || !near(info.Bounds.Y, titleBarHeight) ||
			!near(info.Bounds.W, 800) || !near(info.Bounds.H, 600-titleBarHeight) {
			t.Errorf("scale %v: content = %+v, want 0,%v 800x%v", scale, info.Bounds, titleBarHeight, 600-titleBarHeight)
		}
		img := tr.Image()
		if img.Bounds().Dx() != int(800*scale) || img.Bounds().Dy() != int(600*scale) {
			t.Errorf("scale %v: frame = %v, want 800x600 DIPs scaled", scale, img.Bounds().Size())
		}
	}
}

// A rounded card clips what it holds to its corners: a child filling it does
// not paint into the square corner outside the arc.
func TestCardClipsToItsCorners(t *testing.T) {
	tr := ui.NewTester(func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			Card(CardProps{}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(120), s.Background(s.RGB(220, 40, 40)))
			}).Style(s.Width(200))
		})
	}, 300, 220)
	tr.Frame()
	img := tr.Image()
	r, g, b, _ := img.RGBAAt(21, 21).RGBA()
	if uint8(r>>8) == 220 && uint8(g>>8) == 40 && uint8(b>>8) == 40 {
		t.Errorf("the card's corner shows the child's fill %d,%d,%d, want the page under it", r>>8, g>>8, b>>8)
	}
	cr, cg, cb, _ := img.RGBAAt(120, 80).RGBA()
	if uint8(cr>>8) != 220 || uint8(cg>>8) != 40 || uint8(cb>>8) != 40 {
		t.Errorf("the card's middle shows %d,%d,%d, want the child's fill", cr>>8, cg>>8, cb>>8)
	}
}

// A list builds only the rows near the view: ten thousand items cost the
// same as a screenful.
func TestListViewBuildsTheViewOnly(t *testing.T) {
	items := make([]int, 10000)
	for i := range items {
		items[i] = i
	}
	tr := ui.NewTester(func() {
		ListView(items, func(i int) int { return i }, ListViewProps{Label: "Big"}, func(i int, _ ui.ListRow) {
			ui.Text(fmt.Sprintf("row-%d", i))
		})
	}, 400, 400)
	tr.Frame()
	texts := tr.Texts()
	if len(texts) > 40 {
		t.Errorf("a 10,000-row list built %d texts, want only the view's rows", len(texts))
	}
	if !tr.HasText("row-0") {
		t.Error("the first row is not built")
	}
	if tr.HasText("row-9999") {
		t.Error("the last row is built though it is far outside the view")
	}
}

// A select near the bottom edge opens above its trigger and stays inside the
// window, rather than running off the edge.
func TestSelectFlipsAtTheBottomEdge(t *testing.T) {
	sel := ui.NewSignal("a")
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(10)).Children(func() {
			Select(sel, []SelectOption[string]{
				{Value: "a", Label: "A"},
				{Value: "b", Label: "B"},
				{Value: "c", Label: "C"},
			}, SelectProps{Placeholder: "Pick"}).Label("Pick")
		})
	}, 400, 220)
	tr.Frame()
	trigger, _ := tr.Find("Pick")
	tr.ClickAt(ui.Point{X: trigger.X + trigger.W/2, Y: trigger.Y + trigger.H/2})
	tr.Frame()
	option, ok := tr.Find("C")
	if !ok {
		t.Fatal("the select did not open")
	}
	if option.Y+option.H > trigger.Y {
		t.Errorf("the last option ends at %v, want above the trigger at %v", option.Y+option.H, trigger.Y)
	}
	if option.Y < 0 {
		t.Errorf("the panel starts at %v, outside the window", option.Y)
	}
}

// With nothing changing, a frame lays out, paints and shapes nothing: the
// kit's static surfaces ask for no work and no next frame.
func TestIdleFrameDoesNothing(t *testing.T) {
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			ui.Text("Static")
			SecondaryButton("Go")
			Checkbox(ui.NewSignal(false), "Check")
			Progress(0.5, ProgressProps{})
		})
	}, 400, 300)
	tr.Frame()
	before := tr.Stats()
	tr.Frame()
	tr.Frame()
	after := tr.Stats()
	if after.Frames != before.Frames || after.Painted != before.Painted || after.Shaped != before.Shaped || after.Bindings != before.Bindings {
		t.Errorf("idle frames did work: before %+v, after %+v", before, after)
	}
	if tr.FrameRequested() {
		t.Error("an idle frame asked for another")
	}
}

// The compiled theme names a font chain that covers Latin and Chinese, so a
// mixed label falls back from Segoe UI to Microsoft YaHei UI rather than to a
// default that lacks the glyphs.
func TestDefaultFontFallsBackToChinese(t *testing.T) {
	font := theme.Compile(theme.Dark()).Font
	for _, want := range []string{"Segoe UI Variable", "Segoe UI", "Microsoft YaHei UI"} {
		if !strings.Contains(font, want) {
			t.Errorf("default font %q does not name %q", font, want)
		}
	}
}

// Tab walks the form in source order, wraps at the end, and Shift+Tab walks
// back: the base owns the order, and the kit's wrappers join it instead of
// taking the focus out of it.
func TestTabOrderWalksTheForm(t *testing.T) {
	text := ui.NewSignal("")
	checked := ui.NewSignal(false)
	on := ui.NewSignal(false)
	value := ui.NewSignal(5.0)
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			Input(text, InputProps{}).Label("Name")
			Checkbox(checked, "Check")
			Switch(on).Label("Switch")
			Slider(value, 0, 10, SliderProps{}).Label("Slide")
			SecondaryButton("Go")
		})
	}, 400, 400)
	tr.Frame()
	order := []string{"Name", "Check", "Switch", "Slide", "Go"}
	for i, want := range order {
		tr.Key(0, ui.KeyTab)
		tr.Frame()
		for _, name := range order {
			if tr.Focused(name) != (name == want) {
				t.Fatalf("after %d Tabs, focus on %q = %v, want %q", i+1, name, tr.Focused(name), want)
			}
		}
	}
	tr.Key(0, ui.KeyTab)
	tr.Frame()
	if !tr.Focused("Name") {
		t.Error("Tab past the last control did not wrap to the first")
	}
	tr.Key(ui.Shift, ui.KeyTab)
	tr.Frame()
	if !tr.Focused("Go") {
		t.Error("Shift+Tab from the first control did not walk back to the last")
	}
}

// A disabled control keeps out of the keyboard and the pointer: Tab skips it,
// and a press on it runs nothing, so the disabled state outranks hover and
// focus everywhere.
func TestDisabledControlsKeepOutOfFocus(t *testing.T) {
	text := ui.NewSignal("")
	checked := ui.NewSignal(false)
	clicks := 0
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			Input(text, InputProps{}).Label("Name")
			Checkbox(checked, "Off").Disabled(true)
			SecondaryButton("Go")
			SecondaryButton("Blocked").Disabled(true).OnClick(func() { clicks++ })
		})
	}, 400, 300)
	tr.Frame()
	tr.Key(0, ui.KeyTab) // Name
	tr.Frame()
	tr.Key(0, ui.KeyTab)
	tr.Frame()
	if tr.Focused("Off") {
		t.Error("Tab focused a disabled check box")
	}
	if !tr.Focused("Go") {
		t.Error("Tab did not skip the disabled check box to the next control")
	}
	r, ok := tr.Find("Blocked")
	if !ok {
		t.Fatal("no disabled button")
	}
	tr.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tr.Frame()
	if clicks != 0 {
		t.Errorf("a press on a disabled button ran OnClick %d times, want 0", clicks)
	}
	if checked.Get() {
		t.Error("a disabled check box changed state")
	}
}

// A scale change at runtime keeps the layout's DIPs and snaps the edges: a
// one-DIP rule covers whole device pixels at every scale, with no half-lit row
// that would read as a blurred edge.
func TestScaleSwitchKeepsEdgesCrisp(t *testing.T) {
	tr := ui.NewTester(func() {
		ui.Row().Style(s.Padding(50)).Children(func() {
			ui.Box().Style(s.Width(100), s.Height(1), s.Background(s.RGB(220, 40, 40)))
		})
	}, 200, 100)
	for _, scale := range []float32{1, 1.25, 1.5, 1.75, 2} {
		tr.SetScale(scale)
		tr.Frame()
		img := tr.Image()
		red, partial := 0, 0
		for y := int(48 * scale); y <= int(52*scale); y++ {
			_, g, _, _ := img.RGBAAt(int(100*scale), y).RGBA()
			switch {
			case g>>8 == 40:
				red++
			case g>>8 > 50 && g>>8 < 240:
				partial++
			}
		}
		if red == 0 {
			t.Errorf("scale %v: the rule painted no whole device pixel", scale)
		}
		if partial != 0 {
			t.Errorf("scale %v: the rule has %d partly covered rows, want a hard edge", scale, partial)
		}
	}
}

// An input follows the system input method: the composition's caret stays in
// the field, the provisional text reaches the input method, committing writes
// the value, and the editing shortcuts still apply to composed text.
func TestInputComposesCaretAndCommits(t *testing.T) {
	text := ui.NewSignal("")
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			Input(text, InputProps{}).Label("Name")
		})
	}, 300, 120)
	tr.Frame()
	if err := tr.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Compose("中", 1)
	caret, ok := tr.TextCaret()
	if !ok {
		t.Fatal("the field took no composition")
	}
	field, ok := tr.Find("Name")
	if !ok {
		t.Fatal("no field")
	}
	if caret.X < field.X || caret.X > field.X+field.W || caret.Y < field.Y || caret.Y > field.Y+field.H {
		t.Errorf("composition caret %+v is outside the field %+v", caret, field)
	}
	if got := text.Get(); got != "" {
		t.Errorf("the composition committed %q before it was typed", got)
	}
	tr.Type("中")
	tr.Frame()
	if got := text.Get(); got != "中" {
		t.Fatalf("committing the composition wrote %q, want 中", got)
	}
	tr.Key(ui.Ctrl, ui.KeyA)
	tr.Key(0, ui.KeyBackspace)
	tr.Frame()
	if got := text.Get(); got != "" {
		t.Errorf("select-all then backspace left %q, want empty", got)
	}
}

// A scroll view moves its content with the wheel and clips it to the view:
// what is below the viewport is not painted.
func TestScrollViewMovesAndClips(t *testing.T) {
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			ui.ScrollView().Style(s.Width(200), s.Height(100), s.Overflow(s.Scroll)).Children(func() {
				for i := range 50 {
					ui.Textf("line-%d", i).Style(s.Width(s.Fill))
				}
			})
		})
	}, 300, 260)
	tr.Frame()
	before, ok := tr.Find("line-0")
	if !ok {
		t.Fatal("no first line")
	}
	tr.Scroll(ui.Point{X: 120, Y: 60}, 0, 120)
	for range 30 {
		tr.Frame()
	}
	after, ok := tr.Find("line-0")
	if !ok {
		t.Fatal("the first line went away")
	}
	if after.Y >= before.Y {
		t.Errorf("the first line stayed at %v after the wheel, want it scrolled up", after.Y)
	}
	// The view ends at y=120; the page below it must be bare.
	img := tr.Image()
	base := img.RGBAAt(120, 125)
	for _, p := range [][2]int{{40, 125}, {120, 150}, {200, 190}, {120, 240}} {
		if img.RGBAAt(p[0], p[1]) != base {
			t.Errorf("pixel %v shows clipped content below the scroll view", p)
			break
		}
	}

	// The scroll bar shows while the content moves and hides again once the
	// pointer leaves and the view comes to rest.
	bar := func() bool { return tr.Image().RGBAAt(216, 40) != base }
	if !bar() {
		t.Error("the scroll bar is hidden right after the wheel")
	}
	tr.MoveTo(ui.Point{X: 5, Y: 250})
	for range 80 { // 80 frames, past the hide delay
		tr.Advance(16 * time.Millisecond)
		tr.Frame()
	}
	if bar() {
		t.Error("the scroll bar stayed visible after the pointer left and the view rested")
	}
}

// The tree and the table build only the rows near the view too: thousands of
// items cost a screenful, as the list does.
func TestTreeAndTableBuildTheViewOnly(t *testing.T) {
	roots := make([]TreeItem, 2000)
	for i := range roots {
		roots[i] = TreeItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("branch-%d", i)}
	}
	tr := ui.NewTester(func() {
		Tree(roots, func(it TreeItem) string { return it.ID }, func(TreeItem) []TreeItem { return nil }, func(it TreeItem, _ ui.TreeRow) {
			ui.Text(it.Label)
		})
	}, 400, 400)
	tr.Frame()
	if texts := tr.Texts(); len(texts) > 40 {
		t.Errorf("a 2,000-row tree built %d texts, want only the view's rows", len(texts))
	}
	if tr.HasText("branch-1999") {
		t.Error("the tree built a row far outside the view")
	}

	items := make([]int, 2000)
	for i := range items {
		items[i] = i
	}
	tt := ui.NewTester(func() {
		DataTable(items, func(i int) int { return i }, DataTableProps{
			Columns: []ui.TableColumn{{Title: "Name", Width: 180}},
			Label:   "Table",
		}, func(i int, _ int) {
			ui.Text(fmt.Sprintf("cell-%d", i))
		})
	}, 400, 400)
	tt.Frame()
	if texts := tt.Texts(); len(texts) > 60 {
		t.Errorf("a 2,000-row table built %d texts, want only the view's rows", len(texts))
	}
	if tt.HasText("cell-1999") {
		t.Error("the table built a row far outside the view")
	}
}

// Every interactive control answers the pointer and the keyboard and stays
// still when disabled: hover and press change what it paints, Tab adds the
// focus cue, and a disabled control under the pointer keeps its rest look.
func TestInteractiveControlsCoverTheirStates(t *testing.T) {
	type control struct {
		name  string
		label string
		hover string
		press bool
		build func(disabled bool) ui.Element
	}
	controls := []control{
		{"Button", "Go", "", true, func(d bool) ui.Element { return SecondaryButton("Go").Disabled(d) }},
		{"Checkbox", "Check", "", true, func(d bool) ui.Element { return Checkbox(ui.NewSignal(false), "Check").Disabled(d) }},
		{"Switch", "Switch", "", true, func(d bool) ui.Element { return Switch(ui.NewSignal(false)).Label("Switch").Disabled(d) }},
		{"Slider", "Slide", "", false, func(d bool) ui.Element {
			return Slider(ui.NewSignal(5.0), 0, 10, SliderProps{}).Label("Slide").Disabled(d)
		}},
		{"Input", "Name", "", false, func(d bool) ui.Element {
			return Input(ui.NewSignal(""), InputProps{}).Label("Name").Disabled(d)
		}},
		{"ToggleButton", "Pin", "", true, func(d bool) ui.Element {
			return ToggleButton(ui.NewSignal(false), "Pin", ToggleButtonProps{}).Disabled(d)
		}},
		{"NumberField", "Num", "", false, func(d bool) ui.Element {
			return NumberField(ui.NewSignal(4.0), 0, 10, 1, NumberFieldProps{Label: "Num", Disabled: d})
		}},
		{"Combobox", "Combo", "", false, func(d bool) ui.Element {
			return Combobox(ui.NewSignal(""), []string{"A", "B"}, ComboboxProps{Disabled: d}).Label("Combo")
		}},
		{"Segmented", "Seg", "B", false, func(d bool) ui.Element {
			return Segmented(ui.NewSignal(0), []string{"A", "B"}).Label("Seg").Disabled(d)
		}},
		{"Tabs", "Tabs", "T2", false, func(d bool) ui.Element {
			return Tabs(ui.NewSignal(0), []string{"T1", "T2"}, TabsProps{}).Label("Tabs").Disabled(d)
		}},
		{"ColorField", "Color", "", false, func(d bool) ui.Element {
			return ColorField(ui.NewSignal(s.RGB(96, 205, 255)), ColorFieldProps{Label: "Color", Disabled: d})
		}},
	}
	newTester := func(c control, disabled bool) *ui.Tester {
		return ui.NewTester(func() {
			ui.Row().Style(s.Padding(40)).Children(func() { c.build(disabled) })
		}, 400, 200)
	}
	settle := func(tr *ui.Tester) *image.RGBA {
		tr.Advance(300 * time.Millisecond)
		tr.Frame()
		return tr.Image()
	}
	for _, c := range controls {
		t.Run(c.name, func(t *testing.T) {
			tr := newTester(c, false)
			tr.Frame()
			rest := tr.Image()
			target := c.label
			if c.hover != "" {
				target = c.hover
			}
			info, ok := tr.Find(target)
			if !ok {
				t.Fatalf("no %s", target)
			}
			at := info.Center()
			tr.MoveTo(at)
			hover := settle(tr)
			if bytes.Equal(rest.Pix, hover.Pix) {
				t.Error("hover paints the same as rest")
			}
			if c.press {
				tr.PressButton(at, 0, 1)
				pressed := settle(tr)
				if bytes.Equal(hover.Pix, pressed.Pix) {
					t.Error("press paints the same as hover")
				}
				tr.ReleaseButton(at, 0)
			}

			focus := newTester(c, false)
			focus.Frame()
			rest2 := focus.Image()
			focus.Key(0, ui.KeyTab)
			focused := settle(focus)
			if bytes.Equal(rest2.Pix, focused.Pix) {
				t.Error("keyboard focus paints no cue")
			}

			off := newTester(c, true)
			off.Frame()
			before := off.Image()
			off.MoveTo(info.Center())
			after := settle(off)
			if !bytes.Equal(before.Pix, after.Pix) {
				t.Error("a disabled control answered the pointer")
			}
		})
	}
}
