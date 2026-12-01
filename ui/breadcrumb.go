package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// BreadcrumbBarProps is a path's state beyond its steps. The zero value draws
// every step and never folds the path.
type BreadcrumbBarProps struct {
	// Label names the path's navigation landmark for assistive technology.
	Label string
	// Width caps the path in DIPs. When the steps and their chevrons take
	// more, the leading ones fold behind an ellipsis that opens them as a
	// menu, and the current step shortens to the room left. Zero draws the
	// whole path and never folds it; the bar stays as wide as what it shows,
	// so the caller also keeps it out of its neighbours' way.
	Width float32
	// Overflow names the ellipsis button for assistive technology. Empty
	// leaves it unnamed; pass a word whenever Width can fold the path.
	Overflow string
}

// breadcrumbOverflowKey keys the ellipsis's open state on the bar.
type breadcrumbOverflowKey struct{}

// breadcrumbStepKey identifies the step at a place in items, so its state
// follows it when the folded set before it changes.
type breadcrumbStepKey int

// breadcrumbChevronKey identifies the chevron in front of the step at a place
// in items.
type breadcrumbChevronKey int

// BreadcrumbBar draws a path of steps, the trail from a root to the page the
// user is on: every step but the last is a link, and the last is the current
// page, which takes no input. A click on a link, or Enter while it has the
// focus, calls onPick with the step's index; a nil onPick leaves the links
// inert but still navigable. Each link is its own Tab stop, so assistive
// technology reads links in a navigation landmark, named by Label.
//
// When Width caps the path and it does not fit, the leading steps fold into
// an ellipsis button, named by Overflow, which lists them as a menu, as long
// as that is narrower than the steps it hides; the current page always stays,
// and it shortens when the room is tight. The fit is decided from the
// measured labels at build time, so it follows a change of items or Width at
// once. MyGo owns the links, the menu, the focus and the keys; the kit owns
// the boxes, the chevrons and the colors.
//
// The bar is as wide as its steps: it aligns to the leading edge so a column
// does not stretch it, as Tabs does.
func BreadcrumbBar(c *ui.Context, items []string, onPick func(i int), p BreadcrumbBarProps) ui.Element {
	tk := theme.Of(c)
	bar := ui.Row(c).Gap(0).AlignItems(ui.Center).AlignSelf(ui.Start)
	bar.Role(ui.RoleNavigation)
	bar = withLabel(bar, p.Label)
	open := ui.Local(bar, breadcrumbOverflowKey{}, func() bool { return false })
	if len(items) == 0 {
		*open = false
		return bar
	}
	bar.Height(InlineHeight)

	// A step's box is its label plus the inset at both ends; the current
	// step's label is measured with the weight it draws at.
	last := len(items) - 1
	texts := make([]float32, len(items))
	widths := make([]float32, len(items))
	for i, item := range items {
		weight := 0
		if i == last {
			weight = FontWeightMedium
		}
		texts[i], _ = c.MeasureText(0, ui.Span{
			Text: item, Size: ControlTextSize, Weight: weight,
		})
		widths[i] = texts[i] + 2*BreadcrumbItemPadX
	}

	start, more := breadcrumbFit(widths, p.Width, BreadcrumbChevronSize, breadcrumbEllipsisWidth())
	if !more {
		*open = false
	}
	// The current step may have less room than its label takes once the
	// ellipsis has its share; it shortens rather than pushing the path past
	// the cap. A cap too small to leave any room leaves the label uncaught,
	// as no truncation can make it fit anyway.
	lastText := texts[last]
	if limit := breadcrumbCurrentRoom(widths, start, more, p.Width, BreadcrumbChevronSize); limit > 0 && limit < lastText {
		lastText = limit
	}

	chevron := "chevron-right"
	if c.Direction() == ui.RightToLeft {
		chevron = "chevron-left"
	}
	bar.Children(func() {
		if more {
			c.Key(breadcrumbOverflowKey{})
			breadcrumbEllipsis(c, tk, items[:start], onPick, open, p.Overflow)
			c.Key(breadcrumbChevronKey(start))
			breadcrumbChevron(c, tk, chevron)
		}
		for i := start; i <= last; i++ {
			if i > start {
				c.Key(breadcrumbChevronKey(i))
				breadcrumbChevron(c, tk, chevron)
			}
			c.Key(breadcrumbStepKey(i))
			if i == last {
				breadcrumbCurrent(c, tk, items[i], i, len(items), lastText)
				continue
			}
			breadcrumbLink(c, tk, items[i], i, len(items), onPick)
		}
	})
	return bar
}

// breadcrumbTone is a step's fill. The pointer steps it up to the stronger
// fill while down and the subtler one while over it, as a tab does; the
// ellipsis keeps the subtler fill while its menu is open, so the button still
// reads as the panel's owner once the pointer leaves it.
func breadcrumbTone(tk *theme.Tokens, hovered, pressed, open bool) ui.Color {
	switch {
	case pressed:
		return tk.Fill
	case hovered, open:
		return tk.FillSubtle
	}
	return ui.Transparent
}

// breadcrumbChevron draws the separator between two steps, out of the way of
// assistive technology.
func breadcrumbChevron(c *ui.Context, tk *theme.Tokens, name string) {
	Lucide(c, name, BreadcrumbChevronSize, tk.TextTertiary).Shrink(0).AccessHidden(true)
}

// breadcrumbLink draws a step before the last: a link that reports its index.
func breadcrumbLink(c *ui.Context, tk *theme.Tokens, label string, i, n int, onPick func(int)) {
	b := ui.ButtonBase(c).Height(InlineHeight).PaddingX(BreadcrumbItemPadX).
		Radius(tk.RadiusSM).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).
		Unselectable().Cursor(ui.CursorPointer).Transition(RowTransition).
		Role(ui.RoleLink).Label(label).PositionInSet(i+1, n)
	fg := choiceTextColor(tk, false, b.Hovered(), false)
	b.Background(breadcrumbTone(tk, b.Hovered(), b.Pressed(), false)).TextColor(fg)
	b.Children(func() {
		ui.Text(c, label).FontSize(ControlTextSize).
			FixedLineHeight(ControlTextLine).SingleLine()
	})
	if onPick != nil && b.Clicked() {
		onPick(i)
	}
}

// breadcrumbCurrent draws the last step: the page the user is on, at the body
// text's weight, in the room the fit leaves it.
func breadcrumbCurrent(c *ui.Context, tk *theme.Tokens, label string, i, n int, max float32) {
	row := ui.Row(c).Height(InlineHeight).PaddingX(BreadcrumbItemPadX).
		AlignItems(ui.Center).Shrink(0).Unselectable().
		Role(ui.RoleText).Current(ui.CurrentPage).PositionInSet(i+1, n).
		FontWeight(FontWeightMedium).TextColor(tk.TextPrimary)
	row.Children(func() {
		text := ui.Text(c, label).FontSize(ControlTextSize).
			FixedLineHeight(ControlTextLine).SingleLine()
		if max > 0 {
			text.MaxWidth(max)
		}
	})
}

// breadcrumbEllipsis draws the button that opens the steps folded out of the
// path. It holds the same box as a step so the row keeps one height and
// rhythm, and names itself for assistive technology when the caller gives it
// a word.
func breadcrumbEllipsis(c *ui.Context, tk *theme.Tokens, hidden []string, onPick func(int), open *bool, name string) {
	items := make([]MenuItemProps, len(hidden))
	for i, label := range hidden {
		at := i
		// The row reports the step's place in the whole path, not in the
		// folded prefix, so a pick names the same step a link would.
		items[i] = MenuItemProps{Label: label, Action: func() {
			if onPick != nil {
				onPick(at)
			}
		}}
	}
	trig := Menu(c, open, items, nil)
	trig.Height(InlineHeight).PaddingX(BreadcrumbItemPadX).Radius(tk.RadiusSM).
		AlignItems(ui.Center).Justify(ui.Center).Shrink(0).
		Cursor(ui.CursorPointer).Transition(RowTransition)
	trig = withLabel(trig, name)
	// The open menu keeps the hover fill, so the button reads as the panel's
	// owner, as an action button does.
	fg := choiceTextColor(tk, false, trig.Hovered(), false)
	trig.Background(breadcrumbTone(tk, trig.Hovered(), trig.Pressed(), *open)).TextColor(fg)
	trig.Children(func() {
		Lucide(c, "ellipsis", IconButtonGlyphSize, fg)
	})
}

// breadcrumbEllipsisWidth is the ellipsis button's width: its glyph and the
// two insets of a step.
func breadcrumbEllipsisWidth() float32 {
	return IconButtonGlyphSize + 2*BreadcrumbItemPadX
}

// breadcrumbFit decides which steps a width shows. It keeps the current step
// always, and the longest suffix of its ancestors that fits beside an
// ellipsis, reporting the first visible index and whether the ellipsis is
// drawn. A zero width, or a path that fits, shows every step from 0.
func breadcrumbFit(widths []float32, width, sep, ellipsis float32) (start int, more bool) {
	n := len(widths)
	if n < 2 || width <= 0 {
		return 0, false
	}
	var total float32
	for i, w := range widths {
		if i > 0 {
			total += sep
		}
		total += w
	}
	if total <= width {
		return 0, false
	}
	start = n - 1
	used := widths[n-1] + ellipsis + sep
	for start > 1 && used+sep+widths[start-1] <= width {
		used += sep + widths[start-1]
		start--
	}
	// The ellipsis takes room of its own, so folding a short prefix would
	// leave the path wider than it was (used is the folded width). WinUI
	// folds only when the hidden steps are wider than the ellipsis; here the
	// path stays whole and the current label shortens instead.
	if used >= total {
		return 0, false
	}
	return start, true
}

// breadcrumbCurrentRoom is the width the current step's label may take in a
// path capped at width: the cap less every other visible step, the chevrons,
// the ellipsis and the step's own insets. A zero or negative room leaves the
// label uncaught.
func breadcrumbCurrentRoom(widths []float32, start int, more bool, width, sep float32) float32 {
	if width <= 0 {
		return 0
	}
	room := width
	if more {
		room -= breadcrumbEllipsisWidth() + sep
	}
	for i := start; i < len(widths)-1; i++ {
		room -= widths[i] + sep
	}
	return room - 2*BreadcrumbItemPadX
}
