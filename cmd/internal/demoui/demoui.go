// Package demoui holds the page furniture the two demos share: the column and
// header of a demo page, and the small helpers its pages are written with. The
// library ships controls and shells, not a page layout (L-004), so the page
// choices live with the applications that made them.
package demoui

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// The demo pages' own measures. They mirror the kit's type steps, which stay
// public, and choose their own layout values, which the kit keeps internal.
const (
	pageColumnWidth    = vui.PageColumnWidth
	pageColumnGap      = 32
	pageColumnBottom   = 40
	pageHeaderHeight   = 72
	pageHeaderGap      = 12
	pageHeaderStackGap = 2

	noteListGap = 2
	noteRowGap  = 8
	noteDotSize = 4

	sectionGap      = 40
	sectionTitleGap = 12

	metricCardHeight  = 140
	metricCardPadding = 24
	metricCardGap     = 6
)

// PageFullWidth tells PageHeader to run to the page's edges, for a body that is
// a full-bleed grid rather than a centred text column.
const PageFullWidth float32 = 0

// PageColumn is the single 720 wide column the demo pages share. Each page
// draws its own head, so the column starts with the body. The column is centered
// in the content area and carries a band of empty space under its last row, so
// the final action never sits on the fold.
func PageColumn(c *ui.Context, body func()) {
	ui.Scroll(c).Fill().Children(func() {
		ui.Row(c).FillWidth().Justify(ui.Center).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Padding(vui.PageSidePadding, vui.PageSidePadding,
				vui.PageSidePadding+pageColumnBottom, vui.PageSidePadding).
				Gap(pageColumnGap).Width(pageColumnWidth).MaxWidthPercent(100).Children(body)
		})
	})
}

// PageHeader is the one title row of a demo page: the title, an optional
// guidance line, and the air below it. width is the body column the title lines
// up with; PageFullWidth follows a full-bleed body.
func PageHeader(c *ui.Context, width float32, title, subtitle string, actions func()) {
	tk := theme.Of(c)
	head := func() {
		ui.Row(c).FillWidth().Gap(pageHeaderGap).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontSize(vui.PageTitleSize).FixedLineHeight(vui.PageTitleLine).
				FontWeight(600).TextColor(tk.TextPrimary).SingleLine()
			ui.Box(c).Grow(1)
			if actions != nil {
				actions()
			}
		})
		if subtitle != "" {
			ui.Text(c, subtitle).FontSize(vui.BodySize).FixedLineHeight(vui.BodyLine).
				TextColor(tk.TextSecondary).MaxLines(1)
		}
	}
	if width == PageFullWidth {
		ui.Column(c).Height(pageHeaderHeight).Shrink(0).FillWidth().
			PaddingX(vui.PageSidePadding).Justify(ui.Center).Gap(pageHeaderStackGap).Children(head)
	} else {
		ui.Row(c).Height(pageHeaderHeight).Shrink(0).FillWidth().
			Justify(ui.Center).Children(func() {
			ui.Column(c).Width(width).MaxWidthPercent(100).Height(pageHeaderHeight).
				PaddingX(vui.PageSidePadding).Justify(ui.Center).Gap(pageHeaderStackGap).Children(head)
		})
	}
}

// Section is a borderless page section: its title with an optional note beside
// it, then the body, separated by spacing alone.
func Section(c *ui.Context, title, note string, body func()) {
	tk := theme.Of(c)
	ui.Column(c).FillWidth().Gap(sectionGap).Children(func() {
		ui.Row(c).FillWidth().Gap(sectionTitleGap).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontSize(vui.TitleSize).FixedLineHeight(vui.TitleLine).
				FontWeight(600).TextColor(tk.TextPrimary).Shrink(0)
			if note != "" {
				ui.Text(c, note).FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
					TextColor(tk.TextSecondary).MaxLines(1)
			}
		})
		body()
	})
}

// MetricCard is one figure of an overview page: a large number, its name and a
// line of context. A card with an onClick is a link into the view behind the
// figure.
func MetricCard(c *ui.Context, value, label, note, tooltip string, onClick func()) {
	tk := theme.Of(c)
	if onClick == nil {
		ui.Column(c).Grow(1).MinWidth(0).Height(metricCardHeight).
			Padding(metricCardPadding).Gap(metricCardGap).
			Radius(tk.RadiusLG).Background(tk.SurfaceRaised).
			Border(1, tk.BorderHairline).Children(func() {
			metricCardText(c, value, label, note)
		})
		return
	}
	card := ui.ButtonBase(c).Grow(1).Shrink(1).MinWidth(0).Height(metricCardHeight).Column().
		AlignItems(ui.Stretch).Justify(ui.Start).
		Padding(metricCardPadding).Gap(metricCardGap).
		Radius(tk.RadiusLG).Background(tk.SurfaceRaised).
		Border(1, tk.BorderHairline).Cursor(ui.CursorPointer).
		Transition(vui.RowTransition)
	// A button is a leaf role, so its text children never reach assistive
	// technology: the name carries the figure and its context instead.
	name := value + " " + label
	if note != "" {
		name += " " + note
	}
	card.Label(name)
	vui.Tooltip(c, card, tooltip)
	if card.Hovered() {
		card.Background(layer(tk.SurfaceRaised, tk.Fill))
	}
	card.Children(func() {
		metricCardText(c, value, label, note)
	})
	if card.Clicked() {
		onClick()
	}
}

// metricCardText is the figure, name and context a MetricCard shows.
func metricCardText(c *ui.Context, value, label, note string) {
	tk := theme.Of(c)
	ui.Text(c, value).FontSize(vui.MetricSize).FixedLineHeight(vui.MetricLine).
		FontWeight(600).FontFeatures("tnum").TextColor(tk.TextPrimary).SingleLine()
	ui.Text(c, label).FontSize(vui.ControlTextSize).FixedLineHeight(vui.ControlTextLine).
		TextColor(tk.TextPrimary)
	if note != "" {
		ui.Text(c, note).FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
			TextColor(tk.TextSecondary).SingleLine()
	}
}

// NoteLine is secondary copy: 12/18 muted, wrapping.
func NoteLine(c *ui.Context, text string) ui.Element {
	return mutedText(c, text, vui.ControlTextSize, vui.ControlTextLine, true)
}

// NoteList is NoteLine split into one rule per item, so several rules read as a
// list instead of a paragraph.
func NoteList(c *ui.Context, lines ...string) ui.Element {
	tk := theme.Of(c)
	const size, line = vui.ControlTextSize, vui.ControlTextLine
	return ui.Column(c).FillWidth().Gap(noteListGap).Children(func() {
		for _, text := range lines {
			ui.Row(c).Gap(noteRowGap).AlignItems(ui.Start).Children(func() {
				ui.Box(c).Size(noteDotSize, noteDotSize).Radius(noteDotSize/2).
					Background(tk.Border).
					Margin((line-noteDotSize)/2, 0, 0, 0)
				ui.Text(c, text).FontSize(size).FixedLineHeight(line).
					TextColor(tk.TextSecondary).Grow(1).Wrap()
			})
		}
	})
}

// ReasonLine explains, next to a disabled button, what is missing.
func ReasonLine(c *ui.Context, text string) {
	mutedText(c, text, vui.MetaSize, vui.MetaLine, true)
}

// InlineLabel is a row's quiet name: 12/18 secondary, on one line.
func InlineLabel(c *ui.Context, text string) ui.Element {
	return mutedText(c, text, vui.MetaSize, vui.MetaLine, false)
}

// mutedText is secondary copy at one type step, wrapping when wrap is set.
func mutedText(c *ui.Context, text string, size, line float32, wrap bool) ui.Element {
	e := ui.Text(c, text).FontSize(size).FixedLineHeight(line).
		TextColor(theme.Of(c).TextSecondary)
	if wrap {
		e.Wrap()
	}
	return e
}

// HexColor writes a color the way the palette sheets label it. A translucent
// color keeps its alpha.
func HexColor(c ui.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}

// layer puts a translucent color over an opaque one.
func layer(base, top ui.Color) ui.Color {
	return base.Mix(ui.RGB(top.R, top.G, top.B), float32(top.A)/255)
}
