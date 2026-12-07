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
// A backdrop click or Escape, which MyGo reports by turning its flag false,
// closes the caller's flag the same frame.
//
// MyGo centers the panel in the backdrop. build gets the backdrop too, so a
// modal that hangs its panel elsewhere, as the command palette does, can
// place it; one that keeps the centre leaves the backdrop alone.
func modalOverlay(open *bool, build func(backdrop, panel ui.Element, tk *theme.Tokens)) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	watched := ui.NewSignal(*open)
	ui.DialogBase(watched, func(backdrop, panel ui.Element) {
		panel.Key(open)
		tk := theme.Of()
		panelEnter(panel, MotionDialogScale)
		backdrop.Background(tk.Canvas.Alpha(DialogScrimAlpha))
		build(backdrop, panel, tk)
	})
	if !watched.Peek() {
		*open = false
	}
	return ui.Element{}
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
func modalContent(panel ui.Element, tk *theme.Tokens, m modalFrame, title, description string, body, footer func(), scrollBody bool) {
	panel.Children(func() {
		if title != "" || description != "" {
			// TODO(mygo 1.0): .Gap(m.headerGap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(m.headerGap)).Children(func() {
				if title != "" {
					// Two lines is the whole heading: a title that wrapped
					// freely would push the body down a line at a time until
					// the dialog said nothing at all. Two lines of TitleLine
					// come to 56, the height WinUI caps its own title at.
					// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(title).Style(s.FontSize(TitleSize), s.FixedLineHeight(TitleLine), s.FontWeight(s.Weight(
						FontWeightSemibold)), s.TextColor(tk.TextPrimary), s.MaxLines(2))
				}
				if description != "" {
					// TODO(mygo 1.0): .FontSize(tk.FontSizeSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(tk.TextDescription) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(description).Style(s.FontSize(tk.FontSizeSM), s.FixedLineHeight(MetaLine), s.TextColor(tk.TextDescription))
				}
			})
		}
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case body == nil:
		case scrollBody:
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(body)
		default:
			body()
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if footer != nil {
			// TODO(mygo 1.0): .Gap(m.footerGap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(m.footerGap), s.Justify(s.End)).Children(footer)
		}
	})
}
