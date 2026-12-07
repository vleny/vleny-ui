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
func searchFieldTester(query *string, p SearchFieldProps) *ui.Tester {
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
	query := ""
	submitted := false
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): this handler changes submitted, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		SearchField(&query, SearchFieldProps{Label: searchFieldName}).OnSubmit(func() {
			submitted = true
		})
	}, 320, 240)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	if !searchFieldInfo(t, tt).Focused {
		t.Fatal("Tab did not focus the search field")
	}
	tt.Type("mail")
	if query != "mail" {
		t.Fatalf("typing wrote %q, want %q", query, "mail")
	}

	submitted = false
	tt.Key(0, ui.KeyEnter)
	if !submitted {
		t.Error("Enter did not submit the field")
	}

	tt.Key(0, ui.KeyEscape)
	if query != "" {
		t.Errorf("Escape left the query %q, want it cleared", query)
	}
	if info := searchFieldInfo(t, tt); info.Value != "" {
		t.Errorf("after Escape the accessible value is %q, want empty", info.Value)
	}
}

// The placeholder reaches the input inside MyGo's field box, not just the
// outer row the kit styles.
func TestSearchFieldPlaceholder(t *testing.T) {
	query := ""
	const placeholder = "Search mail"
	tt := searchFieldTester(&query, SearchFieldProps{Placeholder: placeholder})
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
			query := ""
			tt := searchFieldTester(&query, tc.p)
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
	query := ""
	tt := searchFieldTester(&query, SearchFieldProps{Disabled: true})
	tt.Frame()

	if info := searchFieldInfo(t, tt); !info.Disabled {
		t.Fatal("the field is not reported disabled")
	}
	tt.Key(0, ui.KeyTab)
	if searchFieldInfo(t, tt).Focused {
		t.Error("a disabled field took the focus")
	}
	tt.Type("x")
	if query != "" {
		t.Errorf("typing into a disabled field changed the query to %q", query)
	}
}

// The whole field focuses the input, not only the line the accessible input
// covers: the padding above and below that line belongs to MyGo's clickable
// field row. This records the base's shape (L-010): the visible field is 32
// high, while the accessible input is one line high.
func TestSearchFieldWholeBoxFocuses(t *testing.T) {
	tests := []struct {
		name string
		// clickY returns the click's y inside the field box, outside the
		// accessible input line.
		clickY func(field, line ui.Rect) float32
	}{
		{"above the input line", func(_, line ui.Rect) float32 { return line.Y - 2 }},
		{"below the input line", func(_, line ui.Rect) float32 { return line.Y + line.H + 2 }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			query := ""
			var box ui.Rect
			tt := ui.NewTester(func() {
				box = SearchField(&query, SearchFieldProps{Label: searchFieldName, Width: 240}).Bounds()
			}, 320, 240)
			tt.Frame()

			line := searchFieldInfo(t, tt).Bounds
			if !near(box.H, InlineHeight) {
				t.Fatalf("field height = %v, want the InlineHeight token %v", box.H, InlineHeight)
			}
			if line.H >= box.H {
				t.Fatalf("accessible input line %v is not shorter than the field %v; the click needs the field's padding", line, box)
			}
			y := tc.clickY(box, line)
			if y < box.Y || y > box.Y+box.H {
				t.Fatalf("click y %v falls outside the field %v", y, box)
			}
			x := line.X + line.W/2
			t.Logf("field %v, accessible input line %v, click (%v, %v)", box, line, x, y)

			tt.ClickAt(ui.Point{X: x, Y: y})
			if !searchFieldInfo(t, tt).Focused {
				t.Errorf("a click at (%v, %v), inside the field but outside its input line, did not focus the input", x, y)
			}
		})
	}
}

// A nil query is a programming error, so it panics before the context is
// read.
func TestSearchFieldNilQuery(t *testing.T) {
	msg, panicked := recoverMessage(func() { SearchField(nil, nil, SearchFieldProps{}) })
	if !panicked {
		t.Fatal("SearchField with a nil query did not panic")
	}
	if !strings.Contains(msg, "SearchField") || !strings.Contains(msg, "non-nil query pointer") {
		t.Fatalf("panic message = %q, want it to name SearchField and the non-nil query pointer", msg)
	}
}

// The field's outer box takes the input's recipe, so the two line up.
func TestSearchFieldMetrics(t *testing.T) {
	tk := theme.Dark()
	m := searchFieldMetrics(&tk)
	if m.height != InlineHeight {
		t.Errorf("field height = %v, want the InlineHeight token %v", m.height, InlineHeight)
	}
	if m.padY != controlPadY || m.padX != controlPadX {
		t.Errorf("field padding = %v,%v, want controlPadY,controlPadX %v,%v", m.padY, m.padX, controlPadY, controlPadX)
	}
	if m.radius != tk.RadiusSM {
		t.Errorf("field radius = %v, want the BorderRadiusSM token %v", m.radius, tk.RadiusSM)
	}
}
