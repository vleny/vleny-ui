package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// toastTransition brings a toast in and takes it out: it rises four DIPs and
// fades while its parent viewport stays, so a closed toast leaves as a copy.
// It enters on the enter curve and leaves on the exit one, as every surface of
// the kit does, and stays short enough not to delay reading the message.
var toastTransition = ui.ElementTransition{
	Duration:     MotionFast,
	Ease:         EaseEnter,
	ExitDuration: MotionFast,
	ExitEase:     EaseExit,
	Enter:        &ui.Motion{Y: MotionToastY},
	Exit:         &ui.Motion{Y: MotionToastY},
}

// toastKind maps a toast's Type onto the tone whose surface and icon it takes.
// An unknown type is information, as an empty type is.
func toastKind(typ string) Tone {
	switch typ {
	case "success":
		return ToneSuccess
	case "error":
		return ToneError
	case "warning":
		return ToneWarning
	}
	return ToneInfo
}

func toastTone(tk *theme.Tokens, typ string) messageTone {
	return messageToneOf(tk, toastKind(typ))
}

// toastMetrics is a toast's frame, shared by every toast in the viewport.
type toastMetrics struct {
	viewportPadding, viewportGap, maxWidth, gap, padY, padX float32
	iconSize, textGap, radius                               float32
}

func toastMetricsOf(tk *theme.Tokens) toastMetrics {
	return toastMetrics{
		viewportPadding: toastViewportPadding,
		viewportGap:     toastViewportGap,
		maxWidth:        toastMaxWidth,
		gap:             toastGap,
		padY:            toastPaddingY,
		padX:            toastPaddingX,
		iconSize:        toastIconSize,
		textGap:         toastTextGap,
		radius:          tk.RadiusLG,
	}
}

// ToastViewportProps is a toast viewport's copy.
type ToastViewportProps struct {
	// CloseLabel names the close button for assistive technology and shows as
	// its tooltip. Empty draws no close button: the kit supplies no word of
	// its own.
	CloseLabel string
}

// ToastViewport draws the window's toasts in the bottom right corner, each
// with the icon and tone of its Type. Call it once in the view, wherever; it
// builds nothing when add-or-close left no toast and keeps the viewport for
// the last toast to leave.
//
// MyGo owns when a toast shows and how it closes; the kit owns only its look.
// A toast's Action is drawn as a text button, and its close button is drawn
// only when the caller names it, so the kit never adds an unnamed button or a
// word of its own. A toast that never times out and carries no Action
// therefore stays until Escape when CloseLabel is empty; name the button when
// the toast must close with the pointer.
func ToastViewport(c *ui.Context, p ToastViewportProps) ui.Element {
	tk := theme.Of(c)
	m := toastMetricsOf(tk)
	return ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(m.viewportPadding).Gap(m.viewportGap).AlignItems(ui.End)
		for _, t := range toasts {
			tone := toastTone(tk, t.Type)
			toast := ui.ToastBase(c, t)
			toast.Root.Row().Gap(m.gap).Padding(m.padY, m.padX).
				Radius(m.radius).Background(tk.SurfaceRaised).
				Border(1, tk.BorderHairline).MaxWidth(m.maxWidth).
				Transition(toastTransition)
			tk.Elevate(toast.Root, theme.ElevationOverlay)
			toast.Root.Children(func() {
				ui.Icon(c, tone.icon).FontSize(m.iconSize).
					TextColor(tone.FG).Shrink(0)
				ui.Column(c).Grow(1).Shrink(1).Gap(m.textGap).Children(func() {
					ui.Text(c, t.Title).FontSize(tk.FontSize).
						TextColor(tk.TextLabel)
					if t.Description != "" {
						ui.Text(c, t.Description).FontSize(tk.FontSizeSM).
							TextColor(tk.TextSecondary)
					}
				})
				if t.Action != "" {
					StyleButton(c, toast.ActionButton(), t.Action, ButtonProps{
						Variant: Text,
						Size:    Small,
					}).Label(t.Action).Shrink(0)
				}
				if p.CloseLabel != "" {
					StyleActionIcon(c, toast.CloseButton(), Icon("x"), ActionIconProps{
						Size:  Small,
						Title: p.CloseLabel,
					}).Shrink(0)
				}
			})
		}
	})
}
