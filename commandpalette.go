package uikit

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Command is one entry of a CommandPalette. The kit draws the row; the program
// decides what running it means.
type Command struct {
	// ID identifies the command in the run callback. Two commands with the
	// same ID share a row identity, so keep IDs unique.
	ID string
	// Label is the row's text and its accessible name.
	Label string
	// Keywords are extra words the query matches, such as a synonym or a
	// category; the label always matches too.
	Keywords string
	// Icon is the row's leading icon, nil for none.
	Icon *ui.SVG
	// Shortcut is the row's trailing key hint, already written for the
	// platform; empty draws none.
	Shortcut string
	// Disabled draws the row dimmed and keeps it from running.
	Disabled bool
}

// CommandPaletteProps is a palette's content and its two state pointers. The
// zero value is an unnamed palette with an empty list.
type CommandPaletteProps struct {
	// Label names the palette for assistive technology. An empty label leaves
	// it unnamed.
	Label string
	// InputLabel names the query field. An empty label leaves it unnamed.
	InputLabel string
	// Placeholder shows in the query field while it is empty.
	Placeholder string
	// EmptyText shows when no command matches. An empty text draws no line.
	EmptyText string
	// Query is the text typed so far. A nil pointer is a programming error
	// and panics.
	Query *string
	// Cursor is the index of the highlighted match among the matching
	// commands. A nil pointer is a programming error and panics. The palette
	// clamps it to the matches and moves it to the first match when the query
	// changes.
	Cursor *int
	// Commands are the entries, in display order.
	Commands []Command
	// Width is the panel's width in DIPs. Zero and negative take
	// DialogWidthWide.
	Width float32
	// MaxHeight caps the list's height in DIPs. Zero and negative take
	// CommandPaletteMaxHeight.
	MaxHeight float32
}

// CommandPalette shows a query field over the commands that match it while
// *open is true. Up, Down, Home and End move the highlight; Enter or a click
// runs the highlighted command and closes the palette; Escape or a click on
// the backdrop closes it without running one. A query matches a command's
// label or keywords without case.
//
// The palette keeps no state: the caller owns the open flag, the query and the
// cursor, and clears the query and the cursor when it opens. A nil run keeps
// the rows selectable and does nothing on Enter or a click. MyGo owns the
// dialog's backdrop, focus trap, Escape and accessible dialog role; the kit
// draws the rows.
func CommandPalette(c *ui.Context, open *bool, p CommandPaletteProps, run func(id string)) ui.Element {
	if open == nil {
		panic("uikit: CommandPalette needs a non-nil open pointer")
	}
	if p.Query == nil {
		panic("uikit: CommandPalette needs a non-nil query pointer")
	}
	if p.Cursor == nil {
		panic("uikit: CommandPalette needs a non-nil cursor pointer")
	}
	tk := theme.Of(c)
	m := paletteMetricsOf(p)
	// The backdrop must be keyed before MyGo builds it (L-014).
	if *open {
		c.Key(open)
	}
	return ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		panel.Key(open)
		backdrop.Background(tk.BgBase.Alpha(DialogScrimAlpha))

		panel.Width(m.width).MaxWidthPercent(100).
			Padding(CommandPalettePadding).Gap(CommandPaletteGap).
			Radius(tk.BorderRadiusLG).Background(tk.BgElevated).
			Border(1, tk.BorderSecondary)
		tk.Elevate(panel, theme.ElevationDialog)
		panelEnter(c, panel, MotionDialogY, MotionDialogScale)
		if p.Label != "" {
			panel.Label(p.Label)
		}

		// The query moved: the old cursor points into another list.
		last := ui.Local(panel, "query", func() string { return *p.Query })
		if *last != *p.Query {
			*last = *p.Query
			*p.Cursor = 0
		}
		matches := commandMatches(p.Commands, *p.Query)
		*p.Cursor = clampMatch(*p.Cursor, len(matches))

		panel.Children(func() {
			in := Input(c, p.Query, InputProps{Placeholder: p.Placeholder})
			if p.InputLabel != "" {
				in.Label(p.InputLabel)
			}
			in.AutoFocus()
			in.OnTextKey(func(k ui.TextKey) bool {
				// The editor may hold text ahead of the bound query, so the
				// keys match against the text as it comes.
				found := commandMatches(p.Commands, k.Text())
				switch k.Key {
				case ui.KeyDown:
					*p.Cursor = clampMatch(*p.Cursor+1, len(found))
				case ui.KeyUp:
					*p.Cursor = clampMatch(*p.Cursor-1, len(found))
				case ui.KeyHome:
					*p.Cursor = 0
				case ui.KeyEnd:
					*p.Cursor = max(len(found)-1, 0)
				case ui.KeyEnter:
					if len(found) == 0 {
						return true
					}
					cmd := p.Commands[found[clampMatch(*p.Cursor, len(found))]]
					if !cmd.Disabled && run != nil {
						run(cmd.ID)
						*open = false
					}
				case ui.KeyEscape:
					*open = false
				default:
					return false
				}
				return true
			})
			Divider(c)
			if chosen := commandList(c, tk, p, matches, run, open, m); chosen != nil {
				in.ActiveDescendant(*chosen)
			}
		})
	})
}

// commandPaletteMetrics is the panel's width and the list's height cap, with
// both defaults resolved.
type paletteMetrics struct{ width, maxHeight float32 }

func paletteMetricsOf(p CommandPaletteProps) paletteMetrics {
	width, height := p.Width, p.MaxHeight
	if width <= 0 {
		width = DialogWidthWide
	}
	if height <= 0 {
		height = CommandPaletteMaxHeight
	}
	return paletteMetrics{width: width, maxHeight: height}
}

// commandMatches returns the indexes of the commands a query matches, without
// case, in their own order. A query of spaces matches every command.
func commandMatches(commands []Command, query string) []int {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]int, 0, len(commands))
	for i := range commands {
		cmd := &commands[i]
		if q == "" ||
			strings.Contains(strings.ToLower(cmd.Label), q) ||
			strings.Contains(strings.ToLower(cmd.Keywords), q) {
			out = append(out, i)
		}
	}
	return out
}

// clampMatch keeps a cursor inside n matches, at 0 when there are none.
func clampMatch(cursor, n int) int {
	if n <= 0 {
		return 0
	}
	return min(max(cursor, 0), n-1)
}

// commandList draws the matching commands, or the empty line, and returns the
// highlighted row so the query field can name it as the active descendant.
func commandList(
	c *ui.Context, tk *theme.Tokens, p CommandPaletteProps,
	matches []int, run func(string), open *bool, m paletteMetrics,
) *ui.Element {
	if len(matches) == 0 {
		if p.EmptyText == "" {
			return nil
		}
		ui.Row(c).Height(CommandPaletteEmptyHeight).FillWidth().
			Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			ui.Text(c, p.EmptyText).FontSize(MetaSize).FixedLineHeight(MetaLine).
				TextColor(tk.TextTertiary)
		})
		return nil
	}
	height := min(float32(len(matches))*InlineHeight, m.maxHeight)
	scroll := ui.Scroll(c).Height(height).FillWidth()
	// The highlight is scrolled into view only when it moves: doing it every
	// frame would drag the list back from the user's wheel.
	last := ui.Local(scroll, "cursor", func() int { return -1 })
	jumped := *last != *p.Cursor
	*last = *p.Cursor

	var chosen *ui.Element
	scroll.Children(func() {
		ui.Column(c).FillWidth().Role(ui.RoleListBox).Label(p.Label).Children(func() {
			for k, i := range matches {
				row := commandRow(c, tk, p.Commands[i], k == *p.Cursor, jumped, run, open)
				if k == *p.Cursor {
					chosen = &row
				}
			}
		})
	})
	return chosen
}

// commandRow draws one command. chosen is the palette's highlight; jumped says
// it moved this frame, so the row scrolls itself into view.
func commandRow(
	c *ui.Context, tk *theme.Tokens, cmd Command,
	chosen, jumped bool, run func(string), open *bool,
) ui.Element {
	fg := tk.Text
	if cmd.Disabled {
		fg = tk.TextDisabled
	}
	row := ui.ButtonBase(c).Key(cmd.ID).Label(cmd.Label).
		Height(InlineHeight).FillWidth().Padding(0, SelectItemPadX).
		Radius(tk.BorderRadiusSM).AlignItems(ui.Center).Gap(MenuItemGap).
		Role(ui.RoleOption).Checked(chosen).Transition(RowTransition).
		Disabled(cmd.Disabled)
	switch {
	case cmd.Disabled:
	case chosen:
		row.Background(tk.FillSecondary)
	case row.Hovered():
		row.Background(tk.FillTertiary)
	}
	if jumped && chosen {
		row.ScrollIntoView()
	}
	row.Children(func() {
		if cmd.Icon != nil {
			ui.Icon(c, cmd.Icon).Size(CommandPaletteIconSize, CommandPaletteIconSize).
				TextColor(fg)
		}
		ui.Text(c, cmd.Label).FontSize(tk.FontSize).TextColor(fg).Grow(1).SingleLine()
		if cmd.Shortcut != "" {
			Keycap(c, cmd.Shortcut)
		}
	})
	if !cmd.Disabled && run != nil && row.Clicked() {
		run(cmd.ID)
		*open = false
	}
	return row
}
