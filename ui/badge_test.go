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
	for _, tone := range []Tone{ToneSuccess, ToneError, ToneWarning, ToneInfo} {
		bg, fg := toneColorsOf(tone)
		want := messageToneOf(tone)
		if bg != want.BG || fg != want.FG {
			t.Errorf("tone %v = %v/%v, want the message tone %v/%v",
				tone, bg, fg, want.BG, want.FG)
		}
	}
	for _, tone := range []Tone{ToneNeutral, Tone(99)} {
		bg, fg := toneColorsOf(tone)
		if bg != theme.FillSubtle || fg != theme.TextSecondary {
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

// A text signal that becomes empty hides the whole pill, not just its text, so
// the badge takes no room, as an empty static text draws nothing.
func TestBadgeDynamicEmptyHides(t *testing.T) {
	text := ui.NewSignal("Beta")
	tr := ui.NewTester(func() {
		ui.Row().Style(s.Gap(10)).Children(func() {
			Badge(text, BadgeProps{})
			ui.Box().Label("after").Style(s.Width(20), s.Height(20))
		})
	}, 200, 100)
	tr.Frame()
	shown, ok := tr.Find("after")
	if !ok || shown.X <= 0 {
		t.Fatalf("the badge took no room at rest: after at %v", shown.X)
	}
	text.Set("")
	tr.Frame()
	gone, ok := tr.Find("after")
	if !ok {
		t.Fatal("the sibling was not drawn")
	}
	if gone.X != 0 {
		t.Errorf("an empty dynamic badge still takes %v of room, want none", gone.X)
	}
	text.Set("Gamma")
	tr.Frame()
	back, ok := tr.Find("after")
	if !ok || back.X <= 0 {
		t.Errorf("the badge did not return when its text came back: after at %v", back.X)
	}
}
