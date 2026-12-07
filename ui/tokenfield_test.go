package vlenyui

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// tokenFieldTester shows one labeled token field, wide enough for its chips and
// its suggestions.
func tokenFieldTester(tokens *ui.Signal[[]string], p TokenFieldProps) *ui.Tester {
	if p.Width == 0 {
		p.Width = 320
	}
	if p.Label == "" {
		p.Label = "Tags"
	}
	return ui.NewTester(func() {
		TokenField(tokens, p)
	}, 400, 320)
}

// Enter adds what was typed as a token and clears the input; a comma adds
// every token before it and leaves the rest as the text being typed.
func TestTokenFieldAddsWithEnterAndComma(t *testing.T) {
	tokens := ui.NewSignalFunc([]string(nil), slices.Equal)
	tt := tokenFieldTester(tokens, TokenFieldProps{})
	tt.Frame()

	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Type("alpha")
	tt.Key(0, ui.KeyEnter)
	if got := tokens.Get(); !slices.Equal(got, []string{"alpha"}) {
		t.Fatalf("Enter added %q, want [alpha]", got)
	}

	tt.Type("beta,")
	if got := tokens.Get(); !slices.Equal(got, []string{"alpha", "beta"}) {
		t.Fatalf("a comma added %q, want [alpha beta]", got)
	}
	if info, ok := tt.AccessByRole(ui.RoleTextField, "Tags"); !ok || info.Value != "" {
		t.Fatalf("after a comma the input = (%+v, %v), want it empty", info, ok)
	}
}

// Backspace in the empty input takes out the last token.
func TestTokenFieldBackspaceRemovesLast(t *testing.T) {
	tokens := ui.NewSignalFunc([]string{"alpha", "beta"}, slices.Equal)
	tt := tokenFieldTester(tokens, TokenFieldProps{})
	tt.Frame()

	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyBackspace)
	if got := tokens.Get(); !slices.Equal(got, []string{"alpha"}) {
		t.Fatalf("Backspace left %q, want [alpha]", got)
	}
	tt.Key(0, ui.KeyBackspace)
	if got := tokens.Get(); len(got) != 0 {
		t.Fatalf("a second Backspace left %q, want no tokens", got)
	}
}

// Clicking a suggestion adds it as a token, as Enter on it would.
func TestTokenFieldAddsSuggestionByClick(t *testing.T) {
	tokens := ui.NewSignalFunc([]string(nil), slices.Equal)
	tt := tokenFieldTester(tokens, TokenFieldProps{Suggestions: []string{"Alpha", "Beta", "Gamma"}})
	tt.Frame()

	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Type("al")
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Alpha"); !ok {
		t.Fatalf("typing al showed no Alpha suggestion: %q", tt.Texts())
	}
	if err := tt.Click("Alpha"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	if got := tokens.Get(); !slices.Equal(got, []string{"Alpha"}) {
		t.Fatalf("clicking the suggestion added %q, want [Alpha]", got)
	}
	info, ok := tt.AccessByRole(ui.RoleComboBox, "Tags")
	if !ok {
		t.Fatalf("the input is not a combo box named Tags: %q", tt.Texts())
	}
	if info.Value != "" {
		t.Fatalf("the input = %q after a suggestion, want it empty", info.Value)
	}
}

// The chip's removal button takes that token out and leaves the others.
func TestTokenFieldRemovesChip(t *testing.T) {
	tokens := ui.NewSignalFunc([]string{"alpha", "beta"}, slices.Equal)
	tt := tokenFieldTester(tokens, TokenFieldProps{})
	tt.Frame()

	if err := tt.Click("Remove alpha"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	if got := tokens.Get(); !slices.Equal(got, []string{"beta"}) {
		t.Fatalf("removing the alpha chip left %q, want [beta]", got)
	}
}

// The placeholder reaches the inner input, and assistive technology reads it
// in place of the empty value.
func TestTokenFieldPlaceholder(t *testing.T) {
	tokens := ui.NewSignalFunc([]string(nil), slices.Equal)
	tt := tokenFieldTester(tokens, TokenFieldProps{Placeholder: "Add tags"})
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleTextField, "Tags")
	if !ok {
		t.Fatal("the token field's input is not a text field named Tags")
	}
	if info.Placeholder != "Add tags" {
		t.Errorf("placeholder = %q, want %q", info.Placeholder, "Add tags")
	}
}

// A disabled field takes no input: clicking and typing add no token, and
// assistive technology reports it disabled.
func TestTokenFieldDisabled(t *testing.T) {
	tokens := ui.NewSignalFunc([]string(nil), slices.Equal)
	tt := tokenFieldTester(tokens, TokenFieldProps{Disabled: true})
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleTextField, "Tags")
	if !ok || !info.Disabled {
		t.Fatalf("the input = (%+v, %v), want it disabled", info, ok)
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Type("alpha")
	tt.Key(0, ui.KeyEnter)
	if got := tokens.Get(); len(got) != 0 {
		t.Fatalf("a disabled field added %q, want none", got)
	}
}

// An empty suggestion list leaves the input a plain text field, and adding
// tokens still works: there is nothing to suggest, not nothing to type.
func TestTokenFieldWithoutSuggestions(t *testing.T) {
	tokens := ui.NewSignalFunc([]string(nil), slices.Equal)
	tt := tokenFieldTester(tokens, TokenFieldProps{Suggestions: []string{}})
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleTextField, "Tags"); !ok {
		t.Fatal("without suggestions the input is not a text field named Tags")
	}
	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Type("zig")
	tt.Key(0, ui.KeyEnter)
	if got := tokens.Get(); !slices.Equal(got, []string{"zig"}) {
		t.Fatalf("Enter added %q, want [zig]", got)
	}
}

// TokenField needs the slice it edits; a nil one is a programming error,
// caught before the context is read.
func TestTokenFieldNilTokensPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		TokenField(nil, TokenFieldProps{})
	})
	if !panicked {
		t.Fatal("TokenField with a nil tokens pointer did not panic")
	}
	if !strings.HasPrefix(msg, "vlenyui: ") || !strings.Contains(msg, "TokenField") {
		t.Fatalf("panic message = %q, want it to start with vlenyui: and name TokenField", msg)
	}
}

// tokenFieldMetrics matches an Input's box, except that the height is only a
// floor: the chips wrap.
func TestTokenFieldMetrics(t *testing.T) {
	tk := theme.Dark()
	m := tokenFieldMetrics(&tk)
	if m.height != InlineHeight {
		t.Errorf("min height = %v, want the InlineHeight token %v", m.height, InlineHeight)
	}
	if m.padY != controlPadY || m.padX != controlPadX {
		t.Errorf("padding = %v, %v, want the control padding %v, %v",
			m.padY, m.padX, controlPadY, controlPadX)
	}
	if m.radius != tk.RadiusSM {
		t.Errorf("radius = %v, want the BorderRadiusSM token %v", m.radius, tk.RadiusSM)
	}
}
