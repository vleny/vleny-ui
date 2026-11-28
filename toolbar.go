package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ToolbarProps names a toolbar for assistive technology.
type ToolbarProps struct {
	Label string
}

// The bar's own metrics. The height is the page token; the insets and the gap
// are the bar's alone, so they stay out of the shared token set until another
// component needs them. The 6 vertical inset is (44-32)/2, centring a 32-high
// control in the band, and the 8 gap is the row-of-controls step, so buttons in
// the bar keep the air they have in any other row. The 1px bottom rule counts
// inside the 44, leaving a 31-high content box, so a 32-high control sits half
// a pixel past the box on each side.
const (
	toolbarPadY float32 = 6
	toolbarPadX float32 = 8
	toolbarGap  float32 = 8
)

// Toolbar is the page's command bar: a 44-high band holding the controls body
// builds. MyGo owns the bar's keys, focus, overflow menu and accessible toolbar
// role; the kit owns the band's surface, its insets and its bottom rule. A nil
// body draws the empty band. Label names the toolbar for assistive technology
// when it is not empty.
//
// The controls in body keep their kit look: build them with SecondaryButton,
// ActionIcon, MenuButton and the like. Keep them 32 high or less: ActionIcon's
// default medium box is 36 and overflows the content box, so pass Size: Small
// or BlockSize: 32 inside the bar. The overflow (more) button MyGo appends
// keeps MyGo's own look, since the base styles it while building.
func Toolbar(c *ui.Context, p ToolbarProps, body func()) ui.Element {
	tk := theme.Of(c)
	if body == nil {
		body = func() {}
	}
	bar := ui.Toolbar(c, body)
	bar.Height(ToolbarHeight).PaddingY(toolbarPadY).PaddingX(toolbarPadX).
		Gap(toolbarGap).Background(tk.BgLayout).
		BorderWidth(0, 0, 1, 0).BorderColor(tk.BorderSecondary)
	if p.Label != "" {
		bar.Label(p.Label)
	}
	return bar
}
