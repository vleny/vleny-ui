package uikit

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A click toggles only the section it lands on; a section's body is there only
// while that section is open.
func TestAccordionClickTogglesOne(t *testing.T) {
	general, privacy := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		Accordion(c, []AccordionItem{
			{Label: "General", Open: &general, Body: func() { ui.Text(c, "Save") }},
			{Label: "Privacy", Open: &privacy, Body: func() { ui.Text(c, "Tracking") }},
		})
	}, 400, 300)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()

	if err := tt.Click("General"); err != nil {
		t.Fatal(err)
	}
	if general || tt.HasText("Save") {
		t.Errorf("clicking General: open %v, shows its body %v", general, tt.HasText("Save"))
	}
	if privacy {
		t.Error("clicking General closed Privacy too")
	}
	if err := tt.Click("Privacy"); err != nil {
		t.Fatal(err)
	}
	if !privacy || !tt.HasText("Tracking") || general {
		t.Errorf("clicking Privacy: open %v, shows %v, General open %v",
			privacy, tt.HasText("Tracking"), general)
	}
}

// The arrows, Home and End move the focus between the headers.
func TestAccordionKeysMoveFocus(t *testing.T) {
	general, privacy, advanced := true, false, false
	tt := ui.NewTester(func(c *ui.Context) {
		Accordion(c, []AccordionItem{
			{Label: "General", Open: &general},
			{Label: "Privacy", Open: &privacy},
			{Label: "Advanced", Open: &advanced},
		})
	}, 400, 300)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()

	if err := tt.Click("General"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("General") {
		t.Fatal("clicking a header did not focus it")
	}
	steps := []struct {
		key  ui.Key
		want string
	}{
		{ui.KeyDown, "Privacy"},
		{ui.KeyDown, "Advanced"},
		{ui.KeyDown, "Advanced"},
		{ui.KeyUp, "Privacy"},
		{ui.KeyHome, "General"},
		{ui.KeyEnd, "Advanced"},
		{ui.KeyUp, "Privacy"},
	}
	for _, step := range steps {
		tt.Key(0, step.key)
		if !tt.Focused(step.want) {
			t.Fatalf("%v did not move the focus to %s", step.key, step.want)
		}
	}
}

// Enter and Space toggle the section whose header has the focus, and the
// section's expanded state follows.
func TestAccordionKeysToggle(t *testing.T) {
	general, privacy := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		Accordion(c, []AccordionItem{
			{Label: "General", Open: &general, Body: func() { ui.Text(c, "Save") }},
			{Label: "Privacy", Open: &privacy, Body: func() { ui.Text(c, "Tracking") }},
		})
	}, 400, 300)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()

	if err := tt.Click("General"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !general || !tt.HasText("Save") {
		t.Fatal("Enter did not open General")
	}
	tt.Key(0, ui.KeySpace)
	if general || tt.HasText("Save") {
		t.Fatal("Space did not close General")
	}
	if privacy {
		t.Error("toggling General changed Privacy")
	}
}

// A nil Open keeps the section's own state, expanded at first, so a stack of
// zero-value states opens without any pointer.
func TestAccordionNilOpenStartsExpanded(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		Accordion(c, []AccordionItem{
			{Label: "General", Body: func() { ui.Text(c, "Save") }},
			{Label: "Privacy", Body: func() { ui.Text(c, "Tracking") }},
		})
	}, 400, 300)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()

	if !disclosureExpanded(t, tt, "General") || !disclosureExpanded(t, tt, "Privacy") {
		t.Fatal("a nil Open did not start expanded")
	}
	if !tt.HasText("Save") || !tt.HasText("Tracking") {
		t.Fatal("the expanded sections do not show their bodies")
	}

	if err := tt.Click("General"); err != nil {
		t.Fatal(err)
	}
	for frame := 0; frame < 3; frame++ {
		tt.Frame()
		if disclosureExpanded(t, tt, "General") || tt.HasText("Save") {
			t.Fatalf("frame %d: the closed section reopened itself", frame)
		}
		if !disclosureExpanded(t, tt, "Privacy") {
			t.Fatalf("frame %d: closing General changed Privacy", frame)
		}
	}
}

// A nil body draws an empty panel, and an empty item list draws an empty stack;
// neither is a crash.
func TestAccordionZeroValues(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		Accordion(c, []AccordionItem{{Label: "General"}})
		Accordion(c, nil)
	}, 400, 300)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	if !disclosureExpanded(t, tt, "General") {
		t.Error("a section with a nil body did not open")
	}
}
