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
	// collapsed at first. That state lives as long as the view that builds the
	// accordion: a rebuild starts it collapsed again. Pass a signal to keep it
	// across rebuilds.
	Open *ui.Signal[bool]
	// Key identifies the section among its siblings, as ui.Element.Key does.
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
// state, collapsed at first, for as long as the view that builds the accordion:
// MyGo's CollapsibleBase dereferences Open, so the kit supplies the state there
// rather than panicking, and a rebuild starts it collapsed again. Pass a signal
// to keep it across rebuilds.
func Accordion(items []AccordionItem) ui.Element {
	tk := theme.Of()
	acc := ui.AccordionBase()
	acc.Root.Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(accordionGap))
	acc.Root.Children(func() {
		for _, it := range items {
			item := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(collapsiblePanelGap))
			if it.Key != nil {
				item.Key(it.Key)
			}
			item.Children(func() {
				open := it.Open
				if open == nil {
					open = ui.NewSignal(false)
				}
				// The base attaches its header to the current parent as it is
				// created, so it has to be built here: only then are the header
				// and the panel it opens both children of item, in that order.
				parts := acc.Item(open)
				disclosureTrigger(tk, parts, open, it.Label, "")
				disclosurePanel(tk, parts, false, it.Body)
			})
		}
	})
	return acc.Root
}
