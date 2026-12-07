package vlenyui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
// The shift a toast comes in from and leaves towards: up from a stack at the
// bottom, and down from one at the top.
var (
	toastMotionUp   = ui.Motion{Y: MotionToastY}
	toastMotionDown = ui.Motion{Y: -MotionToastY}
)

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// toastTransition brings a toast in and takes it out: it comes from four DIPs
// toward its edge and leaves the same way, up from a bottom stack and down
// from a top one, while fading. Its parent viewport stays, so a closed toast
// leaves as a copy. It enters on the enter curve and leaves on the exit one,
// as every surface of the kit does, and stays short enough not to delay
// reading the message.
func toastTransition(pos ToastPosition) ui.ElementTransition {
	motion := &toastMotionUp
	if pos.top() {
		motion = &toastMotionDown
	}
	return ui.ElementTransition{
		Duration:     MotionFast,
		Ease:         EaseEnter,
		ExitDuration: MotionFast,
		ExitEase:     EaseExit,
		Enter:        motion,
		Exit:         motion,
	}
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

// ToastPosition is the window corner the toast stack grows from. The corners
// are physical, whatever the writing direction. The zero value is the bottom
// right corner, where Windows shows its notifications.
type ToastPosition int

const (
	ToastBottomRight ToastPosition = iota
	ToastBottomLeft
	ToastTopRight
	ToastTopLeft
)

// toastPositionOf folds an unknown position onto the default, so a bad integer
// never places the stack at a corner the layout does not know.
func toastPositionOf(pos ToastPosition) ToastPosition {
	switch pos {
	case ToastBottomLeft, ToastTopRight, ToastTopLeft:
		return pos
	}
	return ToastBottomRight
}

// top tells whether the stack grows from the top edge.
func (pos ToastPosition) top() bool {
	return pos == ToastTopRight || pos == ToastTopLeft
}

// right tells whether the stack sits on the right edge.
func (pos ToastPosition) right() bool {
	return pos == ToastBottomRight || pos == ToastTopRight
}

// toastPlacement returns the cross-axis alignment and the main-axis
// justification that place a stack at pos. The corners are physical, so a
// right corner asks for the logical start in a right-to-left context, where
// MyGo mirrors the ends of the column.
func toastPlacement(pos ToastPosition) (align, justify s.Alignment) {
	c := ui.Current()
	align = s.Start
	if pos.right() != (c.Direction() == ui.RightToLeft) {
		align = s.End
	}
	if pos.top() {
		return align, s.Start
	}
	return align, s.End
}

// ToastViewportProps is a toast viewport's copy.
type ToastViewportProps struct {
	// Position is the window corner the stack grows from. Zero is
	// ToastBottomRight; an unknown value falls back to it too.
	Position ToastPosition
	// CloseLabel names the close button for assistive technology and shows as
	// its tooltip. Empty draws no close button: the kit supplies no word of
	// its own.
	CloseLabel string
}

// ToastViewport draws the window's toasts in the corner Position names, each
// with the icon and tone of its Type. The stack grows away from that corner,
// so the newest toast sits nearest it. Call it once in the view, wherever; it
// builds nothing when add-or-close left no toast and keeps the viewport for
// the last toast to leave.
//
// MyGo owns when a toast shows and how it closes; the kit owns only its look.
// A toast's Action is drawn as a text button, and its close button is drawn
// only when the caller names it, so the kit never adds an unnamed button or a
// word of its own. A toast that never times out and carries no Action
// therefore stays until Escape when CloseLabel is empty; name the button when
// the toast must close with the pointer.
func ToastViewport(p ToastViewportProps) ui.Element {
	tk := theme.Of()
	m := toastMetricsOf(tk)
	pos := toastPositionOf(p.Position)
	align, justify := toastPlacement(pos)
	transition := toastTransition(pos)
	return ui.ToastViewportBase(func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(m.viewportPadding).Gap(m.viewportGap).
			AlignItems(align).Justify(justify)
		if pos.top() {
			// MyGo gives the toasts oldest first. A stack at the top reads
			// the other way, newest nearest the corner like the bottom one,
			// so draw them in reverse without touching the caller's slice.
			toasts = slices.Clone(toasts)
			slices.Reverse(toasts)
		}
		for _, t := range toasts {
			tone := toastTone(tk, t.Type)
			// TODO(mygo 1.0): ui.ToastBase is gone: ToastViewportBase's toast function gets each toast's ToastParts, and c.AddToast adds one
			toast := ui.ToastBase(t)
			toast.Root.Row().Gap(m.gap).Padding(m.padY, m.padX).
				Radius(m.radius).Background(tk.SurfaceRaised).
				Border(1, tk.BorderHairline).MaxWidth(m.maxWidth).
				Transition(transition)
			tk.Elevate(toast.Root, theme.ElevationOverlay)
			toast.Root.Children(func() {
				// TODO(mygo 1.0): .FontSize(m.iconSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(tone.FG) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Icon(tone.icon).Style(s.FontSize(m.iconSize), s.TextColor(tone.FG), s.NoShrink(true))
				// TODO(mygo 1.0): .Gap(m.textGap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(m.textGap)).Children(func() {
					// TODO(mygo 1.0): .FontSize(tk.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(tk.TextLabel) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(t.Title).Style(s.FontSize(tk.FontSize), s.TextColor(tk.TextLabel))
					if t.Description != "" {
						// TODO(mygo 1.0): .FontSize(tk.FontSizeSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(t.Description).Style(s.FontSize(tk.FontSizeSM), s.TextColor(tk.TextSecondary))
					}
				})
				if t.Action != "" {
					StyleButton(toast.ActionButton(), t.Action, ButtonProps{
						Variant: Text,
						Size:    Small,
					}).Label(t.Action).Style(s.NoShrink(true))
				}
				if p.CloseLabel != "" {
					StyleActionIcon(toast.CloseButton(), Icon("x"), ActionIconProps{
						Size:  Small,
						Title: p.CloseLabel,
					}).Style(s.NoShrink(true))
				}
			})
		}
	})
}
