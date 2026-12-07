package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Only a remove callback with a name draws the button, so the kit never adds
// an unnamed control (L-008).
func TestTagShowsRemoveOnlyWhenNamed(t *testing.T) {
	remove := func() {}
	cases := []struct {
		name     string
		onRemove func()
		label    string
		want     bool
	}{
		{"named", remove, "Remove Red", true},
		{"no label", remove, "", false},
		{"no callback", nil, "Remove Red", false},
		{"neither", nil, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tagShowsRemove(tc.onRemove, tc.label); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// An outlined tag keeps the tone in its text; a filled tag borrows the message
// bar's tone pair.
func TestTagColors(t *testing.T) {
	tk := theme.Dark()
	neutralBG, neutralFG := toneColorsOf(&tk, ToneNeutral)
	errorBG, errorFG := toneColorsOf(&tk, ToneError)

	cases := []struct {
		name             string
		variant          TagVariant
		tone             Tone
		wantBG, wantFG   s.Color
		wantBorderOpaque bool
	}{
		{"outlined neutral", TagOutlined, ToneNeutral, s.Transparent, tk.TextPrimary, true},
		{"outlined error", TagOutlined, ToneError, s.Transparent, errorFG, true},
		{"filled neutral", TagFilled, ToneNeutral, neutralBG, neutralFG, false},
		{"filled error", TagFilled, ToneError, errorBG, errorFG, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bg, border, fg := tagColors(&tk, tc.variant, tc.tone)
			if bg != tc.wantBG || fg != tc.wantFG {
				t.Fatalf("got %v/%v, want %v/%v", bg, fg, tc.wantBG, tc.wantFG)
			}
			if opaque := border.A != 0; opaque != tc.wantBorderOpaque {
				t.Fatalf("border alpha %d, want opaque=%v", border.A, tc.wantBorderOpaque)
			}
		})
	}
}

// The remove button is a real button: a click runs the callback.
func TestTagRemoveRunsCallback(t *testing.T) {
	removed := false
	tr := ui.NewTester(func() {
		Tag("Red", TagProps{
			RemoveLabel: "Remove Red",
			OnRemove:    func() { removed = true },
		})
	}, 240, 80)
	if err := tr.Click("Remove Red"); err != nil {
		t.Fatalf("click: %v", err)
	}
	if !removed {
		t.Fatal("the remove button did not run its callback")
	}
}

// A tag without a remove name draws no button at all.
func TestTagWithoutNameDrawsNoRemove(t *testing.T) {
	tr := ui.NewTester(func() {
		Tag("Red", TagProps{OnRemove: func() {}})
	}, 240, 80)
	if _, ok := tr.AccessNamed("Remove"); ok {
		t.Fatal("a tag without RemoveLabel drew a remove button")
	}
}
