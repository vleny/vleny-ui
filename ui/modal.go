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

// modalPresence keeps a modal panel built through its exit. The flag MyGo
// watches stays true until the panel has left, so the overlay does not drop
// under the animation (L-014).
type modalPresence struct {
	shown, closing, exiting bool
}

// modalOverlay builds the keyed, dimmed overlay every modal panel shares. The
// backdrop and the panel are keyed to open before MyGo reads their state
// (L-014). build draws the panel on the elevated surface. The scrim and the
// panel's opacity are one amount: the backdrop is born in the same frame as
// the panel, so a Transition would never enter, and the keyed panel carries it
// for both.
//
// MyGo drops the overlay the frame the flag turns false (L-014), so the overlay
// keeps its own presence: a closed panel grows back to the size it entered at
// over the fast tempo, taking no input, and stays built until it has settled.
// A backdrop click or Escape, which MyGo reports by turning its flag false,
// closes the caller's flag the same frame.
//
// MyGo centers the panel in the backdrop. build gets the backdrop too, so a
// modal that hangs its panel elsewhere, as the command palette does, can
// place it; one that keeps the centre leaves the backdrop alone.
func modalOverlay(open *bool, build func(backdrop, panel ui.Element, tk *theme.Tokens)) ui.Element {
	c := ui.Current()
	st := detachedState(open, func() modalPresence { return modalPresence{} })
	if *open {
		st.shown, st.closing, st.exiting = true, false, false
	} else if st.shown {
		st.closing = true
	}
	if !st.shown {
		return ui.Element{}
	}
	// MyGo turns the flag it is given off when the backdrop is clicked or
	// Escape is pressed; the caller's flag follows below.
	watched := st.shown
	gone := false
	// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
	c.Key(open)
	// TODO(mygo 1.0): ui.DialogBase takes a signal in 1.0, not a pointer: keep watched in a *ui.Signal and pass it
	panel := ui.DialogBase(&watched, func(backdrop, panel ui.Element) {
		panel.Key(open)
		tk := theme.Of()
		// A dialog comes in larger and contracts, as WinUI 3's ContentDialog
		// does, and leaves the way it came: at 1.05, over the fast tempo. It
		// cannot use overlayEnter: the backdrop it sits in is built in the
		// same frame, so the Transition would never enter (L-014). The scrim
		// is painted with the panel's own opacity, so the dimming arrives with
		// the surface instead of ahead of it.
		var dim float32
		if st.closing {
			panel.IgnoreInput(true)
			dim, gone = panelExit(panel, st, MotionDialogScale)
			panel.Style(ui.LiveOpacity(dim))
		} else {
			dim = panelEnter(panel, MotionDialogScale)
			panel.Style(ui.LiveOpacity(dim))
		}
		backdrop.Background(tk.Canvas.Alpha(DialogScrimAlpha * dim))
		build(backdrop, panel, tk)
	})
	if !watched {
		*open = false
	}
	if gone {
		st.shown, st.closing, st.exiting = false, false, false
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	}
	return panel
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
