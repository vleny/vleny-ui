package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// modalFrame is the frame Dialog, Drawer and CommandPalette share: the panel's
// inset and the gaps between its header, body and footer. A modal's own width
// or placement stays with that modal.
type modalFrame struct {
	padY, padX, sectionGap, headerGap, footerGap float32
}

// defaultModalFrame is the one modal frame the kit's panels use.
func defaultModalFrame() modalFrame {
	return modalFrame{
		padY:       DialogPaddingY,
		padX:       DialogPaddingX,
		sectionGap: DialogSectionGap,
		headerGap:  DialogHeaderGap,
		footerGap:  DialogFooterGap,
	}
}

// modalOverlay builds the keyed, dimmed overlay every modal panel shares. The
// backdrop and the panel are keyed to open before MyGo reads their state
// (L-014). build draws the panel on the elevated surface. The scrim fades in
// with the panel: the backdrop is born in the same frame as the panel, so a
// Transition would never enter, and the keyed panel carries the amount.
//
// MyGo centers the panel in the backdrop. build gets the backdrop too, so a
// modal that hangs its panel elsewhere, as the command palette does, can
// place it; one that keeps the centre leaves the backdrop alone.
func modalOverlay(c *ui.Context, open *bool, build func(backdrop, panel ui.Element, tk *theme.Tokens)) ui.Element {
	if *open {
		c.Key(open)
	}
	return ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		panel.Key(open)
		tk := theme.Of(c)
		backdrop.Background(tk.Canvas.Alpha(DialogScrimAlpha * scrimAmount(c, panel)))
		build(backdrop, panel, tk)
	})
}

// modalSurface gives panel the elevated surface every modal shares: the raised
// fill, the secondary edge and the dialog shadow tier. A modal sets its own
// inset, corner and placement.
func modalSurface(panel ui.Element, tk *theme.Tokens) {
	panel.Background(tk.SurfaceRaised).Border(1, tk.BorderHairline)
	tk.Elevate(panel, theme.ElevationDialog)
}

// modalName names the panel after its heading. RoleDialog does not take its
// name from its content, so the panel takes the title, or the description when
// there is no title.
func modalName(panel ui.Element, title, description string) {
	if title != "" {
		panel.Label(title)
	} else if description != "" {
		panel.Label(description)
	}
}

// modalContent draws the header, body and footer a modal panel holds. The
// header appears only with a title or a description; a nil body and footer
// draw nothing.
//
// scrollBody puts the body in a scroll view that takes the room the header and
// the footer leave. Only a panel with a height cap needs it: without the cap
// the panel is as tall as its body, the scroll view never overflows, and the
// wheel would be captured for nothing.
func modalContent(c *ui.Context, panel ui.Element, tk *theme.Tokens, m modalFrame, title, description string, body, footer func(), scrollBody bool) {
	panel.Children(func() {
		if title != "" || description != "" {
			ui.Column(c).Gap(m.headerGap).Children(func() {
				if title != "" {
					// Two lines is the whole heading: a title that wrapped
					// freely would push the body down a line at a time until
					// the dialog said nothing at all. Two lines of TitleLine
					// come to 56, the height WinUI caps its own title at.
					ui.Text(c, title).FontSize(TitleSize).FixedLineHeight(TitleLine).
						FontWeight(FontWeightSemibold).TextColor(tk.TextPrimary).
						MaxLines(2)
				}
				if description != "" {
					ui.Text(c, description).FontSize(tk.FontSizeSM).
						FixedLineHeight(MetaLine).TextColor(tk.TextDescription)
				}
			})
		}
		switch {
		case body == nil:
		case scrollBody:
			ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Children(body)
		default:
			body()
		}
		if footer != nil {
			ui.Row(c).FillWidth().Gap(m.footerGap).Justify(ui.End).Children(footer)
		}
	})
}
