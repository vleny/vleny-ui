package vlenyui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// comboboxTester shows one labeled combobox, wide enough to open and filter.
func comboboxTester(text *ui.Signal[string], options []string, p ComboboxProps) *ui.Tester {
	if p.Width == 0 {
		p.Width = 200
	}
	return ui.NewTester(func() {
		Combobox(text, options, p).Label("Font")
	}, 320, 240)
}

// Down opens the popup and shows every option, the arrows move the highlight,
// and Enter writes the choice into both the text and the accessible value.
func TestComboboxOpensChoosesAndCloses(t *testing.T) {
	text := ui.NewSignal("")
	options := []string{"Alpha", "Beta", "Gamma"}
	tt := comboboxTester(text, options, ComboboxProps{})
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
	if got := text.Get(); got != "Beta" {
		t.Errorf("Enter chose %q, want %q", got, "Beta")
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
	text := ui.NewSignal("")
	options := []string{"Alpha", "Beta", "Gamma"}
	tt := comboboxTester(text, options, ComboboxProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Type("be")
	if got := text.Get(); got != "be" {
		t.Fatalf("typed text = %q, want %q", got, "be")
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

// Two equal options keep their own rows: the popup shows both instead of
// collapsing them into one shared key.
func TestComboboxDuplicateOptionsStaySeparate(t *testing.T) {
	text := ui.NewSignal("")
	tt := comboboxTester(text, []string{"Alpha", "Beta", "Alpha"}, ComboboxProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	count := 0
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleListItem && node.Name == "Alpha" {
			count++
		}
	}
	if count != 2 {
		t.Errorf("the popup shows %d Alpha rows, want 2", count)
	}
}

// The placeholder shows in the empty input and is what assistive technology
// reads in its place.
func TestComboboxPlaceholder(t *testing.T) {
	text := ui.NewSignal("")
	tt := comboboxTester(text, []string{"Alpha"}, ComboboxProps{Placeholder: "Pick one"})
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
	if got := text.Get(); got != "" {
		t.Errorf("showing the placeholder changed the text to %q", got)
	}
}

// An empty placeholder clears the base's localized one, so the kit never shows
// product copy of its own. In 1.0 a view runs once and ComboboxProps is read as
// the control is built, so a plain variable changed later cannot rebuild the
// placeholder; the caller re-mounts the combobox, or reads its own signal while
// building. The old "placeholder updates" probe has no in-place 1.0 equivalent,
// so this test pins the empty value's behavior instead.
func TestComboboxEmptyPlaceholder(t *testing.T) {
	text := ui.NewSignal("")
	tt := ui.NewTester(func() {
		Combobox(text, []string{"Alpha"}, ComboboxProps{}).Label("Font")
	}, 320, 240)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleComboBox, "Font")
	if !ok {
		t.Fatal("the combobox is not named Font")
	}
	if info.Placeholder != "" {
		t.Errorf("placeholder = %q, want none", info.Placeholder)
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
	text := ui.NewSignal("")
	tt := comboboxTester(text, []string{"Alpha", "Beta", "Gamma"}, ComboboxProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown) // open, the highlight on Alpha
	tt.Key(0, ui.KeyDown) // Beta
	tt.Key(0, ui.KeyEnter)
	if got := text.Get(); got != "Beta" {
		t.Fatalf("Enter chose %q, want %q", got, "Beta")
	}
	tt.Type("x")
	if got := text.Get(); got != "x" {
		t.Errorf("typing after a choice = %q, want %q, the choice replaced", got, "x")
	}
}

// A disabled combobox takes no focus, opens no popup and keeps its text.
func TestComboboxDisabled(t *testing.T) {
	text := ui.NewSignal("")
	tt := comboboxTester(text, []string{"Alpha"}, ComboboxProps{Disabled: true})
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
	if got := text.Get(); got != "" {
		t.Errorf("typing into a disabled combobox changed the text to %q", got)
	}
}

// A click on an option chooses it, as Enter does.
func TestComboboxClickChooses(t *testing.T) {
	text := ui.NewSignal("")
	tt := comboboxTester(text, []string{"Alpha", "Beta", "Gamma"}, ComboboxProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	item, ok := tt.AccessByRole(ui.RoleListItem, "Gamma")
	if !ok {
		t.Fatal("the open popup does not show Gamma")
	}
	r := item.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if got := text.Get(); got != "Gamma" {
		t.Errorf("clicking Gamma = %q, want %q", got, "Gamma")
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Error("choosing an option left the popup open")
	}
}

// Escape closes an open popup.
func TestComboboxEscapeCloses(t *testing.T) {
	text := ui.NewSignal("")
	tt := comboboxTester(text, []string{"Alpha", "Beta"}, ComboboxProps{})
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
	text := ui.NewSignal("")
	tt := comboboxTester(text, []string{"Alpha", "Beta", "Gamma"}, ComboboxProps{})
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
	if got := text.Get(); got != "Beta" {
		t.Errorf("Enter right to left chose %q, want %q", got, "Beta")
	}
}

// comboboxPads puts the chevron's slot at the inline end: the right, or the
// left right to left, and the control padding at the other side.
func TestComboboxPads(t *testing.T) {
	left, right := comboboxPads(false)
	if left != controlPadX || right != comboboxChevronSlot {
		t.Errorf("left to right pads = %v, %v, want %v, %v",
			left, right, controlPadX, comboboxChevronSlot)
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
		Combobox[[]string](nil, nil, ComboboxProps{})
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

// A long Combobox virtualizes its popup: opening builds only the rows in view,
// filtering narrows them, and Enter chooses the highlighted option. A filter
// that narrows the list below the threshold keeps the virtual list.
func TestComboboxLongListVirtualizes(t *testing.T) {
	text := ui.NewSignal("")
	var options []string
	for i := 0; i < 200; i++ {
		options = append(options, fmt.Sprintf("Option %03d", i))
	}
	tt := ui.NewTester(func() {
		Combobox(text, options, ComboboxProps{Width: 200}).Label("Font")
	}, 320, 240)
	tt.Frame()

	before := tt.Stats()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Advance(2 * MotionNormal)
	if made := tt.Stats().Made - before.Made; made > 120 {
		t.Errorf("opening 200 options made %d nodes, want only the rows in view", made)
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Option 000"); !ok {
		t.Fatal("the open popup does not show Option 000")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Option 199"); ok {
		t.Error("the open popup built an off-screen option")
	}

	tt.Type("Option 199")
	for _, hidden := range []string{"Option 000", "Option 198"} {
		if _, ok := tt.AccessByRole(ui.RoleListItem, hidden); ok {
			t.Errorf("the filtered popup still shows %q", hidden)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Option 199"); !ok {
		t.Fatal("the filtered popup does not show Option 199")
	}
	tt.Key(0, ui.KeyEnter)
	if got := text.Get(); got != "Option 199" {
		t.Errorf("Enter chose %q, want Option 199", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Error("Enter left the popup open")
	}
}
