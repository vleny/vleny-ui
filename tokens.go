// Package uikit is the Vleny interface kit: the design tokens every Vleny
// application shares and the primitives drawn from them.
//
// The kit depends on MyGo and Lobe MyGo only. It must never import a domain,
// store or application package (D-037): a page belongs to one application,
// while the skin, the page frame and the read-only tables are the same in every
// Vleny program. A second application can import this package as it stands.
package uikit

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// PrimaryInk is the text on solid light and red buttons. The kit uses pure
// black here, which reads as a hole punched through the button.
const PrimaryInk = "#17181C"

// DarkTokens softens the kit's dark tokens. Their pure black surfaces left the
// panels, their borders and the rows indistinguishable, while near-white text
// and a #EEE primary button glared on a long shift. The steps below keep every
// surface distinct and every text grey readable, with neither end of the scale
// at the extreme.
func DarkTokens() theme.Tokens {
	t := theme.Default().Tokens(true)

	// Surfaces climb in small steps away from the canvas.
	t.BgBase = ui.Hex("#121317")
	t.BgLayout = ui.Hex("#121317")
	t.BgContainerSecondary = ui.Hex("#17181D")
	t.BgContainer = ui.Hex("#1C1E23")
	t.BgElevated = ui.Hex("#26282E")
	t.BgSpotlight = ui.Hex("#303239")
	t.BorderBg = t.BgContainer

	// Corners follow Fluent 2's ramp (D-032): 4 for controls, list rows and
	// flat cards, 8 for a card that holds a picture, 2 for small marks.
	t.BorderRadius = 4
	t.BorderRadiusSM = 4
	t.BorderRadiusLG = 8
	t.BorderRadiusXS = 2

	// Borders carry the panel structure, so they are brighter than the kit's
	// near-invisible rule.
	t.Border = ui.Hex("#3A3D44")
	t.BorderSecondary = ui.Hex("#2B2E33")
	t.BorderDisabled = ui.Hex("#555A62")

	// Text and the greys above the quaternary step stay above 4.5:1 on a
	// container; the lower steps are for disabled labels and scrollbars.
	t.Text = ui.Hex("#D3D6DC")
	t.TextBase = ui.Hex("#E0E3E8")
	t.TextHeading = t.TextBase
	t.TextSecondary = ui.Hex("#9FA3AB")
	t.TextTertiary = ui.Hex("#858992")
	t.TextQuaternary = ui.Hex("#64686F")
	t.TextDescription = ui.Hex("#8F939B")
	t.TextLabel = ui.Hex("#B4B8C0")
	t.TextDisabled = ui.Hex("#5A5E66")
	t.TextPlaceholder = ui.Hex("#6B6F76")
	t.Icon = ui.Hex("#8A8E96")
	t.IconHover = ui.Hex("#C6C9CF")

	// The primary action is a light button, not a white one.
	t.Primary = ui.Hex("#CDD1D8")
	t.PrimaryHover = ui.Hex("#DDE0E5")
	t.PrimaryActive = ui.Hex("#B4B8C0")
	t.PrimaryText = t.Primary
	t.PrimaryTextHover = t.PrimaryHover
	t.PrimaryTextActive = t.PrimaryActive
	t.PrimaryForeground = ui.Hex(PrimaryInk)
	t.PrimaryBg = ui.Hex("#23252B")
	t.PrimaryBgHover = ui.Hex("#2B2D34")
	t.PrimaryBorder = ui.Hex("#5B5F67")
	t.PrimaryBorderHover = ui.Hex("#7C8189")

	// Status colors keep their meaning at a lower saturation, and each tinted
	// background stays a step away from the container under it.
	t.Success = ui.Hex("#7CB98A")
	t.SuccessHover = ui.Hex("#9CCBA6")
	t.SuccessActive = ui.Hex("#63A171")
	t.SuccessText = t.Success
	t.SuccessTextHover = t.SuccessHover
	t.SuccessTextActive = t.SuccessActive
	t.SuccessBg = ui.Hex("#18231B")
	t.SuccessBgHover = ui.Hex("#1F2E22")
	t.SuccessBorder = ui.Hex("#34543D")
	t.SuccessBorderHover = ui.Hex("#436A4C")
	t.SuccessFillTertiary = ui.RGBA(124, 185, 138, 0.08)
	t.SuccessFillQuaternary = ui.RGBA(124, 185, 138, 0.04)

	t.Error = ui.Hex("#DC6B70")
	t.ErrorHover = ui.Hex("#EB9296")
	t.ErrorActive = ui.Hex("#BF565D")
	t.ErrorText = t.Error
	t.ErrorTextHover = t.ErrorHover
	t.ErrorTextActive = t.ErrorActive
	t.ErrorAffix = t.Error
	t.ErrorBg = ui.Hex("#251417")
	t.ErrorBgHover = ui.Hex("#2F191C")
	t.ErrorBorder = ui.Hex("#603337")
	t.ErrorBorderHover = ui.Hex("#7A4448")
	t.ErrorFillTertiary = ui.RGBA(220, 107, 112, 0.08)
	t.ErrorFillQuaternary = ui.RGBA(220, 107, 112, 0.04)

	t.Warning = ui.Hex("#D8A85F")
	t.WarningHover = ui.Hex("#EAC58C")
	t.WarningActive = ui.Hex("#B98A40")
	t.WarningText = t.Warning
	t.WarningTextHover = t.WarningHover
	t.WarningTextActive = t.WarningActive
	t.WarningAffix = t.Warning
	t.WarningBg = ui.Hex("#251D11")
	t.WarningBgHover = ui.Hex("#302517")
	t.WarningBorder = ui.Hex("#5E4826")
	t.WarningBorderHover = ui.Hex("#765B31")
	t.WarningFillTertiary = ui.RGBA(216, 168, 95, 0.08)
	t.WarningFillQuaternary = ui.RGBA(216, 168, 95, 0.04)

	// Info, Link and the focus ring keep the kit's saturated blue: they mark
	// focus and links, and a washed blue would read as disabled.

	return *t
}

// LobeDark is the palette every application draws from: our own surfaces and
// the components of the kit take one set of colors.
var LobeDark = DarkTokens()

// TextStrong is the color of a page title, a section title and a figure. Only
// the colors that a page cannot take from the theme tokens live here;
// everything else reads theme.TokensOf(c).
var TextStrong = LobeDark.Text

// The window frame: both bands stay fixed, so a busy page can only take the
// room between them.
const (
	TitleBarHeight = 35
	// StatusBarHeight is the band at the bottom edge. A status entry is 24
	// high: enough of a target to click without reading the bar, inside the
	// 28 band with 2 of air above and below.
	StatusBarHeight     = 28
	StatusBarItemHeight = 24
)

// The page frame: the head, the toolbar, the two sidebars and the column every
// project page shares.
const (
	PageHeaderHeight = 48
	ToolbarHeight    = 44
	SidebarWidth     = 248
	// SidebarRailWidth is the folded sidebar: room for one centred icon row.
	SidebarRailWidth = 56
	// NavFoldWidth is the window width under which the sidebar folds on its
	// own. A wider window unfolds it again unless the user folded it by hand.
	NavFoldWidth float32 = 1280

	IconButtonSize = 32
	IconSize       = 18

	InlineHeight      = 32 // controls inside a table row or a field
	TableHeaderHeight = 32

	// Spacing follows Fluent 2's 4px grid (D-032): 4, 8, 12, 16, 20, 24, 32,
	// 40, 48. Only tight stacks of text, such as a label over its description,
	// step down to 2.
	PageSidePadding = 32

	// HoverRowGap separates rows that paint a hover fill. The fill runs to the
	// row's own edge, so the space has to sit between rows, not inside them: a
	// padding change would leave the two highlights touching.
	HoverRowGap float32 = 4

	// PageColumnWidth is the width of the single column every project page
	// shares.
	PageColumnWidth float32 = 720
	// PageColumnBottomSpace is the empty band below the last row of a page
	// column, so the final save action never sits on the fold.
	PageColumnBottomSpace float32 = 40
	// PageChrome is the main column's margin and border around a page
	// (8+8 margins and 1+1 borders), as the page width tests count it.
	PageChrome float32 = 18
)

// Dialog widths. Eight tiers exist because each dialog's content was measured
// at its width; the ladder is named by the kind of content it holds, not by a
// step, so a dialog never takes a neighbour's width by accident.
const (
	DialogWidthConfirm  float32 = 420 // one question and its two actions
	DialogWidthForm     float32 = 460 // a short form or a reason list
	DialogWidthCompact  float32 = 480 // a compact chooser or a wizard step
	DialogWidthSettings float32 = 500 // the settings dialog
	DialogWidthDefault  float32 = 520 // lists and record dialogs
	DialogWidthWide     float32 = 560 // options with a table
	DialogWidthReport   float32 = 620 // a report or a copy dialog
	DialogWidthHelp     float32 = 880 // the help overlay
)

// The type scale. Every size in the app is one of these pairs. It follows
// Fluent 2 (D-032): display 28, page title 20, section title 16, body 14,
// caption 12.
const (
	LauncherSize    float32 = 28
	LauncherLine    float32 = 36
	PageTitleSize   float32 = 20
	PageTitleLine   float32 = 28
	MetricSize      float32 = 28
	MetricLine      float32 = 36
	TitleSize       float32 = 16
	TitleLine       float32 = 24
	BodySize        float32 = 14
	BodyLine        float32 = 22
	MetaSize        float32 = 12
	MetaLine        float32 = 18
	ControlTextSize float32 = 12
	// Controls and badges share the caption's 12/18 pair, so a 12px label
	// keeps one height whether it sits in a form control or in a badge.
	ControlTextLine float32 = MetaLine
	BadgeSize       float32 = 12
	BadgeLine       float32 = MetaLine
)

// themeValue is the one theme value every caller shares.
var themeValue = func() *ui.Theme {
	cfg := theme.NewConfig(*theme.Default().Tokens(false), LobeDark)
	th := cfg.Theme(true)
	th.DisableAutoDimming = false
	th.InactiveAccent = th.Accent
	// The kit separates panels with a faint rule; the border carries the panel
	// structure here, so the theme and the tokens agree on one value.
	th.Border = LobeDark.Border
	// Lobe UI marks selection in yellow, which reads as a second accent over
	// class colors. A text selection takes the info blue at low alpha: it reads
	// on the container without competing with a class color.
	th.Selection = LobeDark.Info.Alpha(0.35)
	// Tooltips and toasts share the overlay hint's dark elevated skin: a dark
	// bubble over the dark page, not the flipped light one the kit defaults to.
	th.Inverse = LobeDark.BgElevated
	th.InverseText = LobeDark.Text
	th.Font = "Microsoft YaHei UI"
	th.TooltipDelay = 400 * time.Millisecond
	return th
}()

// Theme returns the dark inspection theme: the shell recedes, the picture and
// the status words carry the contrast.
//
// The theme comes from our own Lobe config, not the kit's: Default().Theme
// hands back one shared pointer, and adjusting it would change the library for
// every caller.
func Theme() *ui.Theme {
	return themeValue
}
