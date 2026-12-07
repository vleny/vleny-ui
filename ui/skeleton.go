package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Skeleton is a placeholder bar for content that has not arrived: a tertiary
// fill with the small corner. A zero or negative width or height draws nothing.
//
// The bar is a static fill. A pulse would repaint and allocate every frame for
// a placeholder that only has to hold the layout, so the kit leaves the motion
// out until a consumer shows a gain from it.
func Skeleton(w, h float32) ui.Element {
	if w <= 0 || h <= 0 {
		return ui.Box()
	}
	return skeletonBar().Style(s.Width(w), s.Height(h))
}

// SkeletonText is a placeholder paragraph of lines bars, each as wide as the
// parent and SkeletonTextLineHeight high, SkeletonTextGap apart. Zero or
// negative lines draw nothing.
func SkeletonText(lines int) ui.Element {
	if lines <= 0 {
		return ui.Box()
	}
	return ui.Column().Style(s.Width(s.Fill), s.Gap(SkeletonTextGap)).Children(func() {
		for range lines {
			skeletonBar().Style(s.Width(s.Fill), s.Height(SkeletonTextLineHeight))
		}
	})
}

// skeletonBar is the placeholder surface Skeleton and SkeletonText share.
func skeletonBar() ui.Element {
	return ui.Box().Style(themed(func(tk *theme.Tokens) s.Attr {
		return s.Of(s.Radius(tk.RadiusSM), s.Background(tk.FillSubtle))
	}))
}
