package vlenyui

import (
	s "github.com/egoist/mygo/style"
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
func SettingsCard(p SettingsCardProps, body func()) ui.Element {
	tk := theme.Of()
	var card ui.Element
	if p.OnClick == nil {
		card = settingsCardSurface(ui.Row(), tk).Style(s.Align(s.Center), s.MinHeight(settingsCardMinHeight), s.Padding(settingsCardPadY, 0, settingsCardPadY, 0), s.PaddingStart(settingsCardPadX), s.PaddingEnd(settingsCardPadX)).Disabled(p.Disabled)
	} else {
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		card = settingsCardSurface(ui.ButtonBase(), tk).Style(s.Align(s.Center), s.MinHeight(settingsCardMinHeight), s.Padding(settingsCardPadY, 0, settingsCardPadY, 0), s.PaddingStart(settingsCardPadX), s.PaddingEnd(settingsCardPadX), s.Cursor(s.CursorPointer)).
			Transition(RowTransition).Disabled(p.Disabled)
		card.Label(linkName(p.Header, p.Description))
		if card.Pressed() {
			card.Background(layer(tk.SurfaceRaised, tk.FillStrong))
		} else if card.Hovered() {
			card.Background(layer(tk.SurfaceRaised, tk.Fill))
		}
	}
	card.Children(func() {
		settingsFace(tk, p, body)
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
func SettingsItem(p SettingsCardProps, body func()) ui.Element {
	tk := theme.Of()
	end := settingsItemPadEndNoAction
	var row ui.Element
	if p.OnClick == nil {
		row = settingsItemSurface(ui.Row(), tk, end).Disabled(p.Disabled)
	} else {
		end = settingsItemPadEnd
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		row = settingsItemSurface(ui.ButtonBase(), tk, end).
			Style(s.Cursor(s.CursorPointer)).Transition(RowTransition).Disabled(p.Disabled)
		row.Label(linkName(p.Header, p.Description))
		if row.Pressed() {
			row.Background(layer(tk.SurfaceRaised, tk.FillStrong))
		} else if row.Hovered() {
			row.Background(layer(tk.SurfaceRaised, tk.Fill))
		}
	}
	row.Children(func() {
		settingsFace(tk, p, body)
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
func SettingsExpander(open *bool, p SettingsExpanderProps, content func(), items func()) ui.Element {
	tk := theme.Of()
	root := settingsCardSurface(ui.Column(), tk).Disabled(p.Disabled)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if open == nil {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		open = ui.Local(root, collapsibleOpenState{}, func() bool { return false })
	}
	root.Children(func() {
		var parts ui.CollapsibleParts
		header := ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center), s.MinHeight(settingsCardMinHeight), s.Padding(settingsCardPadY, 0, settingsCardPadY, 0), s.PaddingStart(settingsCardPadX), s.PaddingEnd(settingsExpanderPadEnd))
		header.Children(func() {
			settingsFace(tk, SettingsCardProps{
				Header:      p.Header,
				Description: p.Description,
				Icon:        p.Icon,
			}, content)
			// The base attaches its trigger as it is created, so it is built
			// after the header content and lands at the trailing edge.
			parts = ui.CollapsibleBase(open)
			settingsChevron(tk, parts, p)
		})
		settingsItems(parts, items)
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
	return e.FillWidth().Shrink(0).AlignItems(s.Center).
		MinHeight(settingsItemMinHeight).
		PaddingY(settingsItemPadY).PaddingStart(settingsItemIndent).
		PaddingEnd(end).
		BorderWidth(1, 0, 0, 0).BorderColor(tk.BorderHairline)
}

// settingsFace builds a settings row's content into the current parent: the
// leading icon, the header column and the trailing control, then the action
// glyph when the row is clickable.
func settingsFace(tk *theme.Tokens, p SettingsCardProps, body func()) {
	c := ui.Current()
	if p.Icon != nil {
		// TODO(mygo 1.0): .TextColor(tk.Icon) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(p.Icon).Size(settingsCardIconSize, settingsCardIconSize).
			Style(s.TextColor(tk.Icon), s.NoShrink(true), s.MarginEnd(settingsCardIconGap))
	}
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(settingsCardGap), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			if p.Header != "" {
				// TODO(mygo 1.0): .FontSize(tk.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(p.Header).Style(s.FontSize(tk.FontSize), s.FixedLineHeight(ControlTextLine), s.TextColor(tk.TextPrimary), s.SingleLine(true))
			}
			if p.Description != "" {
				// The description gives up its end rather than pushing the
				// control out; the full line stays in its tooltip.
				// TODO(mygo 1.0): .TextColor(tk.TextDescription) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				EllipsisText(p.Description, 0).Style(s.FontSize(MetaSize), s.FixedLineHeight(MetaLine), s.TextColor(tk.TextDescription))
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if body != nil {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(body)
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
		// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Icon(glyph).Size(settingsCardActionGlyph, settingsCardActionGlyph).
			Rotate(turn).Style(s.TextColor(tk.TextSecondary), s.NoShrink(true), s.MarginStart(settingsCardActionGap)).AccessHidden(true)
	}
}

// settingsChevron turns the expander's disclosure trigger into the 32 box at
// the header's trailing edge. The glyph turns from down to up with the panel's
// progress, and the box keeps the pointer fill of a quiet icon button.
func settingsChevron(tk *theme.Tokens, parts ui.CollapsibleParts, p SettingsExpanderProps) {
	c := ui.Current()
	name := p.ChevronLabel
	if name == "" {
		name = p.Header
	}
	tr := parts.Trigger.Size(settingsExpanderChevronBox, settingsExpanderChevronBox).
		AlignItems(s.Center).Justify(s.Center).Shrink(0).
		MarginStart(settingsExpanderChevronGap).
		Radius(tk.RadiusSM).Cursor(s.CursorPointer).Transition(RowTransition)
	if name != "" {
		tr.Label(name)
	}
	if p.ChevronLabel != "" {
		Tooltip(tr, p.ChevronLabel)
	}
	if tr.Pressed() {
		tr.Background(layer(tk.SurfaceRaised, tk.FillStrong))
	} else if tr.Hovered() {
		tr.Background(layer(tk.SurfaceRaised, tk.Fill))
	}
	tr.Children(func() {
		// TODO(mygo 1.0): .TextColor(tk.Icon) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Icon(Icon("chevron-down")).Size(settingsExpanderChevronGlyph, settingsExpanderChevronGlyph).
			Rotate(chevronAngle(parts.Progress(), c.Direction() == ui.RightToLeft)).
			Style(s.TextColor(tk.Icon)).AccessHidden(true)
	})
}

// settingsItems builds the rows of an expander's panel. The panel draws
// nothing itself: each SettingsItem carries the hairline that separates it, so
// a caller that builds something else gets no rule it did not ask for.
func settingsItems(parts ui.CollapsibleParts, items func()) {
	if items == nil {
		return
	}
	parts.Panel(func() {
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 0, settingsExpanderBottomPad, 0)).Children(items)
	})
}
