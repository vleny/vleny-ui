package vlenyui

import (
	s "github.com/egoist/mygo/style"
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
func Collapsible(open *bool, p CollapsibleProps, body func()) ui.Element {
	tk := theme.Of()
	root := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(collapsiblePanelGap))
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if open == nil {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		open = ui.Local(root, collapsibleOpenState{}, func() bool { return false })
	}
	root.Children(func() {
		// The base attaches its trigger to the current parent as it is
		// created, so it has to be built here: only then are the trigger and
		// the panel it opens both children of root, in that order.
		parts := ui.CollapsibleBase(open)
		disclosureTrigger(tk, parts, p.Label, p.Description)
		disclosurePanel(tk, parts, true, body)
	})
	return root
}

// disclosureTrigger is the trigger row both Collapsible and Accordion use. Row
// lays its children from the leading edge, which is the right in right-to-left
// layouts; the chevron, the last child, therefore lands on the trailing edge
// and changes sides by itself. It is turned about its own centre, and a down
// chevron mirrored across the line still points down, so the angle only
// reverses.
func disclosureTrigger(tk *theme.Tokens, parts ui.CollapsibleParts, label, description string) {
	c := ui.Current()
	tr := parts.Trigger.FillWidth().AlignItems(s.Center).
		Gap(collapsibleGlyphGap).Padding(collapsiblePadY, collapsiblePadX).
		Radius(tk.RadiusSM).Cursor(s.CursorPointer).Label(label).
		Transition(RowTransition)
	if tr.Hovered() {
		tr.Background(tk.FillSubtle)
	}
	tr.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			// TODO(mygo 1.0): .FontSize(tk.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(tk.TextLabel) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(tk.FontSize), s.FixedLineHeight(BodyLine), s.TextColor(tk.TextLabel), s.SingleLine(true))
			// The description is context, not the trigger's name.
			if description != "" {
				// TODO(mygo 1.0): .TextColor(tk.TextDescription) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				hint := ui.Text(description).Style(s.FontSize(MetaSize), s.FixedLineHeight(MetaLine), s.TextColor(tk.TextDescription), s.SingleLine(true)).AccessHidden(true)
				// Read after the name, as the trigger's description; the hint
				// stays hidden from the tree itself, so it is not read twice.
				tr.DescribedBy(hint)
			}
		})
		// TODO(mygo 1.0): .TextColor(tk.Icon) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Icon(Icon("chevron-down")).Size(collapsibleGlyphSize, collapsibleGlyphSize).
			Rotate(chevronAngle(parts.Progress(), c.Direction() == ui.RightToLeft)).Style(s.TextColor(tk.Icon), s.NoShrink(true)).AccessHidden(true)
	})
}

// disclosurePanel builds the body in the base's panel. guide draws a rule down
// the panel's leading edge: a standalone disclosure carries the indent guide,
// while an accordion's stacked sections already read as one block and leave the
// panel plain, lined up with the header text instead.
func disclosurePanel(tk *theme.Tokens, parts ui.CollapsibleParts, guide bool, body func()) {
	if body == nil {
		body = func() {}
	}
	panel := parts.Panel(func() {
		if !guide {
			body()
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch), s.Gap(collapsibleGuideGap)).Children(func() {
			// TODO(mygo 1.0): .Background(tk.BorderHairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(collapsibleGuideWidth), s.NoShrink(true), s.Background(tk.BorderHairline))
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(body)
		})
	})
	if !guide {
		// The guided panel starts the body one step in, past its rule and the
		// gutter; a plain panel pads the same step so its body lines up with
		// the header text's leading edge.
		panel.Padding(0, collapsiblePadX)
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
