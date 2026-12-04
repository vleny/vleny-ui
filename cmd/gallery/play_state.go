package main

import (
	"time"

	"github.com/egoist/mygo/ui"

	vui "github.com/vleny/vleny-ui/ui"
)

// playState is every parameter bench's draft. The gallery owns it; the kit
// holds none of it, and a reset writes the defaults back.
type playState struct {
	// Buttons.
	btnVariant, btnSize int
	btnLabel            string
	btnDisabled         bool

	iconVariant, iconSize, iconPick int
	iconDanger, iconDisabled        bool

	comboLabel              string
	comboPrimary, comboMenu bool
	comboDisabled           bool

	// Text inputs.
	inputValue, inputPlaceholder               string
	inputReadOnly, inputInvalid, inputDisabled bool

	areaValue, areaPlaceholder              string
	areaReadOnly, areaInvalid, areaDisabled bool

	numberValue, numberMin, numberMax, numberStep, numberWidth float64
	numberDisabled                                             bool

	searchValue, searchPlaceholder string
	searchWidth                    float64
	searchDisabled                 bool

	colorValue                 ui.Color
	colorFormats               int
	colorAlpha, colorSwatches  bool
	colorRecent, colorContrast bool

	// Choices.
	checkOn, checkDisabled bool
	checkLabel             string

	radioValue      string
	radioHorizontal bool
	radioDisabled   bool
	radioRow        bool

	switchOn, switchDisabled bool

	stepperValue, stepperStep, stepperWidth float64

	// inbox is the token field's running value, so the bench adds and removes
	// chips in place as it draws.
	tokenPlaceholder string
	tokens           []string

	rangeLow, rangeHigh, rangeStep float64

	toastTitle, toastType int

	metricValue, metricLabel, metricNote string
	metricClick                          bool

	messageKind int
	messageText string

	sliderValue, sliderMin, sliderMax, sliderStep float64

	chipSelected, chipIcon, chipDot, chipDisabled bool
	chipText                                      string

	segIndex  int
	segCountF float64

	// Pickers.
	selectValue, selectPlaceholder string
	selectWidth                    float64
	selectDisabled                 bool

	comboValue, comboPlaceholder string
	comboWidth                   float64

	dateValue, timeValue time.Time
	dateWidth, timeWidth float64
	dateDisabled         bool
	timeDisabled         bool

	// Data.
	badgeTone int

	tagText    string
	tagVariant int
	tagTone    int
	tagDot     bool
	tagIcon    bool
	tagRemove  bool

	avatarName string
	avatarSize float64

	// Status.
	progressValue float64
	progressTone  int
	spinnerSize   float64

	skeletonWidth, skeletonHeight, skeletonLines float64

	// Scrub.
	scrubValue, scrubMin, scrubMax, scrubStep, scrubWidth float64
	scrubCaption                                          string

	// Data table. Its own ListState, as the page's table has one too and a
	// state shown by two tables panics.
	tableRows, tableRowHeight float64
	playTable                 ui.ListState

	// List. Its own state for the same reason as the table's.
	listRows, listRowHeight float64
	playList                ui.ListState

	emptyIcon, emptyAction bool
	emptyTitle, emptyDesc  string

	// Navigation.
	tabIndex   int
	tabCountF  float64
	tabDisable bool

	collapseOpen, collapseDesc bool

	navWidthF float64
	navFolded bool

	calendarBrowse bool

	// Overlays.
	dialogOpen, dialogDesc, dialogFooter bool
	dialogWidth                          int
	dialogTitle                          string
	dialogDanger, dialogSecondary        bool
	dialogMaxHeightF                     float64

	drawerOpen bool
	drawerSide int
	drawerSize float64

	menuCheck, menuSub, menuShortcut, menuDanger bool

	tooltipText string

	popoverText, popoverBody string
	popoverOpen              bool

	tipOpen                        bool
	tipTitle, tipSubtitle, tipBody string
	tipPlacement                   int
	tipWidthF                      float64
	tipAction, tipClose            bool

	// Industrial.
	gaugeMin, gaugeMax, gaugeSizeF float64
	gaugeUnit                      string
	gaugeLimits                    bool

	knobMin, knobMax, knobStep, knobSizeF float64
	knobDisabled                          bool

	alarmDraft float64
	alarmAck   bool

	// Layout. splitSize is the pane's own pointer; the inspector's slider
	// works on splitDraft, and splitSynced is the draft as it stood last
	// frame, so a drag on the divider and a drag on the slider stay one value.
	splitSize     float32
	splitDraft    float64
	splitSynced   float64
	splitPercent  bool
	splitVertical bool
}

// newPlayState returns the benches' starting values, chosen to show each
// control at its most representative setting.
func newPlayState() playState {
	now := time.Date(2026, time.November, 29, 10, 30, 0, 0, time.Local)
	return playState{
		btnVariant: 1, btnSize: 1, btnLabel: "主要动作",

		iconVariant: 0, iconSize: 1, iconPick: 0,

		comboLabel: "保存", comboPrimary: true, comboMenu: true,

		inputValue: "Vleny", inputPlaceholder: "输入名称",

		areaValue: "一套基于 MyGo 的 Go 原生界面库。", areaPlaceholder: "写一段简介",

		numberValue: 12, numberWidth: 180, numberStep: 1, numberMin: 0, numberMax: 100,

		searchPlaceholder: "搜索组件", searchWidth: 240,

		colorValue:    ui.Hex("#4F8CFF"),
		colorAlpha:    true,
		colorSwatches: true,

		checkOn: true, checkLabel: "启用通知",

		radioValue: "daily", radioHorizontal: true,

		switchOn: true,

		stepperValue: 3, stepperStep: 1, stepperWidth: 120,

		tokenPlaceholder: "输入邮箱后回车",
		tokens:           []string{"hello@example.com"},

		rangeLow: 20, rangeHigh: 80, rangeStep: 10,

		toastTitle: 1, toastType: 1,

		metricValue: "128", metricLabel: "项目", metricNote: "按状态分组", metricClick: true,

		messageText: "保存成功，所有更改已写入。",

		sliderValue: 60, sliderMin: 0, sliderMax: 100, sliderStep: 1,

		chipSelected: true, chipText: "设计",

		segIndex: 1, segCountF: 3,

		selectValue: "", selectWidth: 220,
		selectPlaceholder: "选择水果",

		comboPlaceholder: "输入城市", comboWidth: 220,

		dateValue: now, timeValue: now,
		dateWidth: 180, timeWidth: 160,

		badgeTone: 1,

		tagText: "已发布", tagVariant: 1, tagTone: 1,

		avatarName: "Ada Lovelace", avatarSize: 40,

		progressValue: 0.64,

		spinnerSize: 20,

		skeletonWidth: 240, skeletonHeight: 16, skeletonLines: 3,

		scrubValue: 60, scrubMin: 0, scrubMax: 100, scrubStep: 1, scrubWidth: 0,
		scrubCaption: "不透明度",

		tableRows: float64(len(demoFiles)), tableRowHeight: 32,
		listRows: float64(len(demoFiles)), listRowHeight: 32,

		emptyIcon: true, emptyAction: true,
		emptyTitle: "这里还没有内容", emptyDesc: "创建第一个项目后，它会出现在这里。",

		tabCountF: 3,

		collapseDesc: true,

		navWidthF: 240,

		dialogWidth: 1, dialogDesc: true, dialogFooter: true, dialogTitle: "编辑名称",
		dialogMaxHeightF: 0,

		drawerSize: 320,

		menuCheck: true, menuSub: true, menuShortcut: true,

		tooltipText: "这是一个工具提示",

		popoverText: "弹出层",
		popoverBody: "点击外部或按 Escape 关闭。",

		tipTitle: "教学提示", tipSubtitle: "标题、副标题与正文都由调用方给出。",
		tipBody:      "这里是正文，可以放任意内容。",
		tipPlacement: 2, tipWidthF: 320, tipAction: true, tipClose: true,

		gaugeMin: 0, gaugeMax: 10, gaugeSizeF: 160, gaugeUnit: "MPa", gaugeLimits: true,

		knobMin: 0, knobMax: 200, knobStep: 5, knobSizeF: 72,

		alarmAck: true,

		splitSize: 240, splitDraft: 240, splitSynced: 240,
	}
}

// The reset helpers write one bench's defaults back, so a reset on one page
// leaves every other page's draft alone.

func (p *playState) resetButton() {
	p.btnVariant, p.btnSize, p.btnLabel, p.btnDisabled = 1, 1, "主要动作", false
}

func (p *playState) resetIcon() {
	p.iconVariant, p.iconSize, p.iconPick = 0, 1, 0
	p.iconDanger, p.iconDisabled = false, false
}

func (p *playState) resetInput() {
	p.inputValue, p.inputPlaceholder = "Vleny", "输入名称"
	p.inputReadOnly, p.inputInvalid, p.inputDisabled = false, false, false
}

func (p *playState) resetTextArea() {
	p.areaValue, p.areaPlaceholder = "一套基于 MyGo 的 Go 原生界面库。", "写一段简介"
	p.areaReadOnly, p.areaInvalid, p.areaDisabled = false, false, false
}

func (p *playState) resetNumber() {
	p.numberValue, p.numberWidth, p.numberStep = 12, 180, 1
	p.numberMin, p.numberMax, p.numberDisabled = 0, 100, false
}

func (p *playState) resetSearch() {
	p.searchValue, p.searchPlaceholder, p.searchWidth, p.searchDisabled = "", "搜索组件", 240, false
}

func (p *playState) resetColor() {
	p.colorValue = ui.Hex("#4F8CFF")
	p.colorFormats, p.colorAlpha = 0, true
	p.colorSwatches, p.colorRecent, p.colorContrast = true, false, false
}

func (p *playState) resetCheckbox() {
	p.checkOn, p.checkLabel, p.checkDisabled = true, "启用通知", false
}

func (p *playState) resetRadio() {
	p.radioValue, p.radioHorizontal, p.radioDisabled, p.radioRow = "daily", true, false, false
}

func (p *playState) resetSwitch() { p.switchOn, p.switchDisabled = true, false }

func (p *playState) resetStepper() {
	p.stepperValue, p.stepperStep, p.stepperWidth = 3, 1, 120
}

func (p *playState) resetToken() {
	p.tokenPlaceholder = "输入邮箱后回车"
	p.tokens = []string{"hello@example.com"}
}

func (p *playState) resetComboButton() {
	p.comboLabel, p.comboPrimary, p.comboMenu, p.comboDisabled = "保存", true, true, false
}

func (p *playState) resetRange() { p.rangeLow, p.rangeHigh, p.rangeStep = 20, 80, 10 }

func (p *playState) resetToast() { p.toastTitle, p.toastType = 1, 1 }

func (p *playState) resetMetric() {
	p.metricValue, p.metricLabel, p.metricNote, p.metricClick = "128", "项目", "按状态分组", true
}

func (p *playState) resetMessage() {
	p.messageKind = 1
	p.messageText = "保存成功，所有更改已写入。"
}

func (p *playState) resetSlider() {
	p.sliderValue, p.sliderMin, p.sliderMax, p.sliderStep = 60, 0, 100, 1
}

func (p *playState) resetChip() {
	p.chipText, p.chipSelected = "设计", true
	p.chipIcon, p.chipDot, p.chipDisabled = false, false, false
}

func (p *playState) resetSegmented() { p.segIndex, p.segCountF = 1, 3 }

func (p *playState) resetSelect() {
	p.selectValue, p.selectPlaceholder, p.selectWidth = "", "选择水果", 220
	p.selectDisabled = false
}

func (p *playState) resetCombobox() {
	p.comboValue, p.comboPlaceholder, p.comboWidth, p.comboDisabled = "", "输入城市", 220, false
}

func (p *playState) resetDate() { p.dateWidth, p.dateDisabled = 180, false }
func (p *playState) resetTime() { p.timeWidth, p.timeDisabled = 160, false }

func (p *playState) resetBadge() { p.badgeTone = 1 }

func (p *playState) resetTag() {
	p.tagText, p.tagVariant, p.tagTone, p.tagRemove = "已发布", 1, 1, false
	p.tagDot, p.tagIcon = false, false
}

func (p *playState) resetAvatar() { p.avatarName, p.avatarSize = "Ada Lovelace", 40 }

func (p *playState) resetProgress() { p.progressValue = 0.64 }

func (p *playState) resetLoading() {
	p.spinnerSize = 20
	p.skeletonWidth, p.skeletonHeight, p.skeletonLines = 240, 16, 3
}

func (p *playState) resetScrub() {
	p.scrubValue, p.scrubMin, p.scrubMax, p.scrubStep, p.scrubWidth = 60, 0, 100, 1, 0
	p.scrubCaption = "不透明度"
}

func (p *playState) resetTable() {
	p.tableRows, p.tableRowHeight = float64(len(demoFiles)), 32
}

func (p *playState) resetList() {
	p.listRows, p.listRowHeight = float64(len(demoFiles)), 32
}

func (p *playState) resetSideNav() {
	p.navWidthF, p.navFolded = 240, false
}

func (p *playState) resetCalendar() { p.calendarBrowse = false }

func (p *playState) resetTooltip() { p.tooltipText = "这是一个工具提示" }

func (p *playState) resetPopover() {
	p.popoverText, p.popoverBody = "弹出层", "点击外部或按 Escape 关闭。"
}

func (p *playState) resetTeachingTip() {
	p.tipTitle, p.tipSubtitle = "教学提示", "标题、副标题与正文都由调用方给出。"
	p.tipBody = "这里是正文，可以放任意内容。"
	p.tipPlacement, p.tipWidthF = 2, 320
	p.tipAction, p.tipClose = true, true
}

func (p *playState) resetGauge() {
	p.gaugeMin, p.gaugeMax, p.gaugeSizeF = 0, 10, 160
	p.gaugeUnit, p.gaugeLimits = "MPa", true
}

func (p *playState) resetKnob() {
	p.knobMin, p.knobMax, p.knobStep, p.knobSizeF = 0, 200, 5, 72
	p.knobDisabled = false
}

func (p *playState) resetAlarm() { p.alarmDraft, p.alarmAck = 0, true }

func (p *playState) resetEmpty() {
	p.emptyTitle, p.emptyDesc = "这里还没有内容", "创建第一个项目后，它会出现在这里。"
	p.emptyIcon, p.emptyAction = true, true
}

func (p *playState) resetTabs() { p.tabIndex, p.tabCountF, p.tabDisable = 0, 3, false }

func (p *playState) resetCollapsible() { p.collapseOpen, p.collapseDesc = false, true }

func (p *playState) resetDialog() {
	p.dialogWidth, p.dialogDesc, p.dialogFooter, p.dialogTitle = 1, true, true, "编辑名称"
	p.dialogDanger, p.dialogSecondary, p.dialogMaxHeightF = false, false, 0
}

func (p *playState) resetDrawer() { p.drawerSide, p.drawerSize = 0, 320 }

func (p *playState) resetMenu() {
	p.menuCheck, p.menuDanger, p.menuSub, p.menuShortcut = true, false, true, true
}

func (p *playState) resetSplit() {
	p.splitSize, p.splitDraft, p.splitSynced = 240, 240, 240
	p.splitPercent, p.splitVertical = false, false
}

// splitValue keeps the pane's pointer and the inspector's draft one value:
// when the draft moved, it came from the slider; when it did not, the pane
// moved and the draft follows it.
func (p *playState) splitValue() float32 {
	if p.splitDraft != p.splitSynced {
		p.splitSize = float32(p.splitDraft)
	} else {
		p.splitDraft = float64(p.splitSize)
	}
	p.splitSynced = p.splitDraft
	return p.splitSize
}

// The enums the inspectors and the copied code share, so a name and a value
// cannot drift apart.
var (
	buttonVariants = []string{"Default", "Primary", "Dashed", "Filled", "Text", "Link"}
	buttonSizes    = []string{"Small", "Middle", "Large"}
	iconVariants   = []string{"Borderless", "Filled", "Outlined"}
	iconChoices    = []string{
		"settings", "wrench", "rotate-cw", "check", "search", "plus", "trash-2", "star",
	}
	colorFormats = []string{"HEX", "RGB", "HSL"}
	tones        = []string{"Neutral", "Success", "Error", "Warning", "Info"}
	dialogWidths = []string{"Confirm 420", "Form 460", "Default 520", "Wide 560"}
	// dialogWidthDIP carries the same widths as the select, so the dialog the
	// bench opens and the width its code writes cannot drift.
	dialogWidthDIP = []float32{
		vui.DialogWidthConfirm, vui.DialogWidthForm,
		vui.DialogWidthDefault, vui.DialogWidthWide,
	}
	drawerSides  = []string{"右侧", "左侧", "底部"}
	fruitOptions = []string{"Apple", "Banana", "Cherry", "Durian"}
	cityOptions  = []string{"北京", "上海", "深圳", "杭州", "成都"}
	tabLabels    = []string{"概览", "活动", "设置", "成员", "日志"}
	toastTitles  = []string{"已保存", "保存失败", "存储空间不足"}
	toastTypes   = []string{"info", "success", "warning", "error"}
	messageKinds = []string{"Info", "Success", "Warning", "Error"}
	segLabels    = []string{"列表", "网格", "时间线", "看板", "日历"}
	// tipPlacements names the placements the teaching tip bench offers; the
	// names follow the constants one for one.
	tipPlacements = []string{"Auto", "Top", "Bottom", "Left", "Right", "TopRight", "TopLeft",
		"BottomRight", "BottomLeft", "LeftTop", "LeftBottom", "RightTop", "RightBottom", "Center"}
)

// toneOf folds an index onto a vui.Tone, falling back to neutral.
func toneOf(i int) vui.Tone {
	switch vui.Tone(i) {
	case vui.ToneSuccess, vui.ToneError, vui.ToneWarning, vui.ToneInfo:
		return vui.Tone(i)
	}
	return vui.ToneNeutral
}

// buttonVariantOf folds an index onto a vui.ButtonVariant.
func buttonVariantOf(i int) vui.ButtonVariant {
	if i < 0 || i > int(vui.Link) {
		return vui.Default
	}
	return vui.ButtonVariant(i)
}

// sizeOf folds an index in buttonSizes onto a vui.Size. The labels run small
// to large, but Size's zero value is Middle, so the index cannot be cast.
func sizeOf(i int) vui.Size {
	switch i {
	case 0:
		return vui.Small
	case 2:
		return vui.Large
	default:
		return vui.Middle
	}
}

// iconVariantOf folds an index onto a vui.ActionIconVariant.
func iconVariantOf(i int) vui.ActionIconVariant {
	switch vui.ActionIconVariant(i) {
	case vui.ActionIconFilled, vui.ActionIconOutlined:
		return vui.ActionIconVariant(i)
	}
	return vui.ActionIconBorderless
}

// drawerSideOf folds an index onto a vui.DrawerSide.
func drawerSideOf(i int) vui.DrawerSide {
	switch vui.DrawerSide(i) {
	case vui.DrawerLeft, vui.DrawerBottom:
		return vui.DrawerSide(i)
	}
	return vui.DrawerRight
}

// messageToneOf folds the playground's index onto a vui.Tone.
func messageToneOf(i int) vui.Tone {
	switch i {
	case 1:
		return vui.ToneSuccess
	case 2:
		return vui.ToneWarning
	case 3:
		return vui.ToneError
	}
	return vui.ToneInfo
}

// enumName returns names[i], or the first name for an index outside the list,
// so a copied snippet never carries an empty constant.
func enumName(names []string, i int) string {
	if i < 0 || i >= len(names) {
		return names[0]
	}
	return names[i]
}
