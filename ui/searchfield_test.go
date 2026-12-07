package vlenyui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// searchFieldName is the accessible name the tests below give the field.
const searchFieldName = "Search"

// searchFieldTester shows one labeled search field in a window with room to
// click around it.
func searchFieldTester(query *ui.Signal[string], p SearchFieldProps) *ui.Tester {
	if p.Label == "" {
		p.Label = searchFieldName
	}
	return ui.NewTester(func() {
		SearchField(query, p)
	}, 320, 240)
}

// searchFieldInfo reads the accessible state of the field's input line, the
// element assistive technology reports as the text field.
func searchFieldInfo(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, searchFieldName)
	if !ok {
		t.Fatalf("no text field named %s", searchFieldName)
	}
	return info
}

// Typing writes through to the query, Escape clears it, and Enter submits.
func TestSearchFieldEditsClearsSubmits(t *testing.T) {
	query := ui.NewSignal("")
	submitted := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		SearchField(query, SearchFieldProps{Label: searchFieldName}).OnSubmit(func() {
			submitted.Set(true)
		})
	}, 320, 240)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	if !searchFieldInfo(t, tt).Focused {
		t.Fatal("Tab did not focus the search field")
	}
	tt.Type("mail")
	if got := query.Get(); got != "mail" {
		t.Fatalf("typing wrote %q, want %q", got, "mail")
	}

	submitted.Set(false)
	tt.Key(0, ui.KeyEnter)
	if !submitted.Get() {
		t.Error("Enter did not submit the field")
	}

	tt.Key(0, ui.KeyEscape)
	if got := query.Get(); got != "" {
		t.Errorf("Escape left the query %q, want it cleared", got)
	}
	if info := searchFieldInfo(t, tt); info.Value != "" {
		t.Errorf("after Escape the accessible value is %q, want empty", info.Value)
	}
}

// The placeholder reaches the input inside MyGo's field box, not just the
// outer row the kit styles.
func TestSearchFieldPlaceholder(t *testing.T) {
	query := ui.NewSignal("")
	const placeholder = "Search mail"
	tt := searchFieldTester(query, SearchFieldProps{Placeholder: placeholder})
	tt.Frame()

	if info := searchFieldInfo(t, tt); info.Placeholder != placeholder {
		t.Fatalf("placeholder = %q, want %q on the accessible input", info.Placeholder, placeholder)
	}
}

// The zero value and an explicitly empty placeholder both draw none: the kit
// forwards the empty string, which clears the base's localized placeholder.
func TestSearchFieldEmptyPlaceholder(t *testing.T) {
	tests := []struct {
		name string
		p    SearchFieldProps
	}{
		{"zero props", SearchFieldProps{}},
		{"empty placeholder", SearchFieldProps{Placeholder: ""}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			query := ui.NewSignal("")
			tt := searchFieldTester(query, tc.p)
			tt.Frame()

			if info := searchFieldInfo(t, tt); info.Placeholder != "" {
				t.Errorf("placeholder = %q, want none", info.Placeholder)
			}
		})
	}
}

// Disabled blocks the focus and the typing and is reported to assistive
// technology.
func TestSearchFieldDisabled(t *testing.T) {
	query := ui.NewSignal("")
	tt := searchFieldTester(query, SearchFieldProps{Disabled: true})
	tt.Frame()

	if info := searchFieldInfo(t, tt); !info.Disabled {
		t.Fatal("the field is not reported disabled")
	}
	tt.Key(0, ui.KeyTab)
	if searchFieldInfo(t, tt).Focused {
		t.Error("a disabled field took the focus")
	}
	tt.Type("x")
	if got := query.Get(); got != "" {
		t.Errorf("typing into a disabled field changed the query to %q", got)
	}
}

// The whole field focuses the input: a click at the field's top or bottom edge,
// in the padding around the text line, focuses it. The visible field is one
// InlineHeight box, and MyGo's search input owns that box's padding.
func TestSearchFieldWholeBoxFocuses(t *testing.T) {
	tests := []struct {
		name string
		// clickY returns the click's y inside the field box, in the padding
		// above or below the text line.
		clickY func(field ui.Rect) float32
	}{
		{"top edge padding", func(field ui.Rect) float32 { return field.Y + 2 }},
		{"bottom edge padding", func(field ui.Rect) float32 { return field.Y + field.H - 2 }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			query := ui.NewSignal("")
			var field *ui.TextInputElement
			tt := ui.NewTester(func() {
				field = SearchField(query, SearchFieldProps{Label: searchFieldName, Width: 240})
			}, 320, 240)
			tt.Frame()
			box := field.Bounds()

			info := searchFieldInfo(t, tt)
			if !near(box.H, InlineHeight) {
				t.Fatalf("field height = %v, want the InlineHeight token %v", box.H, InlineHeight)
			}
			if !near(info.Bounds.H, box.H) {
				t.Fatalf("accessible input %v does not cover the field %v", info.Bounds, box)
			}
			y := tc.clickY(box)
			if y < box.Y || y > box.Y+box.H {
				t.Fatalf("click y %v falls outside the field %v", y, box)
			}
			x := box.X + box.W/2
			t.Logf("field %v, click (%v, %v)", box, x, y)

			tt.ClickAt(ui.Point{X: x, Y: y})
			if !searchFieldInfo(t, tt).Focused {
				t.Errorf("a click at (%v, %v), in the field's padding, did not focus the input", x, y)
			}
		})
	}
}

// A nil query is a programming error, so it panics before the context is
// read.
func TestSearchFieldNilQuery(t *testing.T) {
	msg, panicked := recoverMessage(func() { SearchField(nil, SearchFieldProps{}) })
	if !panicked {
		t.Fatal("SearchField with a nil query did not panic")
	}
	if !strings.Contains(msg, "SearchField") || !strings.Contains(msg, "non-nil query pointer") {
		t.Fatalf("panic message = %q, want it to name SearchField and the non-nil query pointer", msg)
	}
}

// The field's outer box takes the input's height and corner, so the two line
// up. The padding stays MyGo's: the base reserves room for its magnifier and
// clear button.
func TestSearchFieldMetrics(t *testing.T) {
	tk := theme.Dark()
	m := searchFieldMetrics(&tk)
	if m.height != InlineHeight {
		t.Errorf("field height = %v, want the InlineHeight token %v", m.height, InlineHeight)
	}
	if m.radius != tk.RadiusSM {
		t.Errorf("field radius = %v, want the BorderRadiusSM token %v", m.radius, tk.RadiusSM)
	}
}

// The base's padding keeps the text clear of the magnifier: a click just past
// the magnifier's 22 DIP end lands before the first rune. The kit once applied
// its own 10 DIP inset over the base's 28, which started the text under the
// icon.
func TestSearchFieldTextClearsMagnifier(t *testing.T) {
	query := ui.NewSignal("iiiiiiii")
	var field *ui.TextInputElement
	tt := ui.NewTester(func() {
		field = SearchField(query, SearchFieldProps{Label: searchFieldName, Width: 240})
	}, 320, 240)
	tt.Frame()
	box := field.Bounds()

	x, y := box.X+25, box.Y+box.H/2
	tt.ClickAt(ui.Point{X: x, Y: y})
	start, end := field.TextSelection()
	if start != 0 || end != 0 {
		t.Errorf("a click at (%v, %v), past the magnifier and before the text, put the caret at %d..%d, want 0..0", x, y, start, end)
	}
}
