package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// CommandLabelPosition says where a primary command's label shows.
type CommandLabelPosition int

const (
	// CommandLabelRight puts the label after the icon, visible at rest. It is
	// the default and keeps a command at the toolbar's 32 control height.
	CommandLabelRight CommandLabelPosition = iota
	// CommandLabelCollapsed keeps only the icon. Label stays the accessible
	// name and becomes the tooltip.
	CommandLabelCollapsed
	// CommandLabelBottom puts the label under the icon at the caption step. The
	// command grows to 36 high, and the band keeps 4 above and below.
	CommandLabelBottom
)

// CommandBarItem is one primary command. Separator draws a rule in place of the
// command. A non-empty Menu makes the item a menu trigger, a non-nil On a
// toggle button, and a nil Icon a text-only command that always keeps its
// label. Menu wins over On.
type CommandBarItem struct {
	// Label is the visible label and the command's accessible name. It is
	// required even when the label is collapsed.
	Label string
	// Icon is the glyph at the command's start. A nil icon draws a text-only
	// command whose label stays visible whatever LabelPosition asks.
	Icon *ui.SVG
	// Title is the tooltip. When empty, a collapsed command uses Label.
	Title string
	// Disabled keeps the command out of the keys' way and the pointer's.
	Disabled bool
	// DisabledTip explains a disabled command. The kit puts it on a wrapper,
	// because a disabled base draws no tip of its own (L-008).
	DisabledTip string
	// Danger draws the glyph and the label in the error color.
	Danger bool
	// On binds a toggle command's pressed state; the base flips it on a click
	// or Space and Action runs after each change.
	On *bool
	// Action runs when the command is clicked or its toggle changes.
	Action func()
	// Menu, when not empty, makes the command a menu trigger instead of an
	// action. Its rows report through their own Action; onPick is not used.
	Menu []MenuItemProps
	// Separator draws a rule before this command and ignores the other fields.
	Separator bool
}

// CommandBarProps is one command band.
type CommandBarProps struct {
	// Label names the toolbar for assistive technology; empty leaves it
	// unnamed.
	Label string
	// LabelPosition places the primary commands' labels; the zero value is
	// CommandLabelRight.
	LabelPosition CommandLabelPosition
	// Primary are the commands in the bar, in importance order. The last ones
	// move into MyGo's overflow when the window is too narrow.
	Primary []CommandBarItem
	// Secondary are the rows of the trailing "…" menu. They keep the Menu look:
	// an icon, a shortcut, a check mark, a submenu or a danger color.
	Secondary []MenuItemProps
	// MoreLabel names the "…" trigger for assistive technology and shows as
	// its tooltip. Give it when Secondary is not empty (L-008).
	MoreLabel string
}

// CommandBar draws a WinUI-style command band: primary commands aligned to the
// trailing edge, and a trailing "…" that opens the secondary commands. MyGo's
// Toolbar owns the keys, focus, accessible toolbar role and responsive
// overflow; the kit owns the command look and the secondary menu.
//
// The band keeps WinUI's closed, compact look. Labels are visible at rest;
// bottom labels take a 36-high column so the band stays 44 high. CommandBar
// does not reproduce CommandBar's open state, its Minimal and Hidden modes or
// its Content area. When the window is too narrow, MyGo moves the trailing
// commands, including "…", into its own "»" menu, so the secondary commands
// sit one level deeper behind "…"; merging them into one menu waits on a
// Toolbar overflow hook.
func CommandBar(c *ui.Context, p CommandBarProps) ui.Element {
	padY := float32(toolbarPaddingY)
	if p.LabelPosition == CommandLabelBottom {
		padY = commandBottomPadY
	}
	return toolbarBand(c, p.Label, padY, func() {
		// WinUI aligns the primary area to the trailing edge. The spacer keeps
		// that edge while the base may move commands into the overflow.
		ui.Spacer(c)
		for _, it := range p.Primary {
			commandBarItem(c, it, p.LabelPosition)
		}
		if len(p.Secondary) > 0 {
			commandBarMore(c, p.MoreLabel, p.Secondary)
		}
	})
}

// commandBarItem draws one primary command, a separator, or a disabled command
// with the tip that explains it.
func commandBarItem(c *ui.Context, it CommandBarItem, pos CommandLabelPosition) {
	if it.Separator {
		ColumnRule(c)
		return
	}
	if it.Disabled && it.DisabledTip != "" {
		DisabledTip(c, it.DisabledTip, func() ui.Element {
			return commandBarControl(c, it, pos)
		})
		return
	}
	commandBarControl(c, it, pos)
}

// commandBarControl chooses the base that gives the command its behavior: a
// Menu trigger, a toggle button, or a plain button. The kit only styles it.
func commandBarControl(c *ui.Context, it CommandBarItem, pos CommandLabelPosition) ui.Element {
	switch {
	case len(it.Menu) > 0:
		open := detachedState(c, commandMenuState{}, func() bool { return false })
		b := Menu(c, open, it.Menu, nil)
		return styleCommand(c, b, it, pos, *open)
	case it.On != nil:
		b := styleCommand(c, ui.ToggleBase(c, it.On), it, pos, *it.On)
		if b.Changed() && it.Action != nil {
			it.Action()
		}
		return b
	default:
		b := styleCommand(c, ui.ButtonBase(c), it, pos, false)
		if b.Clicked() && it.Action != nil {
			it.Action()
		}
		return b
	}
}

// commandMenuState keys a command's menu open state. Every menu command draws
// its own zero-size state box, so one key serves them all.
type commandMenuState struct{}

// styleCommand gives b the command look: no face at rest, a hover fill, and a
// held fill while a toggle is on or a menu is open. active says which of the
// last two holds.
func styleCommand(c *ui.Context, b ui.Element, it CommandBarItem, pos CommandLabelPosition, active bool) ui.Element {
	tk := theme.Of(c)
	labelPos := pos
	if it.Icon == nil {
		// A text-only command has nothing to show when the label collapses,
		// so it keeps the inline label instead.
		labelPos = CommandLabelRight
	}
	fg := tk.TextPrimary
	if it.Danger {
		fg = tk.Error
		if b.Pressed() {
			fg = tk.ErrorActive
		}
	}
	bg := ui.Transparent
	switch {
	case b.Pressed():
		bg = tk.FillStrong
	case active || b.Hovered():
		bg = tk.Fill
	}
	b.Label(it.Label).Disabled(it.Disabled).Background(bg).TextColor(fg).
		Cursor(ui.CursorPointer).Transition(buttonTransition)

	switch labelPos {
	case CommandLabelCollapsed:
		b.Size(InlineHeight, InlineHeight).Radius(tk.RadiusMD).Padding(0).Gap(0)
		b.Children(func() { commandGlyph(c, it.Icon, fg) })
	case CommandLabelBottom:
		b.Height(commandBottomHeight).PaddingX(commandPadX).Radius(tk.RadiusSM)
		b.Children(func() {
			ui.Column(c).AlignItems(ui.Center).Gap(commandBottomGap).Children(func() {
				commandGlyph(c, it.Icon, fg)
				ui.Text(c, it.Label).FontSize(MetaSize).FixedLineHeight(MetaLine).
					FontWeight(fontWeightMedium).SingleLine()
			})
		})
	default:
		b.Height(InlineHeight).PaddingX(commandPadX).Gap(buttonGap).Radius(tk.RadiusSM)
		b.Children(func() {
			if it.Icon != nil {
				commandGlyph(c, it.Icon, fg)
			}
			ui.Text(c, it.Label).FontSize(ControlTextSize).FixedLineHeight(ControlTextLine).
				FontWeight(fontWeightMedium).SingleLine()
		})
	}

	if !it.Disabled {
		tip := it.Title
		if tip == "" && labelPos == CommandLabelCollapsed {
			tip = it.Label
		}
		if tip != "" {
			Tooltip(c, b, tip)
		}
	}
	return b
}

// commandGlyph draws a command's decorative icon; the command's label names it.
func commandGlyph(c *ui.Context, svg *ui.SVG, fg ui.Color) {
	ui.Icon(c, svg).Size(commandGlyphSize, commandGlyphSize).TextColor(fg).
		Shrink(0).AccessHidden(true)
}

// commandBarMore draws the trailing "…" that opens the secondary commands. It
// is the last control in the body, so MyGo moves it into the overflow first on
// a narrow bar; the secondary commands stay reachable behind its row.
func commandBarMore(c *ui.Context, label string, items []MenuItemProps) {
	open := detachedState(c, commandBarMoreState{}, func() bool { return false })
	trig := Menu(c, open, items, nil)
	StyleActionIcon(c, trig, Icon("ellipsis"), ActionIconProps{
		Title:     label,
		GlyphSize: commandGlyphSize,
		BlockSize: InlineHeight,
		Active:    *open,
	})
}

// commandBarMoreState keys the "…" trigger's open state.
type commandBarMoreState struct{}
