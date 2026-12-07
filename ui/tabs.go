package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TabsProps is a tab strip's state. The zero value is a strip whose tabs are
// all enabled.
type TabsProps struct {
	// Disabled disables the tab at the same index. A shorter slice leaves the
	// remaining tabs enabled, so a tab added before its entry stays usable.
	Disabled []bool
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
// box and colors. The base clamps selected into the labels when the strip is
// not empty. The returned list takes the caller's Label for its accessible
// name; the kit supplies none.
//
// The list is as wide as its tabs: it aligns to the leading edge so a column
// does not stretch it, as Badge does, which would leave the accent rule free
// of the strip's last tab.
func Tabs(selected *ui.Signal[int], labels []string, p TabsProps) ui.Element {
	if selected == nil {
		panic("vlenyui: Tabs needs a non-nil selected signal")
	}
	tk := theme.Of()
	tabs := ui.TabsBase(selected)
	list := tabs.List.Style(s.Gap(tabsGap), s.Align(s.Center), s.AlignSelf(s.Start))
	parts := make([]ui.Element, len(labels))
	list.Children(func() {
		for i, label := range labels {
			// Tab makes the tabs in order: the first call is 0.
			tab := tabs.Tab().Style(
				s.Height(InlineHeight), s.PaddingX(tabsPaddingX),
				s.Radius(tk.RadiusSM),
			)
			// An idle tab hovers on the tertiary fill; the chosen tab's fill is
			// the sliding pill under it, so the two never read alike.
			styleChoicePart(tab, func() bool { return i == selected.Get() }, tabDisabled(p, i))
			tab.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
			parts[i] = tab
		}
	})
	// The accent rule slides under the chosen tab and takes its width. The
	// rule is the only mark, so an idle tab never reads as the chosen one.
	slideChoicePill(list, parts, selected.Get, s.Transparent,
		func(pl *ui.Painter, r ui.Rect, x, w float32) {
			pl.Fill(ui.Rect{X: r.X + x, Y: r.Y + r.H - 2, W: w, H: 2},
				theme.Of().Accent, 1)
		})
	return list
}

// styleChoicePart gives a tab or a segment the look the two share: the body
// type, the pointer cursor, the choice text tone, the chosen weight and the
// idle hover fill. chosen reports whether this part is the selected one,
// read as a binding so the tone and weight follow the selection signal. A
// disabled choice keeps the idle tone; the base dims it.
func styleChoicePart(e ui.Element, chosen func() bool, disabled bool) ui.Element {
	e.Disabled(disabled).Style(
		s.Align(s.Center),
		s.FontSize(func() float32 { return theme.Of().FontSize }),
		s.Cursor(s.CursorPointer),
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
		// the hover fill; the binding reads the choice and the theme.
		e.Style(themed(func(tk *theme.Tokens) s.Attr {
			if chosen() {
				return s.Attr{}
			}
			return s.Of(s.Hover(s.Background(tk.FillSubtle)))
		}))
	}
	return e
}

// choiceTextColor is a tab or segment label's tone: the chosen one takes the
// body text, an idle one the secondary text, and hovering an enabled one
// brightens it to the body text. A disabled choice keeps the idle tone; the
// base dims it.
func choiceTextColor(tk *theme.Tokens, on, hovered, disabled bool) s.Color {
	if on {
		return tk.TextPrimary
	}
	if hovered && !disabled {
		return tk.TextPrimary
	}
	return tk.TextSecondary
}
