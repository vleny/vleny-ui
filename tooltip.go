package uikit

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

var (
	// The tip shows above its anchor: it enters from three DIPs below, a
	// little scaled down, on a bouncy spring, and leaves on the exit curve.
	tipTransition = func() ui.ElementTransition {
		enter := bouncy(280 * time.Millisecond)
		return ui.ElementTransition{
			Animation:    &enter,
			ExitDuration: 100 * time.Millisecond,
			ExitEase:     ui.CubicBezier(0.4, 0, 1, 1),
			Enter:        &ui.Motion{Scale: 0.97, Y: 3, Flip: true},
			Exit:         &ui.Motion{Scale: 0.97, Y: 3, Flip: true},
			Colors:       true,
		}
	}()
	tipContentTransition = ui.ElementTransition{Duration: 120 * time.Millisecond, Ease: EaseOut, Enter: &ui.Motion{}}
)

// Tooltip shows text above anchor once the pointer rests on it or the keyboard
// focus comes to it, and describes anchor to assistive technology. One tip
// shows at a time; moving to another anchor rebuilds the tip there, so the box
// jumps and its content fades in. It returns the tip, empty while it does not
// show.
func Tooltip(c *ui.Context, anchor ui.Element, text string) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	anchor.Description(text)
	tk := theme.Of(c)
	return ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, 6, 0).AttachedOrigin()
		// A tip caps at the floating panel's width: it is a short read, and
		// past that a long hint belongs in the page, not over it.
		tip.Padding(4, 8).Radius(tk.BorderRadiusSM).MaxWidth(PopoverMaxWidth).
			Background(tk.BgElevated).TextColor(tk.TextLabel).FontSize(tk.FontSizeSM).
			Transition(tipTransition)
		tk.Elevate(tip, theme.ElevationTooltip)
		tip.Children(func() {
			ui.Row(c.Key(text)).Gap(6).Transition(tipContentTransition).Children(func() {
				ui.Text(c, text)
			})
		})
	})
}
