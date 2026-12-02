package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// SettingsCardProps is a settings card's text, leading mark and action. The
// zero value is an inert card with no text, no icon and no control.
type SettingsCardProps struct {
	// Header is the row's title.
	Header string
	// Description is the hint under the header. An empty description draws no
	// line.
	Description string
	// Icon is the leading glyph. A nil icon draws none.
	Icon *ui.SVG
	// OnClick turns the card into a link into the view behind the row: the
	// card takes the focus, lights up on hover and draws an action glyph at its
	// trailing edge. A nil callback keeps the plain card.
	//
	// A clickable card is a button, so assistive technology sees its name and
	// not its children: give the body no control of its own, and put the header
	// and the description in the props, which name the card.
	OnClick func()
	// ActionIcon replaces the default chevron-right on a clickable card. It is
	// ignored while OnClick is nil.
	ActionIcon *ui.SVG
	// Disabled disables the card and the control inside it. Explain it with
	// DisabledTip.
	Disabled bool
}

// SettingsCard is one row of a settings page: a leading icon, a header and a
// description, and the control that changes the setting at the trailing edge.
// The card is a raised fill inside a hairline, like the kit's other raised
// surfaces.
//
// A nil onClick keeps the plain row and leaves the control visible to
// assistive technology. A non-nil onClick makes the whole row a link, as
// WinUI's click-enabled SettingsCard does.
//
// The header names the row, not the control in it: a Switch or another control
// without a visible label of its own still needs Label, as every such control
// does. The header and the description are text a reader passes on the way to
// the control, not a name MyGo can bind to it.
//
// The row keeps its header, description and control on one line: the header
// column gives up width first, so a long description ends in an ellipsis
// instead of pushing the control out. A narrow card does not stack the control
// under the header as WinUI's does, because the kit lays out a row once and
// does not reflow on width.
func SettingsCard(c *ui.Context, p SettingsCardProps, body func()) ui.Element {
	tk := theme.Of(c)
	var card ui.Element
	if p.OnClick == nil {
		card = settingsCardSurface(ui.Row(c), tk).AlignItems(ui.Center).
			MinHeight(settingsCardMinHeight).
			PaddingY(settingsCardPadY).PaddingStart(settingsCardPadX).
			PaddingEnd(settingsCardPadX).Disabled(p.Disabled)
	} else {
		card = settingsCardSurface(ui.ButtonBase(c), tk).AlignItems(ui.Center).
			MinHeight(settingsCardMinHeight).
			PaddingY(settingsCardPadY).PaddingStart(settingsCardPadX).
			PaddingEnd(settingsCardPadX).Cursor(ui.CursorPointer).
			Transition(RowTransition).Disabled(p.Disabled)
		card.Label(settingsName(p.Header, p.Description))
		if card.Pressed() {
			card.Background(layer(tk.SurfaceRaised, tk.FillStrong))
		} else if card.Hovered() {
			card.Background(layer(tk.SurfaceRaised, tk.Fill))
		}
	}
	card.Children(func() {
		settingsFace(c, tk, p, body)
	})
	if p.OnClick != nil && card.Clicked() {
		p.OnClick()
	}
	return card
}

// SettingsItem is a row inside a SettingsExpander, below its header: the same
// header, description and control as SettingsCard, indented to the header's
// icon column and closed by a top hairline, so a stack of items reads as one
// panel. It takes the same props and the same click behaviour as SettingsCard.
func SettingsItem(c *ui.Context, p SettingsCardProps, body func()) ui.Element {
	tk := theme.Of(c)
	end := settingsItemPadEndNoAction
	var row ui.Element
	if p.OnClick == nil {
		row = settingsItemSurface(ui.Row(c), tk, end).Disabled(p.Disabled)
	} else {
		end = settingsItemPadEnd
		row = settingsItemSurface(ui.ButtonBase(c), tk, end).
			Cursor(ui.CursorPointer).Transition(RowTransition).Disabled(p.Disabled)
		row.Label(settingsName(p.Header, p.Description))
		if row.Pressed() {
			row.Background(layer(tk.SurfaceRaised, tk.FillStrong))
		} else if row.Hovered() {
			row.Background(layer(tk.SurfaceRaised, tk.Fill))
		}
	}
	row.Children(func() {
		settingsFace(c, tk, p, body)
	})
	if p.OnClick != nil && row.Clicked() {
		p.OnClick()
	}
	return row
}

// SettingsExpanderProps is a settings expander's header. The zero value is an
// unnamed expander with no text and no icon.
type SettingsExpanderProps struct {
	// Header is the header's title and, without ChevronLabel, the name of its
	// toggle.
	Header string
	// Description is the hint under the header. An empty description draws no
	// line.
	Description string
	// Icon is the leading glyph. A nil icon draws none.
	Icon *ui.SVG
	// ChevronLabel names the toggle for assistive technology and shows as its
	// tooltip. An empty label falls back to Header. The header itself stays a
	// separate name, so pass a label that says what the toggle does, as "Show
	// all settings".
	ChevronLabel string
	// Disabled disables the header, its toggle and every item.
	Disabled bool
}

// SettingsExpander is a settings card whose body folds away: the header, with
// the control that changes the setting at its trailing edge, and a chevron
// that opens the items below it while *open is true. A click on the chevron,
// or Enter or Space while it has the focus, toggles the panel; MyGo owns the
// disclosure, the panel's height animation and the chevron's turn. A nil items
// builds an empty panel; a nil content draws no trailing control.
//
// The chevron alone is the trigger, not the whole header as in WinUI: a button
// is a leaf for assistive technology, so a header that carried the control
// inside its trigger would hide that control from a reader. The header text
// stays visible and readable, and the control after it stays reachable, at the
// cost of a click on the text doing nothing. Pass ChevronLabel to name the
// toggle and explain it in a tooltip.
//
// A nil open keeps the expander's own state, collapsed at first, as
// Collapsible does. Build the rows inside items with SettingsItem: each one
// draws the hairline that separates it from its neighbours and from the
// header.
func SettingsExpander(c *ui.Context, open *bool, p SettingsExpanderProps, content func(), items func()) ui.Element {
	tk := theme.Of(c)
	root := settingsCardSurface(ui.Column(c), tk).Disabled(p.Disabled)
	if open == nil {
		open = ui.Local(root, collapsibleOpenState{}, func() bool { return false })
	}
	root.Children(func() {
		var parts ui.CollapsibleParts
		header := ui.Row(c).FillWidth().Shrink(0).AlignItems(ui.Center).
			MinHeight(settingsCardMinHeight).
			PaddingY(settingsCardPadY).PaddingStart(settingsCardPadX).
			PaddingEnd(settingsExpanderPadEnd)
		header.Children(func() {
			settingsFace(c, tk, SettingsCardProps{
				Header:      p.Header,
				Description: p.Description,
				Icon:        p.Icon,
			}, content)
			// The base attaches its trigger as it is created, so it is built
			// after the header content and lands at the trailing edge.
			parts = ui.CollapsibleBase(c, open)
			settingsChevron(c, tk, parts, p)
		})
		settingsItems(c, parts, items)
	})
	return root
}

// settingsCardSurface gives e the raised, hairline-edged surface a card and an
// expander share. The padding and the height belong to the content inside, so
// the expander can pad its header alone and let the panel run to the edge.
func settingsCardSurface(e ui.Element, tk *theme.Tokens) ui.Element {
	return e.FillWidth().Shrink(0).MinWidth(settingsCardMinWidth).
		Radius(tk.RadiusLG).Background(tk.SurfaceRaised).
		Border(1, tk.BorderHairline)
}

// settingsItemSurface builds the item's row: the same content as a card, with
// the header's indent, no corner and a top hairline, which closes it off from
// the row above.
func settingsItemSurface(e ui.Element, tk *theme.Tokens, end float32) ui.Element {
	return e.FillWidth().Shrink(0).AlignItems(ui.Center).
		MinHeight(settingsItemMinHeight).
		PaddingY(settingsItemPadY).PaddingStart(settingsItemIndent).
		PaddingEnd(end).
		BorderWidth(1, 0, 0, 0).BorderColor(tk.BorderHairline)
}

// settingsFace builds a settings row's content into the current parent: the
// leading icon, the header column and the trailing control, then the action
// glyph when the row is clickable.
func settingsFace(c *ui.Context, tk *theme.Tokens, p SettingsCardProps, body func()) {
	if p.Icon != nil {
		ui.Icon(c, p.Icon).Size(settingsCardIconSize, settingsCardIconSize).
			TextColor(tk.Icon).Shrink(0).MarginEnd(settingsCardIconGap)
	}
	ui.Row(c).Grow(1).MinWidth(0).Gap(settingsCardGap).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			if p.Header != "" {
				ui.Text(c, p.Header).FontSize(tk.FontSize).
					FixedLineHeight(ControlTextLine).TextColor(tk.TextPrimary).SingleLine()
			}
			if p.Description != "" {
				// The description gives up its end rather than pushing the
				// control out; the full line stays in its tooltip.
				EllipsisText(c, p.Description, 0).FontSize(MetaSize).
					FixedLineHeight(MetaLine).TextColor(tk.TextDescription)
			}
		})
		if body != nil {
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Children(body)
		}
	})
	if p.OnClick != nil {
		glyph, turn := p.ActionIcon, float32(0)
		if glyph == nil {
			glyph = Icon("chevron-right")
			// Icons are not mirrored, so the default chevron turns around
			// right to left. A caller's ActionIcon keeps its angle, since the
			// kit cannot know which glyphs point a direction.
			if c.Direction() == ui.RightToLeft {
				turn = disclosureTurn
			}
		}
		ui.Icon(c, glyph).Size(settingsCardActionGlyph, settingsCardActionGlyph).
			Rotate(turn).TextColor(tk.TextSecondary).Shrink(0).
			MarginStart(settingsCardActionGap).AccessHidden(true)
	}
}

// settingsChevron turns the expander's disclosure trigger into the 32 box at
// the header's trailing edge. The glyph turns from down to up with the panel's
// progress, and the box keeps the pointer fill of a quiet icon button.
func settingsChevron(c *ui.Context, tk *theme.Tokens, parts ui.CollapsibleParts, p SettingsExpanderProps) {
	name := p.ChevronLabel
	if name == "" {
		name = p.Header
	}
	tr := parts.Trigger.Size(settingsExpanderChevronBox, settingsExpanderChevronBox).
		AlignItems(ui.Center).Justify(ui.Center).Shrink(0).
		MarginStart(settingsExpanderChevronGap).
		Radius(tk.RadiusSM).Cursor(ui.CursorPointer).Transition(RowTransition)
	if name != "" {
		tr.Label(name)
	}
	if p.ChevronLabel != "" {
		Tooltip(c, tr, p.ChevronLabel)
	}
	if tr.Pressed() {
		tr.Background(layer(tk.SurfaceRaised, tk.FillStrong))
	} else if tr.Hovered() {
		tr.Background(layer(tk.SurfaceRaised, tk.Fill))
	}
	tr.Children(func() {
		ui.Icon(c, Icon("chevron-down")).Size(settingsExpanderChevronGlyph, settingsExpanderChevronGlyph).
			Rotate(chevronAngle(parts.Progress(), c.Direction() == ui.RightToLeft)).
			TextColor(tk.Icon).AccessHidden(true)
	})
}

// settingsItems builds the rows of an expander's panel. The panel draws
// nothing itself: each SettingsItem carries the hairline that separates it, so
// a caller that builds something else gets no rule it did not ask for.
func settingsItems(c *ui.Context, parts ui.CollapsibleParts, items func()) {
	if items == nil {
		return
	}
	parts.Panel(func() {
		ui.Column(c).FillWidth().Shrink(0).
			Padding(0, 0, settingsExpanderBottomPad, 0).Children(items)
	})
}

// settingsName is a clickable row's accessible name: the header and the
// description, which its children cannot reach through the button's leaf role.
func settingsName(header, description string) string {
	if description == "" {
		return header
	}
	return header + " " + description
}
