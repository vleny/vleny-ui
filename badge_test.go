package vlenyui

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// A status badge borrows the message bar's fill and text rather than adding a
// color of its own; the neutral tone and an out-of-range integer take the
// neutral fill and text, so a bad tone never panics.
func TestToneColorsOf(t *testing.T) {
	tk := theme.Dark()
	status := []struct {
		tone Tone
		kind MessageKind
	}{
		{ToneSuccess, MessageSuccess},
		{ToneError, MessageError},
		{ToneWarning, MessageWarning},
		{ToneInfo, MessageInfo},
	}
	for _, tc := range status {
		bg, fg := toneColorsOf(&tk, tc.tone)
		want := MessageToneOf(&tk, tc.kind)
		if bg != want.BG || fg != want.FG {
			t.Errorf("tone %v = %v/%v, want the message tone %v/%v",
				tc.tone, bg, fg, want.BG, want.FG)
		}
	}
	for _, tone := range []Tone{ToneNeutral, Tone(99)} {
		bg, fg := toneColorsOf(&tk, tone)
		if bg != tk.FillTertiary || fg != tk.TextSecondary {
			t.Errorf("tone %v = %v/%v, want the neutral fill and text", tone, bg, fg)
		}
	}
}

// A badge in a column takes only its own width: its box is the text plus the
// side padding, not the column's width.
func TestBadgeShrinksInColumn(t *testing.T) {
	const windowWidth = 400
	var width float32
	tr := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Children(func() {
			badge := Badge(c, "Beta", BadgeProps{})
			// A frame's bounds are the last frame's.
			width = badge.Bounds().W
		})
	}, windowWidth, 200)
	tr.Frame()
	tr.Frame()

	if width >= windowWidth/2 {
		t.Errorf("badge width %v fills the %v column", width, windowWidth)
	}
	text, ok := tr.Find("Beta")
	if !ok {
		t.Fatal("the badge text was not drawn")
	}
	if want := text.W + 2*BadgePadX; math.Abs(float64(width-want)) > 1 {
		t.Errorf("badge width %v, want the text plus padding %v", width, want)
	}
}

// Empty text draws no element and leaves no text node behind.
func TestBadgeEmptyTextDrawsNothing(t *testing.T) {
	var badge ui.Element
	tr := ui.NewTester(func(c *ui.Context) {
		badge = Badge(c, "", BadgeProps{})
	}, 200, 100)
	tr.Frame()
	if badge.Valid() {
		t.Error("an empty badge drew an element")
	}
	if _, ok := tr.AccessByRole(ui.RoleText, ""); ok {
		t.Error("an empty badge left a text node")
	}
}
