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

// dialogMetrics is a dialog's frame, with its width already resolved.
type dialogMetrics struct {
	width, padY, padX, sectionGap, headerGap, footerGap, radius float32
}

func dialogMetricsOf(tk *theme.Tokens, width float32) dialogMetrics {
	if width <= 0 {
		width = DialogWidthDefault
	}
	return dialogMetrics{
		width:      width,
		padY:       DialogPaddingY,
		padX:       DialogPaddingX,
		sectionGap: DialogSectionGap,
		headerGap:  DialogHeaderGap,
		footerGap:  DialogFooterGap,
		radius:     tk.BorderRadiusLG,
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
	tk := theme.Of(c)
	m := dialogMetricsOf(tk, p.Width)
	// The backdrop must be keyed before MyGo builds it: MyGo reads the
	// backdrop's click before the callback below runs, and a key given there
	// arrives after that read, leaving the click on a state the next frame
	// never looks up. Guarded because a closed dialog builds nothing and would
	// hand the key on to whatever the caller draws next.
	if *open {
		c.Key(open)
	}
	return ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		// The overlay is built afresh each frame, and MyGo names an unkeyed
		// child by its place among its siblings: a toast or a popover
		// appearing before the backdrop would give the panel keyed to it
		// another identity, restarting the entry and the panel's state. The
		// open pointer holds for as long as the dialog shows.
		panel.Key(open)

		backdrop.Background(tk.BgBase.Alpha(DialogScrimAlpha))

		panel.Width(m.width).MaxWidthPercent(100).
			Padding(m.padY, m.padX).Gap(m.sectionGap).
			Radius(m.radius).Background(tk.BgElevated).
			Border(1, tk.BorderSecondary)
		tk.Elevate(panel, theme.ElevationDialog)
		// A dialog travels further than a popover, so it rises and grows more.
		// It cannot use overlayEnter: the backdrop it sits in is built in the
		// same frame, so the Transition would never enter (L-014).
		panelEnter(c, panel, MotionDialogY, MotionDialogScale)
		// RoleDialog does not name itself from its content, so the panel takes
		// the title, or the description when there is no title, as its name.
		if name := p.Title; name != "" {
			panel.Label(name)
		} else if p.Description != "" {
			panel.Label(p.Description)
		}

		panel.Children(func() {
			if p.Title != "" || p.Description != "" {
				ui.Column(c).Gap(m.headerGap).Children(func() {
					if p.Title != "" {
						ui.Text(c, p.Title).FontSize(TitleSize).
							FontWeight(FontWeightSemibold).TextColor(tk.TextHeading)
					}
					if p.Description != "" {
						ui.Text(c, p.Description).FontSize(tk.FontSizeSM).
							TextColor(tk.TextDescription)
					}
				})
			}
			if body != nil {
				body()
			}
			if p.Footer != nil {
				ui.Row(c).FillWidth().Gap(m.footerGap).Justify(ui.End).
					Children(p.Footer)
			}
		})
	})
}
