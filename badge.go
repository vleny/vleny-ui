package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// BadgeTone is a badge's meaning. The zero value is neutral; the status tones
// take the message bar's own roles, so a status reads the same in a badge as
// in a message bar.
type BadgeTone int

const (
	BadgeNeutral BadgeTone = iota
	BadgeSuccess
	BadgeError
	BadgeWarning
	BadgeInfo
)

// badgeToneOf reads a tone's fill and text from the tokens. A status borrows
// the message bar's pair rather than adding a color of its own; a tone outside
// the set falls back to neutral, so a bad integer never panics.
func badgeToneOf(tk *theme.Tokens, tone BadgeTone) (bg, fg ui.Color) {
	switch tone {
	case BadgeSuccess:
		t := MessageToneOf(tk, MessageSuccess)
		return t.BG, t.FG
	case BadgeError:
		t := MessageToneOf(tk, MessageError)
		return t.BG, t.FG
	case BadgeWarning:
		t := MessageToneOf(tk, MessageWarning)
		return t.BG, t.FG
	case BadgeInfo:
		t := MessageToneOf(tk, MessageInfo)
		return t.BG, t.FG
	}
	return tk.FillTertiary, tk.TextSecondary
}

// Badge draws text in a small pill: the tone's fill and text, the small corner
// and the 12px caption. The text is the badge's accessible name, so it must
// say what the badge marks; empty text draws an empty pill.
//
// MyGo's Badge fixes the pill's corner and sets its child text size at build,
// so a wrapper cannot replace the whole look; this draws the same shape from
// elements to keep the kit's corner, padding and type.
func Badge(c *ui.Context, text string, tone BadgeTone) ui.Element {
	tk := theme.Of(c)
	bg, fg := badgeToneOf(tk, tone)
	return ui.Box(c).Shrink(0).Padding(BadgePadY, BadgePadX).
		Radius(tk.BorderRadiusSM).Background(bg).Children(func() {
		ui.Text(c, text).FontSize(tk.FontSizeSM).TextColor(fg).SingleLine()
	})
}
