package vlenyui

import (
	"sync"

	"github.com/egoist/mygo"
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
	// Secondary are the commands that live in the bar's overflow menu, after
	// the primary commands that did not fit: a shortcut, a check mark, a
	// radio, a submenu or a danger color. They take the overflow menu's look,
	// which the base draws, and show even when every primary command fits. A
	// system menu shows their labels, icons, checks and submenus, but not the
	// danger color or the shortcut text, which only drawn menus paint.
	Secondary []MenuItemProps
}

// CommandBar draws a WinUI-style command band: primary commands aligned to the
// trailing edge, and one overflow at its end holding the commands that did not
// fit and the secondary commands. MyGo's Toolbar owns the keys, focus,
// accessible toolbar role, responsive overflow and its menu; the kit owns the
// command look.
//
// The band keeps WinUI's closed, compact look. Labels are visible at rest;
// bottom labels take a 36-high column so the band stays 44 high. CommandBar
// does not reproduce CommandBar's open state, its Minimal and Hidden modes or
// its Content area. The secondary commands are set apart from the primary ones
// by a rule, so a narrow window never nests one menu behind another.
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
			// The base shows the overflow whatever fits, because the secondary
			// commands always belong there.
			ui.ToolbarOverflow(func(m *ui.Menu) {
				commandBarSecondary(m, p.Secondary)
			})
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
		open := detachedState(func() bool { return false })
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

// styleCommand gives b the command look: no face at rest, a hover fill, and a
// held fill while a toggle is on or a menu is open. active reads which of the
// last two holds, nil when neither does.
func styleCommand(b ui.Element, it CommandBarItem, pos CommandLabelPosition, active func() bool) ui.Element {
	labelPos := pos
	if it.Icon == nil {
		// A text-only command has nothing to show when the label collapses,
		// so it keeps the inline label instead.
		labelPos = CommandLabelRight
	}
	fg := s.Palette.Text
	if it.Danger {
		fg = s.Palette.Danger
		b.Style(s.Of(
			s.TextColor(theme.Error),
			s.Pressed(s.TextColor(theme.ErrorActive)),
		))
	} else {
		b.Style(s.TextColor(s.Palette.Text))
	}
	b.Style(
		buttonTransition,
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
			s.Radius(theme.RadiusMD), s.Padding(0), s.Gap(0),
		)
		b.Children(func() { commandGlyph(it.Icon, fg) })
	case CommandLabelBottom:
		b.Style(s.Height(commandBottomHeight), s.PaddingX(commandPadX), s.Radius(theme.RadiusSM))
		b.Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Gap(commandBottomGap)).Children(func() {
				commandGlyph(it.Icon, fg)
				ui.Text(it.Label).Style(s.FontSize(MetaSize), s.FixedLineHeight(MetaLine), s.FontWeight(s.Weight(
					fontWeightMedium)), s.SingleLine(true))
			})
		})
	default:
		b.Style(s.Height(InlineHeight), s.PaddingX(commandPadX), s.Gap(buttonGap), s.Radius(theme.RadiusSM))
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

// commandBarSecondary fills the toolbar's overflow menu with the secondary
// commands, after the primary ones that did not fit. The base sets the
// secondary rows apart with a rule, so the two sets do not blend into one
// list. A row with its own Action reports through it; the menu's onPick is
// not used, since the base numbers the overflow's rows itself.
func commandBarSecondary(m *ui.Menu, items []MenuItemProps) {
	for _, it := range items {
		if it.Separator {
			m.Separator()
			continue
		}
		var row *ui.MenuItem
		parent := len(it.Submenu) > 0 && !it.Checkbox && !it.Radio
		if parent {
			row = m.Submenu(it.Label, func(sub *ui.Menu) {
				commandBarSecondary(sub, it.Submenu)
			})
		} else {
			row = m.Item(it.Label)
			if it.Checkbox || it.Radio {
				row.Checked(it.Checked)
				if it.Radio {
					row.Radio(true)
				}
			}
		}
		row.Disabled(it.Disabled)
		if it.Danger {
			row.Danger()
		}
		if it.Shortcut != "" {
			row.Trailing(it.Shortcut)
		}
		if it.Icon != nil {
			if glyph := menuGlyph(it.Icon); glyph != nil {
				row.Icon(glyph)
			}
		}
		if it.Action != nil && !parent {
			row.OnClick(it.Action)
		}
	}
}

// menuGlyph turns a kit icon into the image a menu row shows. The icon is drawn
// as a template, so the menu paints it in its own text tone. A nil SVG or one
// without a size draws no glyph, as a menu row without an icon.
//
// The image is rasterized once per SVG and kept: the menu is rebuilt each time
// it opens, and the same embedded icon comes back every time.
func menuGlyph(svg *ui.SVG) ui.MenuIcon {
	if svg == nil {
		return nil
	}
	if icon, ok := menuGlyphCache.Load(svg); ok {
		return icon.(ui.MenuIcon)
	}
	icon, err := mygo.NewMenuIconSVG(svg, true)
	if err != nil {
		return nil
	}
	menuGlyphCache.Store(svg, icon)
	return icon
}

// menuGlyphCache keeps the rasterized menu image of each icon by its SVG.
var menuGlyphCache sync.Map
