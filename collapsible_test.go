package uikit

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

// A nil open keeps the disclosure's own state, starting expanded, and a click
// closes it for good rather than only for the frame.
func TestCollapsibleNilOpenHoldsState(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		Collapsible(c, nil, CollapsibleProps{Label: "Advanced"}, func() {
			ui.Text(c, "Inside")
		})
	}, 360, 240)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()

	if !disclosureExpanded(t, tt, "Advanced") || !tt.HasText("Inside") {
		t.Fatal("a nil open did not start expanded")
	}
	if err := tt.Click("Advanced"); err != nil {
		t.Fatal(err)
	}
	for frame := 0; frame < 3; frame++ {
		tt.Frame()
		if disclosureExpanded(t, tt, "Advanced") || tt.HasText("Inside") {
			t.Fatalf("frame %d: the closed disclosure reopened itself", frame)
		}
	}
}

// The description is context, not the trigger's name; it still shows.
func TestCollapsibleDescriptionIsNotTheName(t *testing.T) {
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

// The chevron turns with the panel's progress: down closed, up open, and never
// backwards in between.
func TestChevronAngleFollowsProgress(t *testing.T) {
	if got := chevronAngle(0); got != 0 {
		t.Errorf("closed chevron angle = %v, want 0", got)
	}
	if got := chevronAngle(1); got != disclosureTurn {
		t.Errorf("open chevron angle = %v, want %v", got, disclosureTurn)
	}
	prev := float32(0)
	for _, progress := range []float32{0.25, 0.5, 0.75} {
		angle := chevronAngle(progress)
		if angle <= prev || angle >= disclosureTurn {
			t.Fatalf("angle at progress %v = %v, want it between %v and %v", progress, angle, prev, disclosureTurn)
		}
		prev = angle
	}
}
