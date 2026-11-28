package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// DrawerSide is the edge a drawer docks to. The zero value is the right edge,
// where an inspector or a detail panel opens.
type DrawerSide int

const (
	DrawerRight DrawerSide = iota
	DrawerLeft
	DrawerBottom
)

// drawerSideOf folds an unknown side onto the default, so a bad integer never
// docks a drawer to an edge the layout does not know.
func drawerSideOf(side DrawerSide) DrawerSide {
	switch side {
	case DrawerLeft, DrawerBottom:
		return side
	}
	return DrawerRight
}

// DrawerProps is a drawer's edge, size and frame. The zero value is a right
// drawer of DrawerSizeDefault with no header and no footer.
type DrawerProps struct {
	// Side is the edge the panel docks to.
	Side DrawerSide
	// Size is the panel's width on a side edge, or its height on the bottom
	// edge, in DIPs. Zero and negative take DrawerSizeDefault.
	Size float32
	// Title is the panel's heading. An empty title draws no heading line.
	Title string
	// Description is the line below the title. An empty description draws no
	// line.
	Description string
	// Footer builds the bottom bar, right aligned with 8 between its children.
	// A nil footer draws no bottom bar.
	Footer func()
}

// drawerMetrics is a drawer's frame, with its size already resolved.
type drawerMetrics struct {
	size, padY, padX, sectionGap, headerGap, footerGap float32
}

func drawerMetricsOf(size float32) drawerMetrics {
	if size <= 0 {
		size = DrawerSizeDefault
	}
	return drawerMetrics{
		size:       size,
		padY:       DialogPaddingY,
		padX:       DialogPaddingX,
		sectionGap: DialogSectionGap,
		headerGap:  DialogHeaderGap,
		footerGap:  DialogFooterGap,
	}
}

// Drawer shows a panel docked to an edge over the window while *open is true:
// the same dimmed, modal backdrop as Dialog, with the panel flush to the edge
// instead of centered. body builds the panel's content between its optional
// header and footer; a nil body draws none. Clicking the backdrop or pressing
// Escape sets *open to false.
//
// It returns the panel, or an empty element while closed, so Dismissed reports
// a backdrop or Escape dismissal, as with Dialog. The panel slides in from its
// edge; MyGo drops the overlay in the same frame the flag turns false, so there
// is no exit to hook (L-014).
func Drawer(c *ui.Context, open *bool, p DrawerProps, body func()) ui.Element {
	tk := theme.Of(c)
	m := drawerMetricsOf(p.Size)
	side := drawerSideOf(p.Side)
	// The backdrop must be keyed before MyGo builds it, for the same reason as
	// Dialog's: a key given in the callback arrives after MyGo reads the
	// backdrop's click.
	if *open {
		c.Key(open)
	}
	return ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		// The panel keeps its identity for as long as the open pointer shows,
		// so the entry pose and the panel's state survive a toast or a popover
		// appearing before it in the overlay.
		panel.Key(open)

		backdrop.Background(tk.BgBase.Alpha(DialogScrimAlpha))

		panel.Absolute().Padding(m.padY, m.padX).Gap(m.sectionGap).
			Background(tk.BgElevated).Border(1, tk.BorderSecondary)
		switch side {
		case DrawerLeft:
			panel.Left(0).Top(0).Bottom(0).Width(m.size).MaxWidthPercent(100)
		case DrawerBottom:
			panel.Left(0).Right(0).Bottom(0).Height(m.size).MaxHeightPercent(100)
		default:
			panel.Right(0).Top(0).Bottom(0).Width(m.size).MaxWidthPercent(100)
		}
		tk.Elevate(panel, theme.ElevationDialog)
		drawerEnter(c, panel, side)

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

// drawerEnter brings the panel in from its edge: the frame that first shows it
// draws it shifted outward and faded, and asks for one more frame, which
// settles it over the fast tempo on the enter curve. It follows panelEnter's
// reason for posing rather than transitioning: the backdrop is born in the same
// frame, so a Transition would never enter (L-014).
func drawerEnter(c *ui.Context, panel ui.Element, side DrawerSide) {
	entered := ui.Local(panel, "entered", func() bool { return false })
	pose := ui.Pose{}
	if !*entered {
		switch side {
		case DrawerLeft:
			pose = ui.Pose{X: -MotionDrawerOffset, Fade: 1}
		case DrawerBottom:
			pose = ui.Pose{Y: MotionDrawerOffset, Fade: 1}
		default:
			pose = ui.Pose{X: MotionDrawerOffset, Fade: 1}
		}
		*entered = true
		c.Invalidate()
	}
	panel.AnimatePose(pose, ui.Animation{Duration: MotionFast, Ease: EaseEnter})
}
