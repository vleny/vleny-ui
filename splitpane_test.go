package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The divider takes the focus and the arrows move the first pane.
func TestSplitPaneArrowsMoveDivider(t *testing.T) {
	size := float32(200)
	tr := ui.NewTester(func(c *ui.Context) {
		SplitPane(c, &size, SplitPaneProps{},
			func() { ui.Box(c).Fill() },
			func() { ui.Box(c).Fill() })
	}, 600, 400)
	tr.Key(0, ui.KeyTab)
	tr.Key(0, ui.KeyRight)
	if size <= 200 {
		t.Fatalf("size %v after the right arrow, want above 200", size)
	}
}

// A vertical split moves the first pane's height with the up arrow.
func TestSplitPaneVerticalArrows(t *testing.T) {
	size := float32(200)
	tr := ui.NewTester(func(c *ui.Context) {
		SplitPane(c, &size, SplitPaneProps{Vertical: true},
			func() { ui.Box(c).Fill() },
			func() { ui.Box(c).Fill() })
	}, 600, 600)
	tr.Key(0, ui.KeyTab)
	tr.Key(0, ui.KeyUp)
	if size >= 200 {
		t.Fatalf("size %v after the up arrow, want below 200", size)
	}
}

// A percent split writes the first pane's share back in percent.
func TestSplitPanePercentWritesPercent(t *testing.T) {
	size := float32(30)
	tr := ui.NewTester(func(c *ui.Context) {
		SplitPane(c, &size, SplitPaneProps{Percent: true},
			func() { ui.Box(c).Fill() },
			func() { ui.Box(c).Fill() })
	}, 600, 400)
	tr.Key(0, ui.KeyTab)
	tr.Key(0, ui.KeyRight)
	if size <= 30 || size > 100 {
		t.Fatalf("percent %v after the right arrow, want above 30 and at most 100", size)
	}
}

// A nil size pointer is a programming error.
func TestSplitPaneNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil size did not panic")
		}
	}()
	tr := ui.NewTester(func(c *ui.Context) {
		SplitPane(c, nil, SplitPaneProps{}, nil, nil)
	}, 600, 400)
	tr.Frame()
}
