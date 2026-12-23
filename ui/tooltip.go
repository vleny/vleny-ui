package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// tooltipEnter fades the tip in and out in place, as WinUI 3's ToolTip does:
// its template plays only FadeInThemeAnimation and FadeOutThemeAnimation, so
// the tip neither slides, scales nor springs. It enters on the normal tempo
// and leaves on the fast one, on the enter and exit curves.
var tooltipEnter = s.Of(
	s.Enter(s.Opacity(0)),
	s.Exit(s.Opacity(0)),
	ui.Animate(&ui.Transition{
		Animation:    ui.Animation{Duration: MotionNormal, Ease: EaseEnter},
		Opacity:      true,
		ExitDuration: MotionFast,
		ExitEase:     EaseExit,
	}),
)

// TooltipProps is what TooltipWith varies about a tooltip. The zero value
// keeps Tooltip's placement and pointer behavior.
type TooltipProps struct {
	// Placement puts the tip on the side, alignment and offset p says. The
	// zero Placement keeps the default above the anchor, centered, 6 DIPs
	// away. MyGo flips the tip to the other side where there is no room and
	// keeps it inside the window.
	Placement ui.Placement
	// FollowPointer makes the tip follow the pointer while it is on the
	// anchor. FollowAxes narrows it to the axes listed; empty follows both,
	// placing the tip at the pointer on each axis. A tip shown for the
	// keyboard focus goes by the anchor as Placement places it.
	FollowPointer bool
	// FollowAxes limits FollowPointer to the axes listed. Empty follows
	// both axes; it is ignored when FollowPointer is false.
	FollowAxes []s.Axis
	// AtPointer shows the tip at the pointer where it is when the tip shows,
	// and keeps it there while the pointer moves on the anchor, as the
	// system's tips do; showing it again puts it where the pointer is then.
	// FollowAxes applies to it as to FollowPointer. A tip shown for the
	// keyboard focus still goes by the anchor. AtPointer wins over
	// FollowPointer.
	AtPointer bool
}

// Tooltip shows text above anchor once the pointer rests on it or the keyboard
// focus comes to it, and describes anchor to assistive technology. One tip
// shows at a time; moving to another anchor rebuilds the tip there. MyGo owns
// the placement and the delay.
func Tooltip(anchor ui.Element, text string) {
	TooltipWith(anchor, text, TooltipProps{})
}

// TooltipWith is Tooltip with the placement and pointer behavior p asks for.
// The zero p matches Tooltip.
func TooltipWith(anchor ui.Element, text string, p TooltipProps) {
	if text == "" {
		return
	}
	if p.Placement != (ui.Placement{}) {
		anchor = anchor.TooltipPlacement(p.Placement)
	}
	if p.AtPointer {
		anchor = anchor.TooltipAtPointer(p.FollowAxes...)
	} else if p.FollowPointer {
		anchor = anchor.TooltipFollowsPointer(p.FollowAxes...)
	}
	// A tip over a control inside a zoomed canvas takes the canvas's scale.
	scale := popupScale(ui.Current())
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		scalePopup(tip, scale)
		// A tip caps at the floating panel's width: it is a short read, and
		// past that a long hint belongs in the page, not over it.
		tip.Style(s.Padding(tooltipPaddingY, tooltipPaddingX), s.Radius(theme.RadiusSM), s.MaxWidth(popoverMaxWidth),
			s.FontSize(theme.MetaSize),
			s.Background(theme.SurfaceRaised), s.TextColor(theme.TextLabel),
			tooltipEnter)
		theme.Elevate(tip, theme.ElevationTooltip)
		tip.Children(func() { ui.Text(text) })
	})
}
