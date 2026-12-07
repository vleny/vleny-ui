package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InfoBarProps is an info bar's state, severity and frame. The zero value is a
// closed information bar: it draws nothing until the caller sets Open.
type InfoBarProps struct {
	// Open is the caller's intent to show the bar. The bar shows while it is
	// true and the close button has not been clicked: a click takes the bar
	// down by itself, so the button never reads as inert. Setting Open false
	// clears that click, and setting it true again shows the bar afresh.
	//
	// Changing Open plays the bar's height: it grows out of the edge above its
	// content and pushes the rest of the page down, and shrinks back as it
	// closes. The first frame takes it as it is, so a bar that must animate in
	// starts closed and opens on a later frame.
	Open bool
	// Tone is the severity the bar takes its fill, edge and icon from. The
	// neutral tone draws as information.
	Tone Tone
	// Icon overrides the tone's icon. Nil takes the tone's own.
	Icon *ui.SVG
	// NoIcon draws no icon.
	NoIcon bool
	// CloseLabel names the close button for assistive technology and shows as
	// its tooltip. Empty draws no close button.
	CloseLabel string
	// OnClose runs once, as the close button takes the bar down, so the caller
	// can mirror the dismissal in its own state. The kit closes the bar
	// whether or not OnClose is set; to keep a click from closing it, draw no
	// close button and offer the action in body instead.
	OnClose func()
	// PadX and PadY are the bar's padding. Zero takes InfoBarPadX and
	// InfoBarPadY.
	PadX float32
	PadY float32
	// Radius is the bar's corner. Zero takes the small radius.
	Radius float32
}

// infoBarOpenMotion is how long the bar takes to grow or shrink. It moves the
// page below it, so it takes the normal tempo rather than the fast one of a
// color or a knob.
const infoBarOpenMotion = MotionNormal

// infoBarOpenKey tells the bar's height animation apart from any other
// animation on its element.
type infoBarOpenKey struct{}

// infoBarDismissed is the bar's own record of a close button click, kept apart
// from the caller's Open.
type infoBarDismissed struct{}

// InfoBar is a dismissible message bar: MessageBar's surface with a height that
// grows and shrinks as the bar opens and closes, so the content below travels
// with it instead of jumping. It stays in the tree while closed, which is what
// lets the closing frames play: keep calling InfoBar with Open false rather
// than dropping the call, or the bar vanishes at once.
//
// A click on the close button closes the bar and the kit remembers it until
// the caller sets Open false; OnClose then only reports it, so a caller that
// tracks the bar in its own state stays in step. The caller still owns whether
// the bar belongs on the page: nothing brings a closed bar back except Open
// going false and true again.
//
// The close button is drawn only when CloseLabel names it, as ToastViewport's
// is, so the kit never invents a label.
func InfoBar(p InfoBarProps, body func(fg s.Color)) ui.Element {
	root := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Overflow(s.ClipY))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	dismissed := ui.Local(root, infoBarDismissed{}, func() bool { return false })
	// Open false is the caller taking the bar down; a later Open true is a new
	// showing rather than the old dismissal coming back.
	if !p.Open {
		*dismissed = false
	}
	open := p.Open && !*dismissed
	target := float32(0)
	if open {
		target = 1
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	progress := root.Animate(infoBarOpenKey{}, target, infoBarOpenMotion)
	if progress <= 0 {
		// Nothing to draw, but the root keeps its place in the flow: hiding it
		// would collapse the parent's gap on the close's last frame and snap
		// the content below the bar.
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		root.Height(0)
		return root
	}
	if body == nil {
		body = func(s.Color) {}
	}
	padX, padY := p.PadX, p.PadY
	if padX <= 0 {
		padX = InfoBarPadX
	}
	if padY <= 0 {
		padY = InfoBarPadY
	}
	// The root is the bar's animated box: its height is the part of the bar
	// shown, and the content below is laid out after it, so it moves as the
	// box grows or shrinks. The bar sits in an inner child, as MyGo's
	// collapsible panel does: a fixed height on the box would compress its
	// direct child, and the natural height measured below would shrink with
	// the animation until the box stopped closing.
	var inner ui.Element
	root.Children(func() {
		inner = ui.Column().Style(s.Width(s.Fill), s.NoShrink(true))
		inner.Children(func() {
			messageBar(MessageBarProps{
				Tone: p.Tone, Icon: p.Icon, NoIcon: p.NoIcon,
				PadX: padX, PadY: padY, Radius: p.Radius, Center: true,
			}, func(fg s.Color) {
				// The body fills the width, so the close button sits on the
				// trailing edge rather than right after the text. Its gap is
				// the bar's, so a body of several parts reads as before.
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(messageBarGap), s.Align(s.Center)).Children(func() { body(fg) })
			}, func(s.Color) {
				if p.CloseLabel == "" {
					return
				}
				close := StyleActionIcon(ui.ButtonBase(), Icon("x"), ActionIconProps{
					Size:  Small,
					Title: p.CloseLabel,
				}).Style(s.NoShrink(true))
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if close.Clicked() && !*dismissed {
					*dismissed = true
					if p.OnClose != nil {
						p.OnClose()
					}
				}
			})
		})
	})
	if progress < 1 {
		// The bar's natural height as it was laid out last frame: zero before
		// the first layout, and its full height after it.
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		root.Height(progress * inner.Bounds().H)
	}
	return root
}
