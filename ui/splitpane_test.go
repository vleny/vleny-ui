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
