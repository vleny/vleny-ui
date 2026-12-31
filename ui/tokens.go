package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// The window frame: both bands stay fixed, so a busy page can only take the
// room between them.
const (
	titleBarHeight = 40
	// titleBarStartInset and titleBarEndInset keep the band's content clear of
	// the window controls; the controls' own width is added at build.
	titleBarStartInset   float32 = 14
	titleBarEndInset     float32 = 10
	titleBarGap          float32 = 8
	titleBarContextWidth float32 = 320

	// StatusBarHeight is the band at the bottom edge. A status entry is 24
	// high: enough of a target to click without reading the bar, inside the
	// 28 band with 2 of air above and below.
	StatusBarHeight             = 28
	statusBarItemHeight         = 24
	statusBarPaddingX   float32 = 12
	statusBarGap        float32 = 8
	statusItemPaddingX  float32 = 8
	// statusItemGap separates a status entry's glyph and spinner from its text.
	// The caption's 12/18 pair leaves room for the 16 glyph in the 24 entry.
	statusItemGap          float32 = 6
	statusItemGlyphSize    float32 = 16
	statusItemProgressSize float32 = 16
	// statusDividerWidth and statusDividerHeight size the rule between two
	// groups of status entries; the height clears the single-line text.
	statusDividerWidth  float32 = 1
	statusDividerHeight float32 = 12
)

// The page frame: the head, the toolbar, the two sidebars and the column every
// project page shares.
const (
	// The toolbar's inset is (44-32)/2, which centers a 32-high control in the
	// band; its 1px bottom rule counts inside the height, so the control sits
	// half a pixel past the content box on each side. toolbarGap is the
	// row-of-controls step the bar shares with every other row.
	toolbarHeight           = 44
	toolbarPaddingY float32 = 6
	toolbarPaddingX float32 = 8
	toolbarGap      float32 = 8

	// The command bar shares the toolbar band. A command is the inline 32
	// control; a bottom label takes the caption step under a 16 glyph, so the
	// command grows to 36 and the band takes 4 above and below instead of the
	// toolbar's 6.
	commandGlyphSize    float32 = 16
	commandPadX         float32 = 8
	commandBottomHeight float32 = 36
	commandBottomPadY   float32 = 4
	commandBottomGap    float32 = 2

	SidebarWidth = 248
	// SidebarRailWidth is the folded sidebar: room for one centred icon row.
	SidebarRailWidth = 56
	// NavFoldWidth is the window width under which the sidebar folds on its
	// own. A wider window unfolds it again unless the user folded it by hand.
	NavFoldWidth float32 = 1280

	iconButtonSize = 32
	IconSize       = 18

	InlineHeight = 32 // controls inside a table row or a field

	// controlPadY and controlPadX are the inner padding of a single-line
	// control. 32 high less the 22 line height leaves 5 above and below, which
	// centers the text vertically; this is not an omission from the 4px grid,
	// do not round it to 6. The text input and the select's trigger share it.
	controlPadY float32 = 5
	controlPadX float32 = 10

	// Spacing follows Fluent 2's 4px grid: 4, 8, 12, 16, 20, 24, 32,
	// 40, 48. Only tight stacks of text, such as a label over its description,
	// step down to 2.
	PageSidePadding = 32

	// hoverRowGap separates rows that paint a hover fill. The fill runs to the
	// row's own edge, so the space has to sit between rows, not inside them: a
	// padding change would leave the two highlights touching.
	hoverRowGap float32 = 4

	// PageColumnWidth is the width of the single column a project page shares.
	// The page's own layout, including the gaps between its blocks, belongs to
	// the application.
	PageColumnWidth float32 = 720

	// ruleHeight is every hairline the kit draws: a divider, a table rule, a
	// menu separator.
	ruleHeight float32 = 1

	// NavPanePadding and navPaneGap are the navigation pane's inset and the
	// step between its sections; navItemGap is the step inside one row.
	NavPanePadding float32 = 8
	navPaneGap     float32 = 2
	navItemGap     float32 = 8

	// navSectionIndent is how far a section's rows sit in from its heading, so
	// a group reads as a level below its title; navSectionGuideInset is where
	// the hairline joining the two runs, between the heading's edge and the
	// rows' inset.
	navSectionIndent     float32 = 12
	navSectionGuideInset float32 = 8

	// navSectionGap is the space above a foldable section. MyGo puts 12 above
	// a section unless it is the pane's first child; the kit keeps a foldable
	// section in a box it pads itself, so the gap is the same at every
	// position and the section's own top edge stays on the heading, where the
	// chevron and the heading's fill band are placed.
	navSectionGap float32 = 12

	// A foldable section's heading is a row of the pane, as WinUI 3's
	// expandable navigation items are: the item row's padding and gap, with the
	// small chevron at its trailing edge. navSectionChevronSize matches the
	// 12 DIP disclosure glyph WinUI 3 puts there.
	navSectionHeadPadY    float32 = 6
	navSectionHeadPadX    float32 = 8
	navSectionChevronSize float32 = 12

	// navRailGlyphSize is the icon a folded pane's row shows. MyGo's
	// SidebarItem draws its icon at 16 whatever size the kit asks, and the
	// rail centers that glyph, so the token records the base's value.
	navRailGlyphSize float32 = 16
	// NavRailItemPadX centers that glyph in the rail's content: the 56 rail
	// less the pane's 8 inset on each side, less the 16 glyph, halved.
	NavRailItemPadX float32 = (SidebarRailWidth - 2*NavPanePadding - navRailGlyphSize) / 2

	// textAreaMinHeight and textAreaPadY are the multi-line input's own box: a
	// text area starts its text one step lower than an inline control.
	textAreaMinHeight float32 = 80
	textAreaPadY      float32 = 6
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
	choiceBoxSize = 16
	radioDotSize  = 6
	// radioDotHoverSize and radioDotPressSize are the dot under the pointer and
	// while pressed.
	radioDotHoverSize = 7
	radioDotPressSize = 5

	choiceGap     = 8
	choiceGapWide = 16

	switchWidth    = 36
	switchHeight   = 20
	switchKnobSize = 16
	// switchKnobHoverSize and switchKnobPressWidth size the handle under the
	// pointer and while pressed; the pressed height stays the hover's.
	switchKnobHoverSize  = 18
	switchKnobPressWidth = 21
)

// The anchored overlays. A popover and a select's popup share the elevated
// surface, the large corner and the overlay shadow, whose one-pixel ring is
// the panel's only outline; the popover pads 6 and hangs 6 from its anchor,
// while the select's popup pads 4 and hangs dropdownGap from its trigger.
// WinUI lays the chosen option over the trigger; MyGo's anchored layer places
// a panel beside its anchor and cannot offset it by a row's place, so the kit
// falls back to the standard drop-down: the gap keeps the panel's ring off the
// trigger's, and dropdownEdgeMargin keeps it off the window's edges. The
// select's trigger takes InlineHeight and
// controlPadY/controlPadX, so it lines up with an input; its options pad 6 by
// 8, a looser line and a tighter inset than the trigger, so a stack of labels
// reads as one column. A chosen option marks its leading edge with a 3 by 16
// accent bar; every row reserves the slot, so labels stay in one column. Past
// selectPopupMaxHeight the popup scrolls, as WinUI's max drop-down height
// does. 6 is the popover gap, and the 14 glyph follows the small icon button's
// step beside the body text. The width bounds keep a short body from shrinking
// to its longest word and a long one from running across the window.
const (
	popoverPadding  float32 = 6
	popoverGap      float32 = 6
	popoverMinWidth float32 = 180
	popoverMaxWidth float32 = 320

	selectPopupPadding float32 = 4
	// selectPopupMaxHeight caps the popup before it scrolls: WinUI's
	// MaxDropDownHeight, about fifteen option rows and the panel's inset.
	selectPopupMaxHeight float32 = 504
	// dropdownGap separates a dropdown's panel from its trigger. A flush panel
	// doubles the two borders into one thick line; 4 leaves the trigger's ring
	// and the panel's apart, as the kit's other floating surfaces do.
	dropdownGap float32 = 4
	// dropdownEdgeMargin keeps a dropdown this far from the window's edges
	// when it has to move along to fit, past the shared 4. It also bounds the
	// panel's height to the room it finds.
	dropdownEdgeMargin float32 = 8
	SelectItemPadY     float32 = 6
	SelectItemPadX     float32 = 8
	// selectPillWidth and selectPillHeight size the bar that marks the
	// chosen option at its leading edge. They are WinUI's ComboBoxItem pill.
	selectPillWidth  float32 = 3
	selectPillHeight float32 = 16
	// selectPillRadius rounds the bar's ends. The radius ladder starts at 4,
	// which would make a 3-wide bar a lozenge; WinUI rounds the pill by 1.5,
	// half its width.
	selectPillRadius float32 = 1.5
	// selectGap separates a select's text from the chevron and the pill.
	selectGap float32 = 6
	// selectGlyphSize is the chevron and menu check size beside the body text.
	selectGlyphSize float32 = 14

	// tooltipPaddingY and tooltipPaddingX are the tip's own inset; the tip
	// hangs popoverGap from its anchor, the shared floating-panel gap.
	tooltipPaddingY float32 = 4
	tooltipPaddingX float32 = 8
)

// The teaching tip. WinUI 3 sizes its 320 wide tip across a 336 ceiling and
// reserves a strip on each side that only carries the tail; the kit measures
// the visible body instead, so teachingTipWidth is the panel's own width and
// 336 keeps the platform's ceiling. The body pads 12. The tail is 20 long and 10 deep, its base one
// DIP under the panel's edge so the panel's hairline does not cross it, and
// its centre no nearer than 12 + half its length to the panel's ends; a
// corner placement keeps that centre 28 from the near edge. The header's icon
// is 24 with 12 to the titles, which sit 2 apart; the body and the footer
// follow the header 12 down; the footer's two buttons sit 8 apart. The header
// X is 40 square with a 16 glyph, and the titles keep 28 clear for it. An
// untargeted tip sits 24 above the window's bottom edge.
const (
	teachingTipWidth     float32 = 320
	teachingTipMaxWidth  float32 = 336
	teachingTipMinHeight float32 = 40
	teachingTipMaxHeight float32 = 520
	teachingTipPadding   float32 = 12

	teachingTipTailLong    float32 = 20
	teachingTipTailShort   float32 = 10
	teachingTipTailOverlap float32 = 1
	teachingTipTailEdge    float32 = 12
	teachingTipTailCorner  float32 = 28

	teachingTipIconSize   float32 = 24
	teachingTipIconGap    float32 = 12
	teachingTipTitleGap   float32 = 2
	teachingTipSectionGap float32 = 12
	teachingTipFooterGap  float32 = 8

	teachingTipCloseSize    float32 = 40
	teachingTipCloseGlyph   float32 = 16
	teachingTipCloseReserve float32 = 28

	teachingTipUntargetedMargin float32 = 24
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
	dialogPaddingY   float32 = 16
	dialogPaddingX   float32 = 20
	dialogSectionGap float32 = 12
	dialogHeaderGap  float32 = 4
	dialogFooterGap  float32 = 8
)

// DialogMaxHeight caps a dialog's panel in DIPs, the 756 WinUI gives
// its ContentDialog. Past it the body scrolls instead of the panel growing:
// a dialog taller than the screen hides both its heading and its actions, so
// the cap is what keeps a long record dialog usable. The value lives in theme
// with the rest of the modal policy.
const DialogMaxHeight = theme.DialogMaxHeight

// DialogScrimAlpha is how much of the page the backdrop keeps visible. The
// panel carries elevation and its own border, so the scrim only has to pull
// the page back: below half, the two layers read alike; above two thirds, the
// window looks blank rather than dimmed. The value lives in theme with the
// rest of the modal policy.
const DialogScrimAlpha = theme.DialogScrimAlpha

// DrawerSizeDefault is the width of a drawer on a side edge, or its height on
// the bottom edge, when the caller gives no size: wide enough for a form's
// labels and values at the drawer's 24 DIP padding.
const DrawerSizeDefault float32 = 320

// The drawer frame. A drawer pads 24 around its content, one step wider than a
// dialog: it runs the window's full height, so the heading and the first field
// need more air to read as chrome rather than as page content. A title and its
// description sit 4 apart, the header, body and footer 16 apart, and the
// footer's buttons 8 apart. A hairline parts the header and the footer from
// the scrolling body, 12 from its chrome.
const (
	drawerPadding    float32 = 24
	drawerSectionGap float32 = 16
	drawerRuleGap    float32 = 12
)

// The dialog's content shapes. A titled section parts its title from its body
// by 8 and from the rule beside the title by 12; a read-only table's header and
// rows take their measured heights and one column gap.
const (
	dialogTableHeaderHeight float32 = 32
	dialogTableRowHeight    float32 = 32
	tableRowGap             float32 = 16
	dialogSectionTitleGap   float32 = 12
	dialogSectionBodyGap    float32 = 8
)

// The toast frame. The viewport keeps 16 off the window's corner and stacks
// toasts 8 apart. A toast pads 10 by 14 and sets a 16 icon 10 from its text.
// The 10s and 14 are deliberate optical steps off the 4px grid: 10 balances
// the 16 icon above and below and keeps it from crowding the text, and 14
// matches the small text button's side padding so an action lines up with the
// title. 360 caps the width so a long description wraps instead of spanning a
// wide window.
const (
	toastViewportPadding float32 = 16
	toastViewportGap     float32 = 8
	toastMaxWidth        float32 = 360
	toastGap             float32 = 10
	toastPaddingY        float32 = 10
	toastPaddingX        float32 = 14
	toastIconSize        float32 = 16
	toastTextGap         float32 = 2
)

// The type scale. Every size in the app is one of these pairs. It follows
// Fluent 2: title 28, subtitle 20, body 14, control 14, caption 12,
// with a 32 display for a figure. The ladder itself lives in theme, together
// with the native FontSize it compiles to; these names stay exported for
// callers that align their own layout.
const (
	PageTitleSize   = theme.PageTitleSize
	PageTitleLine   = theme.PageTitleLine
	MetricSize      = theme.MetricSize
	MetricLine      = theme.MetricLine
	TitleSize       = theme.TitleSize
	TitleLine       = theme.TitleLine
	BodySize        = theme.BodySize
	BodyLine        = theme.BodyLine
	MetaSize        = theme.MetaSize
	MetaLine        = theme.MetaLine
	ControlTextSize = theme.ControlTextSize
	ControlTextLine = theme.ControlTextLine
	badgeSize       = theme.BadgeSize
	badgeLine       = theme.BadgeLine
)

// The two text weights the kit sets directly. MyGo's default is 400.
const (
	fontWeightMedium   = 500
	FontWeightSemibold = 600
)

// The button family. A button's height, side padding and label size climb the
// three steps: 12 for the small size, 14 for the middle, 16 for the large. An
// icon button's box is 1.8 times a custom glyph and rounded by a sixth of the
// box; the three fixed boxes take the small, medium and large corners from the
// theme.
const (
	buttonHeightSmall  float32 = 24
	buttonPadXSmall    float32 = 8
	buttonTextSmall    float32 = 12
	buttonHeightMiddle float32 = 32
	buttonPadXMiddle   float32 = 14
	buttonTextMiddle   float32 = 14
	buttonHeightLarge  float32 = 40
	buttonPadXLarge    float32 = 16
	buttonTextLarge    float32 = 16
	// buttonGap separates a button's glyph from its label.
	buttonGap float32 = 6

	actionIconBoxSmall    float32 = 24
	actionIconGlyphSmall  float32 = 14
	actionIconBoxMiddle   float32 = 36
	actionIconGlyphMiddle float32 = 20
	actionIconBoxLarge    float32 = 44
	actionIconGlyphLarge  float32 = 24

	actionIconBoxRatio      float32 = 1.8
	actionIconRadiusDivisor float32 = 6
)

// Hover borders and muted danger ink. A choice control has to show its edge, so
// its border lifts toward the text color; a danger glyph at rest stays quieter
// than its hover tone.
const (
	choiceBorderHoverLift float32 = 0.25
	dangerGlyphRestAlpha  float32 = 0.66
)

// The data-display family's geometry. A badge hugs its caption with 1 above and
// below and 6 at the sides; its 12/18 caption pair and small corner come from
// the type scale and theme tokens. A progress bar is 6 high, so its corner is
// 3. An avatar is 32 across by default.
const (
	badgePadY float32 = 1
	badgePadX float32 = 6

	progressHeight float32 = 6
	// ProgressRingSize is the ring's default diameter: the inline control
	// height, so a ring sits in a field row beside text.
	ProgressRingSize float32 = InlineHeight
	// progressRingStroke is the arc's share of the diameter, as WinUI 3's
	// ring takes; the arc never thins past a DIP.
	progressRingStroke float32 = 0.1
	// progressRingSteps is how many segments an arc is stroked at: fine
	// enough that the curve reads smooth at 32 DIPs and at 96 DIPs.
	progressRingSteps = 64

	AvatarSize float32 = 32

	// colorSwatchSize is the color field's swatch: 18 square, large enough to
	// read inside a 32-high control without becoming the control.
	colorSwatchSize float32 = 18
)

// The color picker. The panel is 264 wide: one step under the popover's 320
// cap, so eight 20 swatches with 6 between them fit with room to spare, and a
// saturation/value area at a 5:3 ratio reads as two axes rather than a band.
// A channel bar is 18 high around an 8 track; its 16 thumb is the slider's
// round target. The transparency checkerboard takes 6 squares, small enough
// that a translucent color still reads through it. A color well is the 32-high
// control row's square, and its swatch takes colorSwatchSize inside it.
const (
	ColorPickerWidth float32 = 264
	// colorPickerMinWidth keeps the text row and the notation switch usable;
	// a narrower request is clamped to it.
	colorPickerMinWidth    float32 = 160
	colorPickerPadding     float32 = 12
	colorPickerGap         float32 = 8
	colorPickerSquareRatio float32 = 0.60
	colorPickerBarHeight   float32 = 18
	colorPickerBarTrack    float32 = 8
	colorPickerThumbSize   float32 = 16
	colorPickerMarkerSize  float32 = 14
	colorPickerSwatchSize  float32 = 20
	colorPickerSwatchGap   float32 = 6
	colorPickerSwatchCols  int     = 8
	colorPickerCheckerSize float32 = 6
	colorPickerRecentMax   int     = 8
	// colorPickerBorder is the panel's hairline edge. The picker subtracts it
	// from its own width, so the parts map the pixels they draw on.
	colorPickerBorder float32 = 1
	// colorPickerChipWidth and colorPickerChipHeight are each contrast sample:
	// two chips of this size hold a line of text between them.
	colorPickerChipWidth  float32 = 32
	colorPickerChipHeight float32 = 24

	// colorPickerChannelPadX is the inset inside a channel box, between its
	// letter and its number. It is tighter than controlPadX: three boxes share
	// the text row's width, and the letter already separates the number from
	// the box's edge.
	colorPickerChannelPadX float32 = 8
	// colorPickerChannelGap separates the channel boxes, the same small step
	// the segmented choices use, so a row of boxes reads as one control.
	colorPickerChannelGap float32 = 4
	// colorPickerBoxWidth is a channel box's basis: room for its letter and
	// three digits at the control type size, so a row that fits shows every
	// number in full.
	colorPickerBoxWidth float32 = 56

	ColorWellSize float32 = 32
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
	chipHeight    float32 = 28
	chipPadX      float32 = 12
	chipGap       float32 = 8
	chipDotSize   float32 = 8
	chipGlyphSize float32 = 14

	tagHeight      float32 = 24
	tagPadX        float32 = 8
	tagGap         float32 = 4
	tagGlyphSize   float32 = 14
	tagRemoveSize  float32 = 18
	tagRemoveGlyph float32 = 12
)

// The page widgets' geometry. A column rule stands 18 high with 12 of air on
// each side; a chosen-row indicator is a 4 by 20 bar; a message bar spaces its
// icon from its text by 8 and defaults the icon to 14. A picker's mark is a 6
// dot and its chevron 14; a destructive commit is at least 80 wide; a page-head
// icon button draws a 16 glyph. The keycap follows the kit's small hotkey cap:
// 16 high, an 11px legend, a 6px side pad and a 16px minimum width.
const (
	columnRuleWidth  float32 = 1
	ColumnRuleHeight float32 = 18
	columnRuleGap    float32 = 12

	// RowIndicator is Fluent 2's selection indicator: four wide, twenty high,
	// rounded at both ends.
	rowIndicatorWidth  float32 = 4
	rowIndicatorHeight float32 = 20

	messageBarGap   float32 = 8
	messageIconSize float32 = 14

	// An info bar pads 12 by 10, the frame the message samples use, so its
	// text sits off the tint without every caller choosing an inset.
	InfoBarPadX float32 = 12
	InfoBarPadY float32 = 10

	pickerMarkSize  float32 = 6
	pickerGlyphSize float32 = 14

	dangerButtonMinWidth float32 = 80

	iconButtonGlyphSize float32 = 16

	keycapSize     float32 = 11
	keycapPadX     float32 = 6
	keycapHeight   float32 = 16
	keycapMinWidth float32 = 16
)

// The card family. A card pads 16 and steps 12 between its header, body and
// footer, so a short card still reads as one surface rather than a stack that
// touches. Its icon takes 20 with 12 before the header, a step lighter than the
// settings row because a card is read as content, not as a control; the title
// and the description sit 2 apart, the tight stack text pairs use. Trailing
// header actions sit 4 apart, the step between adjacent small controls; the
// meta row under the header sits 8 under it and spaces its items by the same
// step. A footer's actions sit 8 apart, the step between sibling buttons.
const (
	cardPadX      float32 = 16
	cardPadY      float32 = 16
	cardGap       float32 = 12
	cardIconSize  float32 = 20
	cardIconGap   float32 = 12
	cardTitleGap  float32 = 2
	cardMetaGap   float32 = 8
	cardActionGap float32 = 4
	cardFooterGap float32 = 8
)

// The settings family. A settings card pads 16 and keeps 68 high, so a row with one line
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
	settingsCardMinHeight   float32 = 68
	settingsCardMinWidth    float32 = 148
	settingsCardPadX        float32 = 16
	settingsCardPadY        float32 = 16
	settingsCardIconSize    float32 = 20
	settingsCardIconGap     float32 = 20
	settingsCardGap         float32 = 24
	settingsCardActionGap   float32 = 14
	settingsCardActionGlyph float32 = 14

	settingsItemMinHeight      float32 = 52
	settingsItemPadY           float32 = 8
	settingsItemPadEnd         float32 = 16
	settingsItemPadEndNoAction float32 = settingsExpanderPadEnd + settingsExpanderChevronBox + settingsExpanderChevronGap
	settingsItemIndent         float32 = settingsCardPadX + settingsCardIconSize + settingsCardIconGap

	settingsExpanderPadEnd       float32 = 4
	settingsExpanderChevronBox   float32 = 32
	settingsExpanderChevronGlyph float32 = 14
	settingsExpanderChevronGap   float32 = 8
	// settingsExpanderBottomPad keeps the last item's hover fill clear of the
	// card's lower corners: MyGo paints a child's fill squarely, so a
	// full-bleed fill against the edge would square off the rounded corner the
	// card draws.
	settingsExpanderBottomPad float32 = 8
)

// The expander family. WinUI 3's Expander is a 48-high header over a panel
// padded 16, both inside one card: the header pads 16 from the leading edge and
// leaves 8 after its 32 chevron box, which sits 20 past the title, and the
// panel pads 16 all round. The kit takes those insets and WinUI's 12-glyph
// chevron; the header icon adds the card's 20 with 12 before the title, the
// card header's step, because an expander header is read as content. The card
// keeps the kit's small 4 corner, WinUI's ControlCornerRadius, and splits the
// header's raised fill from the panel's surface with a hairline.
const (
	// expanderMinWidth is WinUI's FlyoutThemeMinWidth, which the Expander takes
	// as its MinWidth: a card narrow enough to lose its title and chevron reads
	// as broken rather than compact.
	expanderMinWidth     float32 = 96
	expanderMinHeight    float32 = 48
	expanderPadX         float32 = 16
	expanderPadEnd       float32 = 8
	expanderIconSize     float32 = 20
	expanderIconGap      float32 = 12
	expanderChevronGap   float32 = 20
	expanderChevronBox   float32 = 32
	expanderChevronGlyph float32 = 12
	expanderContentPad   float32 = 16
)

// The two compiled themes every caller shares live in theme. These wrappers
// keep the kit's original entry points; they return the same shared pointers.
func Theme() *ui.Theme {
	return theme.Theme()
}

// LightTheme returns the kit's light theme. It shares the geometry and type
// scale with Theme; only colors and shadows differ.
func LightTheme() *ui.Theme {
	return theme.LightTheme()
}

// The breadcrumb family. A step is a 32-high box padding 8 at both ends, the
// select row's inset, so its hover fill hugs the label; the chevron between
// steps is a 12 glyph, WinUI's separator size, and the two paddings around it
// put the labels 28 apart as in a tab strip. The ellipsis that replaces the
// steps which do not fit is an icon button of the same height and inset, with
// the 16 glyph step (iconButtonGlyphSize) because it is a control rather than
// the separator's mark.
const (
	breadcrumbItemPadX    float32 = 8
	breadcrumbChevronSize float32 = 12
)

// The navigation controls. A tab strip and a segmented control are one line of
// mutually exclusive choices, so both take InlineHeight and line up with the
// other controls. A tab fills that height with its fill; the segmented track
// pads 2 around segments one step shorter, so the chosen segment's fill stays
// inside the track's edge. The strip gaps 4 on the grid; the segmented gaps 2,
// because its padding and fill already separate the segments. Both pad 12
// horizontally: one step past the input's controlPadX, short of the middle
// button's 14, which reads as a choice rather than a field.
const (
	tabsPaddingX float32 = 12
	tabsGap      float32 = 4
	// dragStartDistance is how far the pointer moves on a tab or dock tab
	// before a drag starts, in DIPs. MyGo's default is 4, which lets a slightly
	// moving click start a drag on a tab that is also clicked, closed or
	// double-clicked to maximize; 6 keeps a click a click while dragging still
	// starts promptly. The copy that follows the pointer takes tabDragLook:
	// opaque, raised and shadowed, since MyGo's default copy is the element at
	// 0.75 opacity. A reorder placeholder of its own is still open upstream,
	// so the base's accent drop line stays the only drop cue.
	dragStartDistance float32 = 6
	// A closable tab keeps a 16 box for its ×, half the tab's 32 height, with
	// the 12 glyph step. The gap leaves the × off the label without the tab
	// reading as two controls.
	tabsCloseGap   float32 = 4
	tabsCloseSize  float32 = 16
	tabsCloseGlyph float32 = 12
	// tabCloseHitSlop grows a tab close button's pointer target past its box
	// on every side. The 16 and 18 boxes are under the 24 DIP target a pointer
	// needs; 4 brings them to 24 and 26 while staying inside the compact tab's
	// 5 DIP margin and clear of neighbouring tabs' own boxes.
	tabCloseHitSlop float32 = 4

	segmentedPadding     float32 = 2
	segmentedSegmentPadX float32 = 12
	segmentedGap         float32 = 2
)

// The menu family. A menu row takes the select option's inset, corner and glyph
// size from the select tokens (SelectItemPadY, SelectItemPadX, selectGlyphSize)
// on purpose: the menu and the select's popup are one surface family, and
// copying the values here would let them drift. Only what differs from a select
// remains here: the row's own gap to its shortcut, and the air around a
// separator.
const (
	menuItemGap      float32 = 8
	menuSeparatorGap float32 = 4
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
	commandPalettePadding     float32 = 8
	commandPaletteGap         float32 = 8
	CommandPaletteMaxHeight   float32 = 320
	commandPaletteEmptyHeight float32 = 48
	commandPaletteIconSize    float32 = 16
	CommandPaletteTopInset    float32 = 64
	commandPaletteBottomInset float32 = 24

	// commandPaletteGroupHeight is a group heading's row: the caption line and
	// the popup row's vertical inset above it, so a heading reads as a section
	// label instead of a compressed command.
	commandPaletteGroupHeight float32 = MetaLine + SelectItemPadY
)

// The empty and placeholder family. An empty state stacks its slots 8 apart
// and stops its content at 320, so one line of guidance does not run across a
// wide window; its icon takes the 32 step, above the largest control glyph,
// because it carries the state rather than marking a control. A spinner without
// a size takes IconSize, the box of an icon beside body text. A skeleton text
// bar and its gap together fill BodyLine, so a placeholder paragraph and the
// text that replaces it stand the same height.
const (
	emptyGap      float32 = 8
	emptyIconSize float32 = 32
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
	sliderTrackHeight float32 = 4
	sliderThumbSize   float32 = 16
	// sliderMinWidth is the narrowest a slider draws in. MyGo's own Slider
	// takes Space(20) of its 4 spacing, 80, so the same floor keeps an
	// unconstrained slider in a row a usable track instead of collapsing to
	// the thumb's width.
	sliderMinWidth float32 = 80
	// sliderTickWidth and sliderTickHeight are one tick mark: WinUI's tick
	// bar draws its ticks one DIP wide and four high. sliderTickGap is the
	// air between the track's lower edge and the tick's top, which leaves
	// four DIPs under the ticks in the slider's 16-high box.
	sliderTickWidth  float32 = 1
	sliderTickHeight float32 = 4
	sliderTickGap    float32 = 2
	// sliderTickMax caps how many ticks a slider draws. Past it they would
	// stand closer than a DIP apart and read as a bar, so the slider leaves
	// them out instead of painting a smear.
	sliderTickMax = 101
	// sliderThumbEdgeLift is how far the thumb's outline moves from the plain
	// border toward the text tone. The disc's fill sits within a few levels of
	// the track, so the outline alone keeps the resting thumb visible; half the
	// step lands at the strong stroke WinUI gives its thumb.
	sliderThumbEdgeLift float32 = 0.5
	// sliderThumbDotSize is the accent dot inside the thumb before its pointer
	// scale: WinUI 3's 12 ellipse on an 18 thumb, at the kit's 16. The three
	// scales below are WinUI's steps through its states, so the dot rests a
	// little under its base size, grows under the pointer and shrinks while
	// pressed or dragged.
	sliderThumbDotSize  float32 = 9
	sliderThumbDotRest  float32 = 0.86
	sliderThumbDotHot   float32 = 1.167
	sliderThumbDotPress float32 = 0.71
)

// The grid view. An item takes gridItemMinWidth as its narrowest column and
// gridItemHeight as its height when the caller gives neither: a cell that
// holds a thumbnail and a caption. MyGo spaces the cells by its own step.
const (
	gridItemMinWidth float32 = 120
	gridItemHeight   float32 = 96
)

// The scrub label's geometry. ScrubTravel is how far the pointer travels to
// cross the whole range: 200 DIPs, about the width of a wide field, so a
// narrow range and a wide one take the same gesture. scrubFineFactor is what
// Shift multiplies that pace by, a tenth, so fine adjustment needs a steady
// hand rather than a magnifier. scrubPageSteps is what Page Up and Page Down
// take, the ten steps a page key moves a slider by elsewhere. scrubGap parts
// the caption from the value, the step of a row of controls.
const (
	ScrubTravel     float32 = 200
	scrubFineFactor float32 = 0.1
	scrubPageSteps  float64 = 10
	scrubGap        float32 = 8
)

// The disclosure family. The trigger shares the menu and select row's inset and
// body-glyph step (SelectItemPadY, SelectItemPadX, selectGlyphSize and
// menuItemGap), so the surfaces do not drift. The panel hangs 4 below its
// trigger. The optional guide rule is 1 wide with 8 of air before the body, so
// the body starts one step in from the trigger's label; a panel without the
// guide pads the same 8 horizontally, so its body lines up with the header
// text's leading edge instead of the trigger's edge. Accordion sections stack 4
// apart for the same reason the kit separates hover rows (hoverRowGap): both
// triggers and headers paint a hover fill, so the highlights must not touch.
const (
	collapsiblePadY      float32 = SelectItemPadY
	collapsiblePadX      float32 = SelectItemPadX
	collapsibleGlyphGap  float32 = menuItemGap
	collapsibleGlyphSize float32 = selectGlyphSize
	collapsiblePanelGap  float32 = 4

	collapsibleGuideWidth float32 = 1
	collapsibleGuideGap   float32 = 8

	accordionGap float32 = 4
)

// The tree family. A row pads 4 above and below and takes the select option's
// 8 at both ends, so a tree row and a popup row share one inset; its start adds
// one treeIndent step per level to that same 8, so a child's label begins
// exactly one step past its parent's at every depth. The indent is a tree-only
// step and stays apart from the row inset: every row keeps the 8 and only the
// start edge moves. The row's icon, label, badge and chevron take the menu
// row's 8 apart, the step of a row of controls. Rows paint hover fills, so the
// tree stacks them with hoverRowGap from the row family above. The 4 above and
// below is a tree-only step: the select option's 6 is the right air for a
// popup, but over a tree's many rows it spreads every level too far apart.
//
// treeRowMinHeight is the row's border-box height with a badge in it: two row
// paddings plus the badge's line and its two paddings. Every row takes it, so a
// badge, taller than the body text a plain row holds, cannot change the row's
// pitch beside its unbadged neighbours.
//
// The chosen row's bar is Fluent 2's selection indicator (rowIndicatorWidth and
// rowIndicatorHeight), inset by treeBarInset so the row's rounded fill shows
// around the bar at the leading edge.
const (
	treeRowPadY      float32 = 4
	treeRowPadX              = SelectItemPadX
	treeIndent       float32 = 16
	treeGap                  = menuItemGap
	treeRowMinHeight         = 2*treeRowPadY + badgeLine + 2*badgePadY
	treeBarInset     float32 = 2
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
	dockTabStripHeight float32 = 40
	dockTabStripInset  float32 = 4
	dockTabStripGap    float32 = 2
	dockTabHeight              = InlineHeight
	dockTabPaddingX    float32 = 10
	dockTabGap         float32 = 6
	dockTabGlyphSize   float32 = 14
	dockTabMaxWidth    float32 = 220
	dockTabMinWidth    float32 = 72
	dockTabPinnedWidth float32 = 36
	dockTabCloseSize   float32 = 18
	dockTabCloseGlyph  float32 = 12
	dockGroupDotSize   float32 = 6

	dockHeaderActionSize  float32 = 24
	dockHeaderActionGlyph float32 = 14

	dockBorderRail float32 = 32
	dockBorderBar  float32 = 28

	dockFloatWidth     float32 = 360
	dockFloatHeight    float32 = 260
	dockFloatMinWidth  float32 = 180
	dockFloatMinHeight float32 = 140
	dockFloatHandle    float32 = 6

	dockDropBar       float32 = 2
	dockDropInset     float32 = 6
	dockDropFillAlpha float32 = 0.14
	dockDropTintAlpha float32 = 0.10

	dockFloatCascadeStart float32 = 40
	dockFloatCascade      float32 = 24
)

// dockMetrics are the sizes a dock draws its chrome with. The default pair
// is the constants above; the compact pair tightens the tab row, the rail
// and the controls inside them for a program in its compact density.
type dockMetrics struct {
	tabStripHeight, tabStripInset, tabStripGap float32
	tabHeight, tabPaddingX, tabGap             float32
	tabGlyph, tabMinWidth, tabPinnedWidth      float32
	tabCloseSize, tabCloseGlyph, groupDot      float32
	headerActionSize, headerActionGlyph        float32
	borderRail, borderBar                      float32
}

func dockMetricsFor(compact bool) dockMetrics {
	if compact {
		return dockMetricsCompact
	}
	return dockMetricsDefault
}

var (
	dockMetricsDefault = dockMetrics{
		tabStripHeight: dockTabStripHeight, tabStripInset: dockTabStripInset,
		tabStripGap: dockTabStripGap, tabHeight: dockTabHeight,
		tabPaddingX: dockTabPaddingX, tabGap: dockTabGap,
		tabGlyph: dockTabGlyphSize, tabMinWidth: dockTabMinWidth,
		tabPinnedWidth: dockTabPinnedWidth, tabCloseSize: dockTabCloseSize,
		tabCloseGlyph: dockTabCloseGlyph, groupDot: dockGroupDotSize,
		headerActionSize: dockHeaderActionSize, headerActionGlyph: dockHeaderActionGlyph,
		borderRail: dockBorderRail, borderBar: dockBorderBar,
	}
	dockMetricsCompact = dockMetrics{
		tabStripHeight: 32, tabStripInset: 3, tabStripGap: 2,
		tabHeight: 26, tabPaddingX: 8, tabGap: 4,
		tabGlyph: 12, tabMinWidth: 60, tabPinnedWidth: 28,
		tabCloseSize: 16, tabCloseGlyph: 10, groupDot: 5,
		headerActionSize: 20, headerActionGlyph: 12,
		borderRail: 28, borderBar: 24,
	}
)

// The node editor. A node's header is 30 high and its port rows step 20, so a
// title and a run of ports share one rhythm; the node pads 10 at the sides.
// Ports are 4.5 dots on the node edge with a 10 hit radius in screen DIPs,
// which stays a usable target at any zoom. Edges draw 2 DIPs wide and take a
// hit within 8. Grid lines appear only when they are at least 12 DIPs apart;
// snapping and alignment use the same 6 DIP threshold as a drag, and a drag
// begins after 3 DIPs so a click stays a click.
const (
	nodeHeaderHeight   float32 = 30
	nodePortRowHeight  float32 = 20
	nodePaddingX       float32 = 10
	nodeBodyPadding    float32 = 10
	nodePortRadius     float32 = 4.5
	nodePortRingWidth  float32 = 1.5
	nodePortHitRadius  float32 = 10
	nodePortSnapRadius float32 = 14
	nodeEdgeWidth      float32 = 2
	nodeEdgeHitWidth   float32 = 8
	// A link waypoint is a screen-DIP diamond handle. Its shape separates it
	// from the round ports, and the wider hit radius keeps it easy to grab when
	// the canvas is zoomed out.
	nodeRerouteHalf      float32 = 7
	nodeRerouteRingWidth float32 = 1.5
	nodeRerouteHitRadius float32 = 10
	// The add-anchor control is a screen-sized circle with a plus, shown after
	// the pointer rests on a wire. It is larger than a waypoint so it reads as
	// an action rather than another route point.
	nodeAnchorRadius    float32 = 9
	nodeAnchorRingWidth float32 = 1.5
	nodeAnchorHitRadius float32 = 12
	// nodeAnchorTipGap is how far the button's tooltip clears the circle.
	nodeAnchorTipGap float32 = 6
	// nodeLODHeight is the on-screen height below which a node draws as one
	// filled pill: its text, ports and body would be unreadable and cost more
	// than they show. nodeEdgeLODZoom likewise straightens an edge when its
	// curve is only a few pixels tall.
	nodeLODHeight   float32 = 14
	nodeEdgeLODZoom float32 = 0.3
	// An edge label sits on a pill just above the wire. The pill is padded so
	// the text keeps a little air; its width is capped so a long label cannot
	// stretch across the canvas.
	nodeEdgeLabelPadX float32 = 5
	nodeEdgeLabelPadY float32 = 2
	nodeEdgeLabelGap  float32 = 3
	nodeEdgeLabelMax  float32 = 160
	// A cable tie cinches its wires into one thin bundle: the band is a small
	// strap, at least 6 world units from the anchor to each end and 5 thick,
	// that hugs the lanes instead of ringing them with air. Members cross it
	// 4 units apart, one gap between two-pixel wires, so the strands sit like
	// a real tied harness. A trimmed tail is a cut stub half a strap width
	// past the head; 7 units of reach cover head and stub, and an 8 screen-DIP
	// hit radius pads the whole tie. A tied edge's label moves three quarters
	// along its route, past the tie that owns the middle.
	nodeBundleHalf        float32 = 6
	nodeBundleThick       float32 = 5
	nodeBundleTail        float32 = 7
	nodeBundleHitRadius   float32 = 8
	nodeBundleLane        float32 = 4
	nodeBundleLabelAt     float64 = 0.75
	nodeTouchBundleRadius float32 = 18
	// A new tie lands on one of its member wires, where they run within
	// nodeBundleCrowd of each other and the band, head and stub keep
	// nodeBundleClear from node bodies, group frames and notes. Both are
	// world units, so the initial spot does not move with zoom.
	nodeBundleClear float32 = 16
	nodeBundleCrowd float32 = 28
	// A resizable node shows small round handles at its four corners and the
	// midpoints of its top and bottom edges; the left and right edges stay
	// ports. Sizes are screen DIPs, so a handle stays grabbable at any zoom,
	// and a coarse pointer gets a larger dot and hit radius.
	nodeResizeHandleSize   float32 = 6
	nodeResizeHandleRadius float32 = 7
	// nodeResizeMinWidth and nodeResizeMinHeight floor a resized node. The
	// default height also keeps the header and every port row visible.
	nodeResizeMinWidth  float32 = 96
	nodeResizeMinHeight float32 = 48
	// nodeWidgetMinZoom hides inline node controls below this scale: their
	// text is under half size and no longer a useful target. The renderer
	// still draws values, so a zoomed-out graph keeps its shape.
	nodeWidgetMinZoom  float32 = 0.5
	nodeGridSize       float32 = 20
	nodeGridMinSpacing float32 = 12
	// nodeGridMajorEvery is how many minor cells make one major cell on the
	// graph-paper background.
	nodeGridMajorEvery = 5
	// nodeGridDotRadius and nodeGridCrossArm are the screen sizes of the dot
	// and cross marks. Both divide by the zoom like line widths do, so a mark
	// keeps its size while the canvas scales.
	nodeGridDotRadius float32 = 1.2
	nodeGridCrossArm  float32 = 3
	// nodeGridMajorWidth is the screen width of a graph-paper major line.
	nodeGridMajorWidth float32 = 1.5
	// nodeGridMaxLines and nodeGridMaxMarks bound one background pass. Lines
	// count rows plus columns; dots and crosses count intersections, which
	// can be far denser at the same spacing.
	nodeGridMaxLines          = 4000
	nodeGridMaxMarks          = 8000
	nodeSnapThreshold float32 = 6
	nodeDragThreshold float32 = 3
	// Auto-pan scrolls a drag's canvas while the pointer holds near an edge.
	// The margin is wide enough to catch a flick toward the rim, and the top
	// step clears a grid cell per tick at 1:1 zoom, so a held pointer crosses
	// a screenful in about a second at the rim.
	nodeAutoPanMargin  float32 = 36
	nodeAutoPanMaxStep float32 = 24
	// nodeStepStub is the horizontal stub length a folded end's step route
	// leaves before the right-angle turn. It keeps the wire from clipping
	// the frame it just exited.
	nodeStepStub float32 = 12
	// A finger is about 9 mm wide and lands with a few DIPs of jitter, so a
	// coarse pointer gets its own steps: a hit area of roughly a fingertip,
	// a drag that waits out the jitter, and a body edge that still catches a
	// tap beside it. A pinch under this span is two fingers sharing a spot
	// rather than a scale, so it is ignored. The palette's rows grow to the
	// 44 DIP of any touch target.
	nodeTouchPortHitRadius  float32 = 16
	nodeTouchPortSnapRadius float32 = 28
	nodeTouchEdgeHitWidth   float32 = 14
	nodeTouchBodySlop       float32 = 6
	nodeTouchDragThreshold  float32 = 8
	nodeTouchPinchMin       float32 = 8
	nodeTouchRowHeight      float32 = 44
	nodeZoomMin             float32 = 0.1
	nodeZoomMax             float32 = 4
	nodeZoomStep            float32 = 1.2
	nodeFitPadding          float32 = 48
	// A group frame keeps its members this far inside on every side, and one
	// more header's worth above them so the title bar never covers a node.
	nodeGroupHeader float32 = 24
	nodeGroupPad    float32 = 24
	// An empty group still has a body a title and a resize grip can use.
	nodeGroupMinWidth  float32 = 96
	nodeGroupMinHeight float32 = 72
	// The frame's rim drags the whole group; the interior stays canvas, so a
	// drag there still marquees instead of moving the group by accident.
	nodeGroupBorderSlop float32 = 4
	// The header's tighten button keeps its screen size at any zoom, like the
	// resize handles. It hides on touch and when the header is too small to
	// hold it beside the title.
	nodeGroupActionSize      float32 = 20
	nodeGroupActionGlyph     float32 = 12
	nodeGroupActionInset     float32 = 8
	nodeGroupActionGap       float32 = 4
	nodeGroupActionMinHeader float32 = 20
	nodeAnnotationPad        float32 = 8
	// A note stays large enough to show a line of text and its padding.
	nodeAnnotationMinWidth  float32 = 48
	nodeAnnotationMinHeight float32 = 28
	nodeChevronSize         float32 = 10
	nodeTitleSize           float32 = ControlTextSize
	nodeMetaSize            float32 = MetaSize

	// A finger needs a larger resize dot than a mouse's 6 DIP.
	nodeTouchResizeHandleSize   float32 = 14
	nodeTouchResizeHandleRadius float32 = 16

	// The minimap. It sits nodeMinimapMargin from the canvas's bottom and
	// right edges and is 200 by 140: wide enough to keep a graph's shape
	// readable beside the canvas, small enough not to hide a working
	// corner. The content keeps 4 of air inside the frame so a node's
	// edge does not merge with the border; a mini node takes a 1 corner,
	// the smallest step that still reads as a rounded box at that size.
	nodeMinimapWidth      float32 = 200
	nodeMinimapHeight     float32 = 140
	nodeMinimapMargin     float32 = 12
	nodeMinimapPadding    float32 = 4
	nodeMinimapNodeRadius float32 = 1

	// The add-node palette hangs at the pointer over the canvas, so it is
	// narrower than the command palette and keeps only a few rows visible.
	// nodeAddOffset keeps the pointer clear of the panel's corner.
	nodeAddWidth     float32 = 260
	nodeAddMaxHeight float32 = 280
	nodeAddOffset    float32 = 12
)

// Categorical charts (LineChart, BarChart). A plot defaults to a 200-high
// canvas so an unset chart still reads beside a card's metrics; axes leave
// one 8 DIP step between tick labels and the plot; 2 DIP line strokes, 10 DIP
// active dots and an 8 DIP swatch keep the data ink ahead of the chrome.
const (
	chartDefaultHeight float32 = 200
	chartAxisGap       float32 = 8
	chartDefaultTicks          = 4
	chartLineWidth     float32 = 2
	chartDotSize       float32 = 10
	chartDotRingWidth  float32 = 2
	chartSwatchSize    float32 = 8
	chartCrosshairW    float32 = 1
	chartBarGap        float32 = 2

	// The hover card sits 8 below the plot's top and 8 clear of the crosshair;
	// its rows use the 4px grid's tight step. It flips to the crosshair's left
	// past 60% of the plot width so it does not cover the points to its right.
	chartTooltipTop       float32 = 8
	chartTooltipOffset    float32 = 8
	chartTooltipPadY      float32 = 8
	chartTooltipPadX      float32 = 12
	chartTooltipRowGap    float32 = 4
	chartTooltipGroupGap  float32 = 8
	chartTooltipFlipRatio float32 = 0.6
)

// Pie and donut charts (PieChart): a default 180 DIP circle leaves room for
// legend labels beside it, a 3 DIP grow on the chosen sector lifts it off its
// neighbors without clipping, and a 30% ring thickness reads at card size.
const (
	chartPieDefaultSize      float32 = 180
	chartPieDefaultThickness float32 = 0.3
	chartPieGrow             float32 = 3
	chartPiePadAngle         float64 = 0.015
	chartPieEdgeMargin       float32 = 1
	chartPieLegendGap        float32 = 20
	chartPieLegendRowHeight  float32 = 28
	chartPieLegendRowPadX    float32 = 8
	chartPieLegendRowGap     float32 = 2
	chartPieLegendInnerGap   float32 = 8
	chartPieCenterGap        float32 = 2
)
