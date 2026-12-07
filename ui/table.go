package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// A dialog that reports figures uses two shapes: a titled section, parted from
// the section above by a rule, and a read-only table whose rows the same rule
// separates. Both are static: the values only report, so they do not take the
// list widgets that select, sort or resize.

// DialogSection titles one group of dialog content. The rule beside the title
// parts it from the group above, so a long dialog reads in blocks without an
// outer card around each one. It returns the section.
func DialogSection(title string, body func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Gap(dialogSectionBodyGap)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(dialogSectionTitleGap), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.FontSize(MetaSize), s.FixedLineHeight(MetaLine), s.FontWeight(s.Weight(
				FontWeightSemibold)), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			ui.Box().Style(s.Height(ruleHeight), s.Grow(1), s.Background(theme.BorderHairline))
		})
		body()
	})
}

// TableCol is one column of a read-only table: its title, its width (0 shares
// the room the other columns leave) and the alignment of its values.
type TableCol struct {
	Title string
	Width float32
	Align s.Alignment
}

// TableCaption names a table inside a dialog section. It returns the caption.
func TableCaption(text string) ui.Element {
	return ui.Text(text).Style(s.FontSize(MetaSize), s.FixedLineHeight(MetaLine), s.FontWeight(s.Weight(
		FontWeightSemibold)), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
}

// TableHeader draws the column titles and the rule below them. It returns the
// header column.
func TableHeader(cols []TableCol) ui.Element {
	return ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(dialogTableHeaderHeight), s.Gap(tableRowGap), s.Align(s.Center)).Children(func() {
			for _, col := range cols {
				title := ui.Text(col.Title).Style(s.FontSize(MetaSize), s.FixedLineHeight(MetaLine), s.TextColor(theme.TextTertiary), s.MaxLines(1), s.TextAlign(col.Align)).TruncateMiddle()
				SizeTableColumn(title, col)
			}
		})
		TableRule(s.Palette.Border)
	})
}

// TableRow draws one row with the columns' widths. The caller keys the row,
// since a table grows and shrinks with the project; a last row leaves out the
// closing rule. It returns the row column.
func TableRow(key string, cols []TableCol, last bool, cell func(col int)) ui.Element {
	return ui.Column().Key(key).Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinHeight(dialogTableRowHeight), s.Gap(tableRowGap), s.Align(s.Center)).Children(func() {
			for i := range cols {
				cell(i)
			}
		})
		if !last {
			TableRule(theme.BorderHairline)
		}
	})
}

// TableCell is one value of a TableRow, sized and aligned to its column. A value
// that does not fit is truncated; TableCellWrap keeps its text. It returns the
// cell.
func TableCell(col TableCol, text string, color s.Color) ui.Element {
	cell := EllipsisText(text, 0).Style(s.FontSize(ControlTextSize), s.FixedLineHeight(ControlTextLine), s.TextColor(color), s.TextAlign(col.Align))
	SizeTableColumn(cell, col)
	return cell
}

// TableCellWrap is TableCell for a value that may run over more than one line,
// such as the reason a file failed. It returns the cell.
func TableCellWrap(col TableCol, text string, color s.Color) ui.Element {
	cell := ui.Text(text).Style(s.FontSize(ControlTextSize), s.FixedLineHeight(ControlTextLine), s.TextColor(color), s.MaxLines(2), s.TextAlign(col.Align))
	SizeTableColumn(cell, col)
	return cell
}

// TableRule is the hairline between a table's header and its rows, and between
// its rows. It returns the rule.
func TableRule(color s.Color) ui.Element {
	return ui.Box().Style(s.Height(ruleHeight), s.NoShrink(true), s.Width(s.Fill), s.Background(color))
}

// SizeTableColumn gives a cell its column's width, or the room the other
// columns leave when the width is 0.
func SizeTableColumn(e ui.Element, col TableCol) {
	if col.Width > 0 {
		e.Style(s.Width(col.Width))
		return
	}
	e.Style(s.Grow(1), s.MinWidth(0))
}
