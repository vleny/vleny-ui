package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// settingsEdge is the card's hairline. Padding is measured inside it, so a
// reading from the element's bounds starts one past the edge.
const settingsEdge float32 = 1

// settingsView shows one settings control with reduced motion, so a click
// settles its panel in the same frame.
func settingsView(build func()) *ui.Tester {
	tt := ui.NewTester(build, 560, 360)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()
	return tt
}

// A plain card shows its header, its description and the control in the body;
// the header column starts past the leading icon.
func TestSettingsCardShowsTextAndControl(t *testing.T) {
	var cardEl ui.Element
	on := ui.NewSignal(false)
	tt := settingsView(func() {
		cardEl = SettingsCard(SettingsCardProps{
			Header:      "Sync",
			Description: "Keep files up to date",
			Icon:        Icon("settings"),
		}, func() {
			Switch(on).Label("Sync now")
		})
	})
	card := cardEl.Bounds()

	if !tt.HasText("Sync") || !tt.HasText("Keep files up to date") {
		t.Fatalf("the card shows %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "Sync now"); !ok {
		t.Fatal("the control in the body is not reachable")
	}
	hint, ok := tt.Find("Keep files up to date")
	if !ok {
		t.Fatal("the description is not placed")
	}
	if want := card.X + settingsEdge + settingsCardPadX + settingsCardIconSize + settingsCardIconGap; !near(hint.X, want) {
		t.Errorf("header text at X %v, want %v: the icon column should come first", hint.X, want)
	}
	if card.H < settingsCardMinHeight {
		t.Errorf("card is %v high, want at least %v", card.H, settingsCardMinHeight)
	}
	if err := tt.Click("Sync now"); err != nil {
		t.Fatal(err)
	}
	if !on.Get() {
		t.Error("clicking the body control did not toggle it")
	}
}

// A clickable card runs its callback on a click or on Enter and Space while it
// has the focus, and its name carries the description a leaf button hides.
func TestSettingsCardClickAndKeys(t *testing.T) {
	clicks := 0
	name := linkName("Sync", "Keep files up to date")
	tt := settingsView(func() {
		SettingsCard(SettingsCardProps{
			Header:      "Sync",
			Description: "Keep files up to date",
			OnClick:     func() { clicks++ },
		}, nil)
	})

	if err := tt.Click("Sync"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("a click ran the callback %d times, want 1", clicks)
	}
	if !tt.Focused(name) {
		t.Fatal("the click did not focus the card")
	}
	info, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("no button named %q; it has %q", name, tt.Texts())
	}
	if info.Name != name {
		t.Errorf("card name = %q, want the header and the description", info.Name)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if clicks != 3 {
		t.Errorf("Enter and Space ran the callback %d times in all, want 3", clicks)
	}
}

// A disabled card takes neither the pointer nor the focus.
func TestSettingsCardDisabled(t *testing.T) {
	clicks := 0
	name := linkName("Sync", "Keep files up to date")
	tt := settingsView(func() {
		SettingsCard(SettingsCardProps{
			Header:      "Sync",
			Description: "Keep files up to date",
			OnClick:     func() { clicks++ },
			Disabled:    true,
		}, nil)
	})

	if err := tt.Click("Sync"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if clicks != 0 {
		t.Errorf("a disabled card ran its callback %d times", clicks)
	}
	if tt.Focused(name) {
		t.Error("a disabled card took the focus")
	}
}

// The chevron opens and closes the expander, and the items are there only
// while it is open.
func TestSettingsExpanderToggles(t *testing.T) {
	open := ui.NewSignal(false)
	on := ui.NewSignal(false)
	tt := settingsView(func() {
		SettingsExpander(open, SettingsExpanderProps{
			Header:       "Advanced",
			ChevronLabel: "Show all settings",
		}, nil, func() {
			SettingsItem(SettingsCardProps{Header: "Wi-Fi"}, func() {
				Switch(on).Label("Wi-Fi")
			})
		})
	})

	if disclosureExpanded(t, tt, "Show all settings") {
		t.Fatal("the closed expander is expanded")
	}
	if tt.HasText("Wi-Fi") {
		t.Fatal("the closed expander shows its items")
	}
	if err := tt.Click("Show all settings"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() || !disclosureExpanded(t, tt, "Show all settings") || !tt.HasText("Wi-Fi") {
		t.Errorf("after a click: open %v, expanded %v, shows %v",
			open.Get(), disclosureExpanded(t, tt, "Show all settings"), tt.HasText("Wi-Fi"))
	}
	if err := tt.Click("Show all settings"); err != nil {
		t.Fatal(err)
	}
	if open.Get() || disclosureExpanded(t, tt, "Show all settings") || tt.HasText("Wi-Fi") {
		t.Errorf("after a second click: open %v, expanded %v, shows %v",
			open.Get(), disclosureExpanded(t, tt, "Show all settings"), tt.HasText("Wi-Fi"))
	}
}

// The whole header is the toggle: a click on the title or on an empty part of
// the row opens and closes the panel, not only the trailing chevron.
func TestSettingsExpanderWholeHeaderToggles(t *testing.T) {
	open := ui.NewSignal(false)
	tt := settingsView(func() {
		SettingsExpander(open, SettingsExpanderProps{
			Header:       "Advanced",
			Description:  "Rarely changed",
			ChevronLabel: "Show all settings",
		}, nil, func() {
			SettingsItem(SettingsCardProps{Header: "Wi-Fi"}, nil)
		})
	})

	title, ok := tt.Find("Advanced")
	if !ok {
		t.Fatal("the header title is not placed")
	}
	tt.ClickAt(ui.Point{X: title.X + title.W/2, Y: title.Y + title.H/2})
	if !open.Get() || !tt.HasText("Wi-Fi") {
		t.Fatal("a click on the header title did not open the expander")
	}
	toggle, ok := tt.AccessByRole(ui.RoleDisclosure, "Show all settings")
	if !ok {
		t.Fatal("no header toggle")
	}
	// An empty part of the row, between the text and the trailing chevron.
	tt.ClickAt(ui.Point{X: toggle.Bounds.X + toggle.Bounds.W*3/4, Y: toggle.Bounds.Y + toggle.Bounds.H/2})
	if open.Get() || tt.HasText("Wi-Fi") {
		t.Error("a click on the header's empty area did not close the expander")
	}
}

// A nil open keeps the expander's own state, collapsed at first.
func TestSettingsExpanderNilOpenStartsCollapsed(t *testing.T) {
	tt := settingsView(func() {
		SettingsExpander(nil, SettingsExpanderProps{
			Header:       "Advanced",
			ChevronLabel: "Show all settings",
		}, nil, func() {
			SettingsItem(SettingsCardProps{Header: "Wi-Fi"}, nil)
		})
	})

	if disclosureExpanded(t, tt, "Show all settings") || tt.HasText("Wi-Fi") {
		t.Fatal("a nil open did not start collapsed")
	}
	if err := tt.Click("Show all settings"); err != nil {
		t.Fatal(err)
	}
	for frame := range 3 {
		tt.Frame()
		if !disclosureExpanded(t, tt, "Show all settings") || !tt.HasText("Wi-Fi") {
			t.Fatalf("frame %d: the opened expander closed itself", frame)
		}
	}
}

// The control after the header works while the expander is closed, and using
// it does not toggle the expander.
func TestSettingsExpanderContentIsReachable(t *testing.T) {
	open := ui.NewSignal(false)
	on := ui.NewSignal(false)
	tt := settingsView(func() {
		SettingsExpander(open, SettingsExpanderProps{
			Header:       "Network",
			ChevronLabel: "Show network",
		}, func() {
			Switch(on).Label("Wi-Fi")
		}, nil)
	})

	// The control sits above the header's trigger, not inside it, so a reader
	// still finds it.
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "Wi-Fi"); !ok {
		t.Fatal("the header control is hidden from assistive technology")
	}
	if err := tt.Click("Wi-Fi"); err != nil {
		t.Fatal(err)
	}
	if !on.Get() {
		t.Fatal("the header control did not toggle")
	}
	if open.Get() || disclosureExpanded(t, tt, "Show network") {
		t.Error("using the header control toggled the expander")
	}
}

// The item header lines up with the expander header's text, the chevron sits
// at the trailing edge, and a control in an item ends where the header's
// control ends.
func TestSettingsExpanderGeometry(t *testing.T) {
	var rootEl ui.Element
	open := ui.NewSignal(true)
	headerOn, itemOn := ui.NewSignal(false), ui.NewSignal(false)
	tt := settingsView(func() {
		rootEl = SettingsExpander(open, SettingsExpanderProps{
			Header:       "Network",
			Icon:         Icon("settings"),
			ChevronLabel: "Show network",
		}, func() {
			Switch(headerOn).Label("Header switch")
		}, func() {
			SettingsItem(SettingsCardProps{Header: "Wi-Fi"}, func() {
				Switch(itemOn).Label("Item switch")
			})
		})
	})
	root := rootEl.Bounds()

	headerText, ok := tt.Find("Network")
	if !ok {
		t.Fatal("the expander header is not placed")
	}
	itemText, ok := tt.Find("Wi-Fi")
	if !ok {
		t.Fatal("the item is not placed")
	}
	if want := root.X + settingsEdge + settingsItemIndent; !near(headerText.X, want) {
		t.Errorf("expander header text at X %v, want %v", headerText.X, want)
	}
	if !near(itemText.X, headerText.X) {
		t.Errorf("item text at X %v, want the header text's %v", itemText.X, headerText.X)
	}

	toggle, ok := tt.AccessByRole(ui.RoleDisclosure, "Show network")
	if !ok {
		t.Fatal("no header toggle named after the chevron label")
	}
	if want := root.X + settingsEdge; !near(toggle.Bounds.X, want) {
		t.Errorf("the header toggle starts at X %v, want %v", toggle.Bounds.X, want)
	}
	if want := root.W - 2*settingsEdge; !near(toggle.Bounds.W, want) {
		t.Errorf("the header toggle is %v wide, want the row's %v", toggle.Bounds.W, want)
	}
	if toggle.Bounds.H < settingsCardMinHeight {
		t.Errorf("the header toggle is %v high, want at least %v", toggle.Bounds.H, settingsCardMinHeight)
	}

	headerSwitch, ok := tt.Find("Header switch")
	if !ok {
		t.Fatal("the header control is not placed")
	}
	itemSwitch, ok := tt.Find("Item switch")
	if !ok {
		t.Fatal("the item control is not placed")
	}
	if want := root.X + root.W - settingsEdge - settingsItemPadEndNoAction; !near(headerSwitch.X+headerSwitch.W, want) {
		t.Errorf("header control ends at X %v, want %v", headerSwitch.X+headerSwitch.W, want)
	}
	if !near(itemSwitch.X+itemSwitch.W, headerSwitch.X+headerSwitch.W) {
		t.Errorf("item control ends at X %v, want the header control's %v",
			itemSwitch.X+itemSwitch.W, headerSwitch.X+headerSwitch.W)
	}
}

// A right-to-left expander puts the chevron on the left, indents the items
// from the right, and lines the item text up with the header text.
func TestSettingsExpanderRightToLeftMirrors(t *testing.T) {
	var rootEl ui.Element
	open := ui.NewSignal(true)
	tt := settingsView(func() {
		rootEl = SettingsExpander(open, SettingsExpanderProps{
			Header:       "Network",
			Icon:         Icon("settings"),
			ChevronLabel: "Show network",
		}, nil, func() {
			SettingsItem(SettingsCardProps{Header: "Wi-Fi"}, nil)
		})
	})
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Frame()
	root := rootEl.Bounds()

	headerText, ok := tt.Find("Network")
	if !ok {
		t.Fatal("the expander header is not placed")
	}
	itemText, ok := tt.Find("Wi-Fi")
	if !ok {
		t.Fatal("the item is not placed")
	}
	if want := root.X + root.W - settingsEdge - settingsItemIndent; !near(headerText.X+headerText.W, want) {
		t.Errorf("header text ends at X %v, want %v", headerText.X+headerText.W, want)
	}
	if !near(itemText.X+itemText.W, headerText.X+headerText.W) {
		t.Errorf("item text ends at X %v, want the header text's %v",
			itemText.X+itemText.W, headerText.X+headerText.W)
	}
	toggle, ok := tt.AccessByRole(ui.RoleDisclosure, "Show network")
	if !ok {
		t.Fatal("no header toggle named after the chevron label")
	}
	if want := root.X + root.W - settingsEdge; !near(toggle.Bounds.X+toggle.Bounds.W, want) {
		t.Errorf("the header toggle ends at X %v, want the trailing edge %v",
			toggle.Bounds.X+toggle.Bounds.W, want)
	}
}

// A clickable item runs its callback, as a clickable card does.
func TestSettingsItemClick(t *testing.T) {
	open := ui.NewSignal(true)
	clicks := 0
	tt := settingsView(func() {
		SettingsExpander(open, SettingsExpanderProps{
			Header:       "Advanced",
			ChevronLabel: "Show all settings",
		}, nil, func() {
			SettingsItem(SettingsCardProps{
				Header:      "Wi-Fi",
				Description: "Join networks",
				OnClick:     func() { clicks++ },
			}, nil)
		})
	})

	if err := tt.Click(linkName("Wi-Fi", "Join networks")); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Errorf("a click ran the item's callback %d times, want 1", clicks)
	}
}

// Without a chevron label the toggle takes the header's name, so an expander
// is never left unnamed for assistive technology.
func TestSettingsExpanderChevronFallsBackToHeader(t *testing.T) {
	open := ui.NewSignal(false)
	tt := settingsView(func() {
		SettingsExpander(open, SettingsExpanderProps{Header: "Advanced"}, nil, nil)
	})

	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Advanced"); !ok {
		t.Fatalf("no disclosure named after the header; it has %q", tt.Texts())
	}
}

// The expander chevron rests at zero, turns to 180 on the left-to-right open
// state, and to -180 right to left: icons are not mirrored, so the turn swaps.
func TestSettingsChevronTurn(t *testing.T) {
	cases := []struct {
		open, rtl bool
		want      float32
	}{
		{false, false, 0},
		{false, true, 0},
		{true, false, disclosureTurn},
		{true, true, -disclosureTurn},
	}
	for _, c := range cases {
		if got := settingsChevronTurn(c.open, c.rtl); got != c.want {
			t.Errorf("settingsChevronTurn(%v, %v) = %v, want %v", c.open, c.rtl, got, c.want)
		}
	}
}
