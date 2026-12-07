package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// An empty label draws no button, so a confirm needs an action row only while
// one of its labels is set.
func TestConfirmActionRowNeeded(t *testing.T) {
	cases := []struct {
		name string
		p    ConfirmProps
		want bool
	}{
		{"neither", ConfirmProps{}, false},
		{"confirm only", ConfirmProps{ConfirmLabel: "Delete"}, true},
		{"cancel only", ConfirmProps{CancelLabel: "Keep"}, true},
		{"both", ConfirmProps{ConfirmLabel: "Delete", CancelLabel: "Keep"}, true},
	}
	for _, tc := range cases {
		props := confirmProps(tc.p, func() {})
		if got := dialogHasActions(props); got != tc.want {
			t.Errorf("%s: action row %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The commit draws leftmost and the way out rightmost, whatever the caller
// passes: the confirm maps its two labels onto those slots.
func TestConfirmActionOrder(t *testing.T) {
	open := ui.NewSignal(true)
	tr := ui.NewTester(func() {
		Confirm(open, ConfirmProps{ConfirmLabel: "Delete", CancelLabel: "Keep"}, nil)
	}, 800, 600)
	tr.Frame()
	deleteRect, ok := tr.Find("Delete")
	if !ok {
		t.Fatal("no Delete button")
	}
	keepRect, ok := tr.Find("Keep")
	if !ok {
		t.Fatal("no Keep button")
	}
	if deleteRect.X >= keepRect.X {
		t.Fatalf("commit at %v, way out at %v: the commit must be leftmost",
			deleteRect.X, keepRect.X)
	}
}

// Only the commit runs onConfirm; the way out, Escape and the backdrop all
// close without running it.
func TestConfirmReportsCommitOnly(t *testing.T) {
	t.Run("commit", func(t *testing.T) {
		open := ui.NewSignal(true)
		got := false
		tr := ui.NewTester(func() {
			Confirm(open, ConfirmProps{ConfirmLabel: "Delete", CancelLabel: "Keep"}, func() {
				got = true
			})
		}, 800, 600)
		tr.Frame()
		if err := tr.Click("Delete"); err != nil {
			t.Fatal(err)
		}
		tr.Frame()
		if !got {
			t.Fatal("the commit did not run onConfirm")
		}
		if open.Get() {
			t.Fatal("the commit left the dialog open")
		}
	})
	t.Run("cancel", func(t *testing.T) {
		open := ui.NewSignal(true)
		got := false
		tr := ui.NewTester(func() {
			Confirm(open, ConfirmProps{ConfirmLabel: "Delete", CancelLabel: "Keep"}, func() {
				got = true
			})
		}, 800, 600)
		tr.Frame()
		if err := tr.Click("Keep"); err != nil {
			t.Fatal(err)
		}
		tr.Frame()
		if got {
			t.Fatal("the way out ran onConfirm")
		}
		if open.Get() {
			t.Fatal("the way out left the dialog open")
		}
	})
	t.Run("escape", func(t *testing.T) {
		open := ui.NewSignal(true)
		got := false
		tr := ui.NewTester(func() {
			Confirm(open, ConfirmProps{ConfirmLabel: "Delete", CancelLabel: "Keep"}, func() {
				got = true
			})
		}, 800, 600)
		tr.Frame()
		tr.Key(0, ui.KeyEscape)
		tr.Frame()
		if got || open.Get() {
			t.Fatalf("Escape ran onConfirm %v and left the dialog open %v", got, open.Get())
		}
	})
}
