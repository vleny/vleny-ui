package uikit

import (
	"testing"

	"github.com/vleny/vleny-ui/theme"
)

// A status badge borrows the message bar's fill and text rather than adding a
// color of its own; the neutral tone and an out-of-range integer take the
// neutral fill and text, so a bad tone never panics.
func TestBadgeToneOf(t *testing.T) {
	tk := theme.Dark()
	status := []struct {
		tone BadgeTone
		kind MessageKind
	}{
		{BadgeSuccess, MessageSuccess},
		{BadgeError, MessageError},
		{BadgeWarning, MessageWarning},
		{BadgeInfo, MessageInfo},
	}
	for _, tc := range status {
		bg, fg := badgeToneOf(&tk, tc.tone)
		want := MessageToneOf(&tk, tc.kind)
		if bg != want.BG || fg != want.FG {
			t.Errorf("tone %v = %v/%v, want the message tone %v/%v",
				tc.tone, bg, fg, want.BG, want.FG)
		}
	}
	for _, tone := range []BadgeTone{BadgeNeutral, BadgeTone(99)} {
		bg, fg := badgeToneOf(&tk, tone)
		if bg != tk.FillTertiary || fg != tk.TextSecondary {
			t.Errorf("tone %v = %v/%v, want the neutral fill and text", tone, bg, fg)
		}
	}
}
