package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// PopoverProps names a popover for assistive technology. The zero value is an
// unnamed panel; pass Label when a screen reader should read the panel's name.
type PopoverProps struct {
	// Label names the panel for assistive technology. An empty label leaves
	// the panel unnamed.
	Label string
}

// Popover shows body in a panel below anchor while *open is true. MyGo owns
// the placement, the flip above the anchor when the window's bottom is close,
// Escape, the press outside and the accessible popup role; the kit owns the
// panel's raised surface and its gap to the anchor. A nil body draws an empty
// panel.
func Popover(c *ui.Context, anchor ui.Element, open *bool, p PopoverProps, body func()) ui.Element {
	if open == nil {
		panic("vlenyui: Popover needs a non-nil open pointer")
	}
	if body == nil {
		body = func() {}
	}
	tk := theme.Of(c)
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		applyPanel(c, panel, open, tk, popoverMetrics(tk))
		// The panel hangs below the anchor by default; the layout reads the
		// same margin as the gap above it when it flips.
		panel.Margin(PopoverGap, 0, 0, 0)
		if p.Label != "" {
			panel.Label(p.Label)
		}
		panel.Children(body)
	})
}

// popupRowProps is what one popup row varies: the gap before its trailing
// mark, its text tone and whether the pointer or the keys are on it. The box,
// inset, corner and type are the shared popup recipe.
type popupRowProps struct {
	gap         float32
	fg          ui.Color
	highlighted bool
}

// stylePopupRow gives row the kit's popup row surface. The select popup, the
// combobox list and the menu draw the same row, so a change to the recipe
// cannot reach one surface and miss another. The highlight fades in and out
// as the pointer or the keys move, on the same transition as the kit's other
// rows.
func stylePopupRow(row ui.Element, tk *theme.Tokens, p popupRowProps) ui.Element {
	bg := ui.Transparent
	if p.highlighted {
		bg = tk.FillSubtle
	}
	return row.Padding(SelectItemPadY, SelectItemPadX).Radius(tk.RadiusSM).
		Gap(p.gap).AlignItems(ui.Center).FontSize(tk.FontSize).
		Background(bg).TextColor(p.fg).Transition(RowTransition)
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
		padding:   PopoverPadding,
		minWidth:  PopoverMinWidth,
		maxWidth:  PopoverMaxWidth,
		radius:    tk.RadiusLG,
		elevation: theme.ElevationOverlay,
	}
}

// popupMetrics is the menu surface's recipe: the same raised surface, tighter
// inset and no width bounds of its own, since the menu follows its trigger.
// The dropdowns build on it with dropdownMetrics.
func popupMetrics(tk *theme.Tokens) panelMetrics {
	return panelMetrics{
		padding:   SelectPopupPadding,
		radius:    tk.RadiusLG,
		elevation: theme.ElevationOverlay,
	}
}

// dropdownMetrics is the select popup and the combobox list: the popup
// surface capped at the height past which the options scroll instead of
// drawing past the window.
func dropdownMetrics(tk *theme.Tokens) panelMetrics {
	m := popupMetrics(tk)
	m.maxHeight = SelectPopupMaxHeight
	return m
}

// applyPanel gives panel the kit's floating surface: the raised fill, the
// hairline edge Win11 draws around a flyout, and the overlay shadow. The text
// color cascades to the caller's plain text: a body drawn on the elevated
// surface would otherwise keep the window's text color and go dim.
//
// key identifies the panel across frames: MyGo names an unkeyed overlay child
// by its place among the siblings built in the frame, so a toast, a tooltip or
// another popover appearing before it would give it another identity and
// replay its entry. Pass the caller's open or value pointer, the same every
// frame and different from every other overlay shown at once. A nil key leaves
// the panel unkeyed, for a base that keys the panel itself.
func applyPanel(c *ui.Context, panel ui.Element, key any, tk *theme.Tokens, m panelMetrics) {
	if key != nil {
		panel.Key(key)
	}
	panel.Padding(m.padding).Background(tk.SurfaceRaised).Radius(m.radius).
		Border(1, tk.BorderHairline).TextColor(tk.TextPrimary)
	if m.minWidth > 0 {
		panel.MinWidth(m.minWidth)
	}
	if m.maxWidth > 0 {
		panel.MaxWidth(m.maxWidth)
	}
	if m.maxHeight > 0 {
		panel.MaxHeight(m.maxHeight)
	}
	tk.Elevate(panel, m.elevation)
	// Every floating panel built through applyPanel enters and leaves the
	// same way: popover, menu, select and combobox share one surface and one
	// motion. It grows from the edge it shares with its trigger and slides in
	// from that side, so it reads as coming out of the control that opened it.
	panel.AttachedOrigin()
	x, y := anchoredEntry(c, panel)
	panel.Transition(overlayEnter(x, y))
}
