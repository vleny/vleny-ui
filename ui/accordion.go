package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// AccordionItem is one section of an Accordion. The zero value is a collapsed
// section without a label whose body draws nothing.
type AccordionItem struct {
	// Label is the section header's line and names the section for assistive
	// technology; an empty label leaves the section unnamed.
	Label string
	// Open is the section's state. A nil pointer keeps the section's own state,
	// collapsed at first.
	Open *bool
	// Key identifies the section among its siblings, as ui.Element.Key does. A
	// section without a key keeps its state by position, so a caller whose list
	// reorders should set one: the kit-held open state of a nil Open otherwise
	// follows the position rather than the section.
	Key any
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
// state, collapsed at first: MyGo's CollapsibleBase dereferences Open, so the
// kit supplies the state there rather than panicking.
func Accordion(items []AccordionItem) ui.Element {
	tk := theme.Of()
	acc := ui.AccordionBase()
	acc.Root.FillWidth().Shrink(0).Gap(accordionGap)
	acc.Root.Children(func() {
		for _, it := range items {
			item := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(collapsiblePanelGap))
			if it.Key != nil {
				item.Key(it.Key)
			}
			item.Children(func() {
				open := it.Open
				if open == nil {
					// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
					open = ui.Local(item, collapsibleOpenState{}, func() bool { return false })
				}
				// The base attaches its header to the current parent as it is
				// created, so it has to be built here: only then are the header
				// and the panel it opens both children of item, in that order.
				parts := acc.Item(open)
				disclosureTrigger(tk, parts, it.Label, "")
				disclosurePanel(tk, parts, false, it.Body)
			})
		}
	})
	return acc.Root
}
