// Package demoui holds the page furniture the two demos share: the column and
// header of a demo page, and the small helpers its pages are written with. The
// library ships controls and shells, not a page layout, so the page
// choices live with the applications that made them.
package demoui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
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
func PageColumn(body func()) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Padding(vui.PageSidePadding, vui.PageSidePadding, vui.PageSidePadding+pageColumnBottom, vui.PageSidePadding), s.Gap(pageColumnGap), s.Width(pageColumnWidth), s.MaxWidth(s.Percent(

				100))).Children(body)
		})
	})
}

// PageHeader is the one title row of a demo page: the title, an optional
// guidance line, and the air below it. width is the body column the title lines
// up with; PageFullWidth follows a full-bleed body.
func PageHeader(width float32, title, subtitle string, actions func()) {
	tk := theme.Of()
	head := func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(pageHeaderGap), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(title).Style(s.FontSize(vui.PageTitleSize), s.FixedLineHeight(vui.PageTitleLine), s.FontWeight(600), s.TextColor(tk.TextPrimary), s.SingleLine(true))
			ui.Box().Style(s.Grow(1))
			if actions != nil {
				actions()
			}
		})
		if subtitle != "" {
			// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(subtitle).Style(s.FontSize(vui.BodySize), s.FixedLineHeight(vui.BodyLine), s.TextColor(tk.TextSecondary), s.MaxLines(1))
		}
	}
	if width == PageFullWidth {
		ui.Column().Style(s.Height(pageHeaderHeight), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, vui.PageSidePadding, 0, vui.PageSidePadding), s.Justify(s.Center), s.Gap(pageHeaderStackGap)).Children(head)
	} else {
		ui.Row().Style(s.Height(pageHeaderHeight), s.NoShrink(true), s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
			ui.Column().Style(s.Width(width), s.MaxWidth(s.Percent(100)), s.Height(pageHeaderHeight), s.Padding(0, vui.PageSidePadding, 0, vui.PageSidePadding), s.Justify(s.Center), s.Gap(pageHeaderStackGap)).Children(head)
		})
	}
}

// Section is a borderless page section: its title with an optional note beside
// it, then the body, separated by spacing alone.
func Section(title, note string, body func()) {
	tk := theme.Of()
	ui.Column().Style(s.Width(s.Fill), s.Gap(sectionGap)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(sectionTitleGap), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(title).Style(s.FontSize(vui.TitleSize), s.FixedLineHeight(vui.TitleLine), s.FontWeight(600), s.TextColor(tk.TextPrimary), s.NoShrink(true))
			if note != "" {
				// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(note).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextSecondary), s.MaxLines(1))
			}
		})
		body()
	})
}

// MetricCard is one figure of an overview page: a large number, its name and a
// line of context. A card with an onClick is a link into the view behind the
// figure.
func MetricCard(value, label, note, tooltip string, onClick func()) {
	tk := theme.Of()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if onClick == nil {
		// TODO(mygo 1.0): .Radius(tk.RadiusLG) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(tk.BorderHairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(metricCardHeight), s.Padding(metricCardPadding), s.Gap(metricCardGap), s.Radius(tk.RadiusLG), s.Background(tk.SurfaceRaised), s.BorderWidth(1), s.BorderColor(tk.BorderHairline)).Children(func() {
			metricCardText(value, label, note)
		})
		return
	}
	// TODO(mygo 1.0): .Radius(tk.RadiusLG) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(tk.BorderHairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	card := ui.ButtonBase().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Height(metricCardHeight), s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.Padding(metricCardPadding), s.Gap(metricCardGap), s.Radius(tk.RadiusLG), s.Background(tk.SurfaceRaised), s.BorderWidth(1), s.BorderColor(tk.BorderHairline), s.Cursor(s.CursorPointer)).
		Transition(vui.RowTransition)
	// A button is a leaf role, so its text children never reach assistive
	// technology: the name carries the figure and its context instead.
	name := value + " " + label
	if note != "" {
		name += " " + note
	}
	card.Label(name)
	vui.Tooltip(card, tooltip)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if card.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		card.Background(layer(tk.SurfaceRaised, tk.Fill))
	}
	card.Children(func() {
		metricCardText(value, label, note)
	})
	card.OnClick(func() {
		onClick()
	})
}

// metricCardText is the figure, name and context a MetricCard shows.
func metricCardText(value, label, note string) {
	tk := theme.Of()
	// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(value).Style(s.FontSize(vui.MetricSize), s.FixedLineHeight(vui.MetricLine), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(tk.TextPrimary), s.SingleLine(true))
	// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(label).Style(s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine), s.TextColor(tk.TextPrimary))
	if note != "" {
		// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(note).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextSecondary), s.SingleLine(true))
	}
}

// NoteLine is secondary copy: 12/18 muted, wrapping.
func NoteLine(text string) ui.Element {
	return mutedText(text, vui.ControlTextSize, vui.ControlTextLine, true)
}

// NoteList is NoteLine split into one rule per item, so several rules read as a
// list instead of a paragraph.
func NoteList(lines ...string) ui.Element {
	tk := theme.Of()
	const size, line = vui.ControlTextSize, vui.ControlTextLine
	return ui.Column().Style(s.Width(s.Fill), s.Gap(noteListGap)).Children(func() {
		for _, text := range lines {
			ui.Row().Style(s.Gap(noteRowGap), s.Align(s.Start)).Children(func() {
				// TODO(mygo 1.0): .Background(tk.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Size(noteDotSize, noteDotSize).Style(s.Radius(noteDotSize/2), s.Background(tk.Border), s.Margin((line-noteDotSize)/2, 0, 0, 0))
				// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(text).Style(s.FontSize(size), s.FixedLineHeight(line), s.TextColor(tk.TextSecondary), s.Grow(1))
			})
		}
	})
}

// ReasonLine explains, next to a disabled button, what is missing.
func ReasonLine(text string) {
	mutedText(text, vui.MetaSize, vui.MetaLine, true)
}

// InlineLabel is a row's quiet name: 12/18 secondary, on one line.
func InlineLabel(text string) ui.Element {
	return mutedText(text, vui.MetaSize, vui.MetaLine, false)
}

// mutedText is secondary copy at one type step, wrapping when wrap is set.
func mutedText(text string, size, line float32, wrap bool) ui.Element {
	// TODO(mygo 1.0): .TextColor(theme.Of().TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.Text(text).Style(s.FontSize(size), s.FixedLineHeight(line), s.TextColor(theme.Of().TextSecondary))
	if wrap {
		// TODO(mygo 1.0): .Wrap is an attribute now: put s.Wrap(…) in the element's Style, given a signal or a function of the state
		e.Wrap()
	}
	return e
}

// HexColor writes a color the way the palette sheets label it. A translucent
// color keeps its alpha.
func HexColor(c s.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}

// layer puts a translucent color over an opaque one.
func layer(base, top s.Color) s.Color {
	return base.Mix(s.RGB(top.R, top.G, top.B), float32(top.A)/255)
}
