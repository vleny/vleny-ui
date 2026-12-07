package theme

// The type scale is the kit's one ladder of text sizes and line heights. Both
// the native theme's FontSize and every kit recipe read it, so a change moves
// them together instead of splitting a control between two ladders.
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
	// Control labels share the body's 14/20; a badge stays at the caption's
	// 12/18.
	ControlTextSize float32 = 14
	ControlTextLine float32 = 20
	BadgeSize       float32 = 12
	BadgeLine       float32 = MetaLine
)

// The radius ladder and the two text bases Tokens carries. The ladder lives
// here so a palette and a component agree on one value, and so a palette
// literal does not repeat it.
const (
	RadiusXS float32 = 2
	RadiusSM float32 = 4
	RadiusMD float32 = 4
	RadiusLG float32 = 8
	RadiusXL float32 = 8

	FontSize   float32 = BodySize
	FontSizeSM float32 = MetaSize
	Spacing    float32 = 4
)

// Modal policy. The width tiers stay in ui because they describe content, but
// the height cap and the scrim are part of the visual contract and live with
// the theme.
const (
	DialogMaxHeight  float32 = 756
	DialogScrimAlpha float32 = 0.6
)
