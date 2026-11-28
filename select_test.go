package uikit

import (
	"strings"
	"testing"

	"github.com/vleny/vleny-ui/theme"
)

// The trigger shows the chosen option's label, or the placeholder when the
// value is not among the options. The first matching option wins, so a
// duplicate value cannot jump to its second entry.
func TestSelectText(t *testing.T) {
	options := []SelectOption[int]{
		{Value: 1, Label: "one"},
		{Value: 2, Label: "two"},
		{Value: 2, Label: "again"},
	}
	cases := []struct {
		name        string
		value       int
		placeholder string
		want        string
		wantPlace   bool
	}{
		{"chosen", 1, "pick", "one", false},
		{"duplicate value", 2, "pick", "two", false},
		{"missing value", 3, "pick", "pick", true},
		{"missing value without placeholder", 3, "", "", true},
	}
	for _, tc := range cases {
		got, placeholder := selectText(options, tc.value, tc.placeholder)
		if got != tc.want || placeholder != tc.wantPlace {
			t.Errorf("%s: selectText(%d) = (%q, %v), want (%q, %v)",
				tc.name, tc.value, got, placeholder, tc.want, tc.wantPlace)
		}
	}
}

// An empty option list has no match, so the trigger shows the placeholder.
func TestSelectTextWithoutOptions(t *testing.T) {
	got, placeholder := selectText[int](nil, 7, "pick")
	if got != "pick" || !placeholder {
		t.Errorf("selectText with no options = (%q, %v), want (%q, true)", got, placeholder, "pick")
	}
}

func TestSelectTriggerMetrics(t *testing.T) {
	tk := theme.Dark()
	m := selectMetrics(&tk)
	if m.height != InlineHeight {
		t.Errorf("trigger height = %v, want the InlineHeight token %v", m.height, InlineHeight)
	}
	if m.triggerPadY != SelectTriggerPadY || m.triggerPadX != SelectTriggerPadX {
		t.Errorf("trigger padding = %v, %v, want %v, %v",
			m.triggerPadY, m.triggerPadX, SelectTriggerPadY, SelectTriggerPadX)
	}
	if m.gap != SelectGap {
		t.Errorf("gap = %v, want %v", m.gap, SelectGap)
	}
	if m.glyph != SelectGlyphSize {
		t.Errorf("glyph = %v, want %v", m.glyph, SelectGlyphSize)
	}
	if m.radius != tk.BorderRadiusSM {
		t.Errorf("radius = %v, want the BorderRadiusSM token %v", m.radius, tk.BorderRadiusSM)
	}
	if m.fontSize != tk.FontSize {
		t.Errorf("font size = %v, want the body size %v", m.fontSize, tk.FontSize)
	}
}

func TestSelectItemMetrics(t *testing.T) {
	tk := theme.Dark()
	m := selectMetrics(&tk)
	if m.itemPadY != SelectItemPadY || m.itemPadX != SelectItemPadX {
		t.Errorf("item padding = %v, %v, want %v, %v",
			m.itemPadY, m.itemPadX, SelectItemPadY, SelectItemPadX)
	}
}

// At rest the trigger keeps the plain border; hovered, focused or open it
// takes the established border/text mix, not a new color and not either token
// alone.
func TestSelectBorder(t *testing.T) {
	tk := theme.Dark()
	if got := selectBorder(&tk, false); got != tk.Border {
		t.Errorf("rest border = %v, want %v", got, tk.Border)
	}
	got := selectBorder(&tk, true)
	if want := theme.Mix(tk.Border, tk.Text, 0.25); got != want {
		t.Errorf("active border = %v, want %v", got, want)
	}
	if got == tk.Border || got == tk.Text {
		t.Error("active border must be the mix, not one of its ends")
	}
}

// Select needs the pointer it chooses into; a nil one is a programming error,
// caught before the context is read.
func TestSelectNilSelectedPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		Select[int](nil, nil, nil, SelectProps{})
	})
	if !panicked {
		t.Fatal("Select with a nil selected pointer did not panic")
	}
	if !strings.Contains(msg, "Select") || !strings.Contains(msg, "selected") {
		t.Fatalf("panic message = %q, want it to name Select and the selected pointer", msg)
	}
}

// The select draws both glyphs from the embedded set; a missing or malformed
// name is a programming error the renderer would panic on.
func TestSelectIconsAreEmbedded(t *testing.T) {
	Icon("chevron-down")
	Icon("check")
}

// Select and SelectOption must instantiate for every comparable type the
// callers use; the compiler checks each one here.
func TestSelectInstantiates(t *testing.T) {
	var _ = Select[int]
	var _ = Select[string]
	var _ = SelectOption[int]{Value: 1}
	var _ = SelectOption[string]{Value: "a"}
}
