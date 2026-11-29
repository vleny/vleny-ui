package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Skeleton is a placeholder bar for content that has not arrived: a tertiary
// fill with the small corner. A zero or negative width or height draws nothing.
//
// The bar is a static fill. A pulse would repaint and allocate every frame for
// a placeholder that only has to hold the layout, so the kit leaves the motion
// out until a consumer shows a gain from it.
func Skeleton(c *ui.Context, w, h float32) ui.Element {
	if w <= 0 || h <= 0 {
		return ui.Box(c)
	}
	return skeletonBar(c).Size(w, h)
}

// SkeletonText is a placeholder paragraph of lines bars, each as wide as the
// parent and SkeletonTextLineHeight high, SkeletonTextGap apart. Zero or
// negative lines draw nothing.
func SkeletonText(c *ui.Context, lines int) ui.Element {
	if lines <= 0 {
		return ui.Box(c)
	}
	return ui.Column(c).FillWidth().Gap(SkeletonTextGap).Children(func() {
		for range lines {
			skeletonBar(c).FillWidth().Height(SkeletonTextLineHeight)
		}
	})
}

// skeletonBar is the placeholder surface Skeleton and SkeletonText share.
func skeletonBar(c *ui.Context) ui.Element {
	tk := theme.Of(c)
	return ui.Box(c).Radius(tk.BorderRadiusSM).Background(tk.FillTertiary)
}
