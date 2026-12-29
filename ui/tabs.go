package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TabsProps is a tab strip's state. The zero value is a strip whose tabs are
// all enabled and fixed.
type TabsProps struct {
	// Disabled disables the tab at the same index. A shorter slice leaves the
	// remaining tabs enabled, so a tab added before its entry stays usable.
	Disabled []bool
	// OnClose, when not nil, gives each enabled tab a close button and lets
	// Delete close the tab with the focus. close gets the index of the tab to
	// close: remove its label and rebuild the strip, as a signal read in a
	// Dynamic does. The choice moves to the tab after the one closed, or to
	// the one before it for the last.
	OnClose func(i int)
	// Reorder, when not nil, lets the user drag tabs to other places. move
	// gets the index of the tab dragged and that of the tab it goes before,
	// len(labels) for the end: move the label there and rebuild the strip.
	// The dragged tab becomes the chosen one.
	Reorder func(from, to int)
}

// tabDisabled reports whether the tab at i takes no input. An index outside
// Disabled is enabled, which keeps the zero value free of a length check.
func tabDisabled(p TabsProps, i int) bool {
	return i >= 0 && i < len(p.Disabled) && p.Disabled[i]
}

// Tabs is a strip of tabs showing labels, of which selected is the index of
// the chosen one. A click chooses a tab, as do the arrows, Home and End while
// one has the focus, which follows the choice, past the disabled tabs. MyGo
// owns that behaviour and the accessible tab list; the kit owns the strip's
// box and colors. selected is used as it is: an index outside the labels
// checks no tab. The returned list takes the caller's Label for its accessible
// name; the kit supplies none.
//
// The list is as wide as its tabs: it aligns to the leading edge so a column
// does not stretch it, as Badge does, which would leave the accent rule free
// of the strip's last tab.
func Tabs(selected *ui.Signal[int], labels []string, p TabsProps) ui.Element {
	if selected == nil {
		panic("vlenyui: Tabs needs a non-nil selected signal")
	}
	tabs := ui.TabsBase(selected)
	tabs.OnClose(p.OnClose)
	tabs.Reorder(p.Reorder)
	list := tabs.List.Style(s.Gap(tabsGap), s.Align(s.Center), s.AlignSelf(s.Start))
	parts := make([]ui.Element, len(labels))
	list.Children(func() {
		for i, label := range labels {
			// Tab makes the tabs in order: the first call is 0.
			style := []s.Attr{
				s.Height(InlineHeight), s.PaddingX(tabsPaddingX),
				s.Radius(theme.RadiusSM),
			}
			if p.OnClose != nil {
				style = append(style, s.Gap(tabsCloseGap))
			}
			tab := tabs.Tab().Style(style...)
			if p.Reorder != nil {
				tab = tab.DragStartDistance(dragStartDistance).
					DragLook(tabDragLook(theme.RadiusSM)...)
			}
			// An idle tab hovers on the tertiary fill; the chosen tab's fill is
			// the sliding pill under it, so the two never read alike.
			styleChoicePart(tab, func() bool { return i == selected.Get() }, tabDisabled(p, i), theme.RadiusSM)
			tab.Children(func() {
				ui.Text(label).Style(s.SingleLine(true))
				if p.OnClose != nil && !tabDisabled(p, i) {
					tabsCloseButton(tabs)
				}
			})
			parts[i] = hitRounded(tab, theme.RadiusSM)
		}
	})
	// The accent rule slides under the chosen tab and takes its width. The
	// rule is the only mark, so an idle tab never reads as the chosen one.
	slideChoicePill(list, parts, selected.Get,
		func(pl *ui.Painter, r ui.Rect, x, w float32) {
			pl.Fill(ui.Rect{X: r.X + x, Y: r.Y + r.H - 2, W: w, H: 2},
				theme.Accent, 1)
		})
	return list
}

// tabsCloseButton draws a tab's close mark, as TabsProps.OnClose asks for one:
// a small × that closes the tab it is made in without taking the focus, so Tab
// skips it and assistive technology reads the tab by its label alone. The ×
// stays visible so the target is where it shows, as a browser's tab.
func tabsCloseButton(tabs *ui.TabsParts) {
	b := tabs.CloseButton()
	b.Style(
		s.Width(tabsCloseSize), s.Height(tabsCloseSize),
		s.HitSlop(tabCloseHitSlop),
		s.Radius(theme.RadiusSM), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(theme.TextSecondary),
		s.Hover(s.Background(theme.FillSubtle), s.TextColor(theme.TextPrimary)),
	)
	b.Children(func() {
		ui.Icon(Icon("x")).Style(
			s.Width(tabsCloseGlyph), s.Height(tabsCloseGlyph),
		).AccessHidden(true)
	})
}

// tabDragLook is the look of a tab or dock tab copy following the pointer as
// it drags: an opaque raised card with a hairline edge, the part's corner and
// the overlay shadow, so the copy reads as lifted instead of MyGo's
// translucent default. The attributes are constants merged over the element
// as the copy paints, so its box and its children stay as they were.
func tabDragLook(radius float32) []s.Attr {
	return []s.Attr{
		s.Opacity(1),
		s.Background(theme.SurfaceRaised),
		s.BorderWidth(ruleHeight),
		s.BorderColor(theme.BorderHairline),
		s.Radius(radius),
		theme.Shadow(theme.ElevationOverlay),
	}
}

// styleChoicePart gives a tab or a segment the look the two share: the body
// type, the pointer cursor, the choice text tone, the chosen weight and the
// idle hover fill. chosen reports whether this part is the selected one,
// read as a binding so the tone and weight follow the selection signal. A
// disabled choice keeps the idle tone; the base dims it.
func styleChoicePart(e ui.Element, chosen func() bool, disabled bool, radius float32) ui.Element {
	e.Disabled(disabled).Style(
		s.Align(s.Center),
		s.FontSize(theme.BodySize),
		RowTransition,
		s.TextColor(func() s.Color {
			if chosen() {
				return s.Palette.Text
			}
			return s.Palette.TextMuted
		}),
		s.When(chosen, s.FontWeight(fontWeightMedium)),
		s.Hover(s.TextColor(s.Palette.Text)),
	)
	if !disabled {
		// The chosen part keeps its pill alone, so only an idle part takes
		// the hover fill. The role resolves as the theme paints.
		e.Style(s.When(func() bool { return !chosen() }, s.Hover(s.Background(theme.FillSubtle))))
	}
	return doubleFocusRing(e, radius)
}

// choiceTextColor is a tab or segment label's tone: the chosen one takes the
// body text, an idle one the secondary text, and hovering an enabled one
// brightens it to the body text. A disabled choice keeps the idle tone; the
// base dims it.
func choiceTextColor(on, hovered, disabled bool) s.Color {
	if on {
		return theme.TextPrimary
	}
	if hovered && !disabled {
		return theme.TextPrimary
	}
	return theme.TextSecondary
}
