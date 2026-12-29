package vlenyui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// autocompleteTester shows one labeled autocomplete, wide enough to open and
// filter.
func autocompleteTester(value *ui.Signal[string], suggestions []string, p AutocompleteProps) *ui.Tester {
	if p.Width == 0 {
		p.Width = 200
	}
	return ui.NewTester(func() {
		Autocomplete(value, suggestions, p).Label("City")
	}, 320, 240)
}

// Typing filters the suggestions, and a click on one fills the value.
func TestAutocompleteFiltersAndClickChooses(t *testing.T) {
	value := ui.NewSignal("")
	cities := []string{"Paris", "Parma", "Lyon", "Comparis"}
	tt := autocompleteTester(value, cities, AutocompleteProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Type("par")
	if got := value.Get(); got != "par" {
		t.Fatalf("typed text = %q, want %q", got, "par")
	}
	for _, want := range []string{"Paris", "Parma", "Comparis"} {
		if _, ok := tt.AccessByRole(ui.RoleListItem, want); !ok {
			t.Fatalf("the filtered popup does not show %q", want)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Lyon"); ok {
		t.Error("the filtered popup still shows Lyon")
	}

	if err := tt.Click("Parma"); err != nil {
		t.Fatalf("click Parma: %v", err)
	}
	if got := value.Get(); got != "Parma" {
		t.Errorf("clicking Parma = %q, want %q", got, "Parma")
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Error("choosing a suggestion left the popup open")
	}
}

// Enter takes the suggestion the arrows are on, and the caret stays at its end
// so typing continues the choice instead of replacing it.
func TestAutocompleteEnterChooses(t *testing.T) {
	value := ui.NewSignal("")
	tt := autocompleteTester(value, []string{"Paris", "Parma", "Lyon"}, AutocompleteProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Type("par")
	tt.Key(0, ui.KeyDown) // the highlight moves to Paris
	tt.Key(0, ui.KeyDown) // and on to Parma
	tt.Key(0, ui.KeyEnter)
	if got := value.Get(); got != "Parma" {
		t.Fatalf("Enter chose %q, want %q", got, "Parma")
	}
	tt.Type("x")
	if got := value.Get(); got != "Parmax" {
		t.Errorf("typing after a choice = %q, want %q, appended at the caret", got, "Parmax")
	}
}

// Two equal suggestions keep their own rows: the popup shows both instead of
// collapsing them into one shared key.
func TestAutocompleteDuplicateSuggestionsStaySeparate(t *testing.T) {
	value := ui.NewSignal("")
	tt := autocompleteTester(value, []string{"Paris", "Parma", "Paris"}, AutocompleteProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Type("par")
	count := 0
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleListItem && node.Name == "Paris" {
			count++
		}
	}
	if count != 2 {
		t.Errorf("the popup shows %d Paris rows, want 2", count)
	}
}

// A blank text offers nothing: the popup opens with no rows, and the arrow
// keys have nothing to move to.
func TestAutocompleteBlankTextShowsNoRows(t *testing.T) {
	value := ui.NewSignal("")
	tt := autocompleteTester(value, []string{"Paris", "Parma"}, AutocompleteProps{})
	tt.Frame()

	if err := tt.Click("City"); err != nil {
		t.Fatalf("click City: %v", err)
	}
	if tt.HasText("Paris") {
		t.Error("a blank text shows suggestions")
	}
	tt.Key(0, ui.KeyDown)
	if tt.HasText("Paris") {
		t.Error("Down on a blank text shows suggestions")
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Error("a popup with no rows is still visible")
	}
}

// The suggestion equal to the text is not offered again, so a finished value
// leaves nothing to take; the match ignores case.
func TestAutocompleteLeavesOutTheTextItself(t *testing.T) {
	value := ui.NewSignal("")
	tt := autocompleteTester(value, []string{"Paris", "Parma"}, AutocompleteProps{})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Type("pari")
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Paris"); !ok {
		t.Fatal("typing pari does not offer Paris")
	}
	tt.Type("s")
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Paris"); ok {
		t.Error("the suggestion equal to the text is offered again")
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Error("a popup holding only the text's own suggestion still shows")
	}
}

// The input takes the kit's inline height, as Input does.
func TestAutocompleteHeight(t *testing.T) {
	value := ui.NewSignal("")
	tt := autocompleteTester(value, []string{"Paris"}, AutocompleteProps{})
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleComboBox, "City")
	if !ok {
		t.Fatal("the autocomplete is not a combo box named City")
	}
	if !near(info.Bounds.H, InlineHeight) {
		t.Errorf("input height = %v, want the InlineHeight token %v", info.Bounds.H, InlineHeight)
	}
}

// Autocomplete needs the value it edits; a nil one is a programming error,
// caught before the context is read.
func TestAutocompleteNilValuePanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		Autocomplete[[]string](nil, nil, AutocompleteProps{})
	})
	if !panicked {
		t.Fatal("Autocomplete with a nil value pointer did not panic")
	}
	if !strings.Contains(msg, "Autocomplete") || !strings.Contains(msg, "value") {
		t.Fatalf("panic message = %q, want it to name Autocomplete and the value pointer", msg)
	}
}

// A long Autocomplete virtualizes its popup: only the rows in view are built
// while filtering, and Enter chooses the highlighted suggestion.
func TestAutocompleteLongListVirtualizes(t *testing.T) {
	value := ui.NewSignal("")
	var suggestions []string
	for i := 0; i < 200; i++ {
		suggestions = append(suggestions, fmt.Sprintf("City %03d", i))
	}
	tt := ui.NewTester(func() {
		Autocomplete(value, suggestions, AutocompleteProps{Width: 200}).Label("City")
	}, 320, 240)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	before := tt.Stats()
	tt.Type("City")
	tt.Advance(2 * MotionNormal)
	if made := tt.Stats().Made - before.Made; made > 140 {
		t.Errorf("opening 200 suggestions made %d nodes, want only the rows in view", made)
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); !ok {
		t.Fatal("typing did not open the popup")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "City 000"); !ok {
		t.Fatal("the popup does not show City 000")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "City 199"); ok {
		t.Error("the popup built an off-screen suggestion")
	}

	tt.Type(" 199")
	if _, ok := tt.AccessByRole(ui.RoleListItem, "City 000"); ok {
		t.Error("the filtered popup still shows City 000")
	}
	tt.Key(0, ui.KeyEnter)
	if got := value.Get(); got != "City 199" {
		t.Errorf("Enter chose %q, want City 199", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Error("Enter left the popup open")
	}
}
