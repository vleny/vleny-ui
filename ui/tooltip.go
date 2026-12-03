package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// tipTransition fades the tip in and out in place, as WinUI 3's ToolTip does:
// its template plays only FadeInThemeAnimation and FadeOutThemeAnimation, so
// the tip neither slides, scales nor springs. It enters on the normal tempo
// and leaves on the fast one, on the enter and exit curves.
var tipTransition = ui.ElementTransition{
	Duration:     MotionNormal,
	Ease:         EaseEnter,
	ExitDuration: MotionFast,
	ExitEase:     EaseExit,
	Enter:        &ui.Motion{},
	Exit:         &ui.Motion{},
	Colors:       true,
}

// Tooltip shows text above anchor once the pointer rests on it or the keyboard
// focus comes to it, and describes anchor to assistive technology. One tip
// shows at a time; moving to another anchor rebuilds the tip there, so the box
// jumps and the new tip fades in where it lands. It returns the tip, empty
// while it does not show.
func Tooltip(c *ui.Context, anchor ui.Element, text string) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	anchor.Description(text)
	tk := theme.Of(c)
	return ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, popoverGap, 0).AttachedOrigin()
		// A tip caps at the floating panel's width: it is a short read, and
		// past that a long hint belongs in the page, not over it.
		tip.Padding(tooltipPaddingY, tooltipPaddingX).Radius(tk.RadiusSM).MaxWidth(popoverMaxWidth).
			Background(tk.SurfaceRaised).TextColor(tk.TextLabel).FontSize(tk.FontSizeSM).
			Transition(tipTransition)
		tk.Elevate(tip, theme.ElevationTooltip)
		tip.Children(func() { ui.Text(c, text) })
	})
}
