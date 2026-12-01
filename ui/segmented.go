package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Segmented is a segmented control showing labels, of which *selected is the
// index of the chosen segment, as a switch between views. A click chooses a
// segment, as do the arrows while it has the focus. MyGo owns that behaviour,
// the focus and the accessible radio group; the kit owns the track's box and
// the segments' surfaces. An empty labels list draws an empty track. The
// returned track takes the caller's Label for its accessible name; the kit
// supplies none.
//
// The track is as wide as its segments: it aligns to the leading edge so a
// column does not stretch it, as Badge does, since a stretched track would
// leave its wash running past the last segment. FillEqually on the returned
// element takes the parent's width and shares it among the segments.
func Segmented(c *ui.Context, selected *int, labels []string) ui.Element {
	if selected == nil {
		panic("vlenyui: Segmented needs a non-nil selected pointer")
	}
	tk := theme.Of(c)
	parts := ui.SegmentedBase(c, selected, len(labels))
	track := parts.Track.Height(InlineHeight).
		Padding(SegmentedPadding).Gap(SegmentedGap).
		Radius(tk.RadiusSM).Background(tk.FillSubtle).
		AlignItems(ui.Center).AlignSelf(ui.Start)
	segmentHeight := InlineHeight - 2*SegmentedPadding
	// The segment's corner stays concentric with the track's, whatever the
	// track radius becomes.
	segmentRadius := max(tk.RadiusSM-SegmentedPadding, 0)
	segments := make([]ui.Element, len(labels))
	track.Children(func() {
		for i, label := range labels {
			on := i == *selected
			seg := parts.Segment(i)
			seg.Height(segmentHeight).PaddingX(SegmentedSegmentPadX).
				Radius(segmentRadius)
			styleStripChoice(seg, tk, on, seg.Hovered(), false)
			seg.Children(func() { ui.Text(c, label).SingleLine() })
			segments[i] = seg
		}
	})
	// The pill slides under the chosen segment and takes its width, inside the
	// track's padding. The track is the subtle wash and the pill the control
	// fill, so the chosen segment reads as a raised tab as on Windows 11.
	// Before any layout box is known, the chosen segment keeps its own fill
	// for one frame.
	slideChoicePill(track, segments, *selected, tk.ControlFill,
		func(pl *ui.Painter, r ui.Rect, x, w float32) {
			pl.Fill(ui.Rect{
				X: r.X + x, Y: r.Y + SegmentedPadding,
				W: w, H: segmentHeight,
			}, tk.ControlFill, segmentRadius)
		})
	return track
}
