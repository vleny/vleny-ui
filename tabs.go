package uikit

import (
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

// Tabs is a strip of tabs showing labels, of which *selected is the index of
// the chosen one. A click chooses a tab, as do the arrows, Home and End while
// one has the focus, which follows the choice, past the disabled tabs. MyGo
// owns that behaviour and the accessible tab list; the kit owns the strip's
// box and colors. The base clamps *selected into the labels when the strip is
// not empty. The returned list takes the caller's Label for its accessible
// name; the kit supplies none.
func Tabs(c *ui.Context, selected *int, labels []string, p TabsProps) ui.Element {
	if selected == nil {
		panic("uikit: Tabs needs a non-nil selected pointer")
	}
	tk := theme.Of(c)
	tabs := ui.TabsBase(c, selected, len(labels))
	list := tabs.List.Gap(TabsGap).AlignItems(ui.Center)
	list.Children(func() {
		for i, label := range labels {
			on := i == *selected
			disabled := tabDisabled(p, i)
			tab := tabs.Tab(i)
			tab.Height(InlineHeight).PaddingX(TabsPaddingX).
				Radius(tk.BorderRadiusSM).AlignItems(ui.Center).
				FontSize(tk.FontSize).Cursor(ui.CursorPointer).
				TextColor(choiceTextColor(tk, on, tab.Hovered(), disabled)).
				Disabled(disabled)
			if on {
				tab.Background(tk.FillSecondary).FontWeight(500)
			} else if tab.Hovered() && !disabled {
				// The chosen tab owns FillSecondary; an idle tab hovers on the
				// tertiary fill so the two states never read alike.
				tab.Background(tk.FillTertiary)
			}
			tab.Children(func() { ui.Text(c, label).SingleLine() })
		}
	})
	return list
}

// choiceTextColor is a tab or segment label's tone: the chosen one takes the
// body text, an idle one the secondary text, and hovering an enabled one
// brightens it to the body text. A disabled choice keeps the idle tone; the
// base dims it.
func choiceTextColor(tk *theme.Tokens, on, hovered, disabled bool) ui.Color {
	if on {
		return tk.Text
	}
	if hovered && !disabled {
		return tk.Text
	}
	return tk.TextSecondary
}
