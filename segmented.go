package uikit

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
func Segmented(c *ui.Context, selected *int, labels []string) ui.Element {
	if selected == nil {
		panic("uikit: Segmented needs a non-nil selected pointer")
	}
	tk := theme.Of(c)
	parts := ui.SegmentedBase(c, selected, len(labels))
	track := parts.Track.Height(InlineHeight).
		Padding(SegmentedPadding).Gap(SegmentedGap).
		Radius(tk.BorderRadiusSM).Background(tk.BgContainer).
		AlignItems(ui.Center)
	segmentHeight := InlineHeight - 2*SegmentedPadding
	// The segment's corner stays concentric with the track's, whatever the
	// track radius becomes.
	segmentRadius := max(tk.BorderRadiusSM-SegmentedPadding, 0)
	segments := make([]ui.Element, len(labels))
	track.Children(func() {
		for i, label := range labels {
			on := i == *selected
			seg := parts.Segment(i)
			seg.Height(segmentHeight).PaddingX(SegmentedSegmentPadX).
				Radius(segmentRadius).AlignItems(ui.Center).
				FontSize(tk.FontSize).Cursor(ui.CursorPointer).
				TextColor(choiceTextColor(tk, on, seg.Hovered(), false))
			if on {
				seg.FontWeight(FontWeightMedium)
			} else if seg.Hovered() {
				seg.Background(tk.FillTertiary)
			}
			seg.Children(func() { ui.Text(c, label).SingleLine() })
			segments[i] = seg
		}
	})
	// The pill slides under the chosen segment and takes its width, inside the
	// track's padding. Before any layout box is known, the chosen segment
	// keeps its own fill for one frame.
	slid := slidePill(track, segments, *selected, func(pl *ui.Painter, r ui.Rect, x, w float32) {
		pl.Fill(ui.Rect{
			X: r.X + x, Y: r.Y + SegmentedPadding,
			W: w, H: segmentHeight,
		}, tk.BgElevated, segmentRadius)
	})
	if !slid && *selected >= 0 && *selected < len(segments) {
		segments[*selected].Background(tk.BgElevated)
	}
	return track
}
