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

// Collapsible is a disclosure: a trigger that MyGo turns into a disclosure for
// assistive technology, with a panel holding the body below it while open is
// true. A click, Enter or Space toggles it, and the chevron turns from down to
// up as it opens; MyGo owns the behaviour and the panel's height animation, the
// kit owns the trigger row and the panel's indent. A nil body draws an empty
// panel.
//
// A nil open keeps the disclosure's own state, collapsed at first, as
// Accordion does for a section, and for as long as the view that builds it: a
// rebuild starts it collapsed again. MyGo's CollapsibleBase dereferences open,
// so a nil pointer is a programming error there; the kit supplies the state
// instead of panicking.
func Collapsible(open *ui.Signal[bool], p CollapsibleProps, body func()) ui.Element {
	tk := theme.Of()
	root := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(collapsiblePanelGap))
	if open == nil {
		open = ui.NewSignal(false)
	}
	root.Children(func() {
		// The base attaches its trigger to the current parent as it is
		// created, so it has to be built here: only then are the trigger and
		// the panel it opens both children of root, in that order.
		parts := ui.CollapsibleBase(open)
		disclosureTrigger(tk, parts, open, p.Label, p.Description)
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
func disclosureTrigger(tk *theme.Tokens, parts *ui.CollapsibleParts, open *ui.Signal[bool], label, description string) {
	c := ui.Current()
	tr := parts.Trigger.Style(
		s.Width(s.Fill), s.Align(s.Center),
		s.Gap(collapsibleGlyphGap), s.Padding(collapsiblePadY, collapsiblePadX),
		s.Radius(tk.RadiusSM), s.Cursor(s.CursorPointer), RowTransition,
		themed(func(tk *theme.Tokens) s.Attr {
			return s.Of(s.Hover(s.Background(tk.FillSubtle)))
		}),
	).Label(label)
	tr.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(label).Style(
				s.FontSize(tk.FontSize), s.FixedLineHeight(BodyLine),
				s.TextColor(func() s.Color { return theme.Of().TextLabel }),
				s.SingleLine(true),
			)
			// The description is context, not the trigger's name.
			if description != "" {
				hint := ui.Text(description).Style(
					s.FontSize(MetaSize), s.FixedLineHeight(MetaLine),
					s.TextColor(func() s.Color { return theme.Of().TextDescription }),
					s.SingleLine(true),
				).AccessHidden(true)
				// Read after the name, as the trigger's description; the hint
				// stays hidden from the tree itself, so it is not read twice.
				tr.DescribedBy(hint)
			}
		})
		rtl := ui.Untrack(c.Direction) == ui.RightToLeft
		turn := ui.AnimateTo(func() float32 {
			if open.Get() {
				return disclosureTurn
			}
			return 0
		}, ui.Animation{Duration: MotionFast, Ease: EaseOut})
		ui.Icon(Icon("chevron-down")).Style(
			s.Width(collapsibleGlyphSize), s.Height(collapsibleGlyphSize),
			s.Rotate(func() float32 {
				angle := turn.Get()
				if rtl {
					return -angle
				}
				return angle
			}),
			s.TextColor(func() s.Color { return theme.Of().Icon }),
			s.NoShrink(true),
		).AccessHidden(true)
	})
}

// disclosurePanel builds the body in the base's panel. guide draws a rule down
// the panel's leading edge: a standalone disclosure carries the indent guide,
// while an accordion's stacked sections already read as one block and leave the
// panel plain, lined up with the header text instead.
func disclosurePanel(tk *theme.Tokens, parts *ui.CollapsibleParts, guide bool, body func()) {
	if body == nil {
		body = func() {}
	}
	parts.Panel(func(panel ui.Element) {
		panel.Style(s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)), disclosurePanelMotion)
		if !guide {
			// A plain panel pads one step in so its body lines up with the
			// header text's leading edge.
			panel.Style(s.Padding(0, collapsiblePadX))
			body()
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch), s.Gap(collapsibleGuideGap)).Children(func() {
			ui.Box().Style(
				s.Width(collapsibleGuideWidth), s.NoShrink(true),
				s.Background(func() s.Color { return theme.Of().BorderHairline }),
			)
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(body)
		})
	})
}

// disclosurePanelMotion gives the panel its height while MyGo shows and
// hides it, so closing keeps the body until the panel has shrunk. In 1.0
// the base's Panel is a bare Show, which takes the body out at once; the
// kit supplies the collapse the base used to.
var disclosurePanelMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: MotionFast, Ease: EaseOut},
})

// disclosureTurn is the chevron's angle once fully open: it starts down and
// ends up.
const disclosureTurn float32 = 180
