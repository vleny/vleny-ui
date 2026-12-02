package vlenyui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// disclosureView shows one Collapsible with the system's reduced motion, so a
// click settles the panel in the same frame.
func disclosureView(open *bool, p CollapsibleProps, body func(c *ui.Context)) *ui.Tester {
	tt := ui.NewTester(func(c *ui.Context) {
		Collapsible(c, open, p, func() {
			if body != nil {
				body(c)
			}
		})
	}, 360, 240)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	return tt
}

// disclosureExpanded reads the disclosure's expanded state from assistive
// technology.
func disclosureExpanded(t *testing.T, tt *ui.Tester, name string) bool {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleDisclosure, name)
	if !ok {
		t.Fatalf("no disclosure named %s", name)
	}
	return info.Expanded
}

// disclosureBounds is the box assistive technology sees of the named
// disclosure, which is its trigger.
func disclosureBounds(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleDisclosure, name)
	if !ok {
		t.Fatalf("no disclosure named %s", name)
	}
	return info.Bounds
}

// near reports whether two layout measurements are the same within float
// rounding.
func near(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 0.01
}

// A click closes an open disclosure and opens a closed one, and the body is
// there only while it is open.
func TestCollapsibleClickToggles(t *testing.T) {
	open := false
	tt := disclosureView(&open, CollapsibleProps{Label: "Advanced"}, func(c *ui.Context) {
		ui.Text(c, "Inside")
	})
	if disclosureExpanded(t, tt, "Advanced") {
		t.Fatal("the closed disclosure is expanded")
	}
	if tt.HasText("Inside") {
		t.Fatal("the closed disclosure shows its body")
	}

	if err := tt.Click("Advanced"); err != nil {
		t.Fatal(err)
	}
	if !open || !disclosureExpanded(t, tt, "Advanced") || !tt.HasText("Inside") {
		t.Errorf("after a click: open %v, expanded %v, shows %v",
			open, disclosureExpanded(t, tt, "Advanced"), tt.HasText("Inside"))
	}

	if err := tt.Click("Advanced"); err != nil {
		t.Fatal(err)
	}
	if open || disclosureExpanded(t, tt, "Advanced") || tt.HasText("Inside") {
		t.Errorf("after a second click: open %v, expanded %v, shows %v",
			open, disclosureExpanded(t, tt, "Advanced"), tt.HasText("Inside"))
	}
}

// Enter and Space toggle the focused trigger; MyGo owns the keys and the
// disclosure semantics.
func TestCollapsibleKeysToggle(t *testing.T) {
	open := false
	tt := disclosureView(&open, CollapsibleProps{Label: "Advanced"}, nil)

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Advanced") {
		t.Fatal("Tab did not focus the trigger")
	}
	tt.Key(0, ui.KeyEnter)
	if !open {
		t.Error("Enter did not open the disclosure")
	}
	tt.Key(0, ui.KeySpace)
	if open {
		t.Error("Space did not close the disclosure")
	}
}

// A nil body draws an empty panel, not a crash.
func TestCollapsibleNilBody(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		Collapsible(c, &open, CollapsibleProps{Label: "Advanced"}, nil)
	}, 360, 240)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	if !disclosureExpanded(t, tt, "Advanced") {
		t.Error("a disclosure with a nil body did not open")
	}
}

// The trigger is the first child of the disclosure and the body follows it in
// the panel below, by the panel gap; the trigger stays inside the disclosure's
// width. The base attaches both at the moment it is built, so this is the
// check that it is built inside the root's children.
func TestCollapsibleTriggerAboveBody(t *testing.T) {
	var root ui.Rect
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		e := Collapsible(c, &open, CollapsibleProps{Label: "Advanced"}, func() {
			ui.Text(c, "Inside")
		})
		root = e.Bounds()
	}, 360, 240)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()

	trigger := disclosureBounds(t, tt, "Advanced")
	body, ok := tt.Find("Inside")
	if !ok {
		t.Fatal("the open disclosure does not show its body")
	}
	if want := trigger.Y + trigger.H + collapsiblePanelGap; !near(body.Y, want) {
		t.Errorf("body at Y %v, want %v: the trigger ends at %v and the panel gap is %v",
			body.Y, want, trigger.Y+trigger.H, collapsiblePanelGap)
	}
	if trigger.X < root.X || trigger.X+trigger.W > root.X+root.W {
		t.Errorf("trigger %+v is not inside the disclosure's width %+v", trigger, root)
	}
}

// A right-to-left layout puts the header's text column at the right edge of the
// trigger and leaves the chevron on the left, while the panel's guide gutter
// moves to the right and the body sits on the left.
func TestCollapsibleRightToLeftMirrors(t *testing.T) {
	var root ui.Rect
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		e := Collapsible(c, &open, CollapsibleProps{
			Label:       "Advanced",
			Description: "More options",
		}, func() {
			ui.Text(c, "Inside")
		})
		root = e.Bounds()
	}, 360, 240)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Frame()

	trigger := disclosureBounds(t, tt, "Advanced")
	hint, ok := tt.Find("More options")
	if !ok {
		t.Fatal("the description does not show")
	}
	if want := trigger.X + trigger.W - collapsiblePadX; !near(hint.X+hint.W, want) {
		t.Errorf("the header text ends at X %v, want %v: the chevron should be on the left",
			hint.X+hint.W, want)
	}
	body, ok := tt.Find("Inside")
	if !ok {
		t.Fatal("the open disclosure does not show its body")
	}
	if want := trigger.X + trigger.W - collapsibleGuideWidth - collapsibleGuideGap; !near(body.X+body.W, want) {
		t.Errorf("the body ends at X %v, want %v: the guide should be on the right",
			body.X+body.W, want)
	}
	if body.X < root.X || body.X+body.W > root.X+root.W {
		t.Errorf("body %+v is not inside the disclosure's width %+v", body, root)
	}
}

// A nil open keeps the disclosure's own state, starting collapsed, and a click
// opens it for good rather than only for the frame.
func TestCollapsibleNilOpenStartsCollapsed(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		Collapsible(c, nil, CollapsibleProps{Label: "Advanced"}, func() {
			ui.Text(c, "Inside")
		})
	}, 360, 240)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()

	if disclosureExpanded(t, tt, "Advanced") || tt.HasText("Inside") {
		t.Fatal("a nil open did not start collapsed")
	}
	if err := tt.Click("Advanced"); err != nil {
		t.Fatal(err)
	}
	for frame := 0; frame < 3; frame++ {
		tt.Frame()
		if !disclosureExpanded(t, tt, "Advanced") || !tt.HasText("Inside") {
			t.Fatalf("frame %d: the opened disclosure closed itself", frame)
		}
	}
}

// The description shows and is read as the trigger's description, but it is
// not the trigger's name.
func TestCollapsibleDescriptionIsAHint(t *testing.T) {
	open := true
	tt := disclosureView(&open, CollapsibleProps{
		Label:       "Advanced",
		Description: "More options",
	}, nil)
	info, ok := tt.AccessByRole(ui.RoleDisclosure, "Advanced")
	if !ok {
		t.Fatalf("no disclosure named by its label; it has %q", tt.Texts())
	}
	if info.Name != "Advanced" {
		t.Errorf("disclosure name = %q, want the label alone", info.Name)
	}
	if info.Description != "More options" {
		t.Errorf("disclosure description = %q, want the description text", info.Description)
	}
	if !tt.HasText("More options") {
		t.Error("the description does not show")
	}
}

// The panel keeps its body while it shrinks on closing, and drops it once the
// animation ends.
func TestCollapsibleClosingKeepsBodyUntilShrunk(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		Collapsible(c, &open, CollapsibleProps{Label: "Advanced"}, func() {
			ui.Text(c, "Inside")
		})
	}, 360, 240)
	tt.Frame()

	if err := tt.Click("Advanced"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(60 * time.Millisecond)
	if open || !tt.HasText("Inside") {
		t.Fatalf("closing: open %v, shows %v", open, tt.HasText("Inside"))
	}
	tt.Advance(250 * time.Millisecond)
	if tt.HasText("Inside") {
		t.Error("the closed disclosure still shows its body")
	}
}

// The chevron turns with the panel's progress: down closed, up open, and a
// right-to-left layout mirrors the turn.
func TestChevronAngle(t *testing.T) {
	if got := chevronAngle(0, false); got != 0 {
		t.Errorf("closed chevron angle = %v, want 0", got)
	}
	if got := chevronAngle(1, false); got != disclosureTurn {
		t.Errorf("open chevron angle = %v, want %v", got, disclosureTurn)
	}
	if got := chevronAngle(0, true); got != 0 {
		t.Errorf("closed right-to-left chevron angle = %v, want 0", got)
	}
	if got := chevronAngle(1, true); got != -disclosureTurn {
		t.Errorf("open right-to-left chevron angle = %v, want %v", got, -disclosureTurn)
	}
	for _, progress := range []float32{0.25, 0.5, 0.75} {
		ltr, rtl := chevronAngle(progress, false), chevronAngle(progress, true)
		if rtl != -ltr {
			t.Fatalf("angle at progress %v: right-to-left %v, want the mirror of %v", progress, rtl, ltr)
		}
	}
}
