package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// NavPaneProps is a navigation pane's frame. The zero value takes the kit's
// sidebar width and leaves the pane unnamed.
type NavPaneProps struct {
	// Width is the pane's width. Zero or less takes SidebarWidth. A folded
	// pane ignores it and takes SidebarRailWidth.
	Width float32
	// Label names the pane's tree for assistive technology. An empty label
	// leaves it unnamed.
	Label string
	// Folded draws the pane as a rail of icons. The rows follow the flag
	// through NavItemProps.Folded; the caller keeps the flag, toggles it and
	// passes it to each row.
	Folded bool
}

// NavPane is a navigation sidebar of the sections and items body builds, of
// which *selected is the ID of the chosen one. The kit fixes only the frame:
// the width, an 8 inset, a 2 gap, the container surface and the full height
// its parent leaves room for. MyGo owns the click and key choices, the
// first-letter jump, the tree role and the rows' chosen and hover fills. The
// caller decides the sections, the items, their icons and their order: the kit
// keeps no page list, navigation model or ordering (L-004, L-012).
//
// A folded pane is a rail: SidebarRailWidth wide, one centered icon per row,
// with the label as the row's tip and accessible name. A folded pane shows no
// section heading; pass an empty title to NavSection while it is folded, or
// leave the sections out. The kit keeps no fold state: the caller owns the
// flag, draws a toggle with NavFoldButton when it wants one, and may fold on a
// narrow window with NavAutoFolded.
//
// A nil selected is a programming error and panics, because a pane always shows
// a choice. A nil body draws an empty pane.
func NavPane(c *ui.Context, selected *string, p NavPaneProps, body func()) ui.Element {
	if selected == nil {
		panic("uikit: NavPane needs a non-nil selected pointer")
	}
	if body == nil {
		body = func() {}
	}
	tk := theme.Of(c)
	width := p.Width
	if p.Folded {
		width = SidebarRailWidth
	} else if width <= 0 {
		width = SidebarWidth
	}
	// FillHeight only resolves against a known parent height, so the pane
	// fills a sized region and stays content-high where its parent sizes to
	// the content, which is the "fill when there is room" contract.
	return ui.Sidebar(c, selected, body).Width(width).
		Padding(NavPanePadding).Gap(NavPaneGap).
		Background(tk.BgContainerSecondary).Label(p.Label).FillHeight()
}

// NavSection is a group of items under title, shown while *open is true; a nil
// open keeps the section open. A nil body draws an empty group, so a section can
// appear before its items exist. MyGo owns the heading's toggle, its level for
// assistive technology and the gap above a section after the first.
func NavSection(c *ui.Context, title string, open *bool, body func()) ui.Element {
	if body == nil {
		body = func() {}
	}
	return ui.SidebarSection(c, title, open, body)
}

// NavItemProps is what a navigation row shows beyond its ID and label.
type NavItemProps struct {
	// Icon is the row's leading icon, nil for none.
	Icon *ui.SVG
	// Badge is the count drawn at the row's trailing edge, empty for none. It
	// is a visual hint hidden from assistive technology, so a count that
	// matters belongs in the label.
	Badge string
	// Selected is the pane's selected pointer, the same one handed to NavPane.
	// When it points at id the row draws the moving choice indicator; nil
	// draws none.
	Selected *string
	// Folded draws the pane's rail row: the icon alone, centered, with label
	// as its tip and accessible name. A folded row shows no badge and takes
	// no part in the first-letter jump, since its text is not drawn. Pass the
	// pane's flag; a row without an icon shows nothing while folded.
	Folded bool
}

// navItemChosen reports whether selected marks id as the chosen row.
func navItemChosen(selected *string, id string) bool {
	return selected != nil && *selected == id
}

// NavItem is one item of a NavPane choosing id, showing label after Icon. The
// row takes the inline height, the small corner and the 8 gap a row of
// controls shares. MyGo owns the chosen and hover fills, the chosen row's text
// color and the click that writes id into the pane's selected pointer; the kit
// leaves those alone so the chosen row keeps its contrast.
//
// Pass NavPane's selected pointer as Selected to mark the chosen row with an
// indicator that flies to a new choice.
func NavItem(c *ui.Context, id, label string, p NavItemProps) ui.Element {
	tk := theme.Of(c)
	shown := label
	if p.Folded {
		shown = ""
	}
	item := ui.SidebarItem(c, id, p.Icon, shown).
		MinHeight(InlineHeight).Radius(tk.BorderRadiusSM).Gap(NavItemGap)
	badged := p.Badge != "" && !p.Folded
	if p.Folded {
		// SidebarItem always adds its label text, which grows; a folded row
		// takes no gap and pads the icon into the rail's middle instead, and
		// the name and the tip carry the label the text no longer shows.
		item.Gap(0).PaddingX(NavRailItemPadX).Label(label)
		Tooltip(c, item, label)
	} else if badged {
		// A badge would otherwise join the row's accessible name, so a badged
		// row takes its label as the name and the badge stays a visual hint, as
		// Tree's badged rows do.
		item.Label(label)
	}
	chosen := navItemChosen(p.Selected, id)
	if badged || chosen {
		item.Children(func() {
			if badged {
				Badge(c, p.Badge, BadgeProps{}).AlignSelf(ui.Center).AccessHidden(true)
			}
			if chosen {
				navIndicator(c, tk, p.Selected)
			}
		})
	}
	return item
}

// navIndicator puts the bar on a chosen row and flies it between rows as the
// choice changes. Match is the pane's selected pointer, the same value every
// frame, so MyGo knows the bar leaving one row and the bar arriving on another
// are one; Fly paints it over the rows in between, out of the row's clip.
func navIndicator(c *ui.Context, tk *theme.Tokens, selected *string) {
	travel := ui.Animation{Duration: MotionNormal, Ease: EaseEnter}
	RowIndicator(c, tk).Key("nav-indicator").Transition(ui.ElementTransition{
		Animation: &travel,
		Match:     selected,
		Fly:       true,
	})
}

// NavFoldButton is the icon button that folds and unfolds a pane, for a
// toolbar or a status bar: it shows the fold icon while *folded is false and
// the unfold icon while it is true, and a click flips the flag. The kit chooses
// the icons; the caller supplies both accessible names (L-008).
//
// A nil folded pointer is a programming error and panics.
func NavFoldButton(c *ui.Context, folded *bool, foldLabel, unfoldLabel string) ui.Element {
	if folded == nil {
		panic("uikit: NavFoldButton needs a non-nil folded pointer")
	}
	name, label := "panel-left-close", foldLabel
	if *folded {
		name, label = "panel-left-open", unfoldLabel
	}
	b := ActionIcon(c, Icon(name), ActionIconProps{
		GlyphSize: IconButtonGlyphSize,
		BlockSize: IconButtonSize,
		Title:     label,
	})
	if b.Clicked() {
		*folded = !*folded
	}
	return b
}

// NavAutoFolded reports whether the window is narrow enough for a pane to fold
// on its own: narrower than NavFoldWidth. The caller combines it with its own
// flag, because a pane the user unfolded by hand should stay open; the kit
// keeps neither the flag nor that choice.
func NavAutoFolded(c *ui.Context) bool {
	w, _ := c.Size()
	return w < NavFoldWidth
}
