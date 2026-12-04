package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// CardAppearance picks a card's surface. A zero CardAppearance is CardFilled.
type CardAppearance int

const (
	// CardFilled is a raised fill inside a hairline, the card WinUI shows on a
	// page surface and the one SettingsCard uses.
	CardFilled CardAppearance = iota
	// CardOutline has no fill of its own and a control-weight edge, for a card
	// that already sits on a raised surface.
	CardOutline
	// CardSubtle draws no fill and no edge at rest, for grouping content inside
	// another surface without a second frame; it still fills under the pointer
	// when it is clickable.
	CardSubtle
)

// CardProps is a card's text, leading mark, surface and interactions. The zero
// value is an empty filled card: it pads its body and draws nothing else.
type CardProps struct {
	// Header is the card's title, one line over the description.
	Header string
	// Description is the hint under the header. It wraps at the card's width; an
	// empty description draws no line.
	Description string
	// Icon is the leading glyph in the header. A nil icon draws none.
	Icon *ui.SVG
	// Leading builds custom leading content in the header, such as an avatar or
	// a thumbnail. It takes the icon's place and replaces it when set; a nil
	// Leading keeps Icon.
	Leading func()
	// Appearance picks the card's surface. The zero value is CardFilled.
	Appearance CardAppearance
	// Preview builds content above the header, such as an image or a chart. It
	// runs inside the card's rounded clip and fills its width, so the content
	// meets the card's edges instead of the text's padding. A nil Preview draws
	// nothing.
	Preview func()
	// HeaderActions builds content at the header's trailing edge, such as an
	// icon button, a menu trigger or a status badge, spaced by 4. The title
	// column gives up width first, so a long title ends in the room left rather
	// than pushing the actions out. A nil HeaderActions draws nothing.
	HeaderActions func()
	// Meta builds a row under the header, for tags or a status that belongs to
	// the header rather than the body: the row wraps at the card's width, sits
	// 8 under the header and spaces its items by 8. A nil Meta draws nothing.
	Meta func()
	// Footer builds the footer's leading content, such as a timestamp or an
	// avatar row, spaced by 8. A nil Footer draws nothing.
	Footer func()
	// FooterActions builds controls at the footer's trailing edge, spaced by 8.
	// With a Footer, a spacer pushes them to the end; with no Footer they take
	// the end by themselves. A nil FooterActions draws nothing.
	FooterActions func()
	// OnClick turns the card into a button: it takes the focus, lights up on
	// hover and reports Clicked. A nil callback keeps the plain card.
	//
	// A clickable card is a button, so assistive technology sees its name and
	// not its children: give it a Header or set Label on the returned element,
	// and keep the body, the header actions and the footer free of controls.
	// Put controls in a plain card instead.
	OnClick func()
	// Disabled disables the card and everything inside it. Explain it with
	// DisabledTip.
	Disabled bool
}

// Card groups related content on one surface: an optional preview, a header
// with a leading mark, a title, a description and trailing actions, an optional
// meta row, a body the caller builds, and a footer whose content and actions
// take the two ends. It is the generic card of the kit; SettingsCard is the
// settings page's one-line form with a trailing control.
//
// The card fills the width its parent gives it and grows with its content. Its
// corners take the kit's large radius and the preview is clipped to them. A nil
// body leaves the header and the footer; an all-empty card still draws its
// padded surface, which lets a caller use it as a placeholder.
//
// CardFilled is the default and matches SettingsCard's raised surface and
// hairline. CardOutline drops the fill and keeps a control-weight edge for a
// card already on a raised surface. CardSubtle keeps no frame at rest, for
// grouping content inside a card or a panel, and fills only under the pointer
// when it is clickable.
//
// A clickable card is one button: a click, Enter or Space runs OnClick, and the
// card's accessible name is the header and the description joined by a space.
// Do not put other controls in a clickable card, since the button hides them
// from assistive technology. Set Label on the returned element when the header
// does not name the card, as with a card whose only content is a preview.
func Card(c *ui.Context, p CardProps, body func()) ui.Element {
	tk := theme.Of(c)
	var root ui.Element
	if p.OnClick == nil {
		root = ui.Column(c)
	} else {
		root = ui.ButtonBase(c).Column().AlignItems(ui.Stretch).Justify(ui.Start).
			Cursor(ui.CursorPointer).Transition(RowTransition)
	}
	state := buttonRest
	if p.OnClick != nil {
		state = stateOf(root)
	}
	bg, border := cardColors(tk, p.Appearance, state)
	root.Clip().Radius(tk.RadiusLG).Background(bg).Disabled(p.Disabled)
	if p.Appearance != CardSubtle {
		root.Border(1, border)
	}
	root.Children(func() {
		if p.Preview != nil {
			ui.Column(c).FillWidth().Shrink(0).Children(p.Preview)
		}
		content := ui.Column(c).FillWidth().Shrink(0).
			PaddingY(cardPadY).PaddingX(cardPadX).Gap(cardGap)
		content.Children(func() {
			cardHeader(c, tk, p)
			if body != nil {
				ui.Column(c).FillWidth().MinWidth(0).Children(body)
			}
			cardFooter(c, p)
		})
	})
	if p.OnClick != nil {
		if name := linkName(p.Header, p.Description); name != "" {
			root.Label(name)
		}
		if root.Clicked() {
			p.OnClick()
		}
	}
	return root
}

// cardHeader builds a card's header block: the leading mark and the title over
// the description in one row, the header actions at its trailing edge, and the
// meta row under it. A header with nothing to show draws nothing, so an empty
// card has no stray row above its body.
func cardHeader(c *ui.Context, tk *theme.Tokens, p CardProps) {
	hasRow := p.Leading != nil || p.Icon != nil || p.Header != "" ||
		p.Description != "" || p.HeaderActions != nil
	if !hasRow && p.Meta == nil {
		return
	}
	ui.Column(c).FillWidth().Shrink(0).Gap(cardMetaGap).Children(func() {
		if hasRow {
			cardHeaderRow(c, tk, p)
		}
		if p.Meta != nil {
			ui.Row(c).FillWidth().Wrap().Gap(cardMetaGap).
				AlignItems(ui.Center).Children(p.Meta)
		}
	})
}

// cardHeaderRow builds the header's one row: the leading mark, the title
// column, and the trailing actions. The title column grows, so the actions stay
// at the edge; without a title the spacer keeps them there.
func cardHeaderRow(c *ui.Context, tk *theme.Tokens, p CardProps) {
	ui.Row(c).FillWidth().Gap(cardIconGap).AlignItems(ui.Center).Children(func() {
		switch {
		case p.Leading != nil:
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Children(p.Leading)
		case p.Icon != nil:
			ui.Icon(c, p.Icon).Size(cardIconSize, cardIconSize).
				TextColor(tk.Icon).Shrink(0)
		}
		if p.Header != "" || p.Description != "" {
			ui.Column(c).Grow(1).MinWidth(0).Gap(cardTitleGap).Children(func() {
				if p.Header != "" {
					ui.Text(c, p.Header).FontSize(tk.FontSize).
						FixedLineHeight(ControlTextLine).FontWeight(fontWeightMedium).
						TextColor(tk.TextPrimary).SingleLine()
				}
				if p.Description != "" {
					ui.Text(c, p.Description).FontSize(MetaSize).
						FixedLineHeight(MetaLine).TextColor(tk.TextDescription).Wrap()
				}
			})
		} else {
			ui.Box(c).Grow(1)
		}
		if p.HeaderActions != nil {
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(cardActionGap).
				Children(p.HeaderActions)
		}
	})
}

// cardFooter builds the footer row: the leading content, a spacer when there
// are actions, and the actions at the trailing edge. Without actions the
// leading content keeps the start, as a footer with only a note does.
func cardFooter(c *ui.Context, p CardProps) {
	if p.Footer == nil && p.FooterActions == nil {
		return
	}
	ui.Row(c).FillWidth().Gap(cardFooterGap).AlignItems(ui.Center).Children(func() {
		if p.Footer != nil {
			p.Footer()
		}
		if p.FooterActions != nil {
			ui.Box(c).Grow(1)
			p.FooterActions()
		}
	})
}

// linkName is a clickable card's or a settings row's accessible name: the
// header and the description, which its children cannot reach through the
// button's leaf role.
func linkName(header, description string) string {
	if description == "" {
		return header
	}
	return header + " " + description
}

// cardColors returns a card's fill and edge for its appearance and state. The
// fill steps from the surface's own tone to the kit's hover and pressed layers,
// so a card answers the pointer as a settings row does.
func cardColors(tk *theme.Tokens, a CardAppearance, state buttonState) (bg, border ui.Color) {
	switch a {
	case CardOutline:
		switch state {
		case buttonActive:
			return tk.FillStrong, tk.Border
		case buttonHover:
			return tk.Fill, tk.Border
		}
		return ui.Transparent, tk.Border
	case CardSubtle:
		switch state {
		case buttonActive:
			return tk.FillStrong, ui.Transparent
		case buttonHover:
			return tk.Fill, ui.Transparent
		}
		return ui.Transparent, ui.Transparent
	default:
		switch state {
		case buttonActive:
			return layer(tk.SurfaceRaised, tk.FillStrong), tk.BorderHairline
		case buttonHover:
			return layer(tk.SurfaceRaised, tk.Fill), tk.BorderHairline
		}
		return tk.SurfaceRaised, tk.BorderHairline
	}
}
