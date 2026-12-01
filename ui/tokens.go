package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// The window frame: both bands stay fixed, so a busy page can only take the
// room between them.
const (
	TitleBarHeight = 40
	// TitleBarStartInset and TitleBarEndInset keep the band's content clear of
	// the window controls; the controls' own width is added at build.
	TitleBarStartInset   float32 = 14
	TitleBarEndInset     float32 = 10
	TitleBarGap          float32 = 8
	TitleBarContextWidth float32 = 320

	// StatusBarHeight is the band at the bottom edge. A status entry is 24
	// high: enough of a target to click without reading the bar, inside the
	// 28 band with 2 of air above and below.
	StatusBarHeight             = 28
	StatusBarItemHeight         = 24
	StatusBarPaddingX   float32 = 12
	StatusBarGap        float32 = 8
	StatusItemPaddingX  float32 = 8
)

// The page frame: the head, the toolbar, the two sidebars and the column every
// project page shares.
const (
	PageHeaderHeight = 72
	// The toolbar's inset is (44-32)/2, which centers a 32-high control in the
	// band; its 1px bottom rule counts inside the height, so the control sits
	// half a pixel past the content box on each side. ToolbarGap is the
	// row-of-controls step the bar shares with every other row.
	ToolbarHeight           = 44
	ToolbarPaddingY float32 = 6
	ToolbarPaddingX float32 = 8
	ToolbarGap      float32 = 8

	SidebarWidth = 248
	// SidebarRailWidth is the folded sidebar: room for one centred icon row.
	SidebarRailWidth = 56
	// NavFoldWidth is the window width under which the sidebar folds on its
	// own. A wider window unfolds it again unless the user folded it by hand.
	NavFoldWidth float32 = 1280

	IconButtonSize = 32
	IconSize       = 18

	InlineHeight      = 32 // controls inside a table row or a field
	TableHeaderHeight = 32

	// ControlPadY and ControlPadX are the inner padding of a single-line
	// control. 32 high less the 22 line height leaves 5 above and below, which
	// centers the text vertically; this is not an omission from the 4px grid,
	// do not round it to 6. The text input and the select's trigger share it.
	ControlPadY float32 = 5
	ControlPadX float32 = 10

	// Spacing follows Fluent 2's 4px grid (D-032): 4, 8, 12, 16, 20, 24, 32,
	// 40, 48. Only tight stacks of text, such as a label over its description,
	// step down to 2.
	PageSidePadding = 32

	// HoverRowGap separates rows that paint a hover fill. The fill runs to the
	// row's own edge, so the space has to sit between rows, not inside them: a
	// padding change would leave the two highlights touching.
	HoverRowGap float32 = 4

	// PageColumnWidth is the width of the single column every project page
	// shares; PageColumnGap separates its blocks, so each one reads as a band
	// of the page rather than as part of the one above.
	PageColumnWidth float32 = 720
	PageColumnGap   float32 = 32
	// PageColumnBottomSpace is the empty band below the last row of a page
	// column, so the final save action never sits on the fold.
	PageColumnBottomSpace float32 = 40
	// PageChrome is the main column's margin and border around a page
	// (8+8 margins and 1+1 borders), as the page width tests count it.
	PageChrome float32 = 18

	// RowActionMinWidth and RowPrimaryMinWidth give a row's actions one width,
	// so a stack of them keeps a single trailing edge.
	RowActionMinWidth  float32 = 72
	RowPrimaryMinWidth float32 = 96

	// NoteListGap stacks the rules tightly; NoteRowGap separates the dot from
	// its line, and the dot takes the caption step or the body step.
	NoteListGap      float32 = 2
	NoteRowGap       float32 = 8
	NoteDotSize      float32 = 4
	NoteDotSizeLarge float32 = 6

	// RuleHeight is every hairline the kit draws: a divider, a table rule, a
	// menu separator.
	RuleHeight float32 = 1

	// NavPanePadding and NavPaneGap are the navigation pane's inset and the
	// step between its sections; NavItemGap is the step inside one row.
	NavPanePadding float32 = 8
	NavPaneGap     float32 = 2
	NavItemGap     float32 = 8

	// NavRailGlyphSize is the icon a folded pane's row shows. MyGo's
	// SidebarItem draws its icon at 16 whatever size the kit asks, and the
	// rail centers that glyph, so the token records the base's value.
	NavRailGlyphSize float32 = 16
	// NavRailItemPadX centers that glyph in the rail's content: the 56 rail
	// less the pane's 8 inset on each side, less the 16 glyph, halved.
	NavRailItemPadX float32 = (SidebarRailWidth - 2*NavPanePadding - NavRailGlyphSize) / 2

	// TextAreaMinHeight and TextAreaPadY are the multi-line input's own box: a
	// text area starts its text one step lower than an inline control.
	TextAreaMinHeight float32 = 80
	TextAreaPadY      float32 = 6
)

// The choice controls. A check box and a radio share the 16 box, so a stack of
// choices keeps one leading edge; a chosen radio carries a 6 dot. Choices sit
// 8 apart, or 16 in a row, where labels need room. The switch is a 36 by 20
// track with a 16 knob, its height matching the box so a row repeating
// controls stays on one line. The handle takes WinUI's pointer steps: two DIPs
// wider all round under the pointer, then three more across on a press, which
// of a 20-high track leaves one DIP above and below and still clears the ends.
//
// WinUI steps a mark under the pointer too, and the kit scales its steps to the
// 16 box: the radio's dot goes 12 → 14 → 10 in WinUI's 20 box, so 6 → 7 → 5
// here, and the switch's 12 → 14 → 17 × 14 handle gives the pair below.
const (
	ChoiceBoxSize = 16
	RadioDotSize  = 6
	// RadioDotHoverSize and RadioDotPressSize are the dot under the pointer and
	// while pressed.
	RadioDotHoverSize = 7
	RadioDotPressSize = 5

	ChoiceGap     = 8
	ChoiceGapWide = 16

	SwitchWidth    = 36
	SwitchHeight   = 20
	SwitchKnobSize = 16
	// SwitchKnobHoverSize and SwitchKnobPressWidth size the handle under the
	// pointer and while pressed; the pressed height stays the hover's.
	SwitchKnobHoverSize  = 18
	SwitchKnobPressWidth = 21
)

// The anchored overlays. A popover and a select's popup share the elevated
// surface, the large corner and the overlay shadow, whose one-pixel ring is
// the panel's only outline; the popover pads 6 and hangs 6 from its anchor,
// while the select's popup pads 4 and sits flush against its trigger, as
// WinUI's drop-down does. The select's trigger takes InlineHeight and
// ControlPadY/ControlPadX, so it lines up with an input; its options pad 6 by
// 8, a looser line and a tighter inset than the trigger, so a stack of labels
// reads as one column. A chosen option marks its leading edge with a 3 by 16
// accent bar; every row reserves the slot, so labels stay in one column. Past
// SelectPopupMaxHeight the popup scrolls, as WinUI's max drop-down height
// does. 6 is the popover gap, and the 14 glyph follows the small icon button's
// step beside the body text. The width bounds keep a short body from shrinking
// to its longest word and a long one from running across the window.
const (
	PopoverPadding  float32 = 6
	PopoverGap      float32 = 6
	PopoverMinWidth float32 = 180
	PopoverMaxWidth float32 = 320

	SelectPopupPadding float32 = 4
	// SelectPopupMaxHeight caps the popup before it scrolls: WinUI's
	// MaxDropDownHeight, about fifteen option rows and the panel's inset.
	SelectPopupMaxHeight float32 = 504
	SelectItemPadY       float32 = 6
	SelectItemPadX       float32 = 8
	// SelectPillWidth and SelectPillHeight size the bar that marks the
	// chosen option at its leading edge. They are WinUI's ComboBoxItem pill.
	SelectPillWidth  float32 = 3
	SelectPillHeight float32 = 16
	// SelectPillRadius rounds the bar's ends. The radius ladder starts at 4,
	// which would make a 3-wide bar a lozenge; WinUI rounds the pill by 1.5,
	// half its width.
	SelectPillRadius float32 = 1.5
	// SelectGap separates a select's text from the chevron and the pill.
	SelectGap float32 = 6
	// SelectGlyphSize is the chevron and menu check size beside the body text.
	SelectGlyphSize float32 = 14

	// TooltipPaddingY and TooltipPaddingX are the tip's own inset; the tip
	// hangs PopoverGap from its anchor, the shared floating-panel gap.
	TooltipPaddingY float32 = 4
	TooltipPaddingX float32 = 8
)

// The teaching tip. WinUI 3 sizes its 320 wide tip across a 336 ceiling and
// reserves a strip on each side that only carries the tail; the kit measures
// the visible body instead, so TeachingTipWidth is the panel's own width and
// 336 keeps the platform's ceiling. The body pads 12. The tail is 20 long and 10 deep, its base one
// DIP under the panel's edge so the panel's hairline does not cross it, and
// its centre no nearer than 12 + half its length to the panel's ends; a
// corner placement keeps that centre 28 from the near edge. The header's icon
// is 24 with 12 to the titles, which sit 2 apart; the body and the footer
// follow the header 12 down; the footer's two buttons sit 8 apart. The header
// X is 40 square with a 16 glyph, and the titles keep 28 clear for it. An
// untargeted tip sits 24 above the window's bottom edge.
const (
	TeachingTipWidth     float32 = 320
	TeachingTipMaxWidth  float32 = 336
	TeachingTipMinHeight float32 = 40
	TeachingTipMaxHeight float32 = 520
	TeachingTipPadding   float32 = 12

	TeachingTipTailLong    float32 = 20
	TeachingTipTailShort   float32 = 10
	TeachingTipTailOverlap float32 = 1
	TeachingTipTailEdge    float32 = 12
	TeachingTipTailCorner  float32 = 28

	TeachingTipIconSize   float32 = 24
	TeachingTipIconGap    float32 = 12
	TeachingTipTitleGap   float32 = 2
	TeachingTipSectionGap float32 = 12
	TeachingTipFooterGap  float32 = 8

	TeachingTipCloseSize    float32 = 40
	TeachingTipCloseGlyph   float32 = 16
	TeachingTipCloseReserve float32 = 28

	TeachingTipUntargetedMargin float32 = 24
)

// Dialog widths. Four tiers exist because each dialog's content was measured
// at its width; the ladder is named by the kind of content it holds, not by a
// step, so a dialog never takes a neighbour's width by accident.
const (
	DialogWidthConfirm float32 = 420 // one question and its two actions
	DialogWidthForm    float32 = 460 // a short form or a reason list
	DialogWidthDefault float32 = 520 // lists and record dialogs
	DialogWidthWide    float32 = 560 // options with a table
)

// The dialog frame. The panel pads 16 above and below and 20 at the sides, so
// a dialog reads lighter than a full page at the same text size; a title and
// its description sit 4 apart, the header, body and footer 12 apart, and the
// footer's buttons 8 apart.
const (
	DialogPaddingY   float32 = 16
	DialogPaddingX   float32 = 20
	DialogSectionGap float32 = 12
	DialogHeaderGap  float32 = 4
	DialogFooterGap  float32 = 8
)

// DialogMaxHeight caps a dialog's panel in DIPs, the 756 WinUI gives
// its ContentDialog. Past it the body scrolls instead of the panel growing:
// a dialog taller than the screen hides both its heading and its actions, so
// the cap is what keeps a long record dialog usable.
const DialogMaxHeight float32 = 756

// DialogScrimAlpha is how much of the page the backdrop keeps visible. The
// panel carries elevation and its own border, so the scrim only has to pull
// the page back: below half, the two layers read alike; above two thirds, the
// window looks blank rather than dimmed.
const DialogScrimAlpha float32 = 0.6

// DrawerSizeDefault is the width of a drawer on a side edge, or its height on
// the bottom edge, when the caller gives no size: wide enough for a form's
// labels and values at the dialog's 20 DIP padding.
const DrawerSizeDefault float32 = 320

// The dialog's content shapes. A titled section parts its title from its body
// by 8 and from the rule beside the title by 12; a read-only table's header and
// rows take their measured heights and one column gap.
const (
	DialogTableHeaderHeight float32 = 32
	DialogTableRowHeight    float32 = 32
	TableRowGap             float32 = 16
	DialogSectionTitleGap   float32 = 12
	DialogSectionBodyGap    float32 = 8
)

// The toast frame. The viewport keeps 16 off the window's corner and stacks
// toasts 8 apart. A toast pads 10 by 14 and sets a 16 icon 10 from its text.
// The 10s and 14 are deliberate optical steps off the 4px grid: 10 balances
// the 16 icon above and below and keeps it from crowding the text, and 14
// matches the small text button's side padding so an action lines up with the
// title. 360 caps the width so a long description wraps instead of spanning a
// wide window.
const (
	ToastViewportPadding float32 = 16
	ToastViewportGap     float32 = 8
	ToastMaxWidth        float32 = 360
	ToastGap             float32 = 10
	ToastPaddingY        float32 = 10
	ToastPaddingX        float32 = 14
	ToastIconSize        float32 = 16
	ToastTextGap         float32 = 2
)

// The type scale. Every size in the app is one of these pairs. It follows
// Fluent 2 (D-032): title 28, subtitle 20, body 14, control 14, caption 12,
// with a 32 display for a figure.
const (
	PageTitleSize float32 = 28
	PageTitleLine float32 = 36
	MetricSize    float32 = 32
	MetricLine    float32 = 40
	TitleSize     float32 = 20
	TitleLine     float32 = 28
	BodySize      float32 = 14
	BodyLine      float32 = 22
	MetaSize      float32 = 12
	MetaLine      float32 = 18
	// Control labels share the body's 14/20 at weight 500; a badge stays at
	// the caption's 12/18.
	ControlTextSize float32 = 14
	ControlTextLine float32 = 20
	BadgeSize       float32 = 12
	BadgeLine       float32 = MetaLine
)

// The two text weights the kit sets directly. MyGo's default is 400.
const (
	FontWeightMedium   = 500
	FontWeightSemibold = 600
)

// The button family. A button's height, side padding and label size climb the
// three steps: 12 for the small size, 14 for the middle, 16 for the large. An
// icon button's box is 1.8 times a custom glyph and rounded by a sixth of the
// box; the three fixed boxes take the small, medium and large corners from the
// theme.
const (
	ButtonHeightSmall  float32 = 24
	ButtonPadXSmall    float32 = 8
	ButtonTextSmall    float32 = 12
	ButtonHeightMiddle float32 = 32
	ButtonPadXMiddle   float32 = 14
	ButtonTextMiddle   float32 = 14
	ButtonHeightLarge  float32 = 40
	ButtonPadXLarge    float32 = 16
	ButtonTextLarge    float32 = 16
	// ButtonGap separates a button's glyph from its label.
	ButtonGap float32 = 6

	ActionIconBoxSmall    float32 = 24
	ActionIconGlyphSmall  float32 = 14
	ActionIconBoxMiddle   float32 = 36
	ActionIconGlyphMiddle float32 = 20
	ActionIconBoxLarge    float32 = 44
	ActionIconGlyphLarge  float32 = 24

	ActionIconBoxRatio      float32 = 1.8
	ActionIconRadiusDivisor float32 = 6
)

// Hover borders and muted danger ink. A choice control has to show its edge, so
// its border lifts toward the text color; a danger glyph at rest stays quieter
// than its hover tone.
const (
	ChoiceBorderHoverLift float32 = 0.25
	DangerGlyphRestAlpha  float32 = 0.66
)

// The data-display family's geometry. A badge hugs its caption with 1 above and
// below and 6 at the sides; its 12/18 caption pair and small corner come from
// the type scale and theme tokens. A progress bar is 6 high, so its corner is
// 3. An avatar is 32 across by default.
const (
	BadgePadY float32 = 1
	BadgePadX float32 = 6

	ProgressHeight float32 = 6

	AvatarSize float32 = 32

	// ColorSwatchSize is the color field's swatch: 18 square, large enough to
	// read inside a 32-high control without becoming the control.
	ColorSwatchSize float32 = 18
)

// The color picker. The panel is 264 wide: one step under the popover's 320
// cap, so eight 20 swatches with 6 between them fit with room to spare, and a
// saturation/value area at a 5:3 ratio reads as two axes rather than a band.
// A channel bar is 18 high around an 8 track; its 16 thumb is the slider's
// round target. The transparency checkerboard takes 6 squares, small enough
// that a translucent color still reads through it. A color well is the 32-high
// control row's square, and its swatch takes ColorSwatchSize inside it.
const (
	ColorPickerWidth float32 = 264
	// ColorPickerMinWidth keeps the text row and the notation switch usable;
	// a narrower request is clamped to it.
	ColorPickerMinWidth    float32 = 160
	ColorPickerPadding     float32 = 12
	ColorPickerGap         float32 = 8
	ColorPickerSquareRatio float32 = 0.60
	ColorPickerBarHeight   float32 = 18
	ColorPickerBarTrack    float32 = 8
	ColorPickerThumbSize   float32 = 16
	ColorPickerMarkerSize  float32 = 14
	ColorPickerSwatchSize  float32 = 20
	ColorPickerSwatchGap   float32 = 6
	ColorPickerSwatchCols  int     = 8
	ColorPickerCheckerSize float32 = 6
	ColorPickerRecentMax   int     = 8
	// ColorPickerBorder is the panel's hairline edge. The picker subtracts it
	// from its own width, so the parts map the pixels they draw on.
	ColorPickerBorder float32 = 1
	// ColorPickerChipWidth and ColorPickerChipHeight are each contrast sample:
	// two chips of this size hold a line of text between them.
	ColorPickerChipWidth  float32 = 32
	ColorPickerChipHeight float32 = 24

	// ColorPickerChannelPadX is the inset inside a channel box, between its
	// letter and its number. It is tighter than ControlPadX: three boxes share
	// the text row's width, and the letter already separates the number from
	// the box's edge.
	ColorPickerChannelPadX float32 = 8
	// ColorPickerChannelGap separates the channel boxes, the same small step
	// the segmented choices use, so a row of boxes reads as one control.
	ColorPickerChannelGap float32 = 4
	// ColorPickerBoxWidth is a channel box's basis: room for its letter and
	// three digits at the control type size, so a row that fits shows every
	// number in full.
	ColorPickerBoxWidth float32 = 56

	ColorWellSize float32 = 32
)

// The industrial indicator family. A gauge is a square dial; a tank and a
// thermometer are narrow vertical scales; an LED is a small round lamp; a knob
// is a square dial around a circular track; a seven-segment display is a wide
// panel. The caption gap keeps a title and value clear of the drawn body.
const (
	GaugeSize        float32 = 160
	GaugeArcWidth    float32 = 6
	GaugeNeedleWidth float32 = 2

	TankWidth  float32 = 72
	TankHeight float32 = 160

	ThermometerWidth  float32 = 64
	ThermometerHeight float32 = 160

	LEDSize float32 = 16

	KnobSize     float32 = 72
	KnobArcWidth float32 = 6

	SevenSegmentWidth  float32 = 96
	SevenSegmentHeight float32 = 44

	// IndustrialCaptionGap separates a title or value line from the drawn
	// body it names.
	IndustrialCaptionGap float32 = 4
	// AlarmBannerGap stacks alarm rows in one banner.
	AlarmBannerGap float32 = 6
)

// CalendarPadding is the air around a standalone month grid: 12, three grid
// steps, so the day cells and the month's buttons do not touch the panel's
// border.
const CalendarPadding float32 = 12

// The label family's geometry. A chip is a 28-high pill with 12 at the sides
// and 8 between its dot, icon and text; its dot is 8 across and its glyph 14.
// A tag is 24 high with 8 at the sides and 4 between its parts; its remove
// button is an 18 box with a 12 glyph, so it fits inside the tag's height.
const (
	ChipHeight    float32 = 28
	ChipPadX      float32 = 12
	ChipGap       float32 = 8
	ChipDotSize   float32 = 8
	ChipGlyphSize float32 = 14

	TagHeight      float32 = 24
	TagPadX        float32 = 8
	TagGap         float32 = 4
	TagGlyphSize   float32 = 14
	TagRemoveSize  float32 = 18
	TagRemoveGlyph float32 = 12
)

// The page widgets' geometry. A page header gaps its title, subtitle and
// actions by 12; a column rule stands 18 high with 12 of air on each side; a
// chosen-row indicator is a 4 by 20 bar; a message bar spaces its icon from its
// text by 8 and defaults the icon to 14. A metric card is 120 high with 20 of
// padding and 4 between its lines; a section is 20 from its body, 8 around its
// heading and 12 between title and note. A picker's mark is a 6 dot and its
// chevron 14; a destructive commit is at least 80 wide; a page-head icon button
// draws a 16 glyph. The keycap follows the kit's small hotkey cap: 16 high, an
// 11px legend, a 6px side pad and a 16px minimum width.
const (
	PageHeaderGap float32 = 12
	// PageHeaderStackGap separates the title row from the description below it.
	PageHeaderStackGap float32 = 2

	ColumnRuleWidth  float32 = 1
	ColumnRuleHeight float32 = 18
	ColumnRuleGap    float32 = 12

	// RowIndicator is Fluent 2's selection indicator: four wide, twenty high,
	// rounded at both ends.
	RowIndicatorWidth  float32 = 4
	RowIndicatorHeight float32 = 20

	MessageBarGap   float32 = 8
	MessageIconSize float32 = 14

	// An info bar pads 12 by 10, the frame the message samples use, so its
	// text sits off the tint without every caller choosing an inset.
	InfoBarPadX float32 = 12
	InfoBarPadY float32 = 10

	PickerMarkSize  float32 = 6
	PickerGlyphSize float32 = 14

	DangerButtonMinWidth float32 = 80

	MetricCardHeight  float32 = 140
	MetricCardPadding float32 = 24
	MetricCardGap     float32 = 6

	SectionGap       float32 = 40
	SectionHeaderGap float32 = 8
	SectionTitleGap  float32 = 12

	IconButtonGlyphSize float32 = 16

	KeycapSize     float32 = 11
	KeycapPadX     float32 = 6
	KeycapHeight   float32 = 16
	KeycapMinWidth float32 = 16
)

// The settings family. A card pads 16 and keeps 68 high, so a row with one line
// of text still has the air of WinUI's SettingsCard. Its icon takes 20 with 20
// before the header, the trailing control sits 24 after the header column, and
// a clickable card adds a 14 action glyph with 14 of gap. A card takes the 8
// corner of the kit's other raised surfaces rather than WinUI's 4.
//
// An expander shares the card's padding above and below but leaves 4 at the
// trailing edge for its 32 chevron, so the glyph sits near the edge as WinUI's
// does. An item starts 56 in, past the header's icon column (16 + 20 + 20),
// keeps 52 high with 8 above and below, and paints its own top hairline. A
// plain item ends 44 from the edge, where the expander header's content ends;
// the 4 + 32 + 8 of the chevron and its gap make that 44, so a control in an
// item lines up with one in the header. A clickable item ends 16 and its 14
// glyph with 14 of gap takes the rest, keeping the same 44.
const (
	SettingsCardMinHeight   float32 = 68
	SettingsCardMinWidth    float32 = 148
	SettingsCardPadX        float32 = 16
	SettingsCardPadY        float32 = 16
	SettingsCardIconSize    float32 = 20
	SettingsCardIconGap     float32 = 20
	SettingsCardGap         float32 = 24
	SettingsCardActionGap   float32 = 14
	SettingsCardActionGlyph float32 = 14

	SettingsItemMinHeight      float32 = 52
	SettingsItemPadY           float32 = 8
	SettingsItemPadEnd         float32 = 16
	SettingsItemPadEndNoAction float32 = SettingsExpanderPadEnd + SettingsExpanderChevronBox + SettingsExpanderChevronGap
	SettingsItemIndent         float32 = SettingsCardPadX + SettingsCardIconSize + SettingsCardIconGap

	SettingsExpanderPadEnd       float32 = 4
	SettingsExpanderChevronBox   float32 = 32
	SettingsExpanderChevronGlyph float32 = 14
	SettingsExpanderChevronGap   float32 = 8
	// SettingsExpanderBottomPad keeps the last item's hover fill clear of the
	// card's lower corners: MyGo paints a child's fill squarely, so a
	// full-bleed fill against the edge would square off the rounded corner the
	// card draws.
	SettingsExpanderBottomPad float32 = 8
)

// The two compiled themes every caller shares. Compile once and keep the
// result; a variant is a new palette compiled with theme.Compile.
var (
	darkTheme  = theme.Compile(theme.Dark())
	lightTheme = theme.Compile(theme.Light())
)

// Theme returns the kit's dark theme: the shell recedes, the picture and the
// status words carry the contrast.
//
// The theme is shared, so a caller must not modify it; a variant is a new
// palette compiled with theme.Compile.
func Theme() *ui.Theme {
	return darkTheme
}

// LightTheme returns the kit's light theme. It shares the geometry and type
// scale with Theme; only colors and shadows differ.
func LightTheme() *ui.Theme {
	return lightTheme
}

// The breadcrumb family. A step is a 32-high box padding 8 at both ends, the
// select row's inset, so its hover fill hugs the label; the chevron between
// steps is a 12 glyph, WinUI's separator size, and the two paddings around it
// put the labels 28 apart as in a tab strip. The ellipsis that replaces the
// steps which do not fit is an icon button of the same height and inset, with
// the 16 glyph step (IconButtonGlyphSize) because it is a control rather than
// the separator's mark.
const (
	BreadcrumbItemPadX    float32 = 8
	BreadcrumbChevronSize float32 = 12
)

// The navigation controls. A tab strip and a segmented control are one line of
// mutually exclusive choices, so both take InlineHeight and line up with the
// other controls. A tab fills that height with its fill; the segmented track
// pads 2 around segments one step shorter, so the chosen segment's fill stays
// inside the track's edge. The strip gaps 4 on the grid; the segmented gaps 2,
// because its padding and fill already separate the segments. Both pad 12
// horizontally: one step past the input's ControlPadX, short of the middle
// button's 14, which reads as a choice rather than a field.
const (
	TabsPaddingX float32 = 12
	TabsGap      float32 = 4

	SegmentedPadding     float32 = 2
	SegmentedSegmentPadX float32 = 12
	SegmentedGap         float32 = 2
)

// The menu family. A menu row takes the select option's inset, corner and glyph
// size from the select tokens (SelectItemPadY, SelectItemPadX, SelectGlyphSize)
// on purpose: the menu and the select's popup are one surface family, and
// copying the values here would let them drift. Only what differs from a select
// remains here: the row's own gap to its shortcut, and the air around a
// separator.
const (
	MenuItemGap      float32 = 8
	MenuSeparatorGap float32 = 4
)

// The command palette. The panel is the dialog's raised surface with a tighter
// inset; the query field spans it, a hairline parts it from the list, and the
// list caps its height so a long set scrolls rather than runs down the window.
// A row takes the inline height, so it lines up with the menu and select rows.
// The empty line holds a 48 band, enough for one line of guidance without the
// panel collapsing to the field. The 16 icon is the menu row's glyph step.
//
// The panel hangs from the top edge rather than sitting in the middle: the
// list changes height as the query narrows, and a centered panel would move
// by half of every change. TopInset is the title bar's 40 band plus 24 of
// air, so the panel clears the window controls and the first row still sits
// under the reading eye; BottomInset is the air a long list keeps above the
// window's bottom edge.
const (
	CommandPalettePadding     float32 = 8
	CommandPaletteGap         float32 = 8
	CommandPaletteMaxHeight   float32 = 320
	CommandPaletteEmptyHeight float32 = 48
	CommandPaletteIconSize    float32 = 16
	CommandPaletteTopInset    float32 = 64
	CommandPaletteBottomInset float32 = 24
)

// The empty and placeholder family. An empty state stacks its slots 8 apart
// and stops its content at 320, so one line of guidance does not run across a
// wide window; its icon takes the 32 step, above the largest control glyph,
// because it carries the state rather than marking a control. A spinner without
// a size takes IconSize, the box of an icon beside body text. A skeleton text
// bar and its gap together fill BodyLine, so a placeholder paragraph and the
// text that replaces it stand the same height.
const (
	EmptyGap      float32 = 8
	EmptyIconSize float32 = 32
	EmptyMaxWidth float32 = 320

	SkeletonTextGap float32 = 8
	// SkeletonTextLineHeight is the bar that leaves the gap out of BodyLine.
	SkeletonTextLineHeight float32 = BodyLine - SkeletonTextGap
)

// The slider's geometry. The 16 thumb is the smallest round target that still
// reads beside a body line and holds the 4 track centered in it; the slider
// pads half a thumb at each end so the thumb never crosses the edge. Track and
// fill share the half-height corner, so a 4 track reads as a capsule.
const (
	SliderTrackHeight float32 = 4
	SliderThumbSize   float32 = 16
	// SliderMinWidth is the narrowest a slider draws in. MyGo's own Slider
	// takes Space(20) of its 4 spacing, 80, so the same floor keeps an
	// unconstrained slider in a row a usable track instead of collapsing to
	// the thumb's width.
	SliderMinWidth float32 = 80
)

// The scrub label's geometry. ScrubTravel is how far the pointer travels to
// cross the whole range: 200 DIPs, about the width of a wide field, so a
// narrow range and a wide one take the same gesture. ScrubFineFactor is what
// Shift multiplies that pace by, a tenth, so fine adjustment needs a steady
// hand rather than a magnifier. ScrubPageSteps is what Page Up and Page Down
// take, the ten steps a page key moves a slider by elsewhere. ScrubGap parts
// the caption from the value, the step of a row of controls.
const (
	ScrubTravel     float32 = 200
	ScrubFineFactor float32 = 0.1
	ScrubPageSteps  float64 = 10
	ScrubGap        float32 = 8
)

// The disclosure family. The trigger shares the menu and select row's inset and
// body-glyph step (SelectItemPadY, SelectItemPadX, SelectGlyphSize and
// MenuItemGap), so the surfaces do not drift. The panel hangs 4 below its
// trigger. The optional guide rule is 1 wide with 8 of air before the body, so
// the body starts one step in from the trigger's label; a panel without the
// guide pads the same 8 horizontally, so its body lines up with the header
// text's leading edge instead of the trigger's edge. Accordion sections stack 4
// apart for the same reason the kit separates hover rows (HoverRowGap): both
// triggers and headers paint a hover fill, so the highlights must not touch.
const (
	CollapsiblePadY      float32 = SelectItemPadY
	CollapsiblePadX      float32 = SelectItemPadX
	CollapsibleGlyphGap  float32 = MenuItemGap
	CollapsibleGlyphSize float32 = SelectGlyphSize
	CollapsiblePanelGap  float32 = 4

	CollapsibleGuideWidth float32 = 1
	CollapsibleGuideGap   float32 = 8

	AccordionGap float32 = 4
)

// The tree family. A row pads 4 above and below and takes the select option's
// 8 at both ends, so a tree row and a popup row share one inset; its start adds
// one TreeIndent step per level to that same 8, so a child's label begins
// exactly one step past its parent's at every depth. The indent is a tree-only
// step and stays apart from the row inset: every row keeps the 8 and only the
// start edge moves. The row's icon, label, badge and chevron take the menu
// row's 8 apart, the step of a row of controls. Rows paint hover fills, so the
// tree stacks them with HoverRowGap from the row family above. The 4 above and
// below is a tree-only step: the select option's 6 is the right air for a
// popup, but over a tree's many rows it spreads every level too far apart.
//
// TreeRowMinHeight is the row's border-box height with a badge in it: two row
// paddings plus the badge's line and its two paddings. Every row takes it, so a
// badge, taller than the body text a plain row holds, cannot change the row's
// pitch beside its unbadged neighbours.
const (
	TreeRowPadY      float32 = 4
	TreeRowPadX              = SelectItemPadX
	TreeIndent       float32 = 16
	TreeGap                  = MenuItemGap
	TreeRowMinHeight         = 2*TreeRowPadY + BadgeLine + 2*BadgePadY
)

// The dock layout. A tabset header is 40 high: the 32 tab sits inside 4 of air
// above and below, so a tab lines up with the kit's other 32-high controls and
// leaves room for the 4 corner. A tab gaps 2 and pads 10 at both ends, one step
// inside the kit's tab strip, because a dock tab also carries a close button.
// The tab caps at 220 so a long title does not push its neighbours out; a pinned
// tab takes 36 and shows its icon alone. The header's actions are 24 boxes with
// a 14 glyph, the step of a small icon button.
//
// A border keeps a 32 rail (28 along the top or bottom) and opens to 240; a
// floating panel starts at 360 by 260 and never shrinks below 180 by 140. The
// 6 resize handle is the same grip the split divider takes; the four corner
// handles share it. A new panel starts 40 in from the corner and steps 24 from
// the one before, so panels do not cover each other.
//
// A move marks where it would land: a 2-wide bar in a tab strip, 6 inside its
// edges, and a 1-wide outline over a 14 percent wash in a body, while the rest
// of a body merely dragged over takes a 10 percent wash so its content stays
// readable.
const (
	DockTabStripHeight float32 = 40
	DockTabStripInset  float32 = 4
	DockTabStripGap    float32 = 2
	DockTabHeight              = InlineHeight
	DockTabPaddingX    float32 = 10
	DockTabGap         float32 = 6
	DockTabGlyphSize   float32 = 14
	DockTabMaxWidth    float32 = 220
	DockTabMinWidth    float32 = 72
	DockTabPinnedWidth float32 = 36
	DockTabCloseSize   float32 = 18
	DockTabCloseGlyph  float32 = 12
	DockGroupDotSize   float32 = 6

	DockHeaderActionSize  float32 = 24
	DockHeaderActionGlyph float32 = 14

	DockBorderRail float32 = 32
	DockBorderBar  float32 = 28
	DockBorderSize float32 = 240

	// DockSplitFixedSize is a fixed pane's size when Ratio leaves it zero.
	DockSplitFixedSize float32 = 240

	DockFloatWidth     float32 = 360
	DockFloatHeight    float32 = 260
	DockFloatMinWidth  float32 = 180
	DockFloatMinHeight float32 = 140
	DockFloatHandle    float32 = 6

	DockDropBar       float32 = 2
	DockDropInset     float32 = 6
	DockDropFillAlpha float32 = 0.14
	DockDropTintAlpha float32 = 0.10

	DockFloatCascadeStart float32 = 40
	DockFloatCascade      float32 = 24
)
