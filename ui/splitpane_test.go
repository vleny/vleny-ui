package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The divider takes the focus and the arrows move the first pane.
func TestSplitPaneArrowsMoveDivider(t *testing.T) {
	size := ui.NewSignal[float32](200)
	tr := ui.NewTester(func() {
		SplitPane(size, SplitPaneProps{},
			func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
			func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) })
	}, 600, 400)
	tr.Key(0, ui.KeyTab)
	tr.Key(0, ui.KeyRight)
	if size.Get() <= 200 {
		t.Fatalf("size %v after the right arrow, want above 200", size.Get())
	}
}

// A vertical split moves the first pane's height with the up arrow.
func TestSplitPaneVerticalArrows(t *testing.T) {
	size := ui.NewSignal[float32](200)
	tr := ui.NewTester(func() {
		SplitPane(size, SplitPaneProps{Vertical: true},
			func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
			func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) })
	}, 600, 600)
	tr.Key(0, ui.KeyTab)
	tr.Key(0, ui.KeyUp)
	if size.Get() >= 200 {
		t.Fatalf("size %v after the up arrow, want below 200", size.Get())
	}
}

// A percent split writes the first pane's share back in percent.
func TestSplitPanePercentWritesPercent(t *testing.T) {
	size := ui.NewSignal[float32](30)
	tr := ui.NewTester(func() {
		SplitPane(size, SplitPaneProps{Percent: true},
			func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
			func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) })
	}, 600, 400)
	tr.Key(0, ui.KeyTab)
	tr.Key(0, ui.KeyRight)
	if got := size.Get(); got <= 30 || got > 100 {
		t.Fatalf("percent %v after the right arrow, want above 30 and at most 100", got)
	}
}

// A nil size signal is a programming error.
func TestSplitPaneNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil size did not panic")
		}
	}()
	tr := ui.NewTester(func() {
		SplitPane(nil, SplitPaneProps{}, nil, nil)
	}, 600, 400)
	tr.Frame()
}

// Collapsing hides the first pane and the divider, the second taking the whole
// split; showing again restores the first at its remembered size.
func TestSplitPaneCollapsedHidesFirstPane(t *testing.T) {
	size := ui.NewSignal[float32](200)
	hidden := ui.NewSignal(true)
	tr := ui.NewTester(func() {
		sp := SplitPane(size, SplitPaneProps{Collapsed: hidden},
			func() { ui.Box().Label("first").Style(s.Width(s.Fill), s.Height(s.Fill)) },
			func() { ui.Box().Label("second").Style(s.Width(s.Fill), s.Height(s.Fill)) })
		sp.Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 600, 400)
	tr.Frame()
	if _, ok := tr.Find("first"); ok {
		t.Error("the first pane shows, collapsed")
	}
	if _, ok := tr.Find("Divider"); ok {
		t.Error("the divider shows, collapsed")
	}
	second, ok := tr.Find("second")
	if !ok {
		t.Fatal("the second pane hides, collapsed")
	}
	if second.X != 0 || second.Y != 0 || second.W != 600 || second.H != 400 {
		t.Errorf("the second pane is at %+v, want all of 600x400", second)
	}
	hidden.Set(false)
	tr.Frame()
	first, ok := tr.Find("first")
	if !ok || first.W != 200 || first.H != 400 {
		t.Errorf("shown again, the first pane is %+v (found %v), want 200x400", first, ok)
	}
	if _, ok := tr.Find("Divider"); !ok {
		t.Error("the divider stays hidden, shown again")
	}
	second, _ = tr.Find("second")
	if second.X != 201 || second.W != 399 {
		t.Errorf("shown again, the second pane is at %+v, want X 201 and W 399", second)
	}
	if size.Peek() != 200 {
		t.Errorf("collapsing changed the size to %v, want 200", size.Peek())
	}
}

// A nil Collapsed signal leaves the split expanded.
func TestSplitPaneCollapsedNilSignal(t *testing.T) {
	size := ui.NewSignal[float32](200)
	tr := ui.NewTester(func() {
		sp := SplitPane(size, SplitPaneProps{},
			func() { ui.Box().Label("first").Style(s.Width(s.Fill), s.Height(s.Fill)) },
			func() { ui.Box().Label("second").Style(s.Width(s.Fill), s.Height(s.Fill)) })
		sp.Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 600, 400)
	tr.Frame()
	if first, ok := tr.Find("first"); !ok || first.W != 200 {
		t.Errorf("with a nil Collapsed the first pane is %+v (found %v), want 200 wide", first, ok)
	}
}

// LimitsFunc limits the panes by the room, following it as the split resizes
// and stopping the divider at the limit.
func TestSplitPaneLimitsFuncFollowsRoom(t *testing.T) {
	size := ui.NewSignal[float32](300)
	tr := ui.NewTester(func() {
		sp := SplitPane(size, SplitPaneProps{
			LimitsFunc: func(room float32) ui.SplitLimits { return ui.SplitLimits{FirstMax: room / 5} },
		},
			func() { ui.Box().Label("first").Style(s.Width(s.Fill), s.Height(s.Fill)) },
			func() { ui.Box().Label("second").Style(s.Width(s.Fill), s.Height(s.Fill)) })
		sp.Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 500, 300)
	tr.Frame()
	first, ok := tr.Find("first")
	if !ok || first.W != 100 {
		t.Fatalf("the first pane is %+v (found %v), want 100 wide", first, ok)
	}
	tr.Resize(1000, 300)
	tr.Frame()
	first, _ = tr.Find("first")
	if first.W != 200 {
		t.Errorf("the first pane in 1000 is %v wide, want 200", first.W)
	}
	if size.Peek() != 300 {
		t.Errorf("the limits changed the size to %v, want 300", size.Peek())
	}
	tr.Drag(ui.Point{X: 200.5, Y: 150}, ui.Point{X: 600, Y: 150})
	tr.Frame()
	first, _ = tr.Find("first")
	if first.W != 200 || size.Peek() != 200 {
		t.Errorf("dragged past the maximum: first %v wide, size %v, want 200", first.W, size.Peek())
	}
}

// Label names the divider for assistive technology and Tester lookups, in
// place of MyGo's localized default; leaving it empty keeps the default.
func TestSplitPaneLabelNamesDivider(t *testing.T) {
	size := ui.NewSignal[float32](200)
	tr := ui.NewTester(func() {
		sp := SplitPane(size, SplitPaneProps{Label: "Sidebar width"},
			func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
			func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) })
		sp.Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 600, 400)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleSplitter, "Sidebar width")
	if !ok {
		t.Fatal("no splitter named Sidebar width")
	}
	if _, ok := tr.AccessByRole(ui.RoleSplitter, "Divider"); ok {
		t.Error("the default Divider name is still present")
	}
	if !info.Focusable {
		t.Errorf("the splitter = %+v, want it focusable", info)
	}
	if err := tr.Focus("Sidebar width"); err != nil {
		t.Fatalf("focus the divider by its label: %v", err)
	}
	tr.Key(0, ui.KeyRight)
	if size.Get() <= 200 {
		t.Errorf("size %v after focusing the named divider and pressing right, want above 200", size.Get())
	}

	plain := ui.NewTester(func() {
		sp := SplitPane(ui.NewSignal[float32](200), SplitPaneProps{},
			func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
			func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) })
		sp.Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 600, 400)
	plain.Frame()
	if _, ok := plain.AccessByRole(ui.RoleSplitter, "Divider"); !ok {
		t.Error("an empty Label replaced the default Divider name")
	}
}

// Handle widens the band that drags the divider without changing the panes.
func TestSplitPaneHandle(t *testing.T) {
	drag := func(handle float32) (moved bool, bounds ui.Rect) {
		size := ui.NewSignal[float32](100)
		tr := ui.NewTester(func() {
			sp := SplitPane(size, SplitPaneProps{Handle: handle},
				func() { ui.Box().Label("first").Style(s.Width(s.Fill), s.Height(s.Fill)) },
				func() { ui.Box().Label("second").Style(s.Width(s.Fill), s.Height(s.Fill)) })
			sp.Style(s.Width(s.Fill), s.Height(s.Fill))
		}, 300, 300)
		tr.Frame()
		first, _ := tr.Find("first")
		tr.Drag(ui.Point{X: 108, Y: 150}, ui.Point{X: 158, Y: 150})
		tr.Frame()
		info, ok := tr.AccessByRole(ui.RoleSplitter, "")
		if !ok {
			t.Fatal("no splitter")
		}
		return size.Peek() != 100 || first.W != 100, info.Bounds
	}
	if moved, _ := drag(0); moved {
		t.Error("a press 8 DIPs off the divider moved it with the default handle")
	}
	moved, bounds := drag(20)
	if !moved {
		t.Error("a press 8 DIPs off the divider did not move it with a handle of 20")
	}
	if !near(bounds.W, 20) {
		t.Errorf("the splitter reports %v wide, want 20", bounds.W)
	}
}
