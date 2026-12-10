package vlenyui

import (
	"time"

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
// The header sits on the raised card fill and the panel on the surface below
// it, split by a hairline, as WinUI 3's Expander splits its two backgrounds;
// the card takes WinUI's small corner. The header is 48 high, pads 16 from the
// leading edge and leaves 8 after its chevron, and the panel pads 16 all round.
// The whole header is the trigger because an expander's header holds a title
// and an icon alone: put controls in the content, and use SettingsExpander when
// the header itself must carry one.
//
// A nil content draws an empty panel. A nil open keeps the expander's own
// state, collapsed at first, for as long as the view that builds it: a rebuild
// starts it collapsed again. Pass a signal to keep it across rebuilds.
func Expander(open *ui.Signal[bool], p ExpanderProps, content func()) ui.Element {
	root := ui.Column().Style(
		s.Width(s.Fill), s.NoShrink(true),
		s.Radius(theme.RadiusSM), s.Overflow(s.Clip),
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
		expanderPanel(parts, p.Direction, content)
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
		s.PaddingStart(expanderPadX), s.PaddingEnd(expanderPadEnd),
		s.Cursor(s.CursorPointer),
	).Group()
	if p.Header != "" {
		tr.Label(p.Header)
	}
	tr.Children(func() {
		if p.Icon != nil {
			ui.Icon(p.Icon).Style(
				s.Width(expanderIconSize), s.Height(expanderIconSize),
				s.TextColor(s.Palette.Text), s.NoShrink(true),
				s.MarginEnd(expanderIconGap),
			)
		}
		if p.Header == "" {
			ui.Box().Style(s.Grow(1))
		} else {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(p.Header).Style(
					s.FontSize(theme.BodySize), s.FixedLineHeight(ControlTextLine),
					s.TextColor(s.Palette.Text), s.SingleLine(true),
				)
			})
		}
		ui.Box().Style(
			s.Width(expanderChevronBox), s.Height(expanderChevronBox),
			s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			s.MarginStart(expanderChevronGap), s.Radius(theme.RadiusSM),
			// WinUI 3 lights the box behind the chevron alone as the pointer
			// moves over the header, not the whole row, so the header is this
			// box's group. The box takes the faintest fill the kit layers, which
			// is WinUI's subtle fill: a hint that the header is one target, not a
			// button within it. WinUI quiets the box further while it is
			// pressed; the faintest fill is already that quiet, so a press does
			// not deepen it. The state switches at once, as WinUI's does, rather
			// than fading.
			s.GroupHover(s.Background(theme.FillSubtle)),
		).Children(func() {
			ui.Icon(Icon("chevron-down")).Style(
				s.Width(expanderChevronGlyph), s.Height(expanderChevronGlyph),
				s.TextColor(s.Palette.Text),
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

// expanderPanel builds the expander's content in the base's panel: the panel
// takes the surface under the header's raised fill, split from it by the
// hairline the header carries in WinUI 3, and pads the content as WinUI does.
// The collapse gives the panel a height while MyGo shows and hides it.
func expanderPanel(parts *ui.CollapsibleParts, dir ExpanderDirection, content func()) {
	if content == nil {
		content = func() {}
	}
	divider := s.BorderWidth(1, 0, 0, 0)
	if dir == ExpanderUp {
		divider = s.BorderWidth(0, 0, 1, 0)
	}
	parts.Panel(func(panel ui.Element) {
		panel.Style(
			s.Width(s.Fill), s.NoShrink(true),
			s.Background(theme.Surface),
			divider, s.BorderColor(theme.BorderHairline),
			s.Padding(expanderContentPad, expanderContentPad, expanderContentPad, expanderContentPad),
			s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)), expanderPanelMotion,
		)
		content()
	})
}

// expanderPanelMotion is WinUI 3's Expander tempo: the panel unfolds over
// 333 ms on the (0,0,0,1) curve and folds away over 167 ms on (1,1,0,1), the
// kit's MotionFast, so opening and closing do not share one speed.
var expanderPanelMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: 333 * time.Millisecond, Ease: EaseEnter},
	ExitDuration: MotionFast,
	ExitEase:     ui.CubicBezier(1, 1, 0, 1),
})
