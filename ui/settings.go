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
	var card ui.Element
	if p.OnClick == nil {
		card = settingsCardSurface(ui.Row()).Style(s.Align(s.Center), s.MinHeight(settingsCardMinHeight), s.Padding(settingsCardPadY, 0, settingsCardPadY, 0), s.PaddingStart(settingsCardPadX), s.PaddingEnd(settingsCardPadX)).Disabled(p.Disabled)
	} else {
		card = settingsCardSurface(ui.ButtonBase()).Style(s.Align(s.Center), s.MinHeight(settingsCardMinHeight), s.Padding(settingsCardPadY, 0, settingsCardPadY, 0), s.PaddingStart(settingsCardPadX), s.PaddingEnd(settingsCardPadX), s.Cursor(s.CursorPointer), RowTransition,
			settingsRowStates()).Disabled(p.Disabled)
		card.Label(linkName(p.Header, p.Description))
		card.OnClick(p.OnClick)
	}
	card.Children(func() {
		settingsFace(p, body)
	})
	return card
}

// SettingsItem is a row inside a SettingsExpander, below its header: the same
// header, description and control as SettingsCard, indented to the header's
// icon column and closed by a top hairline, so a stack of items reads as one
// panel. It takes the same props and the same click behaviour as SettingsCard.
func SettingsItem(p SettingsCardProps, body func()) ui.Element {
	end := settingsItemPadEndNoAction
	var row ui.Element
	if p.OnClick == nil {
		row = settingsItemSurface(ui.Row(), end).Disabled(p.Disabled)
	} else {
		end = settingsItemPadEnd
		row = settingsItemSurface(ui.ButtonBase(), end).
			Style(s.Cursor(s.CursorPointer), RowTransition,
				settingsRowStates()).Disabled(p.Disabled)
		row.Label(linkName(p.Header, p.Description))
		row.OnClick(p.OnClick)
	}
	row.Children(func() {
		settingsFace(p, body)
	})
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
	// ChevronLabel names the header's toggle for assistive technology and
	// shows as its tooltip. An empty label falls back to Header. The header
	// itself stays a separate name, so pass a label that says what the toggle
	// does, as "Show all settings".
	ChevronLabel string
	// Disabled disables the header, its toggle and every item.
	Disabled bool
}

// SettingsExpander is a settings card whose body folds away: the header, with
// the control that changes the setting at its trailing edge, and a chevron
// that opens the items below it while *open is true. A click anywhere on the
// header, or Enter or Space while it has the focus, toggles the panel; MyGo
// owns the disclosure, the panel's height animation and the chevron's turn. A
// nil items builds an empty panel; a nil content draws no trailing control.
//
// The whole header is the trigger, as in WinUI. MyGo makes the children of a
// disclosure presentational to assistive technology, so the trigger lies under
// the header's face rather than around it: the face lets the pointer through
// where it has no control, and a control in it stays above the trigger and
// takes its own presses. The header text stays readable and the control after
// it stays reachable. Pass ChevronLabel to name the toggle and explain it in a
// tooltip.
//
// A nil open keeps the expander's own state, collapsed at first, as
// Collapsible does, and for as long as the view that builds it: a rebuild
// starts it collapsed again. Pass a signal to keep it across rebuilds. Build
// the rows inside items with SettingsItem: each one draws the hairline that
// separates it from its neighbours and from the header.
func SettingsExpander(open *ui.Signal[bool], p SettingsExpanderProps, content func(), items func()) ui.Element {
	root := settingsCardSurface(ui.Column()).Disabled(p.Disabled)
	if open == nil {
		open = ui.NewSignal(false)
	}
	root.Children(func() {
		var parts *ui.CollapsibleParts
		header := ui.ZStack().Style(s.Width(s.Fill), s.NoShrink(true))
		header.Children(func() {
			// The base attaches its trigger as it is created; it fills the
			// row under the face so a press anywhere on the header opens it.
			parts = ui.CollapsibleBase(open)
			settingsHeaderTrigger(parts.Trigger, p)
			// The face sits above the trigger and lets the pointer through
			// to it, while the control inside the face still takes its own
			// presses above the trigger.
			ui.Row().Style(
				s.Width(s.Fill), s.MinHeight(settingsCardMinHeight),
				s.Align(s.Center), s.Padding(settingsCardPadY, 0, settingsCardPadY, 0),
				s.PaddingStart(settingsCardPadX), s.PaddingEnd(settingsExpanderPadEnd),
			).PassThrough(true).Children(func() {
				settingsFace(SettingsCardProps{
					Header:      p.Header,
					Description: p.Description,
					Icon:        p.Icon,
				}, content)
				settingsChevron(open)
			})
		})
		settingsItems(parts, items)
	})
	return root
}

// settingsRowStates is the fill a clickable settings row takes under the
// pointer and the press, layered over the raised surface. The roles resolve as
// the theme paints, so the states stay constant.
func settingsRowStates() s.Attr {
	return s.Of(
		s.Hover(s.Background(theme.SurfaceRaisedHover)),
		s.Pressed(s.Background(theme.SurfaceRaisedPressed)),
	)
}

// settingsCardSurface gives e the raised, hairline-edged surface a card and an
// expander share. The padding and the height belong to the content inside, so
// the expander can pad its header alone and let the panel run to the edge.
func settingsCardSurface(e ui.Element) ui.Element {
	return e.Style(s.Width(s.Fill), s.NoShrink(true), s.MinWidth(settingsCardMinWidth),
		s.Radius(theme.RadiusLG), s.BorderWidth(1),
		s.Background(theme.SurfaceRaised), s.BorderColor(theme.BorderHairline))
}

// settingsItemSurface builds the item's row: the same content as a card, with
// the header's indent, no corner and a top hairline, which closes it off from
// the row above.
func settingsItemSurface(e ui.Element, end float32) ui.Element {
	return e.Style(s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center),
		s.MinHeight(settingsItemMinHeight),
		s.PaddingY(settingsItemPadY), s.PaddingStart(settingsItemIndent),
		s.PaddingEnd(end),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(theme.BorderHairline))
}

// settingsFace builds a settings row's content into the current parent: the
// leading icon, the header column and the trailing control, then the action
// glyph when the row is clickable.
func settingsFace(p SettingsCardProps, body func()) {
	c := ui.Current()
	if p.Icon != nil {
		ui.Icon(p.Icon).Style(s.Width(settingsCardIconSize), s.Height(settingsCardIconSize),
			s.TextColor(theme.Icon), s.NoShrink(true), s.MarginEnd(settingsCardIconGap))
	}
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(settingsCardGap), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			if p.Header != "" {
				ui.Text(p.Header).Style(s.FontSize(theme.BodySize), s.FixedLineHeight(ControlTextLine), s.TextColor(s.Palette.Text), s.SingleLine(true))
			}
			if p.Description != "" {
				// The description gives up its end rather than pushing the
				// control out; the full line stays in its tooltip.
				EllipsisText(p.Description, 0).Style(s.FontSize(MetaSize), s.FixedLineHeight(MetaLine), s.TextColor(theme.TextDescription))
			}
		})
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
			if ui.Untrack(c.Direction) == ui.RightToLeft {
				turn = disclosureTurn
			}
		}
		ui.Icon(glyph).Style(s.Width(settingsCardActionGlyph), s.Height(settingsCardActionGlyph),
			s.Rotate(turn), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.MarginStart(settingsCardActionGap)).AccessHidden(true)
	}
}

// settingsHeaderTrigger makes the expander's disclosure fill the header row,
// so the whole card top opens the panel, and names it for assistive
// technology. The fill takes the card's corner radius, so its hover and press
// sit flush inside the outline while the panel is closed.
func settingsHeaderTrigger(tr ui.Element, p SettingsExpanderProps) {
	tr.Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Radius(theme.RadiusLG),
		s.Cursor(s.CursorPointer), RowTransition,
		settingsRowStates(),
	)
	name := p.ChevronLabel
	if name == "" {
		name = p.Header
	}
	if name != "" {
		tr.Label(name)
	}
	if p.ChevronLabel != "" {
		Tooltip(tr, p.ChevronLabel)
	}
}

// settingsChevron draws the expander's disclosure mark in the 32 box at the
// header's trailing edge. It is decorative: the header row is the trigger, so
// the mark takes no pointer and hides from assistive technology. The glyph
// turns from down to up with open.
func settingsChevron(open *ui.Signal[bool]) {
	c := ui.Current()
	rtl := ui.Untrack(c.Direction) == ui.RightToLeft
	ui.Row().Style(
		s.Width(settingsExpanderChevronBox), s.Height(settingsExpanderChevronBox),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.MarginStart(settingsExpanderChevronGap),
	).Children(func() {
		ui.Icon(Icon("chevron-down")).Style(
			s.Width(settingsExpanderChevronGlyph), s.Height(settingsExpanderChevronGlyph),
			s.TextColor(theme.Icon),
			s.Rotate(func() float32 { return settingsChevronTurn(open.Get(), rtl) }),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: MotionFast, Ease: EaseOut}, Pose: true}),
		).AccessHidden(true)
	})
}

// settingsChevronTurn is the expander chevron's angle: it rests down while the
// panel is closed and turns up as the panel opens. Icons are not mirrored, so
// right to left turns the other way.
func settingsChevronTurn(open, rtl bool) float32 {
	if !open {
		return 0
	}
	if rtl {
		return -disclosureTurn
	}
	return disclosureTurn
}

// settingsItems builds the rows of an expander's panel. The panel draws
// nothing itself: each SettingsItem carries the hairline that separates it, so
// a caller that builds something else gets no rule it did not ask for.
func settingsItems(parts *ui.CollapsibleParts, items func()) {
	if items == nil {
		return
	}
	parts.Panel(func(panel ui.Element) {
		panel.Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 0, settingsExpanderBottomPad, 0))
		items()
	})
}
