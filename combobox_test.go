package uikit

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
