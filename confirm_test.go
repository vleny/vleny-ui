package uikit

import "testing"

// A destructive confirm commits through the danger button; every other
// confirm commits through the primary one.
func TestConfirmCommitKind(t *testing.T) {
	if got := commitKindOf(false); got != commitPrimary {
		t.Errorf("safe confirm chose %v, want primary", got)
	}
	if got := commitKindOf(true); got != commitDanger {
		t.Errorf("danger confirm chose %v, want danger", got)
	}
}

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
