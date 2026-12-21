package main

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	vui "github.com/vleny/vleny-ui/ui"
)

// playState is every parameter bench's draft. The gallery owns it; the kit
// holds none of it, and a reset writes the defaults back. Every field is a
// signal: the inspector controls write them and the live stage binds or reads
// them.
type playState struct {
	// Buttons.
	btnVariant, btnSize *ui.Signal[int]
	btnLabel            *ui.Signal[string]
	btnDisabled         *ui.Signal[bool]

	iconVariant, iconSize, iconPick *ui.Signal[int]
	iconDanger, iconDisabled        *ui.Signal[bool]

	comboLabel              *ui.Signal[string]
	comboPrimary, comboMenu *ui.Signal[bool]
	comboDisabled           *ui.Signal[bool]

	// Text inputs.
	inputValue, inputPlaceholder               *ui.Signal[string]
	inputReadOnly, inputInvalid, inputDisabled *ui.Signal[bool]

	areaValue, areaPlaceholder              *ui.Signal[string]
	areaReadOnly, areaInvalid, areaDisabled *ui.Signal[bool]

	numberValue, numberMin, numberMax, numberStep, numberWidth *ui.Signal[float64]
	numberDisabled                                             *ui.Signal[bool]

	searchValue, searchPlaceholder *ui.Signal[string]
	searchWidth                    *ui.Signal[float64]
	searchDisabled                 *ui.Signal[bool]

	// colorValue is the color signal all three color controls edit, so a change
	// in one follows in the others.
	colorValue                 *ui.Signal[s.Color]
	colorFormats               *ui.Signal[int]
	colorAlpha, colorSwatches  *ui.Signal[bool]
	colorRecent, colorContrast *ui.Signal[bool]

	// Choices.
	checkOn, checkDisabled *ui.Signal[bool]
	checkLabel             *ui.Signal[string]

	radioValue      *ui.Signal[string]
	radioPick       *ui.Signal[int]
	radioHorizontal *ui.Signal[bool]
	radioDisabled   *ui.Signal[bool]
	radioRow        *ui.Signal[bool]

	switchOn, switchDisabled *ui.Signal[bool]

	stepperValue, stepperStep, stepperWidth *ui.Signal[float64]

	// tokens is the token field's running value, so the bench adds and
	// removes chips in place as it draws.
	tokenPlaceholder *ui.Signal[string]
	tokens           *ui.Signal[[]string]

	rangeLow, rangeHigh, rangeStep *ui.Signal[float64]

	toastTitle, toastType *ui.Signal[int]

	metricValue, metricLabel, metricNote *ui.Signal[string]
	metricClick                          *ui.Signal[bool]

	messageKind *ui.Signal[int]
	messageText *ui.Signal[string]

	sliderValue, sliderMin, sliderMax, sliderStep *ui.Signal[float64]

	chipSelected, chipIcon, chipDot, chipDisabled *ui.Signal[bool]
	chipText                                      *ui.Signal[string]

	segIndex  *ui.Signal[int]
	segCountF *ui.Signal[float64]

	// Pickers.
	selectValue, selectPlaceholder *ui.Signal[string]
	selectWidth                    *ui.Signal[float64]
	selectDisabled                 *ui.Signal[bool]

	comboValue, comboPlaceholder *ui.Signal[string]
	comboWidth                   *ui.Signal[float64]

	dateValue, timeValue *ui.Signal[time.Time]
	dateWidth, timeWidth *ui.Signal[float64]
	dateDisabled         *ui.Signal[bool]
	timeDisabled         *ui.Signal[bool]

	// Data.
	badgeTone *ui.Signal[int]

	tagText    *ui.Signal[string]
	tagVariant *ui.Signal[int]
	tagTone    *ui.Signal[int]
	tagDot     *ui.Signal[bool]
	tagIcon    *ui.Signal[bool]
	tagRemove  *ui.Signal[bool]

	avatarName *ui.Signal[string]
	avatarSize *ui.Signal[float64]

	// Status.
	progressValue *ui.Signal[float64]
	progressTone  *ui.Signal[int]
	spinnerSize   *ui.Signal[float64]

	skeletonWidth, skeletonHeight, skeletonLines *ui.Signal[float64]

	// Scrub.
	scrubValue, scrubMin, scrubMax, scrubStep, scrubWidth *ui.Signal[float64]
	scrubCaption                                          *ui.Signal[string]

	// Data table and list. The rows slider trims the shared demo set, so the
	// two benches have no list state of their own.
	tableRows, tableRowHeight *ui.Signal[float64]
	listRows, listRowHeight   *ui.Signal[float64]

	emptyIcon, emptyAction *ui.Signal[bool]
	emptyTitle, emptyDesc  *ui.Signal[string]

	// Navigation.
	tabIndex   *ui.Signal[int]
	tabCountF  *ui.Signal[float64]
	tabDisable *ui.Signal[bool]

	collapseOpen, collapseDesc *ui.Signal[bool]

	navWidthF *ui.Signal[float64]
	navFolded *ui.Signal[bool]

	calendarBrowse *ui.Signal[bool]

	// Overlays.
	dialogOpen, dialogDesc, dialogFooter *ui.Signal[bool]
	dialogWidth                          *ui.Signal[int]
	dialogTitle                          *ui.Signal[string]
	dialogDanger, dialogSecondary        *ui.Signal[bool]
	dialogMaxHeightF                     *ui.Signal[float64]

	drawerOpen *ui.Signal[bool]
	drawerSide *ui.Signal[int]
	drawerSize *ui.Signal[float64]

	menuCheck, menuSub, menuShortcut, menuDanger *ui.Signal[bool]

	tooltipText *ui.Signal[string]

	popoverText, popoverBody *ui.Signal[string]
	popoverOpen              *ui.Signal[bool]

	tipOpen                        *ui.Signal[bool]
	tipTitle, tipSubtitle, tipBody *ui.Signal[string]
	tipPlacement                   *ui.Signal[int]
	tipWidthF                      *ui.Signal[float64]
	tipAction, tipClose            *ui.Signal[bool]

	// Layout. splitSize is the pane's own signal; the inspector's slider binds
	// splitDraft, and the two are kept one value by the bench's watches.
	// splitPercentLast remembers the unit of the sample's last build, so a
	// rebuild does not read the first apply as a user switch and reset the
	// size.
	splitSize        *ui.Signal[float32]
	splitDraft       *ui.Signal[float64]
	splitPercent     *ui.Signal[bool]
	splitPercentLast bool
	splitVertical    *ui.Signal[bool]
}

// newPlayState returns the benches' starting values, chosen to show each
// control at its most representative setting.
func newPlayState() playState {
	now := time.Date(2026, time.November, 29, 10, 30, 0, 0, time.Local)
	return playState{
		btnVariant: ui.NewSignal(1), btnSize: ui.NewSignal(1), btnLabel: ui.NewSignal("主要动作"),
		btnDisabled: ui.NewSignal(false),

		iconVariant: ui.NewSignal(0), iconSize: ui.NewSignal(1), iconPick: ui.NewSignal(0),
		iconDanger: ui.NewSignal(false), iconDisabled: ui.NewSignal(false),

		comboLabel: ui.NewSignal("保存"), comboPrimary: ui.NewSignal(true), comboMenu: ui.NewSignal(true),
		comboDisabled: ui.NewSignal(false),

		inputValue: ui.NewSignal("Vleny"), inputPlaceholder: ui.NewSignal("输入名称"),
		inputReadOnly: ui.NewSignal(false), inputInvalid: ui.NewSignal(false), inputDisabled: ui.NewSignal(false),

		areaValue: ui.NewSignal("一套基于 MyGo 的 Go 原生界面库。"), areaPlaceholder: ui.NewSignal("写一段简介"),
		areaReadOnly: ui.NewSignal(false), areaInvalid: ui.NewSignal(false), areaDisabled: ui.NewSignal(false),

		numberValue: ui.NewSignal(12.0), numberWidth: ui.NewSignal(180.0), numberStep: ui.NewSignal(1.0),
		numberMin: ui.NewSignal(0.0), numberMax: ui.NewSignal(100.0), numberDisabled: ui.NewSignal(false),

		searchValue: ui.NewSignal(""), searchPlaceholder: ui.NewSignal("搜索组件"),
		searchWidth: ui.NewSignal(240.0), searchDisabled: ui.NewSignal(false),

		colorValue:    ui.NewSignal(s.Hex("#4F8CFF")),
		colorFormats:  ui.NewSignal(0),
		colorAlpha:    ui.NewSignal(true),
		colorSwatches: ui.NewSignal(true),
		colorRecent:   ui.NewSignal(false),
		colorContrast: ui.NewSignal(false),

		checkOn: ui.NewSignal(true), checkLabel: ui.NewSignal("启用通知"), checkDisabled: ui.NewSignal(false),

		radioValue: ui.NewSignal("daily"), radioPick: ui.NewSignal(0), radioHorizontal: ui.NewSignal(true),
		radioDisabled: ui.NewSignal(false), radioRow: ui.NewSignal(false),

		switchOn: ui.NewSignal(true), switchDisabled: ui.NewSignal(false),

		stepperValue: ui.NewSignal(3.0), stepperStep: ui.NewSignal(1.0), stepperWidth: ui.NewSignal(120.0),

		tokenPlaceholder: ui.NewSignal("输入邮箱后回车"),
		tokens:           ui.NewSignalFunc([]string{"hello@example.com"}, slices.Equal),

		rangeLow: ui.NewSignal(20.0), rangeHigh: ui.NewSignal(80.0), rangeStep: ui.NewSignal(10.0),

		toastTitle: ui.NewSignal(1), toastType: ui.NewSignal(1),

		metricValue: ui.NewSignal("128"), metricLabel: ui.NewSignal("项目"), metricNote: ui.NewSignal("按状态分组"), metricClick: ui.NewSignal(true),

		messageKind: ui.NewSignal(0), messageText: ui.NewSignal("保存成功，所有更改已写入。"),

		sliderValue: ui.NewSignal(60.0), sliderMin: ui.NewSignal(0.0), sliderMax: ui.NewSignal(100.0), sliderStep: ui.NewSignal(1.0),

		chipSelected: ui.NewSignal(true), chipText: ui.NewSignal("设计"),
		chipIcon: ui.NewSignal(false), chipDot: ui.NewSignal(false), chipDisabled: ui.NewSignal(false),

		segIndex: ui.NewSignal(1), segCountF: ui.NewSignal(3.0),

		selectValue: ui.NewSignal(""), selectWidth: ui.NewSignal(220.0),
		selectPlaceholder: ui.NewSignal("选择水果"), selectDisabled: ui.NewSignal(false),

		comboValue: ui.NewSignal(""), comboPlaceholder: ui.NewSignal("输入城市"), comboWidth: ui.NewSignal(220.0),

		dateValue: ui.NewSignal(now), timeValue: ui.NewSignal(now),
		dateWidth: ui.NewSignal(180.0), timeWidth: ui.NewSignal(160.0),
		dateDisabled: ui.NewSignal(false), timeDisabled: ui.NewSignal(false),

		badgeTone: ui.NewSignal(1),

		tagText: ui.NewSignal("已发布"), tagVariant: ui.NewSignal(1), tagTone: ui.NewSignal(1),
		tagDot: ui.NewSignal(false), tagIcon: ui.NewSignal(false), tagRemove: ui.NewSignal(false),

		avatarName: ui.NewSignal("Ada Lovelace"), avatarSize: ui.NewSignal(40.0),

		progressValue: ui.NewSignal(0.64), progressTone: ui.NewSignal(0),

		spinnerSize: ui.NewSignal(20.0),

		skeletonWidth: ui.NewSignal(240.0), skeletonHeight: ui.NewSignal(16.0), skeletonLines: ui.NewSignal(3.0),

		scrubValue: ui.NewSignal(60.0), scrubMin: ui.NewSignal(0.0), scrubMax: ui.NewSignal(100.0),
		scrubStep: ui.NewSignal(1.0), scrubWidth: ui.NewSignal(0.0),
		scrubCaption: ui.NewSignal("不透明度"),

		tableRows: ui.NewSignal(float64(len(demoFiles))), tableRowHeight: ui.NewSignal(32.0),
		listRows: ui.NewSignal(float64(len(demoFiles))), listRowHeight: ui.NewSignal(32.0),

		emptyIcon: ui.NewSignal(true), emptyAction: ui.NewSignal(true),
		emptyTitle: ui.NewSignal("这里还没有内容"), emptyDesc: ui.NewSignal("创建第一个项目后，它会出现在这里。"),

		tabIndex: ui.NewSignal(0), tabCountF: ui.NewSignal(3.0), tabDisable: ui.NewSignal(false),

		collapseOpen: ui.NewSignal(false), collapseDesc: ui.NewSignal(true),

		navWidthF: ui.NewSignal(240.0), navFolded: ui.NewSignal(false),

		calendarBrowse: ui.NewSignal(false),

		dialogOpen: ui.NewSignal(false), dialogDesc: ui.NewSignal(true), dialogFooter: ui.NewSignal(true),
		dialogWidth: ui.NewSignal(1), dialogTitle: ui.NewSignal("编辑名称"),
		dialogDanger: ui.NewSignal(false), dialogSecondary: ui.NewSignal(false),
		dialogMaxHeightF: ui.NewSignal(0.0),

		drawerOpen: ui.NewSignal(false), drawerSide: ui.NewSignal(0), drawerSize: ui.NewSignal(320.0),

		menuCheck: ui.NewSignal(true), menuSub: ui.NewSignal(true),
		menuShortcut: ui.NewSignal(true), menuDanger: ui.NewSignal(false),

		tooltipText: ui.NewSignal("这是一个工具提示"),

		popoverText: ui.NewSignal("弹出层"), popoverBody: ui.NewSignal("点击外部或按 Escape 关闭。"),
		popoverOpen: ui.NewSignal(false),

		tipOpen: ui.NewSignal(false), tipTitle: ui.NewSignal("教学提示"), tipSubtitle: ui.NewSignal("标题、副标题与正文都由调用方给出。"),
		tipBody:      ui.NewSignal("这里是正文，可以放任意内容。"),
		tipPlacement: ui.NewSignal(2), tipWidthF: ui.NewSignal(320.0),
		tipAction: ui.NewSignal(true), tipClose: ui.NewSignal(true),

		splitSize: ui.NewSignal(float32(240)), splitDraft: ui.NewSignal(240.0),
		splitPercent: ui.NewSignal(false), splitVertical: ui.NewSignal(false),
	}
}

// The reset helpers write one bench's defaults back, so a reset on one page
// leaves every other page's draft alone.

func (p *playState) resetButton() {
	p.btnVariant.Set(1)
	p.btnSize.Set(1)
	p.btnLabel.Set("主要动作")
	p.btnDisabled.Set(false)
}

func (p *playState) resetIcon() {
	p.iconVariant.Set(0)
	p.iconSize.Set(1)
	p.iconPick.Set(0)
	p.iconDanger.Set(false)
	p.iconDisabled.Set(false)
}

func (p *playState) resetInput() {
	p.inputValue.Set("Vleny")
	p.inputPlaceholder.Set("输入名称")
	p.inputReadOnly.Set(false)
	p.inputInvalid.Set(false)
	p.inputDisabled.Set(false)
}

func (p *playState) resetTextArea() {
	p.areaValue.Set("一套基于 MyGo 的 Go 原生界面库。")
	p.areaPlaceholder.Set("写一段简介")
	p.areaReadOnly.Set(false)
	p.areaInvalid.Set(false)
	p.areaDisabled.Set(false)
}

func (p *playState) resetNumber() {
	p.numberValue.Set(12)
	p.numberWidth.Set(180)
	p.numberStep.Set(1)
	p.numberMin.Set(0)
	p.numberMax.Set(100)
	p.numberDisabled.Set(false)
}

func (p *playState) resetSearch() {
	p.searchValue.Set("")
	p.searchPlaceholder.Set("搜索组件")
	p.searchWidth.Set(240)
	p.searchDisabled.Set(false)
}

func (p *playState) resetColor() {
	p.colorValue.Set(s.Hex("#4F8CFF"))
	p.colorFormats.Set(0)
	p.colorAlpha.Set(true)
	p.colorSwatches.Set(true)
	p.colorRecent.Set(false)
	p.colorContrast.Set(false)
}

func (p *playState) resetCheckbox() {
	p.checkOn.Set(true)
	p.checkLabel.Set("启用通知")
	p.checkDisabled.Set(false)
}

func (p *playState) resetRadio() {
	p.radioValue.Set("daily")
	p.radioPick.Set(0)
	p.radioHorizontal.Set(true)
	p.radioDisabled.Set(false)
	p.radioRow.Set(false)
}

func (p *playState) resetSwitch() {
	p.switchOn.Set(true)
	p.switchDisabled.Set(false)
}

func (p *playState) resetStepper() {
	p.stepperValue.Set(3)
	p.stepperStep.Set(1)
	p.stepperWidth.Set(120)
}

func (p *playState) resetToken() {
	p.tokenPlaceholder.Set("输入邮箱后回车")
	p.tokens.Set([]string{"hello@example.com"})
}

func (p *playState) resetComboButton() {
	p.comboLabel.Set("保存")
	p.comboPrimary.Set(true)
	p.comboMenu.Set(true)
	p.comboDisabled.Set(false)
}

func (p *playState) resetRange() {
	p.rangeLow.Set(20)
	p.rangeHigh.Set(80)
	p.rangeStep.Set(10)
}

func (p *playState) resetToast() {
	p.toastTitle.Set(1)
	p.toastType.Set(1)
}

func (p *playState) resetMetric() {
	p.metricValue.Set("128")
	p.metricLabel.Set("项目")
	p.metricNote.Set("按状态分组")
	p.metricClick.Set(true)
}

func (p *playState) resetMessage() {
	p.messageKind.Set(0)
	p.messageText.Set("保存成功，所有更改已写入。")
}

func (p *playState) resetSlider() {
	p.sliderValue.Set(60)
	p.sliderMin.Set(0)
	p.sliderMax.Set(100)
	p.sliderStep.Set(1)
}

func (p *playState) resetChip() {
	p.chipText.Set("设计")
	p.chipSelected.Set(true)
	p.chipIcon.Set(false)
	p.chipDot.Set(false)
	p.chipDisabled.Set(false)
}

func (p *playState) resetSegmented() {
	p.segIndex.Set(1)
	p.segCountF.Set(3)
}

func (p *playState) resetSelect() {
	p.selectValue.Set("")
	p.selectPlaceholder.Set("选择水果")
	p.selectWidth.Set(220)
	p.selectDisabled.Set(false)
}

func (p *playState) resetCombobox() {
	p.comboValue.Set("")
	p.comboPlaceholder.Set("输入城市")
	p.comboWidth.Set(220)
}

func (p *playState) resetDate() {
	p.dateWidth.Set(180)
	p.dateDisabled.Set(false)
}

func (p *playState) resetTime() {
	p.timeWidth.Set(160)
	p.timeDisabled.Set(false)
}

func (p *playState) resetBadge() { p.badgeTone.Set(1) }

func (p *playState) resetTag() {
	p.tagText.Set("已发布")
	p.tagVariant.Set(1)
	p.tagTone.Set(1)
	p.tagRemove.Set(false)
	p.tagDot.Set(false)
	p.tagIcon.Set(false)
}

func (p *playState) resetAvatar() {
	p.avatarName.Set("Ada Lovelace")
	p.avatarSize.Set(40)
}

func (p *playState) resetProgress() {
	p.progressValue.Set(0.64)
	p.progressTone.Set(0)
}

func (p *playState) resetLoading() {
	p.spinnerSize.Set(20)
	p.skeletonWidth.Set(240)
	p.skeletonHeight.Set(16)
	p.skeletonLines.Set(3)
}

func (p *playState) resetScrub() {
	p.scrubValue.Set(60)
	p.scrubMin.Set(0)
	p.scrubMax.Set(100)
	p.scrubStep.Set(1)
	p.scrubWidth.Set(0)
	p.scrubCaption.Set("不透明度")
}

func (p *playState) resetTable() {
	p.tableRows.Set(float64(len(demoFiles)))
	p.tableRowHeight.Set(32)
}

func (p *playState) resetList() {
	p.listRows.Set(float64(len(demoFiles)))
	p.listRowHeight.Set(32)
}

func (p *playState) resetSideNav() {
	p.navWidthF.Set(240)
	p.navFolded.Set(false)
}

func (p *playState) resetCalendar() { p.calendarBrowse.Set(false) }

func (p *playState) resetTooltip() { p.tooltipText.Set("这是一个工具提示") }

func (p *playState) resetPopover() {
	p.popoverText.Set("弹出层")
	p.popoverBody.Set("点击外部或按 Escape 关闭。")
}

func (p *playState) resetTeachingTip() {
	p.tipTitle.Set("教学提示")
	p.tipSubtitle.Set("标题、副标题与正文都由调用方给出。")
	p.tipBody.Set("这里是正文，可以放任意内容。")
	p.tipPlacement.Set(2)
	p.tipWidthF.Set(320)
	p.tipAction.Set(true)
	p.tipClose.Set(true)
}

func (p *playState) resetEmpty() {
	p.emptyTitle.Set("这里还没有内容")
	p.emptyDesc.Set("创建第一个项目后，它会出现在这里。")
	p.emptyIcon.Set(true)
	p.emptyAction.Set(true)
}

func (p *playState) resetTabs() {
	p.tabIndex.Set(0)
	p.tabCountF.Set(3)
	p.tabDisable.Set(false)
}

func (p *playState) resetCollapsible() {
	p.collapseOpen.Set(false)
	p.collapseDesc.Set(true)
}

func (p *playState) resetDialog() {
	p.dialogWidth.Set(1)
	p.dialogDesc.Set(true)
	p.dialogFooter.Set(true)
	p.dialogTitle.Set("编辑名称")
	p.dialogDanger.Set(false)
	p.dialogSecondary.Set(false)
	p.dialogMaxHeightF.Set(0)
}

func (p *playState) resetDrawer() {
	p.drawerSide.Set(0)
	p.drawerSize.Set(320)
}

func (p *playState) resetMenu() {
	p.menuCheck.Set(true)
	p.menuDanger.Set(false)
	p.menuSub.Set(true)
	p.menuShortcut.Set(true)
}

func (p *playState) resetSplit() {
	p.splitSize.Set(240)
	p.splitDraft.Set(240)
	p.splitPercent.Set(false)
	p.splitPercentLast = false
	p.splitVertical.Set(false)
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
