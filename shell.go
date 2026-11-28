package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// TitleBarProps is what a program puts into the shared title bar. Everything
// product-specific arrives as data or as a slot: the kit draws the band, keeps
// clear of the window controls and drags the window; it knows no program name,
// no project and no menu (L-004).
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
// own window controls. It reports whether the band was drawn: a full screen
// window has no controls and no bar, and a caller with state tied to the bar
// (an open menu, for instance) must reset it when this returns false.
func TitleBar(c *ui.Context, p TitleBarProps) bool {
	bar := c.TitleBar()
	if bar.Height == 0 {
		return false
	}
	tk := theme.TokensOf(c)
	ui.Row(c).Height(TitleBarRoom(c)).Shrink(0).FillWidth().
		Padding(0, bar.Right+10, 0, bar.Left+14).
		AlignItems(ui.Center).Gap(8).Background(tk.BgLayout).
		DragWindow().Children(func() {
		if p.Mark != nil {
			ui.Image(c, p.Mark).Size(IconSize, IconSize)
		}
		ui.Text(c, p.Title).FontSize(ControlTextSize).
			FixedLineHeight(ControlTextLine).TextColor(tk.Text)
		if p.Context != "" {
			ui.Text(c, "·").FontSize(ControlTextSize).TextColor(tk.TextTertiary)
			width := p.ContextWidth
			if width == 0 {
				width = 320
			}
			EllipsisText(c, p.Context, width).FontSize(ControlTextSize).
				FixedLineHeight(ControlTextLine).TextColor(tk.TextSecondary)
		}
		ui.Box(c).Grow(1)
		if p.Actions != nil {
			p.Actions()
		}
	})
	return true
}

// TitleBarRoom is the height of the band the window controls take at the top
// edge, where the app draws its own title bar: the controls' band, or
// TitleBarHeight when they take less. Zero in full screen, where the controls
// hide and no bar is drawn. Overlays that keep clear of the controls use it to
// start below them.
func TitleBarRoom(c *ui.Context) float32 {
	bar := c.TitleBar()
	if bar.Height == 0 {
		return 0
	}
	return max(bar.Height, TitleBarHeight)
}

// StatusBar draws the quiet band at the bottom edge; body fills it with the
// program's entries. The band is a frame, not a tally: what it says is the
// program's business (L-004).
func StatusBar(c *ui.Context, body func()) {
	tk := theme.TokensOf(c)
	ui.Row(c).Height(StatusBarHeight).Shrink(0).FillWidth().PaddingX(12).
		Gap(8).AlignItems(ui.Center).Background(tk.BgLayout).Children(body)
}

// StatusItem is one clickable entry of the status bar in the quiet text color.
// A nil action keeps it as plain text.
func StatusItem(c *ui.Context, label, tooltip string, onClick func()) {
	StatusItemColor(c, label, tooltip, theme.TokensOf(c).TextTertiary, onClick)
}

// StatusItemColor is StatusItem in a given text color, for an entry that
// carries a problem or a success.
func StatusItemColor(c *ui.Context, label, tooltip string, col ui.Color, onClick func()) {
	tk := theme.TokensOf(c)
	b := ui.ButtonBase(c).Height(StatusBarItemHeight).Padding(0, 8).Radius(tk.BorderRadiusSM).
		AlignItems(ui.Center).Shrink(0).Transition(RowTransition)
	b.Label(label)
	if tooltip != "" {
		overlay.Tooltip(c, b, tooltip, overlay.TooltipProps{})
	}
	if onClick == nil {
		b.Disabled(true)
	} else if b.Hovered() {
		b.Background(tk.FillSecondary)
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(MetaSize).FixedLineHeight(MetaLine).
			FontFeatures("tnum").TextColor(col).SingleLine()
	})
	if onClick != nil && b.Clicked() {
		onClick()
	}
}

// StatusSpacer is the expandable gap between groups of status entries.
func StatusSpacer(c *ui.Context) {
	ui.Box(c).Grow(1)
}
