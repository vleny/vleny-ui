package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TeachingTipPlacement is the side of its target a teaching tip hangs on, with
// its tail pointing back at it. TeachingTipAuto starts above the target and
// lets the layout flip the tip to the other side when that side has no room.
type TeachingTipPlacement int

const (
	TeachingTipAuto TeachingTipPlacement = iota
	TeachingTipTop
	TeachingTipBottom
	TeachingTipLeft
	TeachingTipRight
	// The corner placements turn the tip so its body reaches past the
	// target: TopRight hangs above it with the tail near the tip's left
	// edge, LeftTop sits beside it with the tail near the tip's top, and so
	// on, as WinUI 3's do.
	TeachingTipTopRight
	TeachingTipTopLeft
	TeachingTipBottomRight
	TeachingTipBottomLeft
	TeachingTipLeftTop
	TeachingTipLeftBottom
	TeachingTipRightTop
	TeachingTipRightBottom
	// TeachingTipCenter overlaps the target's upper half, tail on the tip's
	// bottom edge pointing at the target's middle.
	TeachingTipCenter
)

// placementKnown folds an unknown placement onto Auto, so a bad integer never
// asks the layout for a side it does not know.
func placementKnown(p TeachingTipPlacement) TeachingTipPlacement {
	if p < TeachingTipAuto || p > TeachingTipCenter {
		return TeachingTipAuto
	}
	return p
}

// belowSide reports whether the placement puts the tip below its target.
func (p TeachingTipPlacement) belowSide() bool {
	switch p {
	case TeachingTipBottom, TeachingTipBottomLeft, TeachingTipBottomRight:
		return true
	}
	return false
}

// onLeft reports a placement on the target's left, whichever corner of the tip
// meets it.
func (p TeachingTipPlacement) onLeft() bool {
	switch p {
	case TeachingTipLeft, TeachingTipLeftTop, TeachingTipLeftBottom:
		return true
	}
	return false
}

// onRight reports a placement on the target's right.
func (p TeachingTipPlacement) onRight() bool {
	switch p {
	case TeachingTipRight, TeachingTipRightTop, TeachingTipRightBottom:
		return true
	}
	return false
}

// TeachingTipProps is a teaching tip's copy, frame and placement. The zero
// value is an untargeted tip with no heading and a body of the caller's.
type TeachingTipProps struct {
	// Title is the tip's heading, drawn semibold. Empty draws no heading.
	Title string
	// Subtitle is the line below the title. Empty draws none.
	Subtitle string
	// Icon is the glyph beside the title and subtitle. Nil draws none.
	Icon *ui.SVG
	// Label names the tip for assistive technology. Empty falls back to
	// Title, then to Subtitle.
	Label string
	// Placement is the side of the target the tip hangs on. Ignored without
	// a target, which always shows untargeted.
	Placement TeachingTipPlacement
	// ActionLabel names the footer's action button. Empty draws none.
	ActionLabel string
	// OnAction runs when the action button is clicked. The action does not
	// close the tip.
	OnAction func()
	// CloseLabel is the footer close button's text. Empty draws no footer
	// button; the tip then closes through its header X, named by CloseTitle.
	CloseLabel string
	// CloseTitle names the header X for assistive technology, and shows as
	// its tooltip. Empty leaves the X unnamed, which a reader cannot
	// announce; pass it whenever the X is the tip's only close button.
	CloseTitle string
	// Width is the tip's width in DIPs. Zero takes teachingTipWidth; the
	// content never makes it wider than teachingTipMaxWidth.
	Width float32
	// HideTail drops the tail while keeping the placement: the tip sits the
	// same distance from its target and points at nothing.
	HideTail bool
	// LightDismiss draws the tip as WinUI 3's light-dismiss tips are: no
	// buttons of its own, any the caller wants in Body. Every tip closes on
	// a press outside it and on Escape, as MyGo's anchored overlays do.
	LightDismiss bool
}

// teachingTipMetrics is a teaching tip's frame: the width bounds, the inset,
// the tail and the gaps between its parts. Every field comes from a token; the
// recipe exists so the layout and a test read one set.
type teachingTipMetrics struct {
	padding, width, maxWidth, maxHeight, minHeight, radius float32
	tailLong, tailShort, tailOverlap, tailEdge, tailCorner float32
	titleGap, sectionGap, footerGap, iconGap, iconSize     float32
	closeSize, closeGlyph, closeReserve, untargetedMargin  float32
}

func teachingTipMetricsOf(tk *theme.Tokens, width float32) teachingTipMetrics {
	if width <= 0 {
		width = teachingTipWidth
	}
	return teachingTipMetrics{
		padding:          teachingTipPadding,
		width:            min(width, teachingTipMaxWidth),
		maxWidth:         teachingTipMaxWidth,
		maxHeight:        teachingTipMaxHeight,
		minHeight:        teachingTipMinHeight,
		radius:           tk.RadiusLG,
		tailLong:         teachingTipTailLong,
		tailShort:        teachingTipTailShort,
		tailOverlap:      teachingTipTailOverlap,
		tailEdge:         teachingTipTailEdge,
		tailCorner:       teachingTipTailCorner,
		titleGap:         teachingTipTitleGap,
		sectionGap:       teachingTipSectionGap,
		footerGap:        teachingTipFooterGap,
		iconGap:          teachingTipIconGap,
		iconSize:         teachingTipIconSize,
		closeSize:        teachingTipCloseSize,
		closeGlyph:       teachingTipCloseGlyph,
		closeReserve:     teachingTipCloseReserve,
		untargetedMargin: teachingTipUntargetedMargin,
	}
}

// tailGap is how far the panel's edge stays from the target so the tail, drawn
// from just inside that edge, reaches it.
func (m teachingTipMetrics) tailGap() float32 { return m.tailShort - m.tailOverlap }

// TeachingTip shows a teaching tip while *open is true: a raised panel with a
// heading, a subtitle and the caller's body, its tail pointing at target, and
// the header X or the footer buttons WinUI 3 picks.
//
// MyGo owns the overlay: a press outside the tip or on Escape sets *open to
// false, which Dismissed reports, as with ui.PopoverBase. A nil target draws
// the tip untargeted, centred above the window's bottom edge and without a
// tail. A nil open pointer panics.
func TeachingTip(target ui.Element, open *bool, p TeachingTipProps, body func()) ui.Element {
	if open == nil {
		panic("vlenyui: TeachingTip needs a non-nil open pointer")
	}
	tk := theme.Of()
	m := teachingTipMetricsOf(tk, p.Width)
	if !target.Valid() {
		return untargetedTeachingTip(open, p, m, tk, body)
	}
	return targetedTeachingTip(target, open, p, m, tk, body)
}

// targetedTeachingTip builds the tip MyGo hangs off target and draws the tail
// inside the panel, so the tail turns with the panel's own flip.
func targetedTeachingTip(target ui.Element, open *bool, p TeachingTipProps, m teachingTipMetrics, tk *theme.Tokens, body func()) ui.Element {
	placement := placementKnown(p.Placement)
	at, self, offX, offY := tipAttach(placement, m)
	panel := ui.PopoverBase(target, open, func(panel ui.Element) {
		panel.AttachTo(target, at, self).AttachedOrigin()
		if offX != 0 {
			panel.Left(offX)
		}
		if offY != 0 {
			panel.Top(offY)
		}
		panel.Margin(tipGapMargin(placement, m))
		styleTeachingTip(panel, open, p, m, tk)
		if !p.HideTail {
			drawTail(panel, target, tk, m)
		}
		teachingTipContent(panel, open, p, m, tk, body)
	})
	return panel
}

// untargetedTeachingTip builds the tip with no target: WinUI 3 centres such a
// tip above the window's bottom edge. It hangs from an invisible point there,
// so MyGo still places it and still closes it, and it draws no tail.
func untargetedTeachingTip(open *bool, p TeachingTipProps, m teachingTipMetrics, tk *theme.Tokens, body func()) ui.Element {
	if !*open {
		return ui.Element{}
	}
	var panel ui.Element
	ui.Overlay(func() {
		anchor := ui.Box().Style(s.Position(s.Absolute), s.Left(s.Percent(50)), s.Top(s.Percent(100)))
		panel = ui.PopoverBase(anchor, open, func(panel ui.Element) {
			panel.AttachTo(anchor, s.AnchorBottom, s.AnchorTop).AttachedOrigin().
				Margin(m.untargetedMargin, 0, 0, 0)
			styleTeachingTip(panel, open, p, m, tk)
			teachingTipContent(panel, open, p, m, tk, body)
		})
	})
	return panel
}

// tipAttach maps a placement onto the anchors AttachTo puts together, with the
// slide the corner placements need to keep their tail at the target's centre.
// Corner offsets along the panel's width are known here; along its height they
// are anchored through the panel's own corner instead, so no measurement of
// the content is needed.
func tipAttach(p TeachingTipPlacement, m teachingTipMetrics) (at, self s.Anchor, offX, offY float32) {
	slide := m.width/2 - m.tailCorner
	switch p {
	case TeachingTipBottom:
		return s.AnchorBottom, s.AnchorTop, 0, 0
	case TeachingTipLeft:
		return s.AnchorLeft, s.AnchorRight, 0, 0
	case TeachingTipRight:
		return s.AnchorRight, s.AnchorLeft, 0, 0
	case TeachingTipTopRight:
		return s.AnchorTop, s.AnchorBottom, slide, 0
	case TeachingTipTopLeft:
		return s.AnchorTop, s.AnchorBottom, -slide, 0
	case TeachingTipBottomRight:
		return s.AnchorBottom, s.AnchorTop, slide, 0
	case TeachingTipBottomLeft:
		return s.AnchorBottom, s.AnchorTop, -slide, 0
	case TeachingTipLeftTop:
		return s.AnchorLeft, s.AnchorBottomRight, 0, m.tailCorner
	case TeachingTipLeftBottom:
		return s.AnchorLeft, s.AnchorTopRight, 0, -m.tailCorner
	case TeachingTipRightTop:
		return s.AnchorRight, s.AnchorBottomLeft, 0, m.tailCorner
	case TeachingTipRightBottom:
		return s.AnchorRight, s.AnchorTopLeft, 0, -m.tailCorner
	case TeachingTipCenter:
		return s.AnchorCenter, s.AnchorBottom, 0, 0
	}
	return s.AnchorTop, s.AnchorBottom, 0, 0
}

// tipGapMargin is the room the tail spans between the panel and the target,
// on the side the placement leaves towards it. Center keeps none: its tail
// points at the target's middle.
func tipGapMargin(p TeachingTipPlacement, m teachingTipMetrics) (top, right, bottom, left float32) {
	gap := m.tailGap()
	switch {
	case p == TeachingTipCenter:
		return 0, 0, 0, 0
	case p.belowSide():
		return gap, 0, 0, 0
	case p.onLeft():
		return 0, gap, 0, 0
	case p.onRight():
		return 0, 0, 0, gap
	}
	return 0, 0, gap, 0
}

// styleTeachingTip gives the panel the raised surface of the kit's overlays.
// The entry reads the panel's attachment, so a tip enters from the side of
// its target whichever placement or flip it lands on.
func styleTeachingTip(panel ui.Element, open *bool, p TeachingTipProps, m teachingTipMetrics, tk *theme.Tokens) {
	// The key keeps the panel's identity across frames. Set after
	// PopoverBase returns it is too late: the press outside reads the
	// state the build made, and without a stable one the tip would never
	// close on a press outside it.
	panel.Key(open).Width(m.width).MaxWidth(m.maxWidth).MaxHeight(m.maxHeight).MinHeight(m.minHeight).
		Radius(m.radius).Background(tk.SurfaceRaised).Border(1, tk.BorderHairline).
		TextColor(tk.TextPrimary).Column()
	tk.Elevate(panel, theme.ElevationOverlay)
	x, y := anchoredEntry(panel)
	panel.Transition(overlayEnter(x, y))
	tipName(panel, p)
}

// tipName names the panel for a reader from the caller's Label, else its
// heading, else its subtitle. RolePopup does not take its name from what it
// holds, so without one a reader would announce an unnamed popup.
func tipName(panel ui.Element, p TeachingTipProps) {
	name := p.Label
	if name == "" {
		name = p.Title
	}
	if name == "" {
		name = p.Subtitle
	}
	if name != "" {
		panel.Label(name)
	}
}

// teachingTipContent lays the tip out: the icon and titles, the caller's body
// and the buttons WinUI 3 picks for the caller's labels. The panel is already
// a column with its surface, its corner and its shadow.
func teachingTipContent(panel ui.Element, open *bool, p TeachingTipProps, m teachingTipMetrics, tk *theme.Tokens, body func()) {
	headerX := headerCloseButton(p)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if headerX {
		panel.Children(func() {
			close := StyleActionIcon(ui.ButtonBase(), Icon("x"), ActionIconProps{
				Size:      Small,
				GlyphSize: m.closeGlyph,
				BlockSize: m.closeSize,
				Title:     p.CloseTitle,
			}).Style(s.Position(s.Absolute), s.Top(0), s.Right(0))
			close.OnClick(func() {
				closeTeachingTip(open)
			})
		})
	}
	panel.Children(func() {
		// TODO(mygo 1.0): .Margin(m.padding) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Margin(m.padding)).Children(func() {
			teachingTipHeader(p, m, tk, headerX)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if body != nil {
				// TODO(mygo 1.0): .Margin(m.sectionGap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Shrink(1), s.Margin(m.sectionGap, 0, 0, 0)).Children(body)
			}
			if p.ActionLabel != "" || p.CloseLabel != "" {
				// TODO(mygo 1.0): .Gap(m.footerGap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Margin(m.sectionGap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(m.footerGap), s.Margin(m.sectionGap, 0, 0, 0)).Children(func() {
					if p.ActionLabel != "" {
						action := StyleButton(ui.ButtonBase(), p.ActionLabel, ButtonProps{
							Variant: Primary,
							Size:    Middle,
						}).Style(s.Grow(1))
						// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
						if action.Clicked() && p.OnAction != nil {
							p.OnAction()
						}
					}
					if p.CloseLabel != "" {
						close := StyleButton(ui.ButtonBase(), p.CloseLabel, ButtonProps{
							Variant: Default,
							Size:    Middle,
						}).Style(s.Grow(1))
						close.OnClick(func() {
							closeTeachingTip(open)
						})
					}
				})
			}
		})
	})
}

// teachingTipHeader draws the icon beside the title and subtitle, keeping the
// titles clear of the header X.
func teachingTipHeader(p TeachingTipProps, m teachingTipMetrics, tk *theme.Tokens, headerX bool) {
	if p.Icon == nil && p.Title == "" && p.Subtitle == "" {
		return
	}
	// TODO(mygo 1.0): .Gap(m.iconGap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(m.iconGap), s.Align(s.Start))
	if p.Icon != nil {
		row.Children(func() {
			// TODO(mygo 1.0): .FontSize(m.iconSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(p.Icon).Style(s.FontSize(m.iconSize), s.TextColor(tk.TextPrimary), s.NoShrink(true))
		})
	}
	row.Children(func() {
		// TODO(mygo 1.0): .Gap(m.titleGap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		titles := ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(m.titleGap))
		if headerX {
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			titles.Margin(0, m.closeReserve, 0, 0)
		}
		titles.Children(func() {
			if p.Title != "" {
				// TODO(mygo 1.0): .FontSize(tk.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(p.Title).Style(s.FontSize(tk.FontSize), s.FontWeight(s.Weight(
					FontWeightSemibold)), s.TextColor(tk.TextPrimary))
			}
			if p.Subtitle != "" {
				// TODO(mygo 1.0): .FontSize(tk.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(p.Subtitle).Style(s.FontSize(tk.FontSize), s.TextColor(tk.TextPrimary))
			}
		})
	})
}

// headerCloseButton reports whether the header X draws. WinUI 3 puts the close
// on the header while the tip has no footer close button and is not light
// dismiss, and in the footer otherwise.
func headerCloseButton(p TeachingTipProps) bool {
	return p.CloseLabel == "" && !p.LightDismiss
}

// closeTeachingTip closes the tip a close button belongs to.
func closeTeachingTip(open *bool) {
	c := ui.Current()
	*open = false
	// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
	c.Invalidate()
}

// drawTail paints the tail on the panel's edge facing the target: a filled
// triangle in the surface colour, its base one DIP inside the edge so the
// panel's hairline does not cross it, and its two slanted sides stroked with
// that hairline.
//
// The edge comes from the anchors the layout gave the panel, which is how the
// tail follows a flip, and the target's centre from its box. Both are read
// while the tip is built, from that frame's layout: Draw runs in a later
// pass, where the elements this closure would touch are past their pass.
func drawTail(panel ui.Element, target ui.Element, tk *theme.Tokens, m teachingTipMetrics) {
	_, self := panel.AttachedAnchors()
	side := tailSideOf(self)
	if side == tailNone {
		return
	}
	tb := target.LayoutBounds()
	pointX, pointY := tb.X+tb.W/2, tb.Y+tb.H/2
	panel.Draw(func(p *ui.Painter, r ui.Rect) {
		half := m.tailLong / 2
		out := m.tailShort - m.tailOverlap
		var x0, y0, x1, y1, tipX, tipY float32
		switch side {
		case tailBottom:
			cx := tailAlong(r.X, r.W, pointX, m)
			y0 = r.Y + r.H - m.tailOverlap
			x0, x1 = cx-half, cx+half
			y1, tipX, tipY = y0, cx, r.Y+r.H+out
		case tailTop:
			cx := tailAlong(r.X, r.W, pointX, m)
			y0 = r.Y + m.tailOverlap
			x0, x1 = cx-half, cx+half
			y1, tipX, tipY = y0, cx, r.Y-out
		case tailRight:
			cy := tailAlong(r.Y, r.H, pointY, m)
			x0 = r.X + r.W - m.tailOverlap
			y0, y1 = cy-half, cy+half
			x1, tipX, tipY = x0, r.X+r.W+out, cy
		case tailLeft:
			cy := tailAlong(r.Y, r.H, pointY, m)
			x0 = r.X + m.tailOverlap
			y0, y1 = cy-half, cy+half
			x1, tipX, tipY = x0, r.X-out, cy
		}
		var fill ui.Path
		fill.MoveTo(x0, y0).LineTo(x1, y1).LineTo(tipX, tipY).Close()
		p.FillPath(&fill, tk.SurfaceRaised)
		var edge ui.Path
		edge.MoveTo(x0, y0).LineTo(tipX, tipY).LineTo(x1, y1)
		p.StrokePath(&edge, 1, tk.BorderHairline)
	})
}

// tailAlong keeps the tail's centre on point, measured along an edge that
// starts at origin and is length long, and clear of both of its ends.
func tailAlong(origin, length, point float32, m teachingTipMetrics) float32 {
	low := origin + m.tailEdge + m.tailLong/2
	high := origin + length - m.tailEdge - m.tailLong/2
	if low > high {
		return origin + length/2
	}
	return min(max(point, low), high)
}

// tailSide is the edge of the tip its tail leaves from.
type tailSide int

const (
	tailNone tailSide = iota
	tailTop
	tailBottom
	tailLeft
	tailRight
)

// tailSideOf reads the edge from the point of the tip the layout put on the
// target: the tip's bottom is against the target, so the tail leaves from the
// bottom, and so on. A flipped tip reports the side it flipped to.
func tailSideOf(self s.Anchor) tailSide {
	switch self {
	case s.AnchorTop, s.AnchorTopLeft, s.AnchorTopRight,
		s.AnchorTopStart, s.AnchorTopEnd:
		return tailTop
	case s.AnchorBottom, s.AnchorBottomLeft, s.AnchorBottomRight,
		s.AnchorBottomStart, s.AnchorBottomEnd, s.AnchorCenter:
		return tailBottom
	case s.AnchorLeft, s.AnchorStart:
		return tailLeft
	case s.AnchorRight, s.AnchorEnd:
		return tailRight
	}
	return tailNone
}
