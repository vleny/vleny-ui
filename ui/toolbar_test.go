package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// toolbarView shows one toolbar for the tests below. A nil body leaves the
// band empty, as the zero ToolbarProps does.
func toolbarView(p ToolbarProps, body func(*ui.Context)) *ui.Tester {
	return ui.NewTester(func() {
		var run func()
		if body != nil {
			run = func() { body() }
		}
		Toolbar(p, run)
	}, 400, 200)
}

// An empty toolbar draws the band at the page token's height and, when named,
// is exposed as a toolbar under that name; a nil body is not an error.
func TestToolbarEmptyBand(t *testing.T) {
	tt := toolbarView(ToolbarProps{Label: "Actions"}, nil)

	bar, ok := tt.AccessByRole(ui.RoleToolbar, "Actions")
	if !ok {
		t.Fatal("the named toolbar has no toolbar role")
	}
	if bar.Bounds.H != toolbarHeight {
		t.Errorf("empty toolbar height = %v, want the toolbarHeight token %v", bar.Bounds.H, toolbarHeight)
	}
}

// Controls built in the body keep their kit look and their clicks: the click
// reaches the callback the caller gave the button.
func TestToolbarButtonClicks(t *testing.T) {
	clicked := ""
	tt := toolbarView(ToolbarProps{Label: "Actions"}, func() {
		// TODO(mygo 1.0): this handler changes clicked, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		SecondaryButton("Save").OnClick(func() {
			clicked = "Save"
		})
		SecondaryButton("Cancel").OnClick(func() {
			clicked = "Cancel"
		})
	})

	if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); !ok {
		t.Fatal("the toolbar has no button named Save")
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicked != "Save" {
		t.Errorf("clicking Save reported %q, want Save", clicked)
	}
}

// The bar is one stop of Tab, and the arrow keys move along its controls: the
// wrapper leaves MyGo's keyboard roaming in place.
func TestToolbarKeysMoveBetweenControls(t *testing.T) {
	tt := toolbarView(ToolbarProps{Label: "Actions"}, func() {
		SecondaryButton("One")
		SecondaryButton("Two")
	})

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("One") {
		t.Fatal("Tab did not enter the toolbar at its first control")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Two") {
		t.Error("Right did not move to the next control")
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("One") {
		t.Error("Left did not move back to the previous control")
	}
}

// The bar pads its controls 8 from its leading edge and keeps them 8 apart, as
// the rest of the kit's rows do.
func TestToolbarInsetsAndGap(t *testing.T) {
	tt := toolbarView(ToolbarProps{Label: "Actions"}, func() {
		SecondaryButton("One")
		SecondaryButton("Two")
	})

	bar, ok := tt.AccessByRole(ui.RoleToolbar, "Actions")
	if !ok {
		t.Fatal("the toolbar has no toolbar role")
	}
	one, ok := tt.AccessByRole(ui.RoleButton, "One")
	if !ok {
		t.Fatal("the toolbar has no button named One")
	}
	two, ok := tt.AccessByRole(ui.RoleButton, "Two")
	if !ok {
		t.Fatal("the toolbar has no button named Two")
	}
	if got := one.Bounds.X - bar.Bounds.X; got != toolbarPaddingX {
		t.Errorf("the first control starts %v from the edge, want %v", got, toolbarPaddingX)
	}
	if got := two.Bounds.X - (one.Bounds.X + one.Bounds.W); got != toolbarGap {
		t.Errorf("controls are %v apart, want %v", got, toolbarGap)
	}
}

// A narrow bar keeps the controls that fit and puts the rest, from the last,
// into its overflow menu; choosing one clicks it, as MyGo's toolbar does.
func TestToolbarOverflowsToMore(t *testing.T) {
	names := []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo"}
	clicked := ""
	tt := ui.NewTester(func() {
		// A column stretches its children across, as a page does with its
		// bands; the width is what makes the controls overflow.
		ui.Column().Style(s.Width(220)).Children(func() {
			Toolbar(ToolbarProps{Label: "Actions"}, func() {
				for _, name := range names {
					// TODO(mygo 1.0): this handler changes clicked, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					SecondaryButton(name).OnClick(func() {
						clicked = name
					})
				}
			})
		})
	}, 400, 200)

	var shown, hidden []string
	for _, name := range names {
		if tt.HasText(name) {
			shown = append(shown, name)
		} else {
			hidden = append(hidden, name)
		}
	}
	if len(shown) == 0 || len(hidden) == 0 {
		t.Fatalf("at 220 wide the bar shows %q and hides %q; want both some shown and some hidden",
			shown, hidden)
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More"); !ok {
		t.Fatal("the narrow toolbar has no overflow button")
	}

	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(hidden[len(hidden)-1]); err != nil {
		t.Fatalf("choosing %s from the overflow menu: %v", hidden[len(hidden)-1], err)
	}
	if want := hidden[len(hidden)-1]; clicked != want {
		t.Errorf("choosing %s from the overflow menu clicked %q", want, clicked)
	}
}
