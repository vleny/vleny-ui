package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TitleBarProps is what a program puts into the shared title bar. Everything
// product-specific arrives as data or as a slot: the kit draws the band, keeps
// clear of the window controls and drags the window; it knows no program name,
// no project and no menu.
type TitleBarProps struct {
	// Mark is the product mark at the leading edge; nil leaves it out.
	Mark *ui.SVG
	// Title is the program name, plain text.
	Title string
	// Context is an optional second line of identity, such as the open
	// project's name. Empty hides it, together with the separator.
	Context string
	// ContextWidth caps Context in DIPs; zero uses 320.
	ContextWidth float32
	// Actions draws the trailing entries. The band's remaining width is
	// already taken, so the slot starts at the right edge.
	Actions func()
}

// TitleBar draws the window band the program owns while the system keeps its
// own window controls. It reports whether the band was drawn when the view was
// built: a full screen window has no controls and no bar, and a caller with
// state tied to the bar (an open menu, for instance) resets it when this
// returns false. The bar's height follows the window after that, so a caller
// that must reset state as the window goes full screen reads c.TitleBar() in
// an Effect (or a Dynamic binding) instead of relying on this return value.
func TitleBar(p TitleBarProps) bool {
	c := ui.Current()
	bar := c.TitleBar()
	if bar.Peek().Height == 0 {
		return false
	}
	ui.Row().Style(s.NoShrink(true), s.Width(s.Fill), s.Align(s.Center), s.Gap(titleBarGap),
		materialBackground(theme.MaterialCanvas, s.Palette.Background),
		s.Dynamic(func() s.Attr {
			b := bar.Get()
			if b.Height <= 0 {
				return s.Of(s.Height(0), s.Padding(0), s.Overflow(s.Clip))
			}
			return s.Of(
				s.Height(max(b.Height, titleBarHeight)),
				s.Padding(0, b.Right+titleBarEndInset, 0, b.Left+titleBarStartInset),
			)
		})).
		DragWindow().Children(func() {
		if p.Mark != nil {
			ui.Image(p.Mark).Style(s.Width(IconSize), s.Height(IconSize))
		}
		ui.Text(p.Title).Style(s.FontSize(ControlTextSize), s.FixedLineHeight(ControlTextLine), s.TextColor(s.Palette.Text))
		if p.Context != "" {
			ui.Text("·").Style(s.FontSize(ControlTextSize), s.TextColor(theme.TextTertiary))
			width := p.ContextWidth
			if width == 0 {
				width = titleBarContextWidth
			}
			EllipsisText(p.Context, width).Style(s.FontSize(ControlTextSize), s.FixedLineHeight(ControlTextLine), s.TextColor(s.Palette.TextMuted))
		}
		ui.Box().Style(s.Grow(1))
		if p.Actions != nil {
			p.Actions()
		}
	})
	return true
}

// TitleBarRoom is the height of the band the window controls take at the top
// edge, where the app draws its own title bar: the controls' band, or
// titleBarHeight when they take less. Zero in full screen, where the controls
// hide and no bar is drawn. Overlays that keep clear of the controls use it to
// start below them.
func TitleBarRoom() float32 {
	c := ui.Current()
	bar := c.TitleBar().Peek()
	if bar.Height == 0 {
		return 0
	}
	return max(bar.Height, titleBarHeight)
}

// ShellProps is the frame a program puts around its pages. Every slot is
// optional: the shell draws only what the caller gives, and knows no page,
// no navigation model and no menu.
type ShellProps struct {
	// TitleBar is the window band. A nil pointer draws no band.
	TitleBar *TitleBarProps
	// Nav builds the navigation pane at the leading edge, beside the content
	// column. A nil slot draws no pane. The pane sizes itself; NavPane does.
	Nav func()
	// Toolbar builds the command band above the content. A nil slot draws no
	// band.
	Toolbar func()
	// Status builds the status band at the bottom edge. A nil slot draws no
	// band.
	Status func()
}

// Shell stacks the window's bands around body: the title bar at the top, the
// status bar at the bottom, and the command band above the content, with the
// navigation pane at the content's leading edge. The bands keep their heights
// and the content takes the rest, so a busy body never pushes a band away.
//
// It reports whether the title bar was drawn, as TitleBar does: a full screen
// window has no band, and a caller with state tied to the band resets it when
// this returns false.
func Shell(p ShellProps, body func()) bool {
	if body == nil {
		body = func() {}
	}
	// The window background follows its material: clear while the system
	// draws Mica or Acrylic behind it, the theme's canvas otherwise. The
	// body paints its own canvas, so content keeps its surface while the
	// bands let the material through.
	ui.Current().Root().Style(materialRoot())
	drawn := false
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		if p.TitleBar != nil {
			drawn = TitleBar(*p.TitleBar)
		}
		ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
			if p.Nav != nil {
				p.Nav()
			}
			// The content column clips, so a body that outgrows its room
			// cannot paint over the status bar or the command band.
			ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
				if p.Toolbar != nil {
					p.Toolbar()
				}
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Background(s.Palette.Background)).Children(body)
			})
		})
		if p.Status != nil {
			p.Status()
		}
	})
	return drawn
}

// materialRoot paints the window background for its material: clear while
// the surface draws Mica or Acrylic behind the view, the theme's canvas
// otherwise. It follows the material as it changes, as turning vibrancy off
// paints the canvas again.
func materialRoot() s.Attr {
	return s.Dynamic(func() s.Attr {
		if materialShown() {
			return s.Background(s.Transparent)
		}
		return s.Background(s.Palette.Background)
	})
}

// materialBackground paints a band with tint while the window shows a
// material and with solid otherwise: a translucent tint over the solid
// canvas would only mix with it and shift the band's color, so the fallback
// has to be the role itself.
func materialBackground(tint, solid s.Color) s.Attr {
	return s.Dynamic(func() s.Attr {
		if materialShown() {
			return s.Background(tint)
		}
		return s.Background(solid)
	})
}

// materialShown reports whether the window's material shows through the
// shell: the surface draws one, and the desktop has not asked for opaque
// surfaces, as its Reduce Transparency setting does. Without either, the
// bands paint their solid role, the degradation path for a window whose
// background cannot be sampled.
func materialShown() bool {
	c := ui.Current()
	return c.Vibrancy().Get() && !c.Preferences().ReduceTransparency
}
