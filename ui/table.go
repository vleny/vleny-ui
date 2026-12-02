package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// A dialog that reports figures uses two shapes: a titled section, parted from
// the section above by a rule, and a read-only table whose rows the same rule
// separates. Both are static: the values only report, so they do not take the
// list widgets that select, sort or resize.

// DialogSection titles one group of dialog content. The rule beside the title
// parts it from the group above, so a long dialog reads in blocks without an
// outer card around each one.
func DialogSection(c *ui.Context, title string, body func()) {
	tk := theme.Of(c)
	ui.Column(c).FillWidth().Gap(dialogSectionBodyGap).Children(func() {
		ui.Row(c).FillWidth().Gap(dialogSectionTitleGap).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontSize(MetaSize).FixedLineHeight(MetaLine).
				FontWeight(FontWeightSemibold).TextColor(tk.TextSecondary).SingleLine()
			ui.Box(c).Height(ruleHeight).Grow(1).Background(tk.BorderHairline)
		})
		body()
	})
}

// TableCol is one column of a read-only table: its title, its width (0 shares
// the room the other columns leave) and the alignment of its values.
type TableCol struct {
	Title string
	Width float32
	Align ui.Align
}

// TableCaption names a table inside a dialog section.
func TableCaption(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(MetaSize).FixedLineHeight(MetaLine).
		FontWeight(FontWeightSemibold).TextColor(theme.Of(c).TextSecondary).SingleLine()
}

// TableHeader draws the column titles and the rule below them.
func TableHeader(c *ui.Context, cols []TableCol) {
	tk := theme.Of(c)
	ui.Column(c).FillWidth().Children(func() {
		ui.Row(c).FillWidth().Height(dialogTableHeaderHeight).Gap(tableRowGap).
			AlignItems(ui.Center).Children(func() {
			for _, col := range cols {
				title := ui.Text(c, col.Title).FontSize(MetaSize).
					FixedLineHeight(MetaLine).TextColor(tk.TextTertiary).
					MaxLines(1).TruncateMiddle().TextAlign(col.Align)
				SizeTableColumn(title, col)
			}
		})
		TableRule(c, tk.Border)
	})
}

// TableRow draws one row with the columns' widths. The caller keys the row,
// since a table grows and shrinks with the project; a last row leaves out the
// closing rule.
func TableRow(c *ui.Context, key string, cols []TableCol, last bool, cell func(col int)) {
	tk := theme.Of(c)
	ui.Column(c.Key(key)).FillWidth().Children(func() {
		ui.Row(c).FillWidth().MinHeight(dialogTableRowHeight).Gap(tableRowGap).
			AlignItems(ui.Center).Children(func() {
			for i := range cols {
				cell(i)
			}
		})
		if !last {
			TableRule(c, tk.BorderHairline)
		}
	})
}

// TableCell is one value of a TableRow, sized and aligned to its column. A value
// that does not fit is truncated; TableCellWrap keeps its text.
func TableCell(c *ui.Context, col TableCol, text string, color ui.Color) {
	cell := EllipsisText(c, text, 0).FontSize(ControlTextSize).FixedLineHeight(ControlTextLine).
		TextColor(color).TextAlign(col.Align)
	SizeTableColumn(cell, col)
}

// TableCellWrap is TableCell for a value that may run over more than one line,
// such as the reason a file failed.
func TableCellWrap(c *ui.Context, col TableCol, text string, color ui.Color) {
	cell := ui.Text(c, text).FontSize(ControlTextSize).FixedLineHeight(ControlTextLine).
		TextColor(color).Wrap().MaxLines(2).TextAlign(col.Align)
	SizeTableColumn(cell, col)
}

// TableRule is the hairline between a table's header and its rows, and between
// its rows.
func TableRule(c *ui.Context, color ui.Color) {
	ui.Box(c).Height(ruleHeight).Shrink(0).FillWidth().Background(color)
}

// SizeTableColumn gives a cell its column's width, or the room the other
// columns leave when the width is 0.
func SizeTableColumn(e ui.Element, col TableCol) {
	if col.Width > 0 {
		e.Width(col.Width)
		return
	}
	e.Grow(1).MinWidth(0)
}
