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
	return skeletonBar().Size(w, h)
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
	tk := theme.Of()
	// TODO(mygo 1.0): .Radius(tk.RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(tk.FillSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Style(s.Radius(tk.RadiusSM), s.Background(tk.FillSubtle))
}
