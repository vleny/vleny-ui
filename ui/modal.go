package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// modalFrame is the frame Dialog, Drawer and CommandPalette share: the panel's
// inset and the gaps between its header, body and footer. A modal's own width
// or placement stays with that modal.
type modalFrame struct {
	padY, padX, sectionGap, headerGap, footerGap float32
	// ruleGap, when not zero, is the room between the header or footer and the
	// hairline that parts it from the body. A centered dialog reads fine
	// without one; a full-height drawer scrolls its body under fixed chrome,
	// so the chrome needs an edge.
	ruleGap float32
}

// defaultModalFrame is the one modal frame the kit's panels use.
func defaultModalFrame() modalFrame {
	return modalFrame{
		padY:       dialogPaddingY,
		padX:       dialogPaddingX,
		sectionGap: dialogSectionGap,
		headerGap:  dialogHeaderGap,
		footerGap:  dialogFooterGap,
	}
}

// modalOverlay builds the keyed, dimmed overlay every modal panel shares. The
// backdrop and the panel are keyed before MyGo reads their state (L-014).
// build draws the panel on the elevated surface. The panel's Transition plays
// the entry and the exit, and DialogBase fades the backdrop with it, so the
// overlay needs no presence of its own: MyGo keeps the layer built until the
// panel has left.
//
// A backdrop click or Escape turns open false, as clicking an action does; the
// signal is the caller's own, so no extra binding has to carry the change back.
//
// MyGo centers the panel in the backdrop. build gets the backdrop too, so a
// modal that hangs its panel elsewhere, as the command palette does, can
// place it; one that keeps the centre leaves the backdrop alone.
func modalOverlay(open *ui.Signal[bool], build func(backdrop, panel ui.Element, tk *theme.Tokens)) {
	if open == nil {
		return
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		tk := theme.Snapshot()
		panelEnter(panel, MotionDialogScale)
		backdrop.Style(s.Background(theme.DialogScrim))
		build(backdrop, panel, tk)
	})
}

// modalSurface gives panel the elevated surface every modal shares: the raised
// fill, the secondary edge and the dialog shadow tier. A modal sets its own
// inset, corner and placement.
func modalSurface(panel ui.Element, tk *theme.Tokens) {
	panel.Style(s.BorderWidth(1),
		s.Background(theme.SurfaceRaised), s.BorderColor(theme.BorderHairline))
	theme.Elevate(panel, theme.ElevationDialog)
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
// the footer leave. A panel whose height is capped or fixed needs it: without a
// cap the panel is as tall as its body, the scroll view never overflows, and
// the wheel would be captured for nothing.
func modalContent(panel ui.Element, tk *theme.Tokens, m modalFrame, title, description string, body, footer func(), scrollBody bool) {
	panel.Children(func() {
		if title != "" || description != "" {
			header := ui.Column().Style(s.Gap(m.headerGap))
			if m.ruleGap > 0 {
				header.Style(s.Width(s.Fill), s.PaddingBottom(m.ruleGap), s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.BorderHairline))
			}
			header.Children(func() {
				if title != "" {
					// Two lines is the whole heading: a title that wrapped
					// freely would push the body down a line at a time until
					// the dialog said nothing at all. Two lines of TitleLine
					// come to 56, the height WinUI caps its own title at.
					ui.Text(title).Style(s.FontSize(TitleSize), s.FixedLineHeight(TitleLine), s.FontWeight(s.Weight(
						FontWeightSemibold)), s.TextColor(s.Palette.Text), s.MaxLines(2))
				}
				if description != "" {
					ui.Text(description).Style(s.FontSize(tk.FontSizeSM), s.FixedLineHeight(MetaLine), s.TextColor(theme.TextDescription))
				}
			})
		}
		switch {
		case body == nil:
		case scrollBody:
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(body)
		default:
			body()
		}
		if footer != nil {
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(m.footerGap), s.Justify(s.End))
			if m.ruleGap > 0 {
				row.Style(s.PaddingTop(m.ruleGap), s.BorderWidth(1, 0, 0, 0), s.BorderColor(theme.BorderHairline))
			}
			row.Children(footer)
		}
	})
}
