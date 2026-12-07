package vlenyui

import (
	s "github.com/egoist/mygo/style"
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
func Card(p CardProps, body func()) ui.Element {
	tk := theme.Of()
	clickable := p.OnClick != nil
	var root ui.Element
	if !clickable {
		root = ui.Column()
	} else {
		root = ui.ButtonBase().Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.Cursor(s.CursorPointer), RowTransition)
		root.OnClick(p.OnClick)
	}
	root.Style(s.Overflow(s.Clip), s.Radius(tk.RadiusLG), cardSurface(p.Appearance, clickable)).Disabled(p.Disabled)
	root.Children(func() {
		if p.Preview != nil {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(p.Preview)
		}
		content := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(cardPadY, cardPadX, cardPadY, cardPadX), s.Gap(cardGap))
		content.Children(func() {
			cardHeader(tk, p)
			if body != nil {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(body)
			}
			cardFooter(p)
		})
	})
	if clickable {
		if name := linkName(p.Header, p.Description); name != "" {
			root.Label(name)
		}
	}
	return root
}

// cardHeader builds a card's header block: the leading mark and the title over
// the description in one row, the header actions at its trailing edge, and the
// meta row under it. A header with nothing to show draws nothing, so an empty
// card has no stray row above its body.
func cardHeader(tk *theme.Tokens, p CardProps) {
	hasRow := p.Leading != nil || p.Icon != nil || p.Header != "" ||
		p.Description != "" || p.HeaderActions != nil
	if !hasRow && p.Meta == nil {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(cardMetaGap)).Children(func() {
		if hasRow {
			cardHeaderRow(tk, p)
		}
		if p.Meta != nil {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(cardMetaGap), s.Align(s.Center)).Children(p.Meta)
		}
	})
}

// cardHeaderRow builds the header's one row: the leading mark, the title
// column, and the trailing actions. The title column grows, so the actions stay
// at the edge; without a title the spacer keeps them there.
func cardHeaderRow(tk *theme.Tokens, p CardProps) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(cardIconGap), s.Align(s.Center)).Children(func() {
		switch {
		case p.Leading != nil:
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(p.Leading)
		case p.Icon != nil:
			ui.Icon(p.Icon).Style(s.Width(cardIconSize), s.Height(cardIconSize), s.TextColor(func() s.Color { return theme.Of().Icon }), s.NoShrink(true))
		}
		if p.Header != "" || p.Description != "" {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(cardTitleGap)).Children(func() {
				if p.Header != "" {
					ui.Text(p.Header).Style(s.FontSize(tk.FontSize), s.FixedLineHeight(ControlTextLine), s.FontWeight(s.Weight(
						fontWeightMedium)), s.TextColor(s.Palette.Text), s.SingleLine(true))
				}
				if p.Description != "" {
					ui.Text(p.Description).Style(s.FontSize(MetaSize), s.FixedLineHeight(MetaLine), s.TextColor(func() s.Color { return theme.Of().TextDescription }))
				}
			})
		} else {
			ui.Box().Style(s.Grow(1))
		}
		if p.HeaderActions != nil {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(cardActionGap)).
				Children(p.HeaderActions)
		}
	})
}

// cardFooter builds the footer row: the leading content, a spacer when there
// are actions, and the actions at the trailing edge. Without actions the
// leading content keeps the start, as a footer with only a note does.
func cardFooter(p CardProps) {
	if p.Footer == nil && p.FooterActions == nil {
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(cardFooterGap), s.Align(s.Center)).Children(func() {
		if p.Footer != nil {
			p.Footer()
		}
		if p.FooterActions != nil {
			ui.Box().Style(s.Grow(1))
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

// cardSurface gives a card its fill and edge, with the pointer's hover and
// pressed steps when the card is clickable. The whole bundle is built at the
// card's own appearance as the theme changes, so a state never picks another
// appearance's colors.
func cardSurface(a CardAppearance, clickable bool) s.Attr {
	return themed(func(tk *theme.Tokens) s.Attr {
		restBG, restBorder := cardColors(tk, a, cardRest)
		if !clickable {
			return s.Of(s.Background(restBG), s.BorderWidth(1), s.BorderColor(restBorder))
		}
		hoverBG, hoverBorder := cardColors(tk, a, cardHovered)
		pressBG, pressBorder := cardColors(tk, a, cardPressed)
		return s.Of(
			s.Background(restBG),
			s.BorderWidth(1),
			s.BorderColor(restBorder),
			s.Hover(s.Background(hoverBG), s.BorderColor(hoverBorder)),
			s.Pressed(s.Background(pressBG), s.BorderColor(pressBorder)),
		)
	})
}

// cardState is a card's pointer state, for its fill and edge.
type cardState int

const (
	cardRest cardState = iota
	cardHovered
	cardPressed
)

// cardColors returns a card's fill and edge for its appearance and state. The
// fill steps from the surface's own tone to the kit's hover and pressed layers,
// so a card answers the pointer as a settings row does.
func cardColors(tk *theme.Tokens, a CardAppearance, state cardState) (bg, border s.Color) {
	switch a {
	case CardOutline:
		switch state {
		case cardPressed:
			return tk.FillStrong, tk.Border
		case cardHovered:
			return tk.Fill, tk.Border
		}
		return s.Transparent, tk.Border
	case CardSubtle:
		switch state {
		case cardPressed:
			return tk.FillStrong, s.Transparent
		case cardHovered:
			return tk.Fill, s.Transparent
		}
		return s.Transparent, s.Transparent
	default:
		switch state {
		case cardPressed:
			return layer(tk.SurfaceRaised, tk.FillStrong), tk.BorderHairline
		case cardHovered:
			return layer(tk.SurfaceRaised, tk.Fill), tk.BorderHairline
		}
		return tk.SurfaceRaised, tk.BorderHairline
	}
}
