package vlenyui

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/internal/match"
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
	// Group is the section the command belongs to. Adjacent matches with the
	// same non-empty group share one heading, drawn above them; empty draws no
	// heading. Group changes only what the list shows, not the order of the
	// matches, the cursor or what running a command means.
	Group string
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
	// Order reorders the matches before they are drawn, for rules that depend
	// on program state such as recency or a relevance score. The palette calls
	// it after matching with the query and the matching commands, and draws
	// them in the order it returns. It must return the commands it was given:
	// others and repeats are ignored, and a match it leaves out still draws
	// after the returned ones, in the order of Commands. Nil keeps the order of
	// Commands. Order changes only the order, not which commands match, the
	// cursor or what running one means. It runs on the render path, so keep it
	// cheap and free of side effects.
	Order func(query string, matches []Command) []Command
	// Literal matches a query only as a case-insensitive substring of a
	// label or keywords, with no split into words and no loose order match.
	// The zero value matches loosely.
	Literal bool
	// Width is the panel's width in DIPs. Zero and negative take
	// DialogWidthWide.
	Width float32
	// MaxHeight caps the list's height in DIPs. Zero and negative take
	// CommandPaletteMaxHeight. The room the window leaves below the panel
	// caps it either way.
	MaxHeight float32
	// Footer draws caller content in a bar under the list, inside the panel and
	// above its bottom edge: hints, counts or anything else the program wants
	// there. The kit draws the rule above it and keeps the panel's inset and
	// background; nil draws no bar. The bar takes no cursor stop and stays out
	// of the list's keyboard navigation. Its height comes out of the list's
	// cap, measured from the previous frame.
	Footer func()
}

// CommandPalette shows a query field over the commands that match it while
// *open is true. Up, Down, Home and End move the highlight; Enter or a click
// runs the highlighted command and closes the palette; Escape or a click on
// the backdrop closes it without running one. A query matches a command's
// label or keywords without case: its words each match, literally or loosely.
// A loose term may skip a letter or two in a word, in any script, so "btn"
// finds "Button" and a skipped-character query still finds a CJK label.
// Literal turns the loose path off and matches the whole query as a substring.
//
// The panel hangs from the top edge, CommandPaletteTopInset below it, and
// stays horizontally centered. It is not centered in the window as a dialog
// is: narrowing the query changes the list's height on almost every
// keystroke, and a centered panel would jump by half of every change. The
// list is capped to the room left below the panel, so it scrolls instead of
// running off the window. Footer, when set, draws a bar under the list inside
// the panel; its height comes out of that cap.
//
// The palette keeps no state: the caller owns the open flag, the query and the
// cursor, and clears the query and the cursor when it opens. A nil run keeps
// the rows selectable and does nothing on Enter or a click. MyGo owns the
// dialog's backdrop, focus trap, Escape and accessible dialog role; the kit
// draws the rows.
func CommandPalette(c *ui.Context, open *bool, p CommandPaletteProps, run func(id string)) ui.Element {
	if open == nil {
		panic("vlenyui: CommandPalette needs a non-nil open pointer")
	}
	if p.Query == nil {
		panic("vlenyui: CommandPalette needs a non-nil query pointer")
	}
	if p.Cursor == nil {
		panic("vlenyui: CommandPalette needs a non-nil cursor pointer")
	}
	return modalOverlay(c, open, func(backdrop, panel ui.Element, tk *theme.Tokens) {
		// The footer is built below the list, so its height is known only after
		// the frame that first draws it. Until then the cap assumes none; a
		// short window can show a one-frame overshoot before it converges.
		footerHeight := ui.Local(panel, "footer-height", func() float32 { return 0 })
		m := paletteMetricsOf(c, p, *footerHeight)
		// MyGo centers a dialog's panel; the palette takes the top edge and
		// keeps the backdrop's horizontal centering, so a shrinking list
		// grows and shrinks downward from a fixed edge.
		backdrop.Justify(ui.Start).Padding(m.top, 0, 0, 0)
		panel.Width(m.width).MaxWidthPercent(100).
			Padding(commandPalettePadding).Gap(commandPaletteGap).
			Radius(tk.RadiusLG)
		modalSurface(panel, tk)
		withLabel(panel, p.Label)

		// The query moved: the old cursor points into another list.
		last := ui.Local(panel, "query", func() string { return *p.Query })
		if *last != *p.Query {
			*last = *p.Query
			*p.Cursor = 0
		}
		matches := commandMatchesOrdered(p.Commands, *p.Query, p.Literal, p.Order)
		*p.Cursor = clampMatch(*p.Cursor, len(matches))

		panel.Children(func() {
			in := withLabel(Input(c, p.Query, InputProps{Placeholder: p.Placeholder}), p.InputLabel)
			in.AutoFocus()
			in.OnTextKey(func(k ui.TextKey) bool {
				// The editor may hold text ahead of the bound query, so the
				// keys match against the text as it comes.
				found := commandMatchesOrdered(p.Commands, k.Text(), p.Literal, p.Order)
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
			if p.Footer != nil {
				Divider(c)
				bar := ui.Box(c).FillWidth().Children(p.Footer)
				// LayoutBounds is the box before the panel's entrance scale,
				// so the cap does not wobble with the animation.
				*footerHeight = bar.LayoutBounds().H
			}
		})
	})
}

// paletteMetrics is the panel's width, its distance from the window's top edge
// and the list's height cap, with every default resolved.
type paletteMetrics struct {
	width, top, maxHeight float32
}

func paletteMetricsOf(c *ui.Context, p CommandPaletteProps, footerHeight float32) paletteMetrics {
	width, height := p.Width, p.MaxHeight
	if width <= 0 {
		width = DialogWidthWide
	}
	if height <= 0 {
		height = CommandPaletteMaxHeight
	}
	// The backdrop covers the window edge to edge, so the panel starts below
	// what the system draws there and below the window controls, which sit in
	// a band of their own.
	safeTop, _, safeBottom, _ := c.SafeArea()
	top := safeTop + max(TitleBarRoom(c), CommandPaletteTopInset)
	// The panel is a query field, a rule and the list, framed by its inset and
	// its hairline border, with one gap above and one below the rule; the room
	// left below them caps the list before the panel leaves the window. A
	// footer adds another rule with a gap on each side, and its own height.
	chrome := 2*(commandPalettePadding+ruleHeight) + InlineHeight + 2*commandPaletteGap + ruleHeight
	if p.Footer != nil {
		chrome += 2*commandPaletteGap + ruleHeight + footerHeight
	}
	_, windowH := c.Size()
	// A window too short for the inset, the frame and one row keeps the row and
	// gives up the inset instead: a cut-off panel serves nobody.
	top = min(top, max(windowH-safeBottom-chrome-InlineHeight-commandPaletteBottomInset, 0))
	room := windowH - safeBottom - chrome - top - commandPaletteBottomInset
	height = max(min(height, room), InlineHeight)
	return paletteMetrics{width: width, top: top, maxHeight: height}
}

// commandTerms folds a query and splits it the way the palette matches.
// Literal keeps the whole trimmed query as one term; the loose path splits it
// on spaces. A query of spaces gives no terms, which matches every command.
func commandTerms(query string, literal bool) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	switch {
	case q == "":
		return nil
	case literal:
		return []string{q}
	default:
		return strings.Fields(q)
	}
}

// commandMatches returns the indexes of the commands a query matches, without
// case, in their own order. A query of spaces matches every command. By default
// the query splits into terms and each must match a label or keywords, literally
// or loosely; literal takes the whole query as one substring instead.
func commandMatches(commands []Command, query string, literal bool) []int {
	terms := commandTerms(query, literal)
	out := make([]int, 0, len(commands))
	for i := range commands {
		cmd := &commands[i]
		if len(terms) == 0 {
			out = append(out, i)
			continue
		}
		label, keywords := strings.ToLower(cmd.Label), strings.ToLower(cmd.Keywords)
		matched := true
		for _, term := range terms {
			if literal {
				if !strings.Contains(label, term) && !strings.Contains(keywords, term) {
					matched = false
					break
				}
				continue
			}
			if _, ok := match.Score(label, term); ok {
				continue
			}
			if _, ok := match.Score(keywords, term); ok {
				continue
			}
			matched = false
			break
		}
		if matched {
			out = append(out, i)
		}
	}
	return out
}

// commandMatchesOrdered returns the indexes of the commands a query matches,
// in the order the palette draws them. It starts from commandMatches and, when
// order is set, lets it reorder the matches: order's answer comes first, and
// any match it leaves out follows in the commands' own order. A command it
// returns twice draws once, and a command it was not given is ignored, so order
// changes the order and never the match set.
func commandMatchesOrdered(
	commands []Command, query string, literal bool,
	order func(string, []Command) []Command,
) []int {
	matches := commandMatches(commands, query, literal)
	if order == nil || len(matches) < 2 {
		return matches
	}
	given := make([]Command, len(matches))
	// positions maps a command to the matched indexes that carry its value, so
	// telling two identical commands apart does not depend on the caller.
	positions := make(map[Command][]int, len(matches))
	for k, i := range matches {
		given[k] = commands[i]
		positions[commands[i]] = append(positions[commands[i]], i)
	}
	taken := make([]bool, len(commands))
	out := make([]int, 0, len(matches))
	for _, cmd := range order(query, given) {
		queue := positions[cmd]
		if len(queue) == 0 {
			continue
		}
		out = append(out, queue[0])
		taken[queue[0]] = true
		positions[cmd] = queue[1:]
	}
	for _, i := range matches {
		if !taken[i] {
			out = append(out, i)
		}
	}
	return out
}

// commandLabelRanges returns the rune ranges of label that the query hits,
// merged and in order. It uses the same terms as commandMatches, but only the
// label contributes: a row found through its keywords gets no label highlight.
// The label is folded here, so the ranges count runes in the text as drawn.
func commandLabelRanges(label, query string, literal bool) []match.Range {
	terms := commandTerms(query, literal)
	if len(terms) == 0 {
		return nil
	}
	lower := strings.ToLower(label)
	var ranges []match.Range
	for _, term := range terms {
		if literal {
			ranges = append(ranges, match.Occurrences(lower, term)...)
		} else {
			ranges = append(ranges, match.Ranges(lower, term)...)
		}
	}
	return mergeMatchRanges(ranges)
}

// mergeMatchRanges sorts ranges and joins the ones that touch or overlap, so a
// label is painted once per run of matching characters.
func mergeMatchRanges(ranges []match.Range) []match.Range {
	if len(ranges) < 2 {
		return ranges
	}
	slices.SortFunc(ranges, func(a, b match.Range) int {
		if a.Start != b.Start {
			return a.Start - b.Start
		}
		return a.End - b.End
	})
	out := ranges[:1]
	for _, r := range ranges[1:] {
		last := &out[len(out)-1]
		if r.Start <= last.End {
			last.End = max(last.End, r.End)
			continue
		}
		out = append(out, r)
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
		ui.Row(c).Height(commandPaletteEmptyHeight).FillWidth().
			Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			ui.Text(c, p.EmptyText).FontSize(MetaSize).FixedLineHeight(MetaLine).
				TextColor(tk.TextTertiary)
		})
		return nil
	}
	height := commandListHeight(p.Commands, matches, m.maxHeight)
	scroll := ui.Scroll(c).Height(height).FillWidth()
	// The highlight is scrolled into view only when it moves: doing it every
	// frame would drag the list back from the user's wheel.
	last := ui.Local(scroll, "cursor", func() int { return -1 })
	jumped := *last != *p.Cursor
	*last = *p.Cursor

	var chosen *ui.Element
	scroll.Children(func() {
		ui.Column(c).FillWidth().Role(ui.RoleListBox).Label(p.Label).Children(func() {
			group := ""
			for k, i := range matches {
				cmd := p.Commands[i]
				if cmd.Group != "" && cmd.Group != group {
					commandGroupHeader(c, tk, cmd.Group)
				}
				group = cmd.Group
				row := commandRow(c, tk, cmd, *p.Query, p.Literal, k == *p.Cursor, jumped, run, open)
				if k == *p.Cursor {
					chosen = &row
				}
			}
		})
	})
	return chosen
}

// commandListHeight is the height of the matching rows and their group
// headings, stopping at the chunk that would cross maxHeight so the list does
// not open with a sliver of the next row. It keeps at least one row's room,
// capped at maxHeight.
func commandListHeight(commands []Command, matches []int, maxHeight float32) float32 {
	height, group := float32(0), ""
	for _, i := range matches {
		cmd := commands[i]
		next := float32(InlineHeight)
		if cmd.Group != "" && cmd.Group != group {
			next += commandPaletteGroupHeight
		}
		group = cmd.Group
		if height > 0 && height+next > maxHeight {
			break
		}
		height += next
	}
	return min(max(height, InlineHeight), maxHeight)
}

// commandGroupHeader draws the heading over a run of commands. It is a label,
// not a command: it takes no cursor stop and stays out of the accessible tree,
// so the rows keep the list's option semantics.
func commandGroupHeader(c *ui.Context, tk *theme.Tokens, group string) {
	ui.Row(c).Height(commandPaletteGroupHeight).FillWidth().
		Padding(0, SelectItemPadX).AlignItems(ui.Center).
		AccessHidden(true).Children(func() {
		ui.Text(c, group).FontSize(MetaSize).FixedLineHeight(MetaLine).
			FontWeight(fontWeightMedium).TextColor(tk.TextTertiary).SingleLine()
	})
}

// commandRow draws one command. chosen is the palette's highlight; jumped says
// it moved this frame, so the row scrolls itself into view.
func commandRow(
	c *ui.Context, tk *theme.Tokens, cmd Command, query string, literal bool,
	chosen, jumped bool, run func(string), open *bool,
) ui.Element {
	fg := tk.TextPrimary
	if cmd.Disabled {
		fg = tk.TextDisabled
	}
	row := ui.ButtonBase(c).Key(cmd.ID).Label(cmd.Label).
		Height(InlineHeight).FillWidth().Padding(0, SelectItemPadX).
		Radius(tk.RadiusSM).AlignItems(ui.Center).Gap(menuItemGap).
		Role(ui.RoleOption).Checked(chosen).Transition(RowTransition).
		Disabled(cmd.Disabled)
	switch {
	case cmd.Disabled:
	case chosen:
		row.Background(tk.FillStrong)
	case row.Hovered():
		row.Background(tk.FillSubtle)
	}
	if jumped && chosen {
		row.ScrollIntoView()
	}
	row.Children(func() {
		if cmd.Icon != nil {
			ui.Icon(c, cmd.Icon).Size(commandPaletteIconSize, commandPaletteIconSize).
				TextColor(fg)
		}
		commandLabel(c, tk, cmd, query, literal, fg)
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

// commandLabel draws a command's label, coloring the characters the query hit
// so the row shows why it matched. A disabled row keeps its dimmed tone,
// highlight included. The row's accessible name comes from the Command, so
// splitting the text into spans changes nothing for assistive technology.
func commandLabel(c *ui.Context, tk *theme.Tokens, cmd Command, query string, literal bool, fg ui.Color) ui.Element {
	ranges := commandLabelRanges(cmd.Label, query, literal)
	if len(ranges) == 0 {
		return ui.Text(c, cmd.Label).FontSize(tk.FontSize).TextColor(fg).Grow(1).SingleLine()
	}
	hit := tk.Accent
	if cmd.Disabled {
		hit = fg
	}
	runes := []rune(cmd.Label)
	spans := make([]ui.Span, 0, 2*len(ranges)+1)
	at := 0
	for _, r := range ranges {
		if r.Start > at {
			spans = append(spans, ui.Span{Text: string(runes[at:r.Start])})
		}
		spans = append(spans, ui.Span{Text: string(runes[r.Start:r.End]), Color: hit})
		at = r.End
	}
	if at < len(runes) {
		spans = append(spans, ui.Span{Text: string(runes[at:])})
	}
	return ui.RichText(c, spans...).FontSize(tk.FontSize).TextColor(fg).Grow(1).SingleLine()
}
