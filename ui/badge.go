package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Tone is the meaning a status shows, whether a badge, a tag, a progress bar
// or a message surface. The zero value is neutral; the other tones take the
// message bar's color roles, so a status reads the same in every mark on a
// page.
type Tone int

const (
	ToneNeutral Tone = iota
	ToneSuccess
	ToneError
	ToneWarning
	ToneInfo
)

// toneColorsOf reads a tone's fill and text from the tokens. A status borrows
// the message surface's pair rather than adding a color of its own; the
// neutral tone, and one outside the set, take the neutral pair, so a bad
// integer never panics.
func toneColorsOf(tk *theme.Tokens, tone Tone) (bg, fg s.Color) {
	switch tone {
	case ToneSuccess, ToneError, ToneWarning, ToneInfo:
		t := messageToneOf(tk, tone)
		return t.BG, t.FG
	}
	return tk.FillSubtle, tk.TextSecondary
}

// BadgeProps is a badge's look. The zero value is the neutral tone.
type BadgeProps struct {
	Tone Tone
}

// rowBadge draws a row's count at its trailing edge. The badge is a visual
// hint, hidden from assistive technology so it never joins the row's name.
func rowBadge(text string) ui.Element {
	return Badge(text, BadgeProps{}).Style(s.AlignSelf(s.Center)).AccessHidden(true)
}

// Badge draws text in a small pill: the tone's fill and text, the small corner
// and the caption's 12/18 pair. The text is the badge's accessible name, so it
// must say what the badge marks. Empty text draws nothing; a tone outside the
// set falls back to neutral rather than panicking. The pill aligns to the
// leading edge so a column does not stretch it; inside a row that centers its
// items, call AlignSelf(Center) on the returned element.
//
// MyGo's Badge sets its child text's font size at build, so a wrapper cannot
// replace it; the corner, fill, padding and text color are replaceable. The kit
// composes the pill itself so the caption takes badgeSize and badgeLine from
// the token block.
func Badge(text string, p BadgeProps) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	tk := theme.Of()
	bg, fg := toneColorsOf(tk, p.Tone)
	// TODO(mygo 1.0): .Radius(tk.RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Style(s.NoShrink(true), s.AlignSelf(s.Start), s.Padding(badgePadY, badgePadX), s.Radius(tk.RadiusSM), s.Background(bg)).Children(func() {
		// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(badgeSize), s.FixedLineHeight(badgeLine), s.TextColor(fg), s.SingleLine(true))
	})
}
