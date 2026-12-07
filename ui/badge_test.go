package vlenyui

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// A status badge borrows the message bar's fill and text rather than adding a
// color of its own; the neutral tone and an out-of-range integer take the
// neutral fill and text, so a bad tone never panics.
func TestToneColorsOf(t *testing.T) {
	tk := theme.Dark()
	for _, tone := range []Tone{ToneSuccess, ToneError, ToneWarning, ToneInfo} {
		bg, fg := toneColorsOf(&tk, tone)
		want := messageToneOf(&tk, tone)
		if bg != want.BG || fg != want.FG {
			t.Errorf("tone %v = %v/%v, want the message tone %v/%v",
				tone, bg, fg, want.BG, want.FG)
		}
	}
	for _, tone := range []Tone{ToneNeutral, Tone(99)} {
		bg, fg := toneColorsOf(&tk, tone)
		if bg != tk.FillSubtle || fg != tk.TextSecondary {
			t.Errorf("tone %v = %v/%v, want the neutral fill and text", tone, bg, fg)
		}
	}
}

// A badge in a column takes only its own width: its box is the text plus the
// side padding, not the column's width.
func TestBadgeShrinksInColumn(t *testing.T) {
	const windowWidth = 400
	// A static view is built once, so read the element's bounds after the
	// frames, not while the view is made.
	var badge ui.Element
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			badge = Badge("Beta", BadgeProps{})
		})
	}, windowWidth, 200)
	tr.Frame()
	tr.Frame()
	width := badge.Bounds().W

	if width >= windowWidth/2 {
		t.Errorf("badge width %v fills the %v column", width, windowWidth)
	}
	text, ok := tr.Find("Beta")
	if !ok {
		t.Fatal("the badge text was not drawn")
	}
	if want := text.W + 2*badgePadX; math.Abs(float64(width-want)) > 1 {
		t.Errorf("badge width %v, want the text plus padding %v", width, want)
	}
}

// Empty text draws no element and leaves no text node behind.
func TestBadgeEmptyTextDrawsNothing(t *testing.T) {
	var badge ui.Element
	tr := ui.NewTester(func() {
		badge = Badge("", BadgeProps{})
	}, 200, 100)
	tr.Frame()
	if badge.Valid() {
		t.Error("an empty badge drew an element")
	}
	if _, ok := tr.AccessByRole(ui.RoleText, ""); ok {
		t.Error("an empty badge left a text node")
	}
}
