package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// toastEnter gives a toast its whole motion: it comes from four DIPs toward
// its edge and leaves the same way, up from a bottom stack and down from a top
// one, while fading. Its parent viewport stays, so a closed toast leaves as a
// copy. It enters on the enter curve and leaves on the exit one, as every
// surface of the kit does, and stays short enough not to delay reading the
// message.
func toastEnter(pos ToastPosition) s.Attr {
	y := MotionToastY
	if pos.top() {
		y = -y
	}
	return s.Of(
		s.Enter(s.Y(y), s.Opacity(0)),
		s.Exit(s.Y(y), s.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation:    ui.Animation{Duration: MotionFast, Ease: EaseEnter},
			Pose:         true,
			Opacity:      true,
			ExitDuration: MotionFast,
			ExitEase:     EaseExit,
		}),
	)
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
func ToastViewport(p ToastViewportProps) {
	tk := theme.Of()
	m := toastMetricsOf(tk)
	pos := toastPositionOf(p.Position)
	enter := toastEnter(pos)
	ui.ToastViewportBase(func(viewport ui.Element) {
		// Anchor the column to its corner and let it size to the stack it
		// holds. A layer-wide column follows the pointer over all of the
		// window, where no toast shows, and so takes the page's clicks.
		// MyGo keeps the hover on the column itself, which still pauses a
		// toast's time while the pointer rests on the stack.
		edge := s.Of(
			s.Position(s.Absolute),
			s.Gap(m.viewportGap),
			// Read the direction where it is laid out, so a window that
			// switches to a right-to-left language moves the stack.
			s.Align(func() s.Alignment { align, _ := toastPlacement(pos); return align }),
			s.Reverse(pos.top()),
		)
		if pos.top() {
			edge = s.Of(edge, s.Top(m.viewportPadding))
		} else {
			edge = s.Of(edge, s.Bottom(m.viewportPadding))
		}
		if pos.right() {
			edge = s.Of(edge, s.Right(m.viewportPadding))
		} else {
			edge = s.Of(edge, s.Left(m.viewportPadding))
		}
		viewport.Style(edge)
	}, func(t ui.ToastParts) {
		tone := toastTone(tk, t.Type)
		t.Root.Style(
			s.Direction(s.Horizontal), s.Gap(m.gap), s.Padding(m.padY, m.padX),
			s.Radius(m.radius), s.BorderWidth(1), s.MaxWidth(m.maxWidth),
			themed(func(tk *theme.Tokens) s.Attr {
				return s.Of(s.Background(tk.SurfaceRaised), s.BorderColor(tk.BorderHairline))
			}),
			enter,
		)
		tk.Elevate(t.Root, theme.ElevationOverlay)
		ui.Icon(tone.icon).Style(s.FontSize(m.iconSize), s.TextColor(tone.FG), s.NoShrink(true))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(m.textGap)).Children(func() {
			ui.Text(t.Title).Style(s.FontSize(tk.FontSize), s.TextColor(func() s.Color { return theme.Of().TextLabel }))
			if t.Description != "" {
				ui.Text(t.Description).Style(s.FontSize(tk.FontSizeSM), s.TextColor(s.Palette.TextMuted))
			}
		})
		if t.Action != "" {
			StyleButton(t.ActionButton(), t.Action, ButtonProps{
				Variant: Text,
				Size:    Small,
			}).Label(t.Action).Style(s.NoShrink(true))
		}
		if p.CloseLabel != "" {
			StyleActionIcon(t.CloseButton(), Icon("x"), ActionIconProps{
				Size:  Small,
				Title: p.CloseLabel,
			}).Style(s.NoShrink(true))
		}
	})
}
