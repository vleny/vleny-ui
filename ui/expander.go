package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ExpanderDirection is the side an Expander's panel unfolds on. The zero value
// is ExpanderDown.
type ExpanderDirection int

const (
	// ExpanderDown unfolds the panel below the header, as WinUI's Expander does
	// by default.
	ExpanderDown ExpanderDirection = iota
	// ExpanderUp unfolds the panel above the header, as WinUI's ExpandDirection
	// Up does: the header moves to the bottom of the card and its chevron rests
	// pointing up.
	ExpanderUp
)

// ExpanderProps is an expander's header and behaviour. The zero value is a
// collapsed, downward expander with no title and no icon.
type ExpanderProps struct {
	// Header is the header's title and the disclosure's name for assistive
	// technology; an empty header leaves it unnamed.
	Header string
	// Icon is the leading glyph. A nil icon draws none.
	Icon *ui.SVG
	// Direction picks the side the panel unfolds on. The zero value is
	// ExpanderDown.
	Direction ExpanderDirection
	// Disabled disables the header and everything inside it. Explain it with
	// DisabledTip.
	Disabled bool
}

// Expander is a card that folds its content away: a header with an optional
// icon, a title and a chevron, and the content on the side Direction picks
// while open is true. A click anywhere on the header, or Enter or Space while
// it has the focus, toggles the content; assistive technology sees a
// disclosure, expanded while open. MyGo owns the disclosure and the panel's
// height animation; the kit owns the card surface, the header row and the
// chevron's turn.
//
// The header and the panel share one raised fill inside a hairline and the
// kit's large corner, so an open expander reads as one surface. The header is
// 48 high and pads 16 from the leading edge, and the panel pads 16 all round,
// as WinUI's Expander does; the icon takes the card's 20 with 12 before the
// title. The whole header is the trigger because an expander's header holds a
// title and an icon alone: put controls in the content, and use SettingsExpander
// when the header itself must carry one.
//
// A nil content draws an empty panel. A nil open keeps the expander's own
// state, collapsed at first, for as long as the view that builds it: a rebuild
// starts it collapsed again. Pass a signal to keep it across rebuilds.
func Expander(open *ui.Signal[bool], p ExpanderProps, content func()) ui.Element {
	root := ui.Column().Style(
		s.Width(s.Fill), s.NoShrink(true),
		s.Radius(theme.RadiusLG), s.Overflow(s.Clip),
		s.BorderWidth(1), s.Background(theme.SurfaceRaised), s.BorderColor(theme.BorderHairline),
	)
	if p.Direction == ExpanderUp {
		// The base only ever adds the panel after its trigger, so the column
		// reverses the two for an upward expander: the trigger keeps its place
		// in reading order and the panel paints above it. A column's reverse is
		// independent of the writing direction.
		root.Style(s.Reverse(true))
	}
	root.Disabled(p.Disabled)
	if open == nil {
		open = ui.NewSignal(false)
	}
	root.Children(func() {
		// The base attaches its trigger as it is created, so it is built in
		// the root's children before the panel it opens.
		parts := ui.CollapsibleBase(open)
		expanderHeader(parts, open, p)
		expanderPanel(parts, content)
	})
	return root
}

// expanderHeader builds the header as the disclosure's trigger: the leading
// icon, the title column and the chevron box. The row itself is the target, so
// the whole header toggles as WinUI's does.
func expanderHeader(parts *ui.CollapsibleParts, open *ui.Signal[bool], p ExpanderProps) {
	c := ui.Current()
	rtl := ui.Untrack(c.Direction) == ui.RightToLeft
	tr := parts.Trigger.Style(
		s.Width(s.Fill), s.MinHeight(expanderMinHeight),
		s.Align(s.Center), s.NoShrink(true),
		// The base row gaps and rounds its children for a label beside an
		// arrow; the card supplies the corner, and the margins below space the
		// icon and the chevron.
		s.Gap(0), s.Radius(0),
		s.PaddingStart(expanderPadX), s.PaddingEnd(expanderPadEnd),
		s.Cursor(s.CursorPointer), RowTransition,
		s.Hover(s.Background(theme.SurfaceRaisedHover)),
		s.Pressed(s.Background(theme.SurfaceRaisedPressed)),
	)
	if p.Header != "" {
		tr.Label(p.Header)
	}
	tr.Children(func() {
		if p.Icon != nil {
			ui.Icon(p.Icon).Style(
				s.Width(expanderIconSize), s.Height(expanderIconSize),
				s.TextColor(theme.Icon), s.NoShrink(true),
				s.MarginEnd(expanderIconGap),
			)
		}
		if p.Header == "" {
			ui.Box().Style(s.Grow(1))
		} else {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(p.Header).Style(
					s.FontSize(theme.BodySize), s.FixedLineHeight(ControlTextLine),
					s.FontWeight(s.Weight(fontWeightMedium)),
					s.TextColor(s.Palette.Text), s.SingleLine(true),
				)
			})
		}
		ui.Box().Style(
			s.Width(expanderChevronBox), s.Height(expanderChevronBox),
			s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			s.MarginStart(expanderChevronGap),
		).Children(func() {
			ui.Icon(Icon("chevron-down")).Style(
				s.Width(expanderChevronGlyph), s.Height(expanderChevronGlyph),
				s.TextColor(theme.Icon),
				s.Rotate(func() float32 { return expanderChevronTurn(open.Get(), p.Direction, rtl) }),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: MotionFast, Ease: EaseOut}, Pose: true}),
			).AccessHidden(true)
		})
	})
}

// expanderChevronTurn is the chevron's angle: a downward expander rests with
// the glyph pointing down and turns it up on opening; an upward expander rests
// pointing up, as WinUI's up template does, and turns it down. Icons are not
// mirrored, so right to left turns the other way.
func expanderChevronTurn(open bool, dir ExpanderDirection, rtl bool) float32 {
	up := dir == ExpanderUp
	if open != up {
		// A downward expander turns its glyph up on opening, and an upward one
		// turns its resting up glyph down.
		if rtl {
			return -disclosureTurn
		}
		return disclosureTurn
	}
	return 0
}

// expanderPanel builds the expander's content in the base's panel: the card
// keeps the fill and the edge, and the panel pads the content as WinUI's does.
// The collapse gives the panel a height while MyGo shows and hides it, as the
// disclosure panels do.
func expanderPanel(parts *ui.CollapsibleParts, content func()) {
	if content == nil {
		content = func() {}
	}
	parts.Panel(func(panel ui.Element) {
		panel.Style(
			s.Width(s.Fill), s.NoShrink(true),
			s.Padding(expanderContentPad, expanderContentPad, expanderContentPad, expanderContentPad),
			s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)), disclosurePanelMotion,
		)
		content()
	})
}
