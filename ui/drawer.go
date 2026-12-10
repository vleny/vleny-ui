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

// drawerMetrics is a drawer's frame, with its size already resolved. A drawer
// keeps its own inset and gaps: it is taller than a dialog, so its chrome
// needs more air than a centered panel's.
type drawerMetrics struct {
	size float32
	modalFrame
}

func drawerMetricsOf(size float32) drawerMetrics {
	if size <= 0 {
		size = DrawerSizeDefault
	}
	return drawerMetrics{
		size: size,
		modalFrame: modalFrame{
			padY:       drawerPadding,
			padX:       drawerPadding,
			sectionGap: drawerSectionGap,
			headerGap:  dialogHeaderGap,
			footerGap:  dialogFooterGap,
			ruleGap:    drawerRuleGap,
		},
	}
}

// drawerCorners rounds only the edge facing the page, so the panel reads as a
// sheet laid over the page rather than as a slice of it: a left drawer rounds
// its right corners, a bottom drawer its top ones, and a right drawer its left
// ones. The edge flush to the window stays square.
func drawerCorners(side DrawerSide, radius float32) s.Attr {
	switch side {
	case DrawerLeft:
		return s.Radius(0, radius, radius, 0)
	case DrawerBottom:
		return s.Radius(radius, radius, 0, 0)
	}
	return s.Radius(radius, 0, 0, radius)
}

// Drawer shows a panel docked to an edge over the window while open is true:
// the same dimmed, modal backdrop as Dialog, with the panel flush to the edge
// instead of centered. body builds the panel's content between its optional
// header and footer; a nil body draws none. A body taller than the panel
// scrolls, so the header and the footer stay put. Clicking the backdrop or
// pressing Escape sets open to false.
//
// The panel slides its whole width or height, both in and out. MyGo keeps the
// overlay built, inert and out of assistive technology's tree, until the slide
// out ends.
func Drawer(open *ui.Signal[bool], p DrawerProps, body func()) {
	if open == nil {
		panic("vlenyui: Drawer needs a non-nil open signal")
	}
	m := drawerMetricsOf(p.Size)
	side := drawerSideOf(p.Side)
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		tk := theme.Snapshot()
		panel.Style(s.Position(s.Absolute), s.Padding(m.padY, m.padX), s.Gap(m.sectionGap),
			drawerCorners(side, tk.RadiusLG))
		modalSurface(panel, tk)
		switch side {
		case DrawerLeft:
			panel.Style(s.Left(0), s.Top(0), s.Bottom(0), s.Width(m.size), s.MaxWidth(s.Percent(100)))
		case DrawerBottom:
			panel.Style(s.Left(0), s.Right(0), s.Bottom(0), s.Height(m.size), s.MaxHeight(s.Percent(100)))
		default:
			panel.Style(s.Right(0), s.Top(0), s.Bottom(0), s.Width(m.size), s.MaxWidth(s.Percent(100)))
		}
		drawerEnter(panel, side, m.size)
		drawerScrim(backdrop)
		modalName(panel, p.Title, p.Description)
		modalContent(panel, tk, m.modalFrame, p.Title, p.Description, body, p.Footer, true)
	})
}

// drawerEnterAnim is the tempo and curve a drawer travels on. The panel moves
// its whole width or height, so it takes the normal tempo a surface uses, not
// the fast one a state change uses.
var drawerEnterAnim = ui.Animation{Duration: MotionNormal, Ease: EaseEnter}

// drawerScrim fades the backdrop on the drawer's tempo. The panel itself stays
// opaque: a drawer that fades while it slides lets the page show through its
// text, while an opaque sheet under a rising scrim reads as drawn over the
// page. The backdrop cannot borrow the panel's opacity here, so it carries a
// Transition of its own.
func drawerScrim(backdrop ui.Element) {
	backdrop.Style(
		s.Background(theme.DialogScrim),
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation:    drawerEnterAnim,
			Opacity:      true,
			ExitDuration: MotionFast,
			ExitEase:     EaseExit,
		}),
	)
}

// drawerEnter gives the panel its whole slide: it comes in from beyond its own
// edge and leaves the same way, while the scrim fades. The distance is the
// panel's size, so it starts entirely off the window and arrives in one
// motion. The panel installs both poses at once, because MyGo plays the Exit
// when the drawer's open flag turns false.
func drawerEnter(panel ui.Element, side DrawerSide, size float32) {
	pose := s.Transform{}
	switch side {
	case DrawerLeft:
		pose = s.Transform{X: -size}
	case DrawerBottom:
		pose = s.Transform{Y: size}
	default:
		pose = s.Transform{X: size}
	}
	panel.Style(
		s.Enter(s.Pose(pose)),
		s.Exit(s.Pose(pose)),
		ui.Animate(&ui.Transition{
			Animation:    drawerEnterAnim,
			Pose:         true,
			ExitDuration: MotionFast,
			ExitEase:     EaseExit,
		}),
	)
}
