package vlenyui

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// comboboxTester shows one labeled combobox, wide enough to open and filter.
func comboboxTester(text *string, options []string, p ComboboxProps) *ui.Tester {
	if p.Width == 0 {
		p.Width = 200
	}
	return ui.NewTester(func(c *ui.Context) {
		Combobox(c, text, options, p).Label("Font")
	}, 320, 240)
}

// Down opens the popup and shows every option, the arrows move the highlight,
// and Enter writes the choice into both the text and the accessible value.
func TestComboboxOpensChoosesAndCloses(t *testing.T) {
	text := ""
	options := []string{"Alpha", "Beta", "Gamma"}
	tt := comboboxTester(&text, options, ComboboxProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if _, ok := tt.AccessByRole(ui.RoleList, ""); !ok {
		t.Fatal("Down did not open the popup")
	}
	for _, opt := range options {
		if _, ok := tt.AccessByRole(ui.RoleListItem, opt); !ok {
			t.Fatalf("the open popup does not show %q", opt)
		}
	}

	tt.Key(0, ui.KeyDown) // the highlight moves to Beta
	tt.Key(0, ui.KeyEnter)
	if text != "Beta" {
		t.Errorf("Enter chose %q, want %q", text, "Beta")
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Error("Enter left the popup open")
	}
	info, ok := tt.AccessByRole(ui.RoleComboBox, "Font")
	if !ok {
		t.Fatal("the combobox is not named Font")
	}
	if info.Value != "Beta" {
		t.Errorf("combobox value = %q, want the choice %q", info.Value, "Beta")
	}
}

// Typing filters the popup to the matching options, ignoring case, and the
// text keeps what was typed.
func TestComboboxFiltersAsTyped(t *testing.T) {
	text := ""
	options := []string{"Alpha", "Beta", "Gamma"}
	tt := comboboxTester(&text, options, ComboboxProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Type("be")
	if text != "be" {
		t.Fatalf("typed text = %q, want %q", text, "be")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Beta"); !ok {
		t.Fatal("the filtered popup does not show Beta")
	}
	for _, hidden := range []string{"Alpha", "Gamma"} {
		if _, ok := tt.AccessByRole(ui.RoleListItem, hidden); ok {
			t.Errorf("the filtered popup still shows %q", hidden)
		}
	}
}

// The placeholder shows in the empty input and is what assistive technology
// reads in its place.
func TestComboboxPlaceholder(t *testing.T) {
	text := ""
	tt := comboboxTester(&text, []string{"Alpha"}, ComboboxProps{Placeholder: "Pick one"})
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleComboBox, "Font")
	if !ok {
		t.Fatal("the combobox is not named Font")
	}
	if info.Placeholder != "Pick one" {
		t.Errorf("placeholder = %q, want %q", info.Placeholder, "Pick one")
	}
	if info.Value != "" {
		t.Errorf("value = %q, want an empty input", info.Value)
	}
	if text != "" {
		t.Errorf("showing the placeholder changed the text to %q", text)
	}
}

// An empty placeholder clears the one set before, so the prop follows the
// caller's state.
func TestComboboxPlaceholderUpdates(t *testing.T) {
	text := ""
	placeholder := "Pick one"
	tt := ui.NewTester(func(c *ui.Context) {
		Combobox(c, &text, []string{"Alpha"}, ComboboxProps{Placeholder: placeholder}).Label("Font")
	}, 320, 240)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleComboBox, "Font")
	if !ok {
		t.Fatal("the combobox is not named Font")
	}
	if info.Placeholder != "Pick one" {
		t.Fatalf("placeholder = %q, want %q", info.Placeholder, "Pick one")
	}
	placeholder = ""
	tt.Frame()
	info, ok = tt.AccessByRole(ui.RoleComboBox, "Font")
	if !ok {
		t.Fatal("the combobox is not named Font after the rebuild")
	}
	if info.Placeholder != "" {
		t.Errorf("cleared placeholder = %q, want none", info.Placeholder)
	}
}

// comboboxMatching keeps the options containing the query, ignoring case and
// surrounding spaces, and puts those starting with it first.
func TestComboboxMatching(t *testing.T) {
	options := []string{"Alphabet", "Beta", "gamma", "BETA"}
	cases := []struct {
		name  string
		query string
		want  []string
	}{
		{"prefix first", "bet", []string{"Beta", "BETA", "Alphabet"}},
		{"ignores case", "BET", []string{"Beta", "BETA", "Alphabet"}},
		{"ignores spaces", " bet ", []string{"Beta", "BETA", "Alphabet"}},
		{"no match", "zeta", nil},
		{"blank shows all", "  ", options},
	}
	for _, tc := range cases {
		got := comboboxMatching(options, tc.query)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: comboboxMatching(%q) = %v, want %v", tc.name, tc.query, got, tc.want)
		}
	}
}

// After a choice the whole text is selected, so the next keystroke replaces it
// instead of appending or splitting it.
func TestComboboxTypingAfterChoiceReplaces(t *testing.T) {
	text := ""
	tt := comboboxTester(&text, []string{"Alpha", "Beta", "Gamma"}, ComboboxProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown) // open, the highlight on Alpha
	tt.Key(0, ui.KeyDown) // Beta
	tt.Key(0, ui.KeyEnter)
	if text != "Beta" {
		t.Fatalf("Enter chose %q, want %q", text, "Beta")
	}
	tt.Type("x")
	if text != "x" {
		t.Errorf("typing after a choice = %q, want %q, the choice replaced", text, "x")
	}
}

// A disabled combobox takes no focus, opens no popup and keeps its text.
func TestComboboxDisabled(t *testing.T) {
	text := ""
	tt := comboboxTester(&text, []string{"Alpha"}, ComboboxProps{Disabled: true})
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleComboBox, "Font")
	if !ok || !info.Disabled {
		t.Fatalf("combobox = (%+v, %v), want it disabled", info, ok)
	}
	tt.Key(0, ui.KeyTab)
	if info, ok := tt.AccessByRole(ui.RoleComboBox, "Font"); ok && info.Focused {
		t.Error("a disabled combobox took the focus")
	}
	tt.Key(0, ui.KeyDown)
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Error("a disabled combobox opened its popup")
	}
	tt.Type("a")
	if text != "" {
		t.Errorf("typing into a disabled combobox changed the text to %q", text)
	}
}

// A click on an option chooses it, as Enter does.
func TestComboboxClickChooses(t *testing.T) {
	text := ""
	tt := comboboxTester(&text, []string{"Alpha", "Beta", "Gamma"}, ComboboxProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	item, ok := tt.AccessByRole(ui.RoleListItem, "Gamma")
	if !ok {
		t.Fatal("the open popup does not show Gamma")
	}
	r := item.Bounds
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if text != "Gamma" {
		t.Errorf("clicking Gamma = %q, want %q", text, "Gamma")
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Error("choosing an option left the popup open")
	}
}

// Escape closes an open popup.
func TestComboboxEscapeCloses(t *testing.T) {
	text := ""
	tt := comboboxTester(&text, []string{"Alpha", "Beta"}, ComboboxProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if _, ok := tt.AccessByRole(ui.RoleList, ""); !ok {
		t.Fatal("Down did not open the popup")
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Error("Escape left the popup open")
	}
}

// Right to left keeps the filtering and the choice: the direction moves where
// the parts sit, not what typing and Enter do.
func TestComboboxRTLFiltersAndChooses(t *testing.T) {
	text := ""
	tt := comboboxTester(&text, []string{"Alpha", "Beta", "Gamma"}, ComboboxProps{})
	tt.SetDirection(ui.RightToLeft)

	tt.Key(0, ui.KeyTab)
	tt.Type("be")
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Beta"); !ok {
		t.Fatal("the filtered popup right to left does not show Beta")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Alpha"); ok {
		t.Error("the filtered popup right to left still shows Alpha")
	}
	tt.Key(0, ui.KeyEnter)
	if text != "Beta" {
		t.Errorf("Enter right to left chose %q, want %q", text, "Beta")
	}
}

// comboboxPads puts the chevron's slot at the inline end: the right, or the
// left right to left, and the control padding at the other side.
func TestComboboxPads(t *testing.T) {
	left, right := comboboxPads(false)
	if left != ControlPadX || right != comboboxChevronSlot {
		t.Errorf("left to right pads = %v, %v, want %v, %v",
			left, right, ControlPadX, comboboxChevronSlot)
	}
	rtlLeft, rtlRight := comboboxPads(true)
	if rtlLeft != right || rtlRight != left {
		t.Errorf("right to left pads = %v, %v, want the left to right pads swapped %v, %v",
			rtlLeft, rtlRight, right, left)
	}
}

// Combobox needs the text it edits; a nil one is a programming error, caught
// before the context is read.
func TestComboboxNilTextPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		Combobox(nil, nil, nil, ComboboxProps{})
	})
	if !panicked {
		t.Fatal("Combobox with a nil text pointer did not panic")
	}
	if !strings.Contains(msg, "Combobox") || !strings.Contains(msg, "text") {
		t.Fatalf("panic message = %q, want it to name Combobox and the text pointer", msg)
	}
}

// The combobox draws its chevron from the embedded set; a missing name is a
// programming error the renderer would panic on.
func TestComboboxIconsAreEmbedded(t *testing.T) {
	Icon("chevron-down")
}
