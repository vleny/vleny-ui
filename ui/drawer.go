package vlenyui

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

// drawerMetrics is a drawer's frame, with its size already resolved. The
// inset and the gaps come from the shared modal frame.
type drawerMetrics struct {
	size float32
	modalFrame
}

func drawerMetricsOf(size float32) drawerMetrics {
	if size <= 0 {
		size = DrawerSizeDefault
	}
	return drawerMetrics{size: size, modalFrame: defaultModalFrame()}
}

// Drawer shows a panel docked to an edge over the window while *open is true:
// the same dimmed, modal backdrop as Dialog, with the panel flush to the edge
// instead of centered. body builds the panel's content between its optional
// header and footer; a nil body draws none. Clicking the backdrop or pressing
// Escape sets *open to false.
//
// It returns the panel, or an empty element while closed, so Dismissed reports
// a backdrop or Escape dismissal, as with Dialog. The panel slides both ways:
// MyGo drops the overlay the frame the flag turns false (L-014), so the drawer
// keeps its own presence and stays built until the slide out ends.
func Drawer(c *ui.Context, open *bool, p DrawerProps, body func()) ui.Element {
	if open == nil {
		panic("vlenyui: Drawer needs a non-nil open pointer")
	}
	st := ui.Local(ui.Box(c).Absolute().Size(0, 0), open, func() drawerPresence {
		return drawerPresence{}
	})
	if *open {
		st.shown, st.closing = true, false
	} else if st.shown {
		st.closing = true
	}
	if !st.shown {
		return ui.Element{}
	}
	m := drawerMetricsOf(p.Size)
	side := drawerSideOf(p.Side)
	gone := false
	c.Key(open)
	panel := ui.DialogBase(c, &st.shown, func(backdrop, panel ui.Element) {
		panel.Key(open)
		tk := theme.Of(c)
		// The backdrop dims with the panel on the way out, so the two leave
		// together instead of the scrim vanishing under a moving panel; on the
		// way in it fades with the panel's own entry.
		dim := float32(1)
		panel.Absolute().Padding(m.padY, m.padX).Gap(m.sectionGap)
		modalSurface(panel, tk)
		switch side {
		case DrawerLeft:
			panel.Left(0).Top(0).Bottom(0).Width(m.size).MaxWidthPercent(100)
		case DrawerBottom:
			panel.Left(0).Right(0).Bottom(0).Height(m.size).MaxHeightPercent(100)
		default:
			panel.Right(0).Top(0).Bottom(0).Width(m.size).MaxWidthPercent(100)
		}
		if st.closing {
			panel.IgnoreInput(true)
			if !st.exiting {
				st.exiting = true
				panel.Jump(drawerSlideKey, 1)
			}
			dim = panel.AnimateTo(drawerSlideKey, 0, drawerExitAnimation)
			away := 100 * (1 - dim)
			switch side {
			case DrawerLeft:
				panel.TranslatePercent(-away, 0)
			case DrawerBottom:
				panel.TranslatePercent(0, away)
			default:
				panel.TranslatePercent(away, 0)
			}
			panel.Opacity(dim)
			gone = dim <= 0.001
		} else {
			drawerEnter(c, panel, side)
			dim = scrimAmount(c, panel)
		}
		backdrop.Background(tk.Canvas.Alpha(DialogScrimAlpha * dim))
		modalName(panel, p.Title, p.Description)
		modalContent(c, panel, tk, m.modalFrame, p.Title, p.Description, body, p.Footer, false)
	})
	if gone {
		st.shown, st.closing, st.exiting = false, false, false
		c.Invalidate()
	}
	return panel
}

// drawerPresence keeps a drawer built through its exit. The flag MyGo watches
// stays true until the slide out ends, so the overlay does not drop under it.
type drawerPresence struct {
	shown, closing, exiting bool
}

const drawerSlideKey = "drawer-slide"

var drawerExitAnimation = ui.Animation{Duration: MotionFast, Ease: EaseExit}

// drawerEnter brings the panel in from its edge: the frame that first shows it
// draws it shifted outward and faded, and asks for one more frame, which
// settles it over the fast tempo on the enter curve. It follows panelEnter's
// reason for posing rather than transitioning: the backdrop is born in the same
// frame, so a Transition would never enter (L-014).
func drawerEnter(c *ui.Context, panel ui.Element, side DrawerSide) {
	pose := ui.Pose{}
	switch side {
	case DrawerLeft:
		pose = ui.Pose{X: -MotionDrawerOffset, Fade: 1}
	case DrawerBottom:
		pose = ui.Pose{Y: MotionDrawerOffset, Fade: 1}
	default:
		pose = ui.Pose{X: MotionDrawerOffset, Fade: 1}
	}
	enterPose(c, panel, pose)
}
