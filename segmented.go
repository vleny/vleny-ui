package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Segmented is a segmented control showing labels, of which *selected is the
// index of the chosen segment, as a switch between views. A click chooses a
// segment, as do the arrows while it has the focus. MyGo owns that behaviour,
// the focus and the accessible radio group; the kit owns the track's box and
// the segments' surfaces. An empty labels list draws an empty track.
func Segmented(c *ui.Context, selected *int, labels []string) ui.Element {
	if selected == nil {
		panic("uikit: Segmented needs a non-nil selected pointer")
	}
	tk := theme.Of(c)
	parts := ui.SegmentedBase(c, selected, len(labels))
	track := parts.Track.Height(SegmentedHeight).
		Padding(SegmentedPadding).Gap(SegmentedGap).
		Radius(tk.BorderRadiusSM).Background(tk.BgContainer).
		AlignItems(ui.Center)
	segmentHeight := SegmentedHeight - 2*SegmentedPadding
	track.Children(func() {
		for i, label := range labels {
			on := i == *selected
			seg := parts.Segment(i)
			seg.Height(segmentHeight).PaddingX(SegmentedSegmentPadX).
				Radius(tk.BorderRadiusXS).AlignItems(ui.Center).
				FontSize(tk.FontSize).Cursor(ui.CursorPointer).
				TextColor(choiceTextColor(tk, on, seg.Hovered(), false))
			if on {
				seg.Background(tk.BgElevated).FontWeight(500)
			}
			seg.Children(func() { ui.Text(c, label).SingleLine() })
		}
	})
	return track
}
