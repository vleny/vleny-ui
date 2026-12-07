package vlenyui

import (
	s "github.com/egoist/mygo/style"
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

// Drawer shows a panel docked to an edge over the window while open is true:
// the same dimmed, modal backdrop as Dialog, with the panel flush to the edge
// instead of centered. body builds the panel's content between its optional
// header and footer; a nil body draws none. Clicking the backdrop or pressing
// Escape sets open to false.
//
// The panel slides both ways: MyGo drops the overlay the frame the flag turns
// false, so the drawer keeps its own presence and stays built until the slide
// out ends.
func Drawer(open *ui.Signal[bool], p DrawerProps, body func()) {
	if open == nil {
		panic("vlenyui: Drawer needs a non-nil open signal")
	}
	m := drawerMetricsOf(p.Size)
	side := drawerSideOf(p.Side)
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		panel.Key(open)
		tk := theme.Of()
		panel.Style(s.Position(s.Absolute), s.Padding(m.padY, m.padX), s.Gap(m.sectionGap))
		modalSurface(panel, tk)
		switch side {
		case DrawerLeft:
			panel.Style(s.Left(0), s.Top(0), s.Bottom(0), s.Width(m.size), s.MaxWidth(s.Percent(100)))
		case DrawerBottom:
			panel.Style(s.Left(0), s.Right(0), s.Bottom(0), s.Height(m.size), s.MaxHeight(s.Percent(100)))
		default:
			panel.Style(s.Right(0), s.Top(0), s.Bottom(0), s.Width(m.size), s.MaxWidth(s.Percent(100)))
		}
		drawerEnter(panel, side)
		backdrop.Style(s.Background(tk.Canvas.Alpha(DialogScrimAlpha)))
		modalName(panel, p.Title, p.Description)
		modalContent(panel, tk, m.modalFrame, p.Title, p.Description, body, p.Footer, false)
	})
}

// drawerEnterAnim is the tempo and curve a drawer slides on.
var drawerEnterAnim = ui.Animation{Duration: MotionFast, Ease: EaseEnter}

// drawerEnter gives the panel its whole slide: it comes in from its edge,
// shifted outward and faded, and leaves the same way. The panel installs both
// poses at once, because MyGo plays the Exit when the drawer's open flag turns
// false; the scrim fades with the panel's own opacity.
func drawerEnter(panel ui.Element, side DrawerSide) {
	pose := s.Transform{}
	switch side {
	case DrawerLeft:
		pose = s.Transform{X: -MotionDrawerOffset}
	case DrawerBottom:
		pose = s.Transform{Y: MotionDrawerOffset}
	default:
		pose = s.Transform{X: MotionDrawerOffset}
	}
	panel.Style(
		s.Enter(s.Pose(pose), s.Opacity(0)),
		s.Exit(s.Pose(pose), s.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation:    drawerEnterAnim,
			Pose:         true,
			Opacity:      true,
			ExitDuration: MotionFast,
			ExitEase:     EaseExit,
		}),
	)
}
