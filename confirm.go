package uikit

import (
	"github.com/egoist/mygo/ui"
)

// ConfirmProps is a confirmation's text and tone. The zero value is a confirm
// with no heading, no message and no buttons.
//
// Empty strings draw no element: a confirm with no labels has no footer, and
// the caller is expected to supply the words the program shows.
type ConfirmProps struct {
	Title       string
	Description string
	// ConfirmLabel names the action that commits. Empty draws no commit
	// button.
	ConfirmLabel string
	// CancelLabel names the action that backs out. Empty draws no cancel
	// button.
	CancelLabel string
	// Danger marks a destructive commit, which draws in the error tone.
	Danger bool
}

// commitKind picks the kit's commit button: a destructive action commits
// through DangerConfirmButton, whose three red states the primary button
// cannot keep; every other confirm commits through PrimaryButton.
type commitKind int

const (
	commitPrimary commitKind = iota
	commitDanger
)

func commitKindOf(danger bool) commitKind {
	if danger {
		return commitDanger
	}
	return commitPrimary
}

func commitButton(c *ui.Context, label string, danger bool) ui.Element {
	if commitKindOf(danger) == commitDanger {
		return DangerConfirmButton(c, label)
	}
	return PrimaryButton(c, label)
}

// confirmFooterNeeded reports whether a confirm has an action to draw. An
// empty label means no button, so a confirm with both labels empty has no
// footer and cannot be answered, only dismissed.
func confirmFooterNeeded(p ConfirmProps) bool {
	return p.ConfirmLabel != "" || p.CancelLabel != ""
}

// Confirm shows a confirmation dialog over the window while *open is true. It
// is built on DialogBase, not on ui.AlertDialog, because the confirm is drawn
// in the kit's own surfaces rather than the platform's.
//
// It returns true in the frame the commit button is clicked, after setting
// *open to false. Cancel, Escape, a backdrop click and a closed dialog all
// return false, so a caller acts only on true.
func Confirm(c *ui.Context, open *bool, p ConfirmProps) bool {
	confirmed := false
	var footer func()
	if confirmFooterNeeded(p) {
		footer = func() {
			if p.CancelLabel != "" {
				if SecondaryButton(c, p.CancelLabel).Clicked() {
					*open = false
				}
			}
			if p.ConfirmLabel != "" {
				if commitButton(c, p.ConfirmLabel, p.Danger).Clicked() {
					*open = false
					confirmed = true
				}
			}
		}
	}
	Dialog(c, open, DialogProps{
		Title:       p.Title,
		Description: p.Description,
		Width:       DialogWidthConfirm,
		Footer:      footer,
	}, nil)
	return confirmed
}
