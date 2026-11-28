package uikit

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
	// line. It is visual context only: Label alone names the trigger.
	Description string
}

// collapsibleOpenState keys the open state of a disclosure whose caller passed
// no pointer.
type collapsibleOpenState struct{}

// Collapsible is a disclosure: a trigger that MyGo turns into a disclosure for
// assistive technology, with the body below it while *open is true. A click,
// Enter or Space toggles it, and the chevron turns from down to up as it opens;
// MyGo owns the behaviour and the panel's height animation, the kit owns the
// trigger row and the panel's indent. A nil body draws an empty panel.
//
// A nil open keeps the disclosure's own state, expanded at first, as
// Accordion does for a section. MyGo's CollapsibleBase dereferences open, so a
// nil pointer is a programming error there; the kit supplies the state instead
// of panicking.
func Collapsible(c *ui.Context, open *bool, p CollapsibleProps, body func()) ui.Element {
	tk := theme.Of(c)
	root := ui.Column(c).FillWidth().Shrink(0).Gap(CollapsiblePanelGap)
	if open == nil {
		open = ui.Local(root, collapsibleOpenState{}, func() bool { return true })
	}
	parts := ui.CollapsibleBase(c, open)
	root.Children(func() {
		disclosureTrigger(c, tk, parts, p.Label, p.Description)
		disclosurePanel(c, tk, parts, true, body)
	})
	return root
}

// disclosureTrigger is the trigger row both Collapsible and Accordion use.
// Row lays its children from the trailing edge in right-to-left layouts, so the
// chevron changes sides by itself; it is turned about its own centre, and a
// down chevron mirrored across the line still points down, so the angle never
// flips.
func disclosureTrigger(c *ui.Context, tk *theme.Tokens, parts ui.CollapsibleParts, label, description string) {
	tr := parts.Trigger.FillWidth().AlignItems(ui.Center).
		Gap(CollapsibleGlyphGap).Padding(CollapsiblePadY, CollapsiblePadX).
		Radius(tk.BorderRadiusSM).Cursor(ui.CursorPointer).Label(label)
	if tr.Hovered() {
		tr.Background(tk.FillTertiary)
	}
	tr.Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			ui.Text(c, label).FontSize(tk.FontSize).FixedLineHeight(BodyLine).
				TextColor(tk.TextLabel).SingleLine()
			// The description is context, not the trigger's name.
			if description != "" {
				ui.Text(c, description).FontSize(MetaSize).FixedLineHeight(MetaLine).
					TextColor(tk.TextDescription).SingleLine().AccessHidden(true)
			}
		})
		ui.Icon(c, Icon("chevron-down")).Size(CollapsibleGlyphSize, CollapsibleGlyphSize).
			Rotate(chevronAngle(parts.Progress())).TextColor(tk.Icon).
			Shrink(0).AccessHidden(true)
	})
}

// disclosurePanel builds the body in the base's panel. guide draws a rule down
// the panel's leading edge: a standalone disclosure carries the indent guide,
// while an accordion's stacked sections already read as one block and leave the
// panel plain.
func disclosurePanel(c *ui.Context, tk *theme.Tokens, parts ui.CollapsibleParts, guide bool, body func()) {
	if body == nil {
		body = func() {}
	}
	parts.Panel(func() {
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
}

// disclosureTurn is the chevron's angle once fully open: it starts down and
// ends up.
const disclosureTurn float32 = 180

// chevronAngle turns the chevron from closed to open with the panel's progress.
func chevronAngle(progress float32) float32 {
	return disclosureTurn * progress
}
