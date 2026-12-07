package vlenyui

import (
	"github.com/egoist/mygo/ui"
)

// ConfirmProps is a confirmation's text and tone. The zero value is a confirm
// with no heading, no message and no buttons.
//
// Empty strings draw no element: a confirm with no labels has no action row,
// and the caller is expected to supply the words the program shows.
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

// commitButton picks the kit's commit button: a destructive action commits
// through DangerConfirmButton, whose three red states the primary button
// cannot keep; every other confirm commits through PrimaryButton.
func commitButton(label string, danger bool) ui.Element {
	if danger {
		return DangerConfirmButton(label)
	}
	return PrimaryButton(label)
}

// confirmProps maps a confirmation onto the dialog frame: the commit takes the
// primary slot and the way out the close slot, so the two draw in the order
// guidance gives them.
func confirmProps(p ConfirmProps, onConfirm func()) DialogProps {
	props := DialogProps{
		Title:       p.Title,
		Description: p.Description,
		Width:       DialogWidthConfirm,
		Danger:      p.Danger,
	}
	if p.ConfirmLabel != "" {
		props.Primary = DialogButton{Label: p.ConfirmLabel, OnClick: onConfirm}
	}
	if p.CancelLabel != "" {
		props.Close = DialogButton{Label: p.CancelLabel}
	}
	return props
}

// Confirm shows a confirmation dialog over the window while open is true. It
// is built on DialogBase, not on ui.AlertDialog, because the confirm is drawn
// in the kit's own surfaces rather than the platform's.
//
// The commit is the leftmost action and the way out the rightmost, as Windows
// draws its dialog buttons.
//
// onConfirm runs when the commit is clicked, after open has been set to false.
// Cancel, Escape and a backdrop click only close the dialog, so a caller that
// acts on the deletion or other change passes the work as onConfirm.
func Confirm(open *ui.Signal[bool], p ConfirmProps, onConfirm func()) {
	Dialog(open, confirmProps(p, onConfirm), nil)
}
