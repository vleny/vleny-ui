package vlenyui

import (
	s "github.com/egoist/mygo/style"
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
	// because a disabled base draws no tip of its own.
	DisabledTip string
	// Danger draws the glyph and the label in the error color.
	Danger bool
	// On binds a toggle command's pressed state; the base flips it on a click
	// or Space and Action runs after each change.
	On *ui.Signal[bool]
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
	// Secondary are the rows of the trailing "…" menu: a shortcut, a check
	// mark, a radio, a submenu or a danger color. The menu is one MyGo draws in
	// the window, whose rows are its own and show no SVG icon.
	Secondary []MenuItemProps
	// MoreLabel names the "…" trigger for assistive technology and shows as
	// its tooltip. Give it when Secondary is not empty.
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
func CommandBar(p CommandBarProps) ui.Element {
	padY := float32(toolbarPaddingY)
	if p.LabelPosition == CommandLabelBottom {
		padY = commandBottomPadY
	}
	return toolbarBand(p.Label, padY, func() {
		// WinUI aligns the primary area to the trailing edge. The spacer keeps
		// that edge while the base may move commands into the overflow.
		ui.Spacer()
		for _, it := range p.Primary {
			commandBarItem(it, p.LabelPosition)
		}
		if len(p.Secondary) > 0 {
			commandBarMore(p.MoreLabel, p.Secondary)
		}
	})
}

// commandBarItem draws one primary command, a separator, or a disabled command
// with the tip that explains it.
func commandBarItem(it CommandBarItem, pos CommandLabelPosition) {
	if it.Separator {
		ColumnRule()
		return
	}
	if it.Disabled && it.DisabledTip != "" {
		DisabledTip(it.DisabledTip, func() ui.Element {
			return commandBarControl(it, pos)
		})
		return
	}
	commandBarControl(it, pos)
}

// commandBarControl chooses the base that gives the command its behavior: a
// Menu trigger, a toggle button, or a plain button. The kit only styles it.
func commandBarControl(it CommandBarItem, pos CommandLabelPosition) ui.Element {
	switch {
	case len(it.Menu) > 0:
		open := detachedState(commandMenuState{}, func() bool { return false })
		b := Menu(open, it.Menu, nil)
		return styleCommand(b, it, pos, func() bool { return open.Get() })
	case it.On != nil:
		b := styleCommand(ui.ToggleBase(it.On), it, pos, func() bool { return it.On.Get() })
		b.OnChange(func() {
			if it.Action != nil {
				it.Action()
			}
		})
		return b
	default:
		b := styleCommand(ui.ButtonBase(), it, pos, nil)
		b.OnClick(func() {
			if it.Action != nil {
				it.Action()
			}
		})
		return b
	}
}

// commandMenuState keys a command's menu open state. Every menu command draws
// its own zero-size state box, so one key serves them all.
type commandMenuState struct{}

// styleCommand gives b the command look: no face at rest, a hover fill, and a
// held fill while a toggle is on or a menu is open. active reads which of the
// last two holds, nil when neither does.
func styleCommand(b ui.Element, it CommandBarItem, pos CommandLabelPosition, active func() bool) ui.Element {
	tk := theme.Of()
	labelPos := pos
	if it.Icon == nil {
		// A text-only command has nothing to show when the label collapses,
		// so it keeps the inline label instead.
		labelPos = CommandLabelRight
	}
	fg := s.Palette.Text
	if it.Danger {
		fg = s.Palette.Danger
		b.Style(themed(func(tk *theme.Tokens) s.Attr {
			return s.Of(
				s.TextColor(tk.Error),
				s.Pressed(s.TextColor(tk.ErrorActive)),
			)
		}))
	} else {
		b.Style(s.TextColor(s.Palette.Text))
	}
	b.Style(
		s.Cursor(s.CursorPointer), buttonTransition,
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	if active != nil {
		b.Style(s.When(active, s.Background(s.Palette.SurfaceHover)))
	}
	b.Label(it.Label).Disabled(it.Disabled)

	switch labelPos {
	case CommandLabelCollapsed:
		b.Style(
			s.Width(InlineHeight), s.Height(InlineHeight),
			s.Radius(tk.RadiusMD), s.Padding(0), s.Gap(0),
		)
		b.Children(func() { commandGlyph(it.Icon, fg) })
	case CommandLabelBottom:
		b.Style(s.Height(commandBottomHeight), s.PaddingX(commandPadX), s.Radius(tk.RadiusSM))
		b.Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Gap(commandBottomGap)).Children(func() {
				commandGlyph(it.Icon, fg)
				ui.Text(it.Label).Style(s.FontSize(MetaSize), s.FixedLineHeight(MetaLine), s.FontWeight(s.Weight(
					fontWeightMedium)), s.SingleLine(true))
			})
		})
	default:
		b.Style(s.Height(InlineHeight), s.PaddingX(commandPadX), s.Gap(buttonGap), s.Radius(tk.RadiusSM))
		b.Children(func() {
			if it.Icon != nil {
				commandGlyph(it.Icon, fg)
			}
			ui.Text(it.Label).Style(s.FontSize(ControlTextSize), s.FixedLineHeight(ControlTextLine), s.FontWeight(s.Weight(
				fontWeightMedium)), s.SingleLine(true))
		})
	}

	if !it.Disabled {
		tip := it.Title
		if tip == "" && labelPos == CommandLabelCollapsed {
			tip = it.Label
		}
		if tip != "" {
			Tooltip(b, tip)
		}
	}
	return b
}

// commandGlyph draws a command's decorative icon; the command's label names it.
func commandGlyph(svg *ui.SVG, fg s.Color) {
	ui.Icon(svg).Style(
		s.Width(commandGlyphSize), s.Height(commandGlyphSize),
		s.TextColor(fg), s.NoShrink(true),
	).AccessHidden(true)
}

// commandBarMore draws the trailing "…" that opens the secondary commands. It
// is the last control in the body, so MyGo moves it into the overflow first on
// a narrow bar; the secondary commands stay reachable behind its row. The
// trigger is a menu button MyGo knows (PopoverMenuButton), so the toolbar can
// turn it into a submenu of its overflow; a bare MenuBase trigger is anchored
// to the hidden button and opens nowhere.
func commandBarMore(label string, items []MenuItemProps) {
	open := detachedState(commandBarMoreState{}, func() bool { return false })
	b := ui.ButtonBase()
	StyleActionIcon(b, Icon("ellipsis"), ActionIconProps{
		Title:     label,
		GlyphSize: commandGlyphSize,
		BlockSize: InlineHeight,
	})
	// The trigger's look is built once; whether it is open is a binding, so
	// opening the menu keeps the active fill without remaking the button.
	b.Style(commandBarMoreActive(open.Get))
	b.PopoverMenuButton(func(m *ui.Menu) {
		fillMenu(m, items, nil)
	}, ui.PopoverMenuButtonOptions{Open: open, Panel: menuPanelSurface(theme.Of())})
}

// commandBarMoreActive holds the icon button's active fill while active is
// true, keeping every pointer state StyleActionIcon set.
func commandBarMoreActive(active func() bool) s.Attr {
	return themed(func(tk *theme.Tokens) s.Attr {
		return s.When(active, s.Background(actionIconFill(tk, ActionIconBorderless, true, buttonRest)))
	})
}

// commandBarMoreState keys the "…" trigger's open state.
type commandBarMoreState struct{}
