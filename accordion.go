package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// AccordionItem is one section of an Accordion. The zero value is an expanded
// section without a label whose body draws nothing.
type AccordionItem struct {
	// Label is the section header's line and names the section for assistive
	// technology; an empty label leaves the section unnamed.
	Label string
	// Open is the section's state. A nil pointer keeps the section's own state,
	// expanded at first.
	Open *bool
	// Body builds what shows below the header while the section is open. A nil
	// body draws an empty panel.
	Body func()
}

// Accordion stacks disclosures that open and close independently: each header
// is a disclosure for assistive technology, a click, Enter or Space toggles it,
// and Up, Down, Home and End move the focus between the headers. MyGo owns
// those keys and the panel's height animation; the kit owns the trigger row and
// the panel, shared with Collapsible so the two families cannot drift.
//
// An empty items list draws an empty stack. A nil Open keeps that section's own
// state, expanded at first: MyGo's CollapsibleBase dereferences Open, so the
// kit supplies the state there rather than panicking.
func Accordion(c *ui.Context, items []AccordionItem) ui.Element {
	tk := theme.Of(c)
	acc := ui.AccordionBase(c)
	acc.Root.FillWidth().Shrink(0).Gap(AccordionGap)
	acc.Root.Children(func() {
		for _, it := range items {
			item := ui.Column(c).FillWidth().Shrink(0).Gap(CollapsiblePanelGap)
			open := it.Open
			if open == nil {
				open = ui.Local(item, collapsibleOpenState{}, func() bool { return true })
			}
			parts := acc.Item(open)
			item.Children(func() {
				disclosureTrigger(c, tk, parts, it.Label, "")
				disclosurePanel(c, tk, parts, false, it.Body)
			})
		}
	})
	return acc.Root
}
