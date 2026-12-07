package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// DialogButton is one action at the foot of a dialog. The zero value is no
// button, so a dialog draws only the actions its props name.
type DialogButton struct {
	// Label names the action. An empty label draws no button.
	Label string
	// Disabled draws the button inert: the base dims it and gives the pointer
	// and the keys nothing. Say why in the dialog's body, as DisabledTip
	// cannot open over a modal.
	Disabled bool
	// OnClick runs in the frame the action is taken, after the dialog has set
	// *open to false. A nil OnClick only closes the dialog.
	OnClick func()
}

// DialogProps is a dialog's frame. The zero value is a dialog with no header,
// no actions and the default width.
type DialogProps struct {
	// Title is the panel's heading. An empty title draws no heading line.
	Title string
	// Description is the line below the title. An empty description draws no
	// line.
	Description string
	// Width is the panel's width in DIPs. Zero and negative take
	// DialogWidthDefault.
	Width float32
	// MaxHeight caps the panel's height in DIPs, below the window's own
	// height. Zero and negative take DialogMaxHeight. The body scrolls when
	// the panel would grow past the cap; the header and the actions stay put.
	MaxHeight float32
	// Primary is the action that commits, drawn leftmost and filled with the
	// accent, or with the error tone when Danger is set. An empty label draws
	// no button.
	Primary DialogButton
	// Secondary is a second action that goes ahead with the dialog's request,
	// drawn between the other two. An empty label draws no button.
	Secondary DialogButton
	// Close is the safe way out, drawn rightmost on the control fill. An empty
	// label draws no button; Escape and a click on the backdrop close the
	// dialog anyway, without running Close's OnClick.
	Close DialogButton
	// Danger marks Primary destructive. State what it does in the label too:
	// the color alone tells no one using assistive technology.
	Danger bool
}

// dialogMetrics is a dialog's frame, with its width already resolved. The
// inset and the gaps come from the shared modal frame.
type dialogMetrics struct {
	width, radius float32
	modalFrame
}

func dialogMetricsOf(tk *theme.Tokens, width float32) dialogMetrics {
	if width <= 0 {
		width = DialogWidthDefault
	}
	return dialogMetrics{
		width:      width,
		radius:     tk.RadiusLG,
		modalFrame: defaultModalFrame(),
	}
}

// dialogAction is one of the three actions with the slot it fills.
type dialogAction struct {
	primary bool
	button  DialogButton
}

// dialogActions lists the three actions in the order they are drawn, which is
// the order the guidance gives them: the commit leftmost, the way out right.
func dialogActions(p DialogProps) [3]dialogAction {
	return [3]dialogAction{
		{primary: true, button: p.Primary},
		{button: p.Secondary},
		{button: p.Close},
	}
}

// dialogHasActions reports whether the dialog draws an action row.
func dialogHasActions(p DialogProps) bool {
	for _, a := range dialogActions(p) {
		if a.button.Label != "" {
			return true
		}
	}
	return false
}

// dialogActionButton draws one action in the kit's buttons. The commit is the
// filled one; the other two sit on the control fill. MyGo builds a button where
// it is called, so only the one asked for is built.
func dialogActionButton(a dialogAction, danger bool) ui.Element {
	var e ui.Element
	if a.primary {
		e = commitButton(a.button.Label, danger)
	} else {
		e = SecondaryButton(a.button.Label)
	}
	return e.Disabled(a.button.Disabled)
}

// dialogFooter builds the action row, right aligned with dialogFooterGap
// between its buttons. An action clicked this frame closes the dialog and runs
// its OnClick.
func dialogFooter(open *bool, p DialogProps) func() {
	return func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(dialogFooterGap), s.Justify(s.End)).Children(func() {
			for _, a := range dialogActions(p) {
				if a.button.Label == "" {
					continue
				}
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if !dialogActionButton(a, p.Danger).Clicked() {
					continue
				}
				*open = false
				if a.button.OnClick != nil {
					a.button.OnClick()
				}
			}
		})
	}
}

// Dialog shows a dialog over the window while *open is true: a dimmed, modal
// backdrop under a raised panel with an optional header and action row. body
// builds the panel's content between them; a nil body draws none.
//
// Clicking the backdrop or pressing Escape sets *open to false, as clicking an
// action does. The action row takes the words the caller gives it; the kit
// supplies none. The focus moves into the dialog as it opens, and Return
// presses whatever button holds it, as on any button.
//
// A panel taller than MaxHeight caps there and scrolls its body: the heading
// stays above the scroll and the actions below it, so neither leaves the
// window however long the record is.
//
// The panel comes in larger and contracts into place, as WinUI 3's
// ContentDialog does, and grows back out of it on the way out: MyGo drops the
// overlay the frame the flag turns false, so the dialog keeps its own
// presence and stays built, inert, until the exit ends.
//
// It returns the panel, or an empty element once the dialog has left, so
// Dismissed reports a backdrop or Escape dismissal, as with ui.DialogBase.
func Dialog(open *bool, p DialogProps, body func()) ui.Element {
	if open == nil {
		panic("vlenyui: Dialog needs a non-nil open pointer")
	}
	m := dialogMetricsOf(theme.Of(), p.Width)
	maxHeight := p.MaxHeight
	if maxHeight <= 0 {
		maxHeight = DialogMaxHeight
	}
	return modalOverlay(open, func(_, panel ui.Element, tk *theme.Tokens) {
		panel.Width(m.width).MaxWidthPercent(100).MaxHeight(maxHeight).
			MaxHeightPercent(100).
			Padding(m.padY, m.padX).Gap(m.sectionGap).Radius(m.radius)
		modalSurface(panel, tk)
		modalName(panel, p.Title, p.Description)
		var footer func()
		if dialogHasActions(p) {
			footer = dialogFooter(open, p)
		}
		modalContent(panel, tk, m.modalFrame, p.Title, p.Description, body, footer, true)
	})
}
