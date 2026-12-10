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
	ui.Row().Style(s.NoShrink(true), s.Width(s.Fill), s.Align(s.Center), s.Gap(titleBarGap), s.Background(s.Palette.Background),
		s.Dynamic(func() s.Attr {
			b := bar.Get()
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

// StatusBar draws the quiet band at the bottom edge; body fills it with the
// program's entries. The band is a frame, not a tally: what it says is the
// program's business. It returns the band.
func StatusBar(body func()) ui.Element {
	return ui.Row().Style(s.Height(StatusBarHeight), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, statusBarPaddingX, 0, statusBarPaddingX), s.Gap(statusBarGap), s.Align(s.Center), s.Background(s.Palette.Background)).Children(body)
}

// StatusItem is one clickable entry of the status bar in the quiet text color.
// A nil action keeps it as plain text. It returns the entry.
func StatusItem(label, tooltip string, onClick func()) ui.Element {
	return statusItem(label, tooltip, theme.TextTertiary, onClick)
}

// StatusItemColor is StatusItem in a given text color, for an entry that
// carries a problem or a success. It returns the entry.
func StatusItemColor(label, tooltip string, col s.Color, onClick func()) ui.Element {
	return statusItem(label, tooltip, col, onClick)
}

// statusItem draws a status entry in col. A palette token or a LightDark pair
// resolves as the theme paints, so the entry follows a runtime switch.
func statusItem(label, tooltip string, col s.Color, onClick func()) ui.Element {
	text := func() {
		ui.Text(label).Style(s.FontSize(MetaSize), s.FixedLineHeight(MetaLine), s.FontFeatures("tnum"), s.TextColor(col), s.SingleLine(true))
	}
	if onClick == nil {
		// An entry without an action is information, not a disabled control:
		// keep its full tone instead of the half opacity a disabled element
		// draws with.
		row := ui.Row().Style(s.Height(statusBarItemHeight), s.Padding(0, statusItemPaddingX), s.Align(s.Center), s.NoShrink(true))
		if tooltip != "" {
			Tooltip(row, tooltip)
		}
		row.Children(text)
		return row
	}
	b := ui.ButtonBase().Style(s.Height(statusBarItemHeight), s.Padding(0, statusItemPaddingX), s.Radius(theme.RadiusSM), s.Align(s.Center), s.NoShrink(true), RowTransition)
	b.Label(label)
	if tooltip != "" {
		Tooltip(b, tooltip)
	}
	// The raised fill keeps the quiet text above the reading-contrast rule
	// while the pointer rests on it; the neutral pressed fill would darken the
	// backdrop past that rule in the light palette.
	b.Style(s.Hover(s.Background(theme.SurfaceRaised)))
	b.OnClick(onClick)
	b.Children(text)
	return b
}

// StatusSpacer is the expandable gap between groups of status entries. It
// returns the spacer.
func StatusSpacer() ui.Element {
	return ui.Box().Style(s.Grow(1))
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
				ui.Column().Style(s.Grow(1), s.Width(s.Fill)).Children(body)
			})
		})
		if p.Status != nil {
			p.Status()
		}
	})
	return drawn
}
