package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ToolbarProps names a toolbar for assistive technology.
type ToolbarProps struct {
	Label string
}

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
func Toolbar(p ToolbarProps, body func()) ui.Element {
	return toolbarBand(p.Label, toolbarPaddingY, body)
}

// toolbarBand styles the base toolbar around body. padY is the vertical inset:
// Toolbar keeps 6 for its 32-high controls, and CommandBar uses 4 for its
// 36-high bottom-label commands so the band stays 44 high.
func toolbarBand(label string, padY float32, body func()) ui.Element {
	if body == nil {
		body = func() {}
	}
	bar := ui.Toolbar(body)
	bar.Style(
		s.Height(toolbarHeight), s.PaddingY(padY), s.PaddingX(toolbarPaddingX),
		s.Gap(toolbarGap), s.Background(s.Palette.Background),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(func() s.Color { return theme.Of().BorderHairline }),
	)
	return withLabel(bar, label)
}
