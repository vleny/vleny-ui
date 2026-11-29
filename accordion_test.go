package vlenyui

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

// The header is the first child of its section and the body follows it in the
// panel below, by the panel gap; the panel without a guide indents the body to
// the header text's leading edge, and the header stays inside the section's
// width. The base attaches the header at the moment it is built, so this is the
// check that it is built inside the section's children.
func TestAccordionHeaderAboveBody(t *testing.T) {
	var root ui.Rect
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		e := Accordion(c, []AccordionItem{
			{Label: "General", Open: &open, Body: func() { ui.Text(c, "Save") }},
		})
		root = e.Bounds()
	}, 400, 300)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()

	header := disclosureBounds(t, tt, "General")
	body, ok := tt.Find("Save")
	if !ok {
		t.Fatal("the open section does not show its body")
	}
	if want := header.Y + header.H + CollapsiblePanelGap; !near(body.Y, want) {
		t.Errorf("body at Y %v, want %v: the header ends at %v and the panel gap is %v",
			body.Y, want, header.Y+header.H, CollapsiblePanelGap)
	}
	if !near(body.X, CollapsiblePadX) {
		t.Errorf("body starts at X %v, want %v: its leading edge should line up with the header text",
			body.X, CollapsiblePadX)
	}
	if header.X < root.X || header.X+header.W > root.X+root.W {
		t.Errorf("header %+v is not inside the accordion's width %+v", header, root)
	}
}

// A nil Open keeps the section's own state, collapsed at first, so a stack of
// zero-value states starts closed without any pointer.
func TestAccordionNilOpenStartsCollapsed(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		Accordion(c, []AccordionItem{
			{Label: "General", Body: func() { ui.Text(c, "Save") }},
			{Label: "Privacy", Body: func() { ui.Text(c, "Tracking") }},
		})
	}, 400, 300)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()

	if disclosureExpanded(t, tt, "General") || disclosureExpanded(t, tt, "Privacy") {
		t.Fatal("a nil Open did not start collapsed")
	}
	if tt.HasText("Save") || tt.HasText("Tracking") {
		t.Fatal("the collapsed sections show their bodies")
	}

	if err := tt.Click("General"); err != nil {
		t.Fatal(err)
	}
	for frame := 0; frame < 3; frame++ {
		tt.Frame()
		if !disclosureExpanded(t, tt, "General") || !tt.HasText("Save") {
			t.Fatalf("frame %d: the opened section closed itself", frame)
		}
		if disclosureExpanded(t, tt, "Privacy") {
			t.Fatalf("frame %d: opening General changed Privacy", frame)
		}
	}
}

// Two accordions on one page keep their own open state across frames.
func TestAccordionsKeepIndependentState(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Gap(8).Children(func() {
			ui.Column(c).Width(180).Children(func() {
				Accordion(c, []AccordionItem{
					{Label: "Left", Body: func() { ui.Text(c, "Left body") }},
				})
			})
			ui.Column(c).Width(180).Children(func() {
				Accordion(c, []AccordionItem{
					{Label: "Right", Body: func() { ui.Text(c, "Right body") }},
				})
			})
		})
	}, 400, 300)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()

	if err := tt.Click("Left"); err != nil {
		t.Fatal(err)
	}
	for frame := 0; frame < 2; frame++ {
		tt.Frame()
		if !disclosureExpanded(t, tt, "Left") || disclosureExpanded(t, tt, "Right") {
			t.Fatalf("frame %d: opening Left: Left %v, Right %v",
				frame, disclosureExpanded(t, tt, "Left"), disclosureExpanded(t, tt, "Right"))
		}
	}

	if err := tt.Click("Right"); err != nil {
		t.Fatal(err)
	}
	if !disclosureExpanded(t, tt, "Left") || !disclosureExpanded(t, tt, "Right") {
		t.Fatalf("clicking Right: Left %v, Right %v",
			disclosureExpanded(t, tt, "Left"), disclosureExpanded(t, tt, "Right"))
	}

	if err := tt.Click("Left"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if disclosureExpanded(t, tt, "Left") || !disclosureExpanded(t, tt, "Right") {
		t.Fatalf("closing Left: Left %v, Right %v",
			disclosureExpanded(t, tt, "Left"), disclosureExpanded(t, tt, "Right"))
	}
}

// A keyed section keeps its open state when the list reorders or drops a
// neighbour: the kit-held state follows the key, not the position.
func TestAccordionKeyKeepsStateAcrossReorder(t *testing.T) {
	type section struct{ key, label string }
	items := []section{{"a", "Alpha"}, {"b", "Beta"}}
	view := func(c *ui.Context) {
		built := make([]AccordionItem, len(items))
		for i, s := range items {
			built[i] = AccordionItem{Key: s.key, Label: s.label}
		}
		Accordion(c, built)
	}
	tt := ui.NewTester(view, 400, 300)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()

	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !disclosureExpanded(t, tt, "Beta") || disclosureExpanded(t, tt, "Alpha") {
		t.Fatal("clicking Beta did not open only Beta")
	}

	items = []section{{"b", "Beta"}, {"a", "Alpha"}}
	tt.Frame()
	tt.Frame()
	if !disclosureExpanded(t, tt, "Beta") || disclosureExpanded(t, tt, "Alpha") {
		t.Fatalf("after reordering: Beta %v, Alpha %v; the state followed the position",
			disclosureExpanded(t, tt, "Beta"), disclosureExpanded(t, tt, "Alpha"))
	}

	items = []section{{"b", "Beta"}}
	tt.Frame()
	tt.Frame()
	if !disclosureExpanded(t, tt, "Beta") {
		t.Fatal("after dropping Alpha: Beta lost its open state")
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
	if disclosureExpanded(t, tt, "General") {
		t.Error("a section with a nil body did not start collapsed")
	}
	if err := tt.Click("General"); err != nil {
		t.Fatal(err)
	}
	if !disclosureExpanded(t, tt, "General") {
		t.Error("a section with a nil body did not open")
	}
}
