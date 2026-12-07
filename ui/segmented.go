package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Segmented is a segmented control showing labels, of which selected is the
// index of the chosen segment, as a switch between views. A click chooses a
// segment, as do the arrows while it has the focus. MyGo owns that behaviour,
// the focus and the accessible radio group; the kit owns the track's box and
// the segments' surfaces. An empty labels list draws an empty track. The
// returned track takes the caller's Label for its accessible name; the kit
// supplies none.
//
// The track is as wide as its segments: it aligns to the leading edge so a
// column does not stretch it, as Badge does, since a stretched track would
// leave its wash running past the last segment. Style the returned element
// with s.Width(s.Fill) to take the parent's width.
func Segmented(selected *ui.Signal[int], labels []string) ui.Element {
	if selected == nil {
		panic("vlenyui: Segmented needs a non-nil selected signal")
	}
	tk := theme.Of()
	parts := ui.SegmentedBase(selected)
	track := parts.Group.Style(
		s.Height(InlineHeight), s.Padding(segmentedPadding), s.Gap(segmentedGap),
		s.Radius(tk.RadiusSM), s.Align(s.Center), s.AlignSelf(s.Start),
		themed(func(tk *theme.Tokens) s.Attr {
			return s.Of(s.Background(tk.FillSubtle))
		}),
	)
	segmentHeight := InlineHeight - 2*segmentedPadding
	// The segment's corner stays concentric with the track's, whatever the
	// track radius becomes.
	segmentRadius := max(tk.RadiusSM-segmentedPadding, 0)
	segments := make([]ui.Element, len(labels))
	track.Children(func() {
		for i, label := range labels {
			// Segment makes the segments in order: the first call is 0.
			seg := parts.Segment().Style(
				s.Height(segmentHeight), s.PaddingX(segmentedSegmentPadX),
				s.Radius(segmentRadius),
			)
			styleChoicePart(seg, func() bool { return i == selected.Get() }, false)
			seg.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
			segments[i] = seg
		}
	})
	// The pill slides under the chosen segment and takes its width, inside the
	// track's padding. The track is the subtle wash and the pill the control
	// fill, so the chosen segment reads as a raised tab as on Windows 11. The
	// pill paints at the chosen segment's box from the first frame, before
	// layout reports the boxes it seeds its travel from.
	slideChoicePill(track, segments, selected.Get,
		func(pl *ui.Painter, r ui.Rect, x, w float32) {
			pl.Fill(ui.Rect{
				X: r.X + x, Y: r.Y + segmentedPadding,
				W: w, H: segmentHeight,
			}, theme.Of().ControlFill, segmentRadius)
		})
	return track
}
