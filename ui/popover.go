package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// PopoverProps names a popover for assistive technology. The zero value is an
// unnamed panel; pass Label when a screen reader should read the panel's name.
type PopoverProps struct {
	// Label names the panel for assistive technology. An empty label leaves
	// the panel unnamed.
	Label string
	// SwallowOutside takes the press outside the panel that dismisses it, as
	// a pop-up menu does: the press goes no further, to the control under it
	// or to the dialog the popover opened in, which stays open. The zero value
	// lets the press through, as a web popover's does.
	SwallowOutside bool
}

// Popover shows body in a panel below anchor while open is true. MyGo owns
// the placement, the flip above the anchor when the window's bottom is close,
// Escape, the press outside and the accessible popup role; the kit owns the
// panel's raised surface and its gap to the anchor. A nil body draws an empty
// panel.
func Popover(anchor ui.Element, open *ui.Signal[bool], p PopoverProps, body func()) {
	if open == nil {
		panic("vlenyui: Popover needs a non-nil open signal")
	}
	if body == nil {
		body = func() {}
	}
	tk := theme.Snapshot()
	// A popover opened inside a zoomed canvas takes the canvas's scale.
	scale := popupScale(ui.Current())
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		scalePopup(panel, scale)
		applyPanel(panel, popoverMetrics(tk))
		if p.Label != "" {
			panel.Label(p.Label)
		}
		panel.Children(body)
	}, ui.Placement{Offset: popoverGap, SwallowOutside: p.SwallowOutside})
}

// popupRowProps is what one popup row varies: the gap before its trailing
// mark, its text tone and the states that fill it. The box, inset, corner and
// type are the shared popup recipe.
type popupRowProps struct {
	gap     float32
	fg      s.Color
	hover   bool
	focused bool
	checked bool
}

// stylePopupRow gives row the kit's popup row surface. The select popup, the
// combobox list and the menu draw the same row, so a change to the recipe
// cannot reach one surface and miss another. Each surface passes the states
// its base reports: the select options take the focus, the combobox options
// are checked while highlighted, and the menu rows take the pointer and the
// focus. The highlight fades in and out as the pointer or the keys move, on
// the same transition as the kit's other rows.
func stylePopupRow(row ui.Element, p popupRowProps) ui.Element {
	attrs := []s.Attr{
		s.Padding(SelectItemPadY, SelectItemPadX), s.Radius(theme.RadiusSM),
		s.Gap(p.gap), s.Align(s.Center), s.FontSize(theme.BodySize),
		s.Background(s.Transparent), s.TextColor(p.fg), RowTransition,
	}
	if p.hover {
		attrs = append(attrs, s.Hover(s.Background(theme.FillSubtle)))
	}
	if p.focused {
		attrs = append(attrs, s.Focused(s.Background(theme.FillSubtle)))
	}
	if p.checked {
		attrs = append(attrs, s.Checked(s.Background(theme.FillSubtle)))
	}
	return row.Style(attrs...)
}

// panelMetrics is a floating panel's box: its inset, the bounds a short panel
// keeps and a long one stops at, its corner, and its shadow tier. A zero bound
// leaves that side to the content.
type panelMetrics struct {
	padding, minWidth, maxWidth, maxHeight, radius float32
	elevation                                      theme.Elevation
}

// popoverMetrics is the popover panel's recipe: the raised surface with a
// narrow width range, so a short body stays readable and a long one does not
// run across the window.
func popoverMetrics(tk *theme.Tokens) panelMetrics {
	return panelMetrics{
		padding:   popoverPadding,
		minWidth:  popoverMinWidth,
		maxWidth:  popoverMaxWidth,
		radius:    tk.RadiusLG,
		elevation: theme.ElevationOverlay,
	}
}

// popupMetrics is the menu surface's recipe: the same raised surface, tighter
// inset and no width bounds of its own, since the menu follows its trigger.
// The dropdowns build on it with dropdownMetrics.
func popupMetrics(tk *theme.Tokens) panelMetrics {
	return panelMetrics{
		padding:   selectPopupPadding,
		radius:    tk.RadiusLG,
		elevation: theme.ElevationOverlay,
	}
}

// dropdownMetrics is the select popup and the combobox list: the popup
// surface capped at the height past which the options scroll instead of
// drawing past the window.
func dropdownMetrics(tk *theme.Tokens) panelMetrics {
	m := popupMetrics(tk)
	m.maxHeight = selectPopupMaxHeight
	return m
}

// applyPanel gives panel the kit's floating surface: the raised fill, the
// hairline edge Win11 draws around a flyout, and the overlay shadow. The text
// color cascades to the caller's plain text: a body drawn on the elevated
// surface would otherwise keep the window's text color and go dim.
func applyPanel(panel ui.Element, m panelMetrics) {
	panel.Style(s.Padding(m.padding), s.Radius(m.radius),
		s.BorderWidth(1), s.TextColor(s.Palette.Text),
		s.Background(theme.SurfaceRaised), s.BorderColor(theme.BorderHairline))
	if m.minWidth > 0 {
		panel.Style(s.MinWidth(m.minWidth))
	}
	if m.maxWidth > 0 {
		panel.Style(s.MaxWidth(m.maxWidth))
	}
	if m.maxHeight > 0 {
		panel.Style(s.MaxHeight(m.maxHeight))
	}
	theme.Elevate(panel, m.elevation)
	// Every floating panel built through applyPanel enters and leaves the
	// same way: popover, menu, select and combobox share one surface and one
	// motion. MyGo scales it from the edge it shares with its trigger.
	panel.Style(overlayEnter(0, -MotionOverlayY))
	// The entry slides and scales the panel, which MyGo paints through its
	// per-pixel transform path. A transformed box's blurred shadow cannot be
	// split around its caster, so without a cache every animation frame
	// re-paints and re-rasterizes each row and the whole shadow behind it: on
	// a phone that overdraw is what stutters a drop-down as it opens. The
	// cache renders the panel once into a bitmap and transforms that, so the
	// entry costs a blit; the rows, the scroll and the highlight still repaint
	// the bitmap as they change, and hit testing, focus and accessibility are
	// untouched.
	panel.Cache()
}
