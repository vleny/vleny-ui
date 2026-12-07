package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// playDefs maps a component ID to its parameter bench. A component without an
// entry (the icon browser, the dock layout, the token sheets) has nothing worth
// tuning, so it draws only its specimens.
var playDefs = map[string]playDef{
	"buttons/button":         buttonPlay,
	"buttons/icon":           iconButtonPlay,
	"buttons/combo":          comboButtonPlay,
	"inputs/input":           inputPlay,
	"inputs/textarea":        textAreaPlay,
	"inputs/search":          searchPlay,
	"inputs/number":          numberPlay,
	"inputs/stepper":         stepperPlay,
	"inputs/token":           tokenPlay,
	"inputs/color":           colorPlay,
	"inputs/scrub":           scrubPlay,
	"choices/checkbox":       checkboxPlay,
	"choices/radio":          radioPlay,
	"choices/switch":         switchPlay,
	"choices/slider":         sliderPlay,
	"choices/range":          rangePlay,
	"choices/chip":           chipPlay,
	"choices/segmented":      segmentedPlay,
	"pickers/select":         selectPlay,
	"pickers/combobox":       comboboxPlay,
	"pickers/date":           datePlay,
	"pickers/time":           timePlay,
	"pickers/calendar":       calendarPlay,
	"data/badge":             badgePlay,
	"data/tag":               tagPlay,
	"data/avatar":            avatarPlay,
	"data/metric":            metricPlay,
	"data/datatable":         dataTablePlay,
	"data/list":              listPlay,
	"status/message":         messagePlay,
	"status/progress":        progressPlay,
	"status/loading":         spinnerPlay,
	"status/empty":           emptyPlay,
	"navigation/tabs":        tabsPlay,
	"navigation/collapsible": collapsiblePlay,
	"navigation/sidenav":     sideNavPlay,
	"overlays/dialog":        dialogPlay,
	"overlays/drawer":        drawerPlay,
	"overlays/menu":          menuPlay,
	"overlays/toast":         toastPlay,
	"overlays/tooltip":       tooltipPlay,
	"overlays/popover":       popoverPlay,
	"overlays/teachingtip":   teachingTipPlay,
	"layout/split":           splitPlay,
}

// --- Buttons ---------------------------------------------------------------

var buttonPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSelectRow("变体", &p.btnVariant, buttonVariants)
		tuneSegmentedRow("尺寸", &p.btnSize, buttonSizes)
		tuneTextRow("文字", &p.btnLabel)
		tuneSwitchRow("禁用", &p.btnDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.Button(p.btnLabel, vui.ButtonProps{
			Variant: buttonVariantOf(p.btnVariant),
			Size:    sizeOf(p.btnSize),
		}).Disabled(p.btnDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		fmt.Fprintf(&b, "vui.Button(c, %q, vui.ButtonProps{\n", p.btnLabel)
		fmt.Fprintf(&b, "\tVariant: vui.%s,\n", enumName(buttonVariants, p.btnVariant))
		fmt.Fprintf(&b, "\tSize:    vui.%s,\n", enumName(buttonSizes, p.btnSize))
		b.WriteString("})")
		b.WriteString(disabledCode(p.btnDisabled))
		return b.String()
	},
	reset: func(g *gallery) { g.play.resetButton() },
}

var iconButtonPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSelectRow("表面", &p.iconVariant, iconVariants)
		tuneSegmentedRow("尺寸", &p.iconSize, buttonSizes)
		tuneSelectRow("图标", &p.iconPick, iconChoices)
		tuneSwitchRow("危险", &p.iconDanger)
		tuneSwitchRow("禁用", &p.iconDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.ActionIcon(vui.Icon(enumName(iconChoices, p.iconPick)), vui.ActionIconProps{
			Variant: iconVariantOf(p.iconVariant),
			Size:    sizeOf(p.iconSize),
			Danger:  p.iconDanger,
			Title:   "示例图标按钮",
		}).Disabled(p.iconDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		fmt.Fprintf(&b, "vui.ActionIcon(c, vui.Icon(%q), vui.ActionIconProps{\n", enumName(iconChoices, p.iconPick))
		fmt.Fprintf(&b, "\tVariant: vui.ActionIcon%s,\n", enumName(iconVariants, p.iconVariant))
		fmt.Fprintf(&b, "\tSize:    vui.%s,\n", enumName(buttonSizes, p.iconSize))
		if p.iconDanger {
			b.WriteString("\tDanger:  true,\n")
		}
		b.WriteString("\tTitle:   \"示例图标按钮\",\n")
		b.WriteString("})")
		b.WriteString(disabledCode(p.iconDisabled))
		return b.String()
	},
	reset: func(g *gallery) { g.play.resetIcon() },
}

// --- Text inputs -----------------------------------------------------------

var inputPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("值", &p.inputValue)
		tuneTextRow("占位符", &p.inputPlaceholder)
		tuneSwitchRow("只读", &p.inputReadOnly)
		tuneSwitchRow("无效", &p.inputInvalid)
		tuneSwitchRow("禁用", &p.inputDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		ui.Column().Style(s.Width(stageWidth(260))).Children(func() {
			vui.Input(&p.inputValue, vui.InputProps{
				Placeholder: p.inputPlaceholder,
				ReadOnly:    p.inputReadOnly,
				Invalid:     p.inputInvalid,
			}).Disabled(p.inputDisabled)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return "vui.Input(c, &value, " + inputPropsCode(p.inputPlaceholder, p.inputReadOnly, p.inputInvalid) + ")" +
			disabledCode(p.inputDisabled)
	},
	reset: func(g *gallery) { g.play.resetInput() },
}

// inputPropsCode writes the shared InputProps literal of the text benches, or
// vui.InputProps{} when no flag is set.
func inputPropsCode(placeholder string, readOnly, invalid bool) string {
	var fields []string
	if placeholder != "" {
		fields = append(fields, fmt.Sprintf("Placeholder: %q", placeholder))
	}
	if readOnly {
		fields = append(fields, "ReadOnly: true")
	}
	if invalid {
		fields = append(fields, "Invalid: true")
	}
	if len(fields) == 0 {
		return "vui.InputProps{}"
	}
	if len(fields) == 1 {
		return "vui.InputProps{" + fields[0] + "}"
	}
	return "vui.InputProps{\n\t" + strings.Join(fields, ",\n\t") + ",\n}"
}

var textAreaPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("值", &p.areaValue)
		tuneTextRow("占位符", &p.areaPlaceholder)
		tuneSwitchRow("只读", &p.areaReadOnly)
		tuneSwitchRow("无效", &p.areaInvalid)
		tuneSwitchRow("禁用", &p.areaDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		ui.Column().Style(s.Width(stageWidth(320))).Children(func() {
			vui.TextArea(&p.areaValue, vui.TextAreaProps{
				Placeholder: p.areaPlaceholder,
				ReadOnly:    p.areaReadOnly,
				Invalid:     p.areaInvalid,
			}).Disabled(p.areaDisabled)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return "vui.TextArea(c, &text, " + inputPropsCode(p.areaPlaceholder, p.areaReadOnly, p.areaInvalid) + ")" +
			disabledCode(p.areaDisabled)
	},
	reset: func(g *gallery) { g.play.resetTextArea() },
}

var scrubPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("标题", &p.scrubCaption)
		tuneSliderRow("值", &p.scrubValue, p.scrubMin, p.scrubMax, p.scrubStep, scrubFormat(p.scrubStep))
		tuneSliderRow("下限", &p.scrubMin, 0, 50, 5, intFormat)
		tuneSliderRow("上限", &p.scrubMax, 50, 400, 10, intFormat)
		tuneSliderRow("步长", &p.scrubStep, 0.5, 10, 0.5, scrubFormat(p.scrubStep))
		tuneSliderRow("宽度", &p.scrubWidth, 0, 240, 20, func(v float64) string {
			if v <= 0 {
				return "自适应"
			}
			return intFormat(v)
		})
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.ScrubLabel(&p.scrubValue, p.scrubMin, p.scrubMax, p.scrubStep, vui.ScrubLabelProps{
			Caption: p.scrubCaption,
			Format:  scrubFormat(p.scrubStep),
			Width:   stageWidth(float32(p.scrubWidth)),
		}).Label(p.scrubCaption)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.ScrubLabel(c, &value, %s, %s, %s, vui.ScrubLabelProps{\n\tCaption: %q,\n})",
			numCode(p.scrubMin), numCode(p.scrubMax), numCode(p.scrubStep), p.scrubCaption)
	},
	reset: func(g *gallery) { g.play.resetScrub() },
}

var searchPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("占位符", &p.searchPlaceholder)
		tuneSliderRow("宽度", &p.searchWidth, 160, 360, 20, intFormat)
		tuneSwitchRow("禁用", &p.searchDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.SearchField(&p.searchValue, vui.SearchFieldProps{
			Placeholder: p.searchPlaceholder,
			Label:       "搜索",
			Width:       stageWidth(float32(p.searchWidth)),
		}).Disabled(p.searchDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.SearchField(c, &query, vui.SearchFieldProps{\n\tPlaceholder: %q,\n\tWidth:       %s,\n})",
			p.searchPlaceholder, numCode(p.searchWidth)) + disabledCode(p.searchDisabled)
	},
	reset: func(g *gallery) { g.play.resetSearch() },
}

var numberPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("值", &p.numberValue, p.numberMin, p.numberMax, p.numberStep, intFormat)
		tuneSliderRow("下限", &p.numberMin, 0, 50, 1, intFormat)
		tuneSliderRow("上限", &p.numberMax, 50, 200, 1, intFormat)
		tuneSliderRow("步长", &p.numberStep, 1, 20, 1, intFormat)
		tuneSliderRow("宽度", &p.numberWidth, 120, 260, 10, intFormat)
		tuneSwitchRow("禁用", &p.numberDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.NumberField(&p.numberValue, p.numberMin, p.numberMax, p.numberStep, vui.NumberFieldProps{
			Label: "数量",
			Width: stageWidth(float32(p.numberWidth)),
		}).Disabled(p.numberDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.NumberField(c, &n, %s, %s, %s, vui.NumberFieldProps{\n\tLabel: \"数量\",\n\tWidth: %s,\n})",
			numCode(p.numberMin), numCode(p.numberMax), numCode(p.numberStep), numCode(p.numberWidth)) +
			disabledCode(p.numberDisabled)
	},
	reset: func(g *gallery) { g.play.resetNumber() },
}

var colorPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSelectRow("格式", &p.colorFormats, colorFormats)
		tuneSwitchRow("不透明度", &p.colorAlpha)
		tuneSwitchRow("预设色板", &p.colorSwatches)
		tuneSwitchRow("最近使用", &p.colorRecent)
		tuneSwitchRow("对比度", &p.colorContrast)
	},
	sample: func(g *gallery) {
		vui.ColorField(&g.play.colorValue, vui.ColorFieldProps{
			Label:  "颜色",
			Width:  stageWidth(200),
			Picker: playPicker(g),
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var formats []string
		for _, f := range []string{"Hex", "RGB", "HSL"}[:p.colorFormats+1] {
			formats = append(formats, fmt.Sprintf("{Format: vui.ColorFormat%s, Label: %q}", f, strings.ToUpper(f)))
		}
		var b strings.Builder
		b.WriteString("vui.ColorField(c, &color, vui.ColorFieldProps{\n")
		b.WriteString("\tLabel: \"颜色\",\n\tWidth: 200,\n")
		b.WriteString("\tPicker: vui.ColorPickerProps{\n")
		fmt.Fprintf(&b, "\t\tFormats: []vui.ColorFormatOption{\n\t\t\t%s,\n\t\t},\n", strings.Join(formats, ",\n\t\t\t"))
		fmt.Fprintf(&b, "\t\tHideAlpha:    %v,\n", !p.colorAlpha)
		fmt.Fprintf(&b, "\t\tHideSwatches: %v,\n", !p.colorSwatches)
		fmt.Fprintf(&b, "\t\tShowRecent:   %v,\n", p.colorRecent)
		fmt.Fprintf(&b, "\t\tShowContrast: %v,\n", p.colorContrast)
		b.WriteString("\t},\n})")
		return b.String()
	},
	reset: func(g *gallery) { g.play.resetColor() },
}

// playPicker builds the picker a color bench's field opens from its toggles.
func playPicker(g *gallery) vui.ColorPickerProps {
	p := &g.play
	all := []vui.ColorFormatOption{
		{Format: vui.ColorFormatHex, Label: "HEX"},
		{Format: vui.ColorFormatRGB, Label: "RGB"},
		{Format: vui.ColorFormatHSL, Label: "HSL"},
	}
	return vui.ColorPickerProps{
		Formats:      all[:p.colorFormats+1],
		HideAlpha:    !p.colorAlpha,
		HideSwatches: !p.colorSwatches,
		Swatches:     playSwatches,
		ShowRecent:   p.colorRecent,
		ShowContrast: p.colorContrast,
		Labels: vui.ColorPickerLabels{
			Area: "饱和度和明度", Hue: "色相", Alpha: "不透明度",
			Value: "颜色值", Swatches: "预设色板", Recent: "最近使用",
		},
	}
}

var playSwatches = []vui.ColorSwatch{
	{Color: s.Hex("#EF4444"), Label: "红"},
	{Color: s.Hex("#F97316"), Label: "橙"},
	{Color: s.Hex("#EAB308"), Label: "黄"},
	{Color: s.Hex("#22C55E"), Label: "绿"},
	{Color: s.Hex("#14B8A6"), Label: "青"},
	{Color: s.Hex("#3B82F6"), Label: "蓝"},
	{Color: s.Hex("#A855F7"), Label: "紫"},
	{Color: s.Hex("#71717A"), Label: "灰"},
}

// --- Choices ---------------------------------------------------------------

var checkboxPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("标签", &p.checkLabel)
		tuneSwitchRow("选中", &p.checkOn)
		tuneSwitchRow("禁用", &p.checkDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.Checkbox(&p.checkOn, p.checkLabel).Disabled(p.checkDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Checkbox(c, &checked, %q)", p.checkLabel) + disabledCode(p.checkDisabled)
	},
	reset: func(g *gallery) { g.play.resetCheckbox() },
}

var radioPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSwitchRow("行式选项", &p.radioRow)
		if !p.radioRow {
			tuneSwitchRow("横向排列", &p.radioHorizontal)
		}
		tuneSwitchRow("禁用「从不」", &p.radioDisabled)
		// The stage changes the same value the select shows, so the select
		// reads the current choice each frame and writes a click back; a
		// change in either place moves the other.
		picked := clampInt(radioIndexOf(p.radioValue), 0, len(radioChoices)-1)
		tuneSelectRow("选中", &picked, radioLabels)
		p.radioValue = radioChoices[picked].Value
	},
	sample: func(g *gallery) {
		p := &g.play
		options := []vui.RadioOption[string]{
			{Value: "daily", Label: "每天"},
			{Value: "weekly", Label: "每周"},
			{Value: "never", Label: "从不", Disabled: p.radioDisabled},
		}
		vui.RadioGroup(&p.radioValue, options, vui.RadioGroupProps{
			Label:      "同步频率",
			Horizontal: p.radioHorizontal && !p.radioRow,
			Row:        p.radioRow,
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		b.WriteString("vui.RadioGroup(c, &frequency, []vui.RadioOption[string]{\n")
		b.WriteString("\t{Value: \"daily\", Label: \"每天\"},\n")
		b.WriteString("\t{Value: \"weekly\", Label: \"每周\"},\n")
		never := "\t{Value: \"never\", Label: \"从不\"},\n"
		if p.radioDisabled {
			never = "\t{Value: \"never\", Label: \"从不\", Disabled: true},\n"
		}
		b.WriteString(never)
		b.WriteString("}, vui.RadioGroupProps{Label: \"同步频率\"")
		if p.radioRow {
			b.WriteString(", Row: true")
		} else {
			fmt.Fprintf(&b, ", Horizontal: %v", p.radioHorizontal)
		}
		b.WriteString("})")
		return b.String()
	},
	reset: func(g *gallery) { g.play.resetRadio() },
}

var radioChoices = []vui.RadioOption[string]{
	{Value: "daily", Label: "每天"},
	{Value: "weekly", Label: "每周"},
	{Value: "never", Label: "从不"},
}

// radioLabels is the inspector's select over the same choices, so the bench
// and the copied code read one option list.
var radioLabels = []string{"每天", "每周", "从不"}

// radioIndexOf returns the position of value in radioChoices, or 0 when no
// option holds it.
func radioIndexOf(value string) int {
	for i, opt := range radioChoices {
		if opt.Value == value {
			return i
		}
	}
	return 0
}

var switchPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSwitchRow("开启", &p.switchOn)
		tuneSwitchRow("禁用", &p.switchDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			vui.Switch(&p.switchOn).Label("自动同步").Disabled(p.switchDisabled)
			demoui.InlineLabel("自动同步")
		})
	},
	code: func(g *gallery) string {
		return "vui.Switch(c, &on).Label(\"自动同步\")" + disabledCode(g.play.switchDisabled)
	},
	reset: func(g *gallery) { g.play.resetSwitch() },
}

var sliderPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("值", &p.sliderValue, p.sliderMin, p.sliderMax, p.sliderStep, intFormat)
		tuneSliderRow("最小值", &p.sliderMin, 0, 50, 1, intFormat)
		tuneSliderRow("最大值", &p.sliderMax, 50, 200, 1, intFormat)
		tuneSliderRow("步长", &p.sliderStep, 1, 20, 1, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		ui.Column().Style(s.Width(stageWidth(320))).Children(func() {
			vui.Slider(&p.sliderValue, p.sliderMin, p.sliderMax,
				vui.SliderProps{Step: p.sliderStep}).Label("音量")
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Slider(c, &value, %s, %s, vui.SliderProps{Step: %s}).Label(\"音量\")",
			numCode(p.sliderMin), numCode(p.sliderMax), numCode(p.sliderStep))
	},
	reset: func(g *gallery) { g.play.resetSlider() },
}

var chipPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("文字", &p.chipText)
		tuneSwitchRow("选中", &p.chipSelected)
		tuneSwitchRow("图标", &p.chipIcon)
		tuneSwitchRow("圆点", &p.chipDot)
		tuneSwitchRow("禁用", &p.chipDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		tk := theme.Of()
		vui.Chip(p.chipText, vui.ChipProps{
			Selected: p.chipSelected,
			Disabled: p.chipDisabled,
			DotColor: playDot(p.chipDot, tk.Info),
			Icon:     playGlyph(p.chipIcon, "check"),
			OnClick:  func() {},
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var fields []string
		if p.chipSelected {
			fields = append(fields, "Selected: true")
		}
		if p.chipDot {
			fields = append(fields, "DotColor: tk.Info")
		}
		if p.chipIcon {
			fields = append(fields, "Icon: vui.Icon(\"check\")")
		}
		if p.chipDisabled {
			fields = append(fields, "Disabled: true")
		}
		fields = append(fields, "OnClick: func() { /* flip the caller's state */ }")
		return fmt.Sprintf("vui.Chip(c, %q, vui.ChipProps{\n\t%s,\n})",
			p.chipText, strings.Join(fields, ",\n\t"))
	},
	reset: func(g *gallery) { g.play.resetChip() },
}

var segmentedPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("段数", &p.segCountF, 2, 5, 1, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		n := clampInt(int(p.segCountF), 2, len(segLabels))
		if p.segIndex >= n {
			p.segIndex = 0
		}
		vui.Segmented(&p.segIndex, segLabels[:n]).Label("视图")
	},
	code: func(g *gallery) string {
		n := clampInt(int(g.play.segCountF), 2, len(segLabels))
		return fmt.Sprintf("vui.Segmented(c, &view, []string{%s}).Label(\"视图\")", quotedList(segLabels[:n]))
	},
	reset: func(g *gallery) { g.play.resetSegmented() },
}

// --- Pickers ---------------------------------------------------------------

var selectPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("占位符", &p.selectPlaceholder)
		tuneSliderRow("宽度", &p.selectWidth, 140, 320, 20, intFormat)
		tuneSwitchRow("禁用「Durian」", &p.selectDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		// The bench starts with nothing chosen, so the placeholder the
		// inspector can edit is visible on the stage. No option holds the
		// empty value, so the trigger falls back to the placeholder.
		options := make([]vui.SelectOption[string], 0, len(fruitOptions))
		for _, name := range fruitOptions {
			options = append(options, vui.SelectOption[string]{
				Value: name, Label: name,
				Disabled: p.selectDisabled && name == "Durian",
			})
		}
		vui.Select(&p.selectValue, options, vui.SelectProps{
			Placeholder: p.selectPlaceholder,
			Width:       stageWidth(float32(p.selectWidth)),
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var rows []string
		for _, name := range fruitOptions {
			if p.selectDisabled && name == "Durian" {
				rows = append(rows, fmt.Sprintf("{Value: %q, Label: %q, Disabled: true}", name, name))
			} else {
				rows = append(rows, fmt.Sprintf("{Value: %q, Label: %q}", name, name))
			}
		}
		return fmt.Sprintf("vui.Select(c, &fruit, []vui.SelectOption[string]{\n\t%s,\n}, vui.SelectProps{Placeholder: %q, Width: %s})",
			strings.Join(rows, ",\n\t"), p.selectPlaceholder, numCode(p.selectWidth))
	},
	reset: func(g *gallery) { g.play.resetSelect() },
}

var comboboxPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("占位符", &p.comboPlaceholder)
		tuneSliderRow("宽度", &p.comboWidth, 140, 320, 20, intFormat)
		tuneSwitchRow("禁用", &p.comboDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.Combobox(&p.comboValue, cityOptions, vui.ComboboxProps{
			Placeholder: p.comboPlaceholder,
			Width:       stageWidth(float32(p.comboWidth)),
		}).Disabled(p.comboDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Combobox(c, &city, []string{%s}, vui.ComboboxProps{\n\tPlaceholder: %q,\n\tWidth:       %s,\n})",
			quotedList(cityOptions), p.comboPlaceholder, numCode(p.comboWidth)) + disabledCode(p.comboDisabled)
	},
	reset: func(g *gallery) { g.play.resetCombobox() },
}

var datePlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("宽度", &p.dateWidth, 130, 260, 10, intFormat)
		tuneSwitchRow("禁用", &p.dateDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.DateField(&p.dateValue, vui.DateFieldProps{
			Label: "日期", Width: stageWidth(float32(p.dateWidth)),
		}).Disabled(p.dateDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.DateField(c, &date, vui.DateFieldProps{Label: \"日期\", Width: %s})",
			numCode(p.dateWidth)) + disabledCode(p.dateDisabled)
	},
	reset: func(g *gallery) { g.play.resetDate() },
}

var timePlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("宽度", &p.timeWidth, 120, 220, 10, intFormat)
		tuneSwitchRow("禁用", &p.timeDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.TimeField(&p.timeValue, vui.TimeFieldProps{
			Label: "时间", Width: stageWidth(float32(p.timeWidth)),
		}).Disabled(p.timeDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.TimeField(c, &clock, vui.TimeFieldProps{Label: \"时间\", Width: %s})",
			numCode(p.timeWidth)) + disabledCode(p.timeDisabled)
	},
	reset: func(g *gallery) { g.play.resetTime() },
}

var calendarPlay = playDef{
	params: func(g *gallery) {
		tuneSwitchRow("只浏览不选择", &g.play.calendarBrowse)
	},
	sample: func(g *gallery) {
		vui.Calendar(&g.calendar, vui.CalendarProps{
			Label: "月历", Browse: g.play.calendarBrowse,
		})
	},
	code: func(g *gallery) string {
		props := "vui.CalendarProps{Label: \"月历\"}"
		if g.play.calendarBrowse {
			props = "vui.CalendarProps{Label: \"月历\", Browse: true}"
		}
		return "vui.Calendar(c, &date, " + props + ")"
	},
	reset: func(g *gallery) { g.play.resetCalendar() },
}

// --- Data ------------------------------------------------------------------

var badgePlay = playDef{
	params: func(g *gallery) {
		tuneSelectRow("色调", &g.play.badgeTone, tones)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.Badge(enumName(tones, p.badgeTone), vui.BadgeProps{Tone: toneOf(p.badgeTone)})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Badge(c, %q, vui.BadgeProps{Tone: vui.Tone%s})",
			enumName(tones, p.badgeTone), enumName(tones, p.badgeTone))
	},
	reset: func(g *gallery) { g.play.resetBadge() },
}

var tagPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("文字", &p.tagText)
		tuneSegmentedRow("变体", &p.tagVariant, []string{"Outlined", "Filled"})
		tuneSelectRow("色调", &p.tagTone, tones)
		tuneSwitchRow("圆点", &p.tagDot)
		tuneSwitchRow("图标", &p.tagIcon)
		tuneSwitchRow("可移除", &p.tagRemove)
	},
	sample: func(g *gallery) {
		p := &g.play
		tk := theme.Of()
		props := vui.TagProps{
			Variant:  vui.TagVariant(clampInt(p.tagVariant, 0, 1)),
			Tone:     toneOf(p.tagTone),
			DotColor: playDot(p.tagDot, tk.Info),
			Icon:     playGlyph(p.tagIcon, "check"),
		}
		if p.tagRemove {
			props.OnRemove = func() {}
			props.RemoveLabel = "移除 " + p.tagText
		}
		vui.Tag(p.tagText, props)
	},
	code: func(g *gallery) string {
		p := &g.play
		var fields []string
		if p.tagVariant == 1 {
			fields = append(fields, "Variant: vui.TagFilled")
		}
		fields = append(fields, fmt.Sprintf("Tone: vui.Tone%s", enumName(tones, p.tagTone)))
		if p.tagDot {
			fields = append(fields, "DotColor: tk.Info")
		}
		if p.tagIcon {
			fields = append(fields, "Icon: vui.Icon(\"check\")")
		}
		if p.tagRemove {
			fields = append(fields, "OnRemove: remove",
				fmt.Sprintf("RemoveLabel: %q", "移除 "+p.tagText))
		}
		return fmt.Sprintf("vui.Tag(c, %q, vui.TagProps{\n\t%s,\n})", p.tagText, strings.Join(fields, ",\n\t"))
	},
	reset: func(g *gallery) { g.play.resetTag() },
}

var avatarPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("姓名", &p.avatarName)
		tuneSliderRow("尺寸", &p.avatarSize, 20, 96, 4, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.Avatar(p.avatarName, nil, vui.AvatarProps{Size: float32(p.avatarSize)})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Avatar(c, %q, nil, vui.AvatarProps{Size: %s})",
			p.avatarName, numCode(p.avatarSize))
	},
	reset: func(g *gallery) { g.play.resetAvatar() },
}

// --- Status ----------------------------------------------------------------

var progressPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("进度", &p.progressValue, 0, 1, 0.05, func(v float64) string {
			return fmt.Sprintf("%.0f%%", v*100)
		})
		tuneSelectRow("色调", &p.progressTone, tones)
	},
	sample: func(g *gallery) {
		p := &g.play
		ui.Column().Style(s.Width(stageWidth(320))).Children(func() {
			vui.Progress(float32(p.progressValue),
				vui.ProgressProps{Tone: toneOf(p.progressTone)}).Label("上传进度")
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Progress(c, %.2f, vui.ProgressProps{Tone: vui.Tone%s}).Label(\"上传进度\")",
			p.progressValue, enumName(tones, p.progressTone))
	},
	reset: func(g *gallery) { g.play.resetProgress() },
}

var spinnerPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("尺寸", &p.spinnerSize, 12, 64, 4, intFormat)
		tuneSliderRow("骨架宽", &p.skeletonWidth, 120, 360, 20, intFormat)
		tuneSliderRow("骨架高", &p.skeletonHeight, 8, 48, 4, intFormat)
		tuneSliderRow("骨架行数", &p.skeletonLines, 1, 5, 1, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		ui.Column().Style(s.Width(stageWidth(320)), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				vui.Spinner(float32(p.spinnerSize)).Label("加载中")
				demoui.InlineLabel(fmt.Sprintf("%.0f DIP", p.spinnerSize))
			})
			vui.Skeleton(stageWidth(float32(p.skeletonWidth)), float32(p.skeletonHeight))
			vui.SkeletonText(clampInt(int(p.skeletonLines), 1, 5))
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Spinner(c, %s).Label(\"加载中\")\nvui.Skeleton(c, %s, %s)\nvui.SkeletonText(c, %d)",
			numCode(p.spinnerSize), numCode(p.skeletonWidth), numCode(p.skeletonHeight),
			clampInt(int(p.skeletonLines), 1, 5))
	},
	reset: func(g *gallery) { g.play.resetLoading() },
}

var emptyPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("标题", &p.emptyTitle)
		tuneTextRow("说明", &p.emptyDesc)
		tuneSwitchRow("图标", &p.emptyIcon)
		tuneSwitchRow("动作", &p.emptyAction)
	},
	sample: func(g *gallery) {
		p := &g.play
		tk := theme.Of()
		icon := ""
		if p.emptyIcon {
			icon = "package"
		}
		props := vui.EmptyProps{Icon: icon, Title: p.emptyTitle, Description: p.emptyDesc}
		if p.emptyAction {
			props.Action = func() { vui.PrimaryButton("新建项目") }
		}
		// TODO(mygo 1.0): .Radius(tk.RadiusLG) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(tk.Surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Height(200), s.Width(s.Fill), s.Radius(tk.RadiusLG), s.Background(tk.Surface)).Children(func() {
			vui.Empty(props)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var fields []string
		if p.emptyIcon {
			fields = append(fields, "Icon:        \"package\"")
		}
		fields = append(fields, fmt.Sprintf("Title:       %q", p.emptyTitle))
		if p.emptyDesc != "" {
			fields = append(fields, fmt.Sprintf("Description: %q", p.emptyDesc))
		}
		if p.emptyAction {
			fields = append(fields, "Action:      func() { vui.PrimaryButton(c, \"新建项目\") }")
		}
		return "vui.Empty(c, vui.EmptyProps{\n\t" + strings.Join(fields, ",\n\t") + ",\n})"
	},
	reset: func(g *gallery) { g.play.resetEmpty() },
}

// --- Navigation ------------------------------------------------------------

var tabsPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("标签数", &p.tabCountF, 2, 5, 1, intFormat)
		tuneSwitchRow("禁用最后一个", &p.tabDisable)
	},
	sample: func(g *gallery) {
		p := &g.play
		n := clampInt(int(p.tabCountF), 2, len(tabLabels))
		if p.tabIndex >= n {
			p.tabIndex = 0
		}
		disabled := make([]bool, n)
		if p.tabDisable {
			disabled[n-1] = true
			if p.tabIndex == n-1 {
				p.tabIndex = 0
			}
		}
		vui.Tabs(&p.tabIndex, tabLabels[:n], vui.TabsProps{Disabled: disabled}).Label("示例标签页")
	},
	code: func(g *gallery) string {
		p := &g.play
		n := clampInt(int(p.tabCountF), 2, len(tabLabels))
		props := "vui.TabsProps{}"
		if p.tabDisable {
			flags := make([]string, n)
			for i := range flags {
				flags[i] = "false"
			}
			flags[n-1] = "true"
			props = fmt.Sprintf("vui.TabsProps{Disabled: []bool{%s}}", strings.Join(flags, ", "))
		}
		return fmt.Sprintf("vui.Tabs(c, &tab, []string{%s}, %s).Label(\"示例标签页\")",
			quotedList(tabLabels[:n]), props)
	},
	reset: func(g *gallery) { g.play.resetTabs() },
}

var collapsiblePlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSwitchRow("展开", &p.collapseOpen)
		tuneSwitchRow("带说明", &p.collapseDesc)
	},
	sample: func(g *gallery) {
		p := &g.play
		props := vui.CollapsibleProps{Label: "高级设置"}
		if p.collapseDesc {
			props.Description = "展开后显示更多选项"
		}
		ui.Column().Style(s.Width(stageWidth(320))).Children(func() {
			vui.Collapsible(&p.collapseOpen, props, func() {
				demoui.NoteLine("面板内容：高度由基座动画。")
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		props := "vui.CollapsibleProps{Label: \"高级设置\""
		if p.collapseDesc {
			props += ", Description: \"展开后显示更多选项\""
		}
		props += "}"
		return "vui.Collapsible(c, &open, " + props + ", func() {\n\t// 面板内容\n})"
	},
	reset: func(g *gallery) { g.play.resetCollapsible() },
}

var sideNavPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSwitchRow("折叠为图标轨道", &p.navFolded)
		tuneSliderRow("宽度", &p.navWidthF, 180, 320, 10, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		ui.Row().Style(s.Height(260), s.Width(s.Fill), s.Gap(16), s.Align(s.Stretch)).Children(func() {
			demoPane(&g.demoNav, p.navFolded || compact(), stageWidth(float32(p.navWidthF)))
			// TODO(mygo 1.0): .Radius(theme.Of().RadiusLG) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(theme.Of().Surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(12), s.Gap(6), s.Radius(theme.Of().RadiusLG), s.Background(theme.Of().Surface)).Children(func() {
				vui.Hint("侧栏固定宽度、内边距、表面与高度，其余由调用方。")
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.NavPane(c, &selected, vui.NavPaneProps{\n\tWidth:  %s,\n\tLabel:  \"示例侧栏\",\n\tFolded: %v,\n}, func() {\n\t// 分区与条目\n})",
			numCode(p.navWidthF), p.navFolded)
	},
	// The pane keeps a readable width beside its content, which the inspector's
	// neighbour cannot give it.
	wide:  true,
	reset: func(g *gallery) { g.play.resetSideNav() },
}

// --- Overlays --------------------------------------------------------------

var dialogPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("标题", &p.dialogTitle)
		tuneSelectRow("宽度", &p.dialogWidth, dialogWidths)
		tuneSwitchRow("说明行", &p.dialogDesc)
		tuneSwitchRow("操作按钮", &p.dialogFooter)
		tuneSwitchRow("次要按钮", &p.dialogSecondary)
		tuneSwitchRow("危险动作", &p.dialogDanger)
		tuneSliderRow("最大高度", &p.dialogMaxHeightF, 0, 600, 40, func(v float64) string {
			if v <= 0 {
				return "不限"
			}
			return intFormat(v)
		})
	},
	sample: func(g *gallery) {
		p := &g.play
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			if vui.SecondaryButton("打开对话框").Clicked() {
				p.dialogOpen = true
			}
			vui.Hint("对话框在窗口级绘制，打开后调整参数即时生效。")
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		b.WriteString("vui.Dialog(c, &open, vui.DialogProps{\n")
		fmt.Fprintf(&b, "\tTitle: %q,\n", p.dialogTitle)
		if p.dialogDesc {
			b.WriteString("\tDescription: \"对话框演示：按 Escape 或点击遮罩关闭。\",\n")
		}
		fmt.Fprintf(&b, "\tWidth: vui.%s,\n", dialogWidthConsts[clampInt(p.dialogWidth, 0, 3)])
		if p.dialogDanger {
			b.WriteString("\tDanger: true,\n")
		}
		if p.dialogMaxHeightF > 0 {
			fmt.Fprintf(&b, "\tMaxHeight: %s,\n", numCode(p.dialogMaxHeightF))
		}
		if p.dialogFooter {
			b.WriteString("\tPrimary: vui.DialogButton{Label: \"保存\", OnClick: func() {\n\t\t// 提交\n\t}},\n")
			if p.dialogSecondary {
				b.WriteString("\tSecondary: vui.DialogButton{Label: \"稍后再说\"},\n")
			}
			b.WriteString("\tClose:   vui.DialogButton{Label: \"取消\"},\n")
		}
		b.WriteString("}, func() {\n\t// 内容\n})")
		return b.String()
	},
	reset: func(g *gallery) { g.play.resetDialog() },
}

// dialogWidthConsts names each selectable width by the constant that carries it.
var dialogWidthConsts = []string{
	"DialogWidthConfirm", "DialogWidthForm", "DialogWidthDefault", "DialogWidthWide",
}

var drawerPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSelectRow("方向", &p.drawerSide, drawerSides)
		tuneSliderRow("尺寸", &p.drawerSize, 240, 480, 20, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			if vui.SecondaryButton("打开抽屉").Clicked() {
				p.drawerOpen = true
			}
			vui.Hint("沿用对话框的遮罩与焦点，从选定边缘滑入。")
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		side := []string{"DrawerRight", "DrawerLeft", "DrawerBottom"}[clampInt(p.drawerSide, 0, 2)]
		return fmt.Sprintf("vui.Drawer(c, &open, vui.DrawerProps{\n\tSide:  vui.%s,\n\tSize:  %s,\n\tTitle: \"检查器\",\n}, func() {\n\t// 内容\n})",
			side, numCode(p.drawerSize))
	},
	reset: func(g *gallery) { g.play.resetDrawer() },
}

var menuPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSwitchRow("复选行", &p.menuCheck)
		tuneSwitchRow("子菜单", &p.menuSub)
		tuneSwitchRow("快捷键", &p.menuShortcut)
		tuneSwitchRow("危险行", &p.menuDanger)
	},
	sample: func(g *gallery) {
		vui.MenuButton("打开菜单", playMenuItems(&g.play), func(i int) {
			g.lastAction = fmt.Sprintf("菜单第 %d 行", i+1)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		b.WriteString("vui.MenuButton(c, \"更多\", []vui.MenuItemProps{\n")
		shortcut := ""
		if p.menuShortcut {
			shortcut = ", Shortcut: \"Ctrl N\""
		}
		fmt.Fprintf(&b, "\t{Label: \"新建\"%s},\n", shortcut)
		if p.menuCheck {
			b.WriteString("\t{Label: \"显示侧栏\", Checkbox: true, Checked: true},\n")
		}
		b.WriteString("\t{Separator: true},\n")
		if p.menuSub {
			b.WriteString("\t{Label: \"更多\", Submenu: []vui.MenuItemProps{{Label: \"导入\"}, {Label: \"导出\"}}},\n")
		}
		if p.menuDanger {
			b.WriteString("\t{Label: \"删除\", Danger: true},\n")
		}
		b.WriteString("}, onPick)")
		return b.String()
	},
	reset: func(g *gallery) { g.play.resetMenu() },
}

// playMenuItems builds the menu the bench's toggles drive.
func playMenuItems(p *playState) []vui.MenuItemProps {
	shortcut := ""
	if p.menuShortcut {
		shortcut = "Ctrl N"
	}
	items := []vui.MenuItemProps{{Label: "新建", Shortcut: shortcut}}
	if p.menuCheck {
		items = append(items, vui.MenuItemProps{Label: "显示侧栏", Checkbox: true, Checked: true})
	}
	items = append(items, vui.MenuItemProps{Separator: true})
	if p.menuSub {
		items = append(items, vui.MenuItemProps{Label: "更多", Submenu: []vui.MenuItemProps{
			{Label: "导入"}, {Label: "导出"},
		}})
	}
	if p.menuDanger {
		items = append(items, vui.MenuItemProps{Label: "删除", Danger: true})
	}
	return items
}

var tooltipPlay = playDef{
	params: func(g *gallery) {
		tuneTextRow("文字", &g.play.tooltipText)
	},
	sample: func(g *gallery) {
		tip := vui.SecondaryButton("悬停查看提示")
		vui.Tooltip(tip, g.play.tooltipText)
	},
	code: func(g *gallery) string {
		return fmt.Sprintf("target := vui.SecondaryButton(c, \"悬停查看提示\")\nvui.Tooltip(c, target, %q)", g.play.tooltipText)
	},
	reset: func(g *gallery) { g.play.resetTooltip() },
}

var popoverPlay = playDef{
	params: func(g *gallery) {
		tuneTextRow("标题", &g.play.popoverText)
		tuneTextRow("正文", &g.play.popoverBody)
	},
	sample: func(g *gallery) {
		g.popoverDemo(&g.play.popoverOpen)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("anchor := vui.SecondaryButton(c, \"打开弹出层\")\nvui.Popover(c, anchor, &open, vui.PopoverProps{Label: %q}, func() {\n\t// 面板内容\n})", p.popoverText)
	},
	reset: func(g *gallery) { g.play.resetPopover() },
}

var teachingTipPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("标题", &p.tipTitle)
		tuneTextRow("副标题", &p.tipSubtitle)
		tuneTextRow("正文", &p.tipBody)
		tuneSelectRow("位置", &p.tipPlacement, tipPlacements)
		tuneSliderRow("宽度", &p.tipWidthF, 240, 420, 20, intFormat)
		tuneSwitchRow("动作按钮", &p.tipAction)
		tuneSwitchRow("关闭按钮", &p.tipClose)
	},
	sample: func(g *gallery) {
		p := &g.play
		var anchor ui.Element
		ui.Column().Style(s.Gap(8)).Children(func() {
			anchor = vui.SecondaryButton("显示教学提示")
			if anchor.Clicked() {
				p.tipOpen = !p.tipOpen
			}
			vui.Hint("尾部指向这个按钮，翻边时跟着转。")
		})
		vui.TeachingTip(anchor, &p.tipOpen, g.teachingTipProps(), func() {
			demoui.NoteLine(p.tipBody)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		b.WriteString("vui.TeachingTip(c, anchor, &open, vui.TeachingTipProps{\n")
		fmt.Fprintf(&b, "\tTitle:     %q,\n", p.tipTitle)
		if p.tipSubtitle != "" {
			fmt.Fprintf(&b, "\tSubtitle:  %q,\n", p.tipSubtitle)
		}
		fmt.Fprintf(&b, "\tPlacement: vui.TeachingTip%s,\n", enumName(tipPlacements, p.tipPlacement))
		fmt.Fprintf(&b, "\tWidth:     %s,\n", numCode(p.tipWidthF))
		if p.tipAction {
			b.WriteString("\tActionLabel: \"明白了\",\n\tOnAction:    func() { /* acknowledge */ },\n")
		}
		if p.tipClose {
			b.WriteString("\tCloseLabel: \"关闭\",\n")
		}
		b.WriteString("}, func() {\n\t// 正文\n})")
		return b.String()
	},
	reset: func(g *gallery) { g.play.resetTeachingTip() },
}

// --- Data table ------------------------------------------------------------

var dataTablePlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("行数", &p.tableRows, 3, float64(len(demoFiles)), 1, intFormat)
		tuneSliderRow("行高", &p.tableRowHeight, 24, 56, 4, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		rows := clampInt(int(p.tableRows), 0, len(demoFiles))
		columns := []ui.TableColumn{
			{Title: "名称", ID: "name", Width: 0},
			{Title: "类型", ID: "kind", Width: 90},
			{Title: "大小", ID: "size", Width: 80, Align: s.End},
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(260)).Children(func() {
			vui.DataTable(&p.playTable, vui.DataTableProps{
				Columns:   columns,
				Rows:      rows,
				RowHeight: float32(p.tableRowHeight),
				Label:     "文件数据表格",
			}, func(row, col int) {
				f := demoFiles[row]
				switch col {
				case 0:
					vui.DataText(f.name)
				case 1:
					vui.DataText(f.kind)
				default:
					vui.DataText(f.size)
				}
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		rows := clampInt(int(p.tableRows), 0, len(demoFiles))
		return fmt.Sprintf("vui.DataTable(c, &files, vui.DataTableProps{\n\tColumns:   columns,\n\tRows:      %d,\n\tRowHeight: %s,\n\tLabel:     \"文件数据表格\",\n}, cell)", rows, numCode(p.tableRowHeight))
	},
	reset: func(g *gallery) { g.play.resetTable() },
}

// --- List ------------------------------------------------------------------

var listPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("行数", &p.listRows, 3, float64(len(demoFiles)), 1, intFormat)
		tuneSliderRow("行高", &p.listRowHeight, 32, 56, 4, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		rows := clampInt(int(p.listRows), 0, len(demoFiles))
		tk := theme.Of()
		ui.Column().Style(s.Width(s.Fill), s.Height(260)).Children(func() {
			vui.ListView(&p.playList, vui.ListViewProps{
				Count:     rows,
				RowHeight: float32(p.listRowHeight),
				Label:     "文件列表",
			}, func(row ui.ListRow) {
				f := demoFiles[row.Index]
				ui.Row(row.Context).Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(row.Context, f.name).Style(s.FontSize(vui.ControlTextSize), s.SingleLine(true), s.TextColor(tk.TextPrimary))
					ui.Box(row.Context).Style(s.Grow(1))
					// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(row.Context, f.size).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextSecondary))
				})
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		rows := clampInt(int(p.listRows), 0, len(demoFiles))
		return fmt.Sprintf("vui.ListView(c, &files, vui.ListViewProps{\n\tCount:     %d,\n\tRowHeight: %s,\n\tLabel:     \"文件列表\",\n}, func(row ui.ListRow) {\n\t// 行内容\n})", rows, numCode(p.listRowHeight))
	},
	reset: func(g *gallery) { g.play.resetList() },
}

// --- Layout ----------------------------------------------------------------

var splitPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSwitchRow("纵向", &p.splitVertical)
		tuneSwitchRow("按百分比", &p.splitPercent)
		if !p.splitPercent {
			tuneSliderRow("第一栏", &p.splitDraft, 80, 480, 20, intFormat)
		}
	},
	sample: func(g *gallery) {
		p := &g.play
		height := float32(180)
		if p.splitVertical {
			height = 300
		}
		// The percent mode reads the pointer as a percentage, so switching to
		// it resets the pointer rather than leaving a DIP count behind.
		if p.splitPercent {
			p.splitSize = 50
		} else {
			p.splitValue()
		}
		// The bench takes the stage's width so the divider has room to travel;
		// a fixed width would overflow the inspector's neighbour on a wide
		// window and hug its content on a narrow one.
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Height(height)).Children(func() {
			vui.SplitPane(&p.splitSize, vui.SplitPaneProps{
				Vertical: p.splitVertical,
				Percent:  p.splitPercent,
				Reset:    50,
			}, func() {
				splitPanel("第一栏", "拖动分隔线调整大小。")
			}, func() {
				splitPanel("第二栏", "双击分隔线回到中点。")
			})
		})
	},
	wide: true,
	code: func(g *gallery) string {
		p := &g.play
		unit := "size 以 DIP 计"
		if p.splitPercent {
			unit = "size 以百分比计"
		}
		return fmt.Sprintf("vui.SplitPane(c, &size, vui.SplitPaneProps{\n\tVertical: %v,\n\tPercent:  %v,\n\tReset:    50,\n\t// %s\n}, first, second)",
			p.splitVertical, p.splitPercent, unit)
	},
	reset: func(g *gallery) { g.play.resetSplit() },
}
