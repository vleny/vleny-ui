package vlenyui

import "testing"

// An empty label draws no button, so a confirm needs a footer only while one
// of its labels is set.
func TestConfirmFooterNeeded(t *testing.T) {
	cases := []struct {
		name    string
		p       ConfirmProps
		visible bool
	}{
		{"neither", ConfirmProps{}, false},
		{"confirm only", ConfirmProps{ConfirmLabel: "Delete"}, true},
		{"cancel only", ConfirmProps{CancelLabel: "Keep"}, true},
		{"both", ConfirmProps{ConfirmLabel: "Delete", CancelLabel: "Keep"}, true},
	}
	for _, tc := range cases {
		if got := confirmFooterNeeded(tc.p); got != tc.visible {
			t.Errorf("%s: footer visible %v, want %v", tc.name, got, tc.visible)
		}
	}
}
