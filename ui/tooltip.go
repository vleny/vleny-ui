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

// Tooltip shows text above anchor once the pointer rests on it or the keyboard
// focus comes to it, and describes anchor to assistive technology. One tip
// shows at a time; moving to another anchor rebuilds the tip there. MyGo owns
// the placement and the delay.
func Tooltip(anchor ui.Element, text string) {
	if text == "" {
		return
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
