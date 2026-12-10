package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// expanderView shows one Expander with the system's reduced motion, so a click
// settles the panel in the same frame.
func expanderView(open *ui.Signal[bool], p ExpanderProps, content func()) *ui.Tester {
	tt := ui.NewTester(func() {
		Expander(open, p, func() {
			if content != nil {
				content()
			}
		})
	}, 360, 240)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()
	return tt
}

// A click on the header closes an open expander and opens a closed one, and the
// content is there only while it is open.
func TestExpanderClickToggles(t *testing.T) {
	open := ui.NewSignal(false)
	tt := expanderView(open, ExpanderProps{Header: "Advanced"}, func() {
		ui.Text("Inside")
	})
	if disclosureExpanded(t, tt, "Advanced") {
		t.Fatal("the closed expander is expanded")
	}
	if tt.HasText("Inside") {
		t.Fatal("the closed expander shows its content")
	}

	if err := tt.Click("Advanced"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() || !disclosureExpanded(t, tt, "Advanced") || !tt.HasText("Inside") {
		t.Errorf("after a click: open %v, expanded %v, shows %v",
			open.Get(), disclosureExpanded(t, tt, "Advanced"), tt.HasText("Inside"))
	}

	if err := tt.Click("Advanced"); err != nil {
		t.Fatal(err)
	}
	if open.Get() || disclosureExpanded(t, tt, "Advanced") || tt.HasText("Inside") {
		t.Errorf("after a second click: open %v, expanded %v, shows %v",
			open.Get(), disclosureExpanded(t, tt, "Advanced"), tt.HasText("Inside"))
	}
}

// Enter and Space toggle the focused header; MyGo owns the keys and the
// disclosure semantics.
func TestExpanderKeysToggle(t *testing.T) {
	open := ui.NewSignal(false)
	tt := expanderView(open, ExpanderProps{Header: "Advanced"}, nil)

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Advanced") {
		t.Fatal("Tab did not focus the header")
	}
	tt.Key(0, ui.KeyEnter)
	if !open.Get() {
		t.Error("Enter did not open the expander")
	}
	tt.Key(0, ui.KeySpace)
	if open.Get() {
		t.Error("Space did not close the expander")
	}
}

// The header fills the card's width inside its hairline and keeps WinUI's 48
// height; the content sits under it, padded by the panel, and reaches the
// card's lower inset.
func TestExpanderGeometry(t *testing.T) {
	var rootEl ui.Element
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		rootEl = Expander(open, ExpanderProps{Header: "Advanced"}, func() {
			ui.Text("Inside")
		})
	}, 360, 240)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()

	// A frame's bounds are the last frame's, so read them after the frames.
	root := rootEl.Bounds()
	header := disclosureBounds(t, tt, "Advanced")
	body, ok := tt.Find("Inside")
	if !ok {
		t.Fatal("the open expander does not show its content")
	}
	if got, want := header.X, root.X+settingsEdge; !near(got, want) {
		t.Errorf("header starts at X %v, want %v", got, want)
	}
	if got, want := header.Y, root.Y+settingsEdge; !near(got, want) {
		t.Errorf("header starts at Y %v, want %v", got, want)
	}
	if header.W < root.W-2*settingsEdge {
		t.Errorf("header is %v wide, want the card's inside width %v", header.W, root.W-2*settingsEdge)
	}
	if header.H < expanderMinHeight {
		t.Errorf("header is %v high, want at least %v", header.H, expanderMinHeight)
	}
	if got, want := body.X, header.X+expanderContentPad; !near(got, want) {
		t.Errorf("content at X %v, want the panel's inset %v", got, want)
	}
	if got, want := body.Y, header.Y+header.H+settingsEdge+expanderContentPad; !near(got, want) {
		t.Errorf("content at Y %v, want %v below the header and its divider", got, want)
	}
	if got, want := body.Y+body.H+expanderContentPad+settingsEdge, root.Y+root.H; !near(got, want) {
		t.Errorf("content ends at Y %v, want the card's lower inset %v", got, want)
	}
}

// A right-to-left layout keeps the header and the content inside the card:
// the header row and the panel use logical padding, so the writing direction
// moves the inset without letting either run past the edge.
func TestExpanderRightToLeftFits(t *testing.T) {
	var rootEl ui.Element
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		rootEl = Expander(open, ExpanderProps{Header: "Advanced"}, func() {
			ui.Text("Inside")
		})
	}, 360, 240)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Frame()

	// A frame's bounds are the last frame's, so read them after the frames.
	root := rootEl.Bounds()
	header := disclosureBounds(t, tt, "Advanced")
	if got, want := header.X, root.X+settingsEdge; !near(got, want) {
		t.Errorf("header starts at X %v, want %v", got, want)
	}
	if header.W < root.W-2*settingsEdge {
		t.Errorf("header is %v wide, want the card's inside width %v", header.W, root.W-2*settingsEdge)
	}
	body, ok := tt.Find("Inside")
	if !ok {
		t.Fatal("the open expander does not show its content")
	}
	if body.X < root.X || body.X+body.W > root.X+root.W {
		t.Errorf("content %+v is not inside the card's width %+v", body, root)
	}
}

// An upward expander puts the panel above the header and keeps the header at
// the card's bottom edge.
func TestExpanderUpOpensAbove(t *testing.T) {
	var rootEl ui.Element
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		rootEl = Expander(open, ExpanderProps{Header: "Advanced", Direction: ExpanderUp}, func() {
			ui.Text("Inside")
		})
	}, 360, 240)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()

	// A frame's bounds are the last frame's, so read them after the frames.
	root := rootEl.Bounds()
	header := disclosureBounds(t, tt, "Advanced")
	body, ok := tt.Find("Inside")
	if !ok {
		t.Fatal("the open expander does not show its content")
	}
	if got, want := header.Y+header.H, root.Y+root.H-settingsEdge; !near(got, want) {
		t.Errorf("header ends at Y %v, want the card's lower inset %v", got, want)
	}
	if got, want := body.Y+body.H, header.Y-settingsEdge-expanderContentPad; !near(got, want) {
		t.Errorf("content ends at Y %v, want %v above the header and its divider", got, want)
	}
}

// A nil open keeps the expander's own state, starting collapsed, and a click
// opens it for good rather than only for the frame.
func TestExpanderNilOpenStartsCollapsed(t *testing.T) {
	tt := expanderView(nil, ExpanderProps{Header: "Advanced"}, func() {
		ui.Text("Inside")
	})

	if disclosureExpanded(t, tt, "Advanced") || tt.HasText("Inside") {
		t.Fatal("a nil open did not start collapsed")
	}
	if err := tt.Click("Advanced"); err != nil {
		t.Fatal(err)
	}
	for frame := range 3 {
		tt.Frame()
		if !disclosureExpanded(t, tt, "Advanced") || !tt.HasText("Inside") {
			t.Fatalf("frame %d: the opened expander closed itself", frame)
		}
	}
}

// A nil content draws an empty panel, not a crash.
func TestExpanderNilContent(t *testing.T) {
	tt := expanderView(ui.NewSignal(true), ExpanderProps{Header: "Advanced"}, nil)
	if !disclosureExpanded(t, tt, "Advanced") {
		t.Error("an expander with a nil content did not open")
	}
}

// A control in the content works while it is open and does not toggle the
// expander.
func TestExpanderContentIsReachable(t *testing.T) {
	open := ui.NewSignal(true)
	on := ui.NewSignal(false)
	tt := expanderView(open, ExpanderProps{Header: "Advanced"}, func() {
		Switch(on).Label("Verbose")
	})

	if err := tt.Click("Verbose"); err != nil {
		t.Fatal(err)
	}
	if !on.Get() {
		t.Fatal("the content switch did not toggle")
	}
	if !open.Get() || !disclosureExpanded(t, tt, "Advanced") {
		t.Error("using the content switch toggled the expander")
	}
}

// A disabled expander takes neither the pointer nor the focus.
func TestExpanderDisabled(t *testing.T) {
	open := ui.NewSignal(false)
	tt := expanderView(open, ExpanderProps{Header: "Advanced", Disabled: true}, func() {
		ui.Text("Inside")
	})

	if err := tt.Click("Advanced"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if open.Get() || tt.Focused("Advanced") {
		t.Errorf("a disabled expander opened %v and focused %v", open.Get(), tt.Focused("Advanced"))
	}
}

// The chevron rests down and turns up for a downward expander; an upward one
// rests up and turns down. Right to left turns the other way.
func TestExpanderChevronTurn(t *testing.T) {
	cases := []struct {
		open bool
		dir  ExpanderDirection
		rtl  bool
		want float32
	}{
		{false, ExpanderDown, false, 0},
		{true, ExpanderDown, false, disclosureTurn},
		{false, ExpanderDown, true, 0},
		{true, ExpanderDown, true, -disclosureTurn},
		{false, ExpanderUp, false, disclosureTurn},
		{true, ExpanderUp, false, 0},
		{false, ExpanderUp, true, -disclosureTurn},
		{true, ExpanderUp, true, 0},
	}
	for _, c := range cases {
		if got := expanderChevronTurn(c.open, c.dir, c.rtl); got != c.want {
			t.Errorf("expanderChevronTurn(%v, %v, %v) = %v, want %v",
				c.open, c.dir, c.rtl, got, c.want)
		}
	}
}
