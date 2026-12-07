package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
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
func Tooltip(anchor ui.Element, text string) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	anchor.Description(text)
	tk := theme.Of()
	// TODO(mygo 1.0): ui.TooltipBase takes the tip's text in 1.0, which also names the anchor for assistive technology: ui.TooltipBase(anchor, text, fn)
	return ui.TooltipBase(anchor, func(tip ui.Element) {
		tip.AttachTo(anchor, s.AnchorTop, s.AnchorBottom).Margin(0, 0, popoverGap, 0).AttachedOrigin()
		// A tip caps at the floating panel's width: it is a short read, and
		// past that a long hint belongs in the page, not over it.
		tip.Padding(tooltipPaddingY, tooltipPaddingX).Radius(tk.RadiusSM).MaxWidth(popoverMaxWidth).
			Background(tk.SurfaceRaised).TextColor(tk.TextLabel).FontSize(tk.FontSizeSM).
			Transition(tipTransition)
		tk.Elevate(tip, theme.ElevationTooltip)
		tip.Children(func() { ui.Text(text) })
	})
}
