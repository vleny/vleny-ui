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
// disclosure, expanded while open. MyGo owns the disclosure; the kit owns the
// card surface, the header row, the chevron's turn and the panel's motion.
//
// The header sits on the raised card fill and the panel on the surface below
// it, split by a hairline, as WinUI 3's Expander splits its two backgrounds;
// the card takes WinUI's small corner. The header is 48 high, pads 16 from the
// leading edge and leaves 8 after its chevron, and the panel pads 16 all round.
// Opening and closing play WinUI 3's tempo: the panel unfolds over 333 ms and
// folds over 167 ms while its content slides home from a panel's height out of
// its place, and the chevron turns as the panel arrives. The whole header is
// the trigger because an expander's header holds a title and an icon alone: put
// controls in the content, and use SettingsExpander when the header itself must
// carry one.
//
// A nil content draws an empty panel. A nil open keeps the expander's own
// state, collapsed at first, for as long as the view that builds it: a rebuild
// starts it collapsed again. Pass a signal to keep it across rebuilds.
func Expander(open *ui.Signal[bool], p ExpanderProps, content func()) ui.Element {
	root := ui.Column().Style(
		s.Width(s.Fill), s.NoShrink(true), s.MinWidth(expanderMinWidth),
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
		expanderPanel(open, p.Direction, content)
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
			// WinUI 3 lights this box alone as the pointer crosses the header, and
			// switches the fill at once rather than fading: the secondary subtle
			// fill on hover and, quieter still, the tertiary one while held. The
			// kit's Fill and FillSubtle are those two steps.
			s.GroupHover(s.Background(theme.Fill)),
			s.GroupPressed(s.Background(theme.FillSubtle)),
		).Children(func() {
			ui.Icon(Icon("chevron-down")).Style(
				s.Width(expanderChevronGlyph), s.Height(expanderChevronGlyph),
				s.TextColor(s.Palette.Text),
				s.Rotate(func() float32 { return expanderChevronTurn(open.Get(), p.Direction, rtl) }),
				expanderChevronMotion,
			).AccessHidden(true)
		})
	})
	expanderHeaderFocus(tr)
}

// expanderChevronMotion turns the chevron as WinUI 3's AnimatedIcon marker
// does: the glyph holds while the panel starts to unfold, then turns over 167
// ms on (0.167, 0.167, 0, 1), so the turn lands as the panel arrives rather
// than leading it.
var expanderChevronMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: MotionFast, Delay: MotionFast, Ease: ui.CubicBezier(0.167, 0.167, 0, 1)},
	Pose:      true,
})

// expanderHeaderFocus gives the header WinUI 3's focus rect: two strokes drawn
// just inside the header, a strong one outside a canvas-toned one. It sits
// inside because the header runs to the card's edge, where an outer ring would
// be clipped away.
func expanderHeaderFocus(tr ui.Element) {
	tr.FocusRing(false)
	tr.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !tr.FocusVisible() {
			return
		}
		tk := theme.OfPainter(p)
		w := tk.FocusRingWidth
		if w <= 0 {
			w = 2
		}
		p.Border(r, tk.TextPrimary, w, theme.RadiusSM)
		inner := ui.Rect{X: r.X + w, Y: r.Y + w, W: max(r.W-2*w, 0), H: max(r.H-2*w, 0)}
		p.Border(inner, tk.Canvas, 1, max(theme.RadiusSM-w, 0))
	})
	ui.Effect(func() {
		tr.FocusVisible()
		tr.Repaint()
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

// expanderPanel builds the expander's content under the header: the panel takes
// the surface under the header's raised fill, split from it by the hairline the
// header carries in WinUI 3, and pads the content as WinUI does. It is mounted
// inside a clip box of its own, so the panel can travel into hiding under the
// header while that box keeps its place, as WinUI's content clip holds still
// around its ExpanderContent.
//
// The motion is WinUI 3's: the box opens and closes by Collapse while the panel
// itself rides a RenderTransform, so the content comes down from a panel's
// height above its place (up: from below) and leaves the same way, at the tempo
// the box unfolds and folds on.
func expanderPanel(open *ui.Signal[bool], dir ExpanderDirection, content func()) {
	if content == nil {
		content = func() {}
	}
	divider := s.BorderWidth(1, 0, 0, 0)
	if dir == ExpanderUp {
		divider = s.BorderWidth(0, 0, 1, 0)
	}
	// A downward expander's content comes from above its place, an upward one's
	// from below: NegativeContentHeight and ContentHeight in WinUI's template.
	from := float32(-100)
	if dir == ExpanderUp {
		from = 100
	}
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Overflow(s.Clip)).Children(func() {
		ui.Show(open, func() {
			panel := ui.Column().Style(
				s.Width(s.Fill), s.NoShrink(true),
				s.Background(theme.Surface),
				divider, s.BorderColor(theme.BorderHairline),
				s.Padding(expanderContentPad, expanderContentPad, expanderContentPad, expanderContentPad),
				s.Enter(s.Collapse(true), s.TranslatePercent(0, from)),
				s.Exit(s.Collapse(true), s.TranslatePercent(0, from)),
				expanderPanelMotion,
			)
			panel.Children(content)
		})
	})
}

// expanderPanelMotion is WinUI 3's Expander tempo: the panel unfolds over
// 333 ms on the (0,0,0,1) curve and folds away over 167 ms on (1,1,0,1), the
// kit's MotionFast, so opening and closing do not share one speed. Pose joins
// the room's Collapse, which a transition always carries, so the same tempo
// moves the panel down (or up) out of its place and back.
var expanderPanelMotion = ui.Animate(&ui.Transition{
	Animation:    ui.Animation{Duration: 333 * time.Millisecond, Ease: EaseEnter},
	ExitDuration: MotionFast,
	ExitEase:     ui.CubicBezier(1, 1, 0, 1),
	Pose:         true,
})
