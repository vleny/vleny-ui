package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// CollapsibleProps is a disclosure's visible text. The zero value is a
// disclosure whose trigger shows no label and no description.
type CollapsibleProps struct {
	// Label is the trigger's line. It also names the disclosure for assistive
	// technology; an empty label leaves the disclosure unnamed.
	Label string
	// Description is the hint under the label. An empty description draws no
	// line. It is visual context only: Label alone names the trigger, and the
	// hint reads as the trigger's description.
	Description string
}

// collapsibleOpenState keys the open state of a disclosure whose caller passed
// no pointer.
type collapsibleOpenState struct{}

// Collapsible is a disclosure: a trigger that MyGo turns into a disclosure for
// assistive technology, with a panel holding the body below it while *open is
// true. A click, Enter or Space toggles it, and the chevron turns from down to
// up as it opens; MyGo owns the behaviour and the panel's height animation, the
// kit owns the trigger row and the panel's indent. A nil body draws an empty
// panel.
//
// A nil open keeps the disclosure's own state, collapsed at first, as
// Accordion does for a section. MyGo's CollapsibleBase dereferences open, so a
// nil pointer is a programming error there; the kit supplies the state instead
// of panicking.
func Collapsible(c *ui.Context, open *bool, p CollapsibleProps, body func()) ui.Element {
	tk := theme.Of(c)
	root := ui.Column(c).FillWidth().Shrink(0).Gap(CollapsiblePanelGap)
	if open == nil {
		open = ui.Local(root, collapsibleOpenState{}, func() bool { return false })
	}
	root.Children(func() {
		// The base attaches its trigger to the current parent as it is
		// created, so it has to be built here: only then are the trigger and
		// the panel it opens both children of root, in that order.
		parts := ui.CollapsibleBase(c, open)
		disclosureTrigger(c, tk, parts, p.Label, p.Description)
		disclosurePanel(c, tk, parts, true, body)
	})
	return root
}

// disclosureTrigger is the trigger row both Collapsible and Accordion use. Row
// lays its children from the leading edge, which is the right in right-to-left
// layouts; the chevron, the last child, therefore lands on the trailing edge
// and changes sides by itself. It is turned about its own centre, and a down
// chevron mirrored across the line still points down, so the angle only
// reverses.
func disclosureTrigger(c *ui.Context, tk *theme.Tokens, parts ui.CollapsibleParts, label, description string) {
	tr := parts.Trigger.FillWidth().AlignItems(ui.Center).
		Gap(CollapsibleGlyphGap).Padding(CollapsiblePadY, CollapsiblePadX).
		Radius(tk.BorderRadiusSM).Cursor(ui.CursorPointer).Label(label).
		Transition(RowTransition)
	if tr.Hovered() {
		tr.Background(tk.FillTertiary)
	}
	tr.Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			ui.Text(c, label).FontSize(tk.FontSize).FixedLineHeight(BodyLine).
				TextColor(tk.TextLabel).SingleLine()
			// The description is context, not the trigger's name.
			if description != "" {
				hint := ui.Text(c, description).FontSize(MetaSize).FixedLineHeight(MetaLine).
					TextColor(tk.TextDescription).SingleLine().AccessHidden(true)
				// Read after the name, as the trigger's description; the hint
				// stays hidden from the tree itself, so it is not read twice.
				tr.DescribedBy(hint)
			}
		})
		ui.Icon(c, Icon("chevron-down")).Size(CollapsibleGlyphSize, CollapsibleGlyphSize).
			Rotate(chevronAngle(parts.Progress(), c.Direction() == ui.RightToLeft)).TextColor(tk.Icon).
			Shrink(0).AccessHidden(true)
	})
}

// disclosurePanel builds the body in the base's panel. guide draws a rule down
// the panel's leading edge: a standalone disclosure carries the indent guide,
// while an accordion's stacked sections already read as one block and leave the
// panel plain, lined up with the header text instead.
func disclosurePanel(c *ui.Context, tk *theme.Tokens, parts ui.CollapsibleParts, guide bool, body func()) {
	if body == nil {
		body = func() {}
	}
	panel := parts.Panel(func() {
		if !guide {
			body()
			return
		}
		ui.Row(c).FillWidth().AlignItems(ui.Stretch).
			Gap(CollapsibleGuideGap).Children(func() {
			ui.Box(c).Width(CollapsibleGuideWidth).Shrink(0).
				Background(tk.BorderSecondary)
			ui.Column(c).Grow(1).MinWidth(0).Children(body)
		})
	})
	if !guide {
		// The guided panel starts the body one step in, past its rule and the
		// gutter; a plain panel pads the same step so its body lines up with
		// the header text's leading edge.
		panel.Padding(0, CollapsiblePadX)
	}
}

// disclosureTurn is the chevron's angle once fully open: it starts down and
// ends up.
const disclosureTurn float32 = 180

// chevronAngle turns the chevron from closed to open with the panel's progress.
// A right-to-left layout turns it the other way, so the two mirror each other;
// both endpoints stay put, since a down chevron turned either way points up.
func chevronAngle(progress float32, rtl bool) float32 {
	if rtl {
		return -disclosureTurn * progress
	}
	return disclosureTurn * progress
}
