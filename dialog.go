package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// DialogProps is a dialog's frame. The zero value is a dialog with no header,
// no footer and the default width.
type DialogProps struct {
	// Title is the panel's heading. An empty title draws no heading line.
	Title string
	// Description is the line below the title. An empty description draws no
	// line.
	Description string
	// Width is the panel's width in DIPs. Zero and negative take
	// DialogWidthDefault.
	Width float32
	// Footer builds the bottom bar, right aligned with 8 between its children.
	// A nil footer draws no bottom bar.
	Footer func()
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
		radius:     tk.BorderRadiusLG,
		modalFrame: defaultModalFrame(),
	}
}

// Dialog shows a dialog over the window while *open is true: a dimmed,
// modal backdrop under a raised panel with an optional header and footer.
// body builds the panel's content between them; a nil body draws none.
// Clicking the backdrop or pressing Escape sets *open to false.
//
// It returns the panel, or an empty element while closed, so Dismissed reports
// a backdrop or Escape dismissal, as with ui.DialogBase.
func Dialog(c *ui.Context, open *bool, p DialogProps, body func()) ui.Element {
	m := dialogMetricsOf(theme.Of(c), p.Width)
	return modalOverlay(c, open, func(panel ui.Element, tk *theme.Tokens) {
		panel.Width(m.width).MaxWidthPercent(100).
			Padding(m.padY, m.padX).Gap(m.sectionGap).
			Radius(m.radius).Background(tk.BgElevated).
			Border(1, tk.BorderSecondary)
		tk.Elevate(panel, theme.ElevationDialog)
		// A dialog travels further than a popover, so it rises and grows more.
		// It cannot use overlayEnter: the backdrop it sits in is built in the
		// same frame, so the Transition would never enter (L-014).
		panelEnter(c, panel, MotionDialogY, MotionDialogScale)
		modalName(panel, p.Title, p.Description)
		modalContent(c, panel, tk, m.modalFrame, p.Title, p.Description, body, p.Footer)
	})
}
