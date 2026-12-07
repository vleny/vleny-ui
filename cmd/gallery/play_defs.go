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

// demoFile names the shared demo row type, so the data benches key, draw and
// select the same set the page shows.
type demoFile = struct {
	name, kind, size, modified string
}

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
		tuneSelectRow("变体", p.btnVariant, buttonVariants)
		tuneSegmentedRow("尺寸", p.btnSize, buttonSizes)
		tuneTextRow("文字", p.btnLabel)
		tuneSwitchRow("禁用", p.btnDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.Button(p.btnLabel.Get(), vui.ButtonProps{
			Variant: buttonVariantOf(p.btnVariant.Get()),
			Size:    sizeOf(p.btnSize.Get()),
		}).Disabled(p.btnDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		fmt.Fprintf(&b, "vui.Button(c, %q, vui.ButtonProps{\n", p.btnLabel.Peek())
		fmt.Fprintf(&b, "\tVariant: vui.%s,\n", enumName(buttonVariants, p.btnVariant.Peek()))
		fmt.Fprintf(&b, "\tSize:    vui.%s,\n", enumName(buttonSizes, p.btnSize.Peek()))
		b.WriteString("})")
		b.WriteString(disabledCode(p.btnDisabled.Peek()))
		return b.String()
	},
	reset: func(g *gallery) { g.play.resetButton() },
}

var iconButtonPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSelectRow("表面", p.iconVariant, iconVariants)
		tuneSegmentedRow("尺寸", p.iconSize, buttonSizes)
		tuneSelectRow("图标", p.iconPick, iconChoices)
		tuneSwitchRow("危险", p.iconDanger)
		tuneSwitchRow("禁用", p.iconDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.ActionIcon(vui.Icon(enumName(iconChoices, p.iconPick.Get())), vui.ActionIconProps{
			Variant: iconVariantOf(p.iconVariant.Get()),
			Size:    sizeOf(p.iconSize.Get()),
			Danger:  p.iconDanger.Get(),
			Title:   "示例图标按钮",
		}).Disabled(p.iconDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		fmt.Fprintf(&b, "vui.ActionIcon(c, vui.Icon(%q), vui.ActionIconProps{\n", enumName(iconChoices, p.iconPick.Peek()))
		fmt.Fprintf(&b, "\tVariant: vui.ActionIcon%s,\n", enumName(iconVariants, p.iconVariant.Peek()))
		fmt.Fprintf(&b, "\tSize:    vui.%s,\n", enumName(buttonSizes, p.iconSize.Peek()))
		if p.iconDanger.Peek() {
			b.WriteString("\tDanger:  true,\n")
		}
		b.WriteString("\tTitle:   \"示例图标按钮\",\n")
		b.WriteString("})")
		b.WriteString(disabledCode(p.iconDisabled.Peek()))
		return b.String()
	},
	reset: func(g *gallery) { g.play.resetIcon() },
}

// --- Text inputs -----------------------------------------------------------

var inputPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("值", p.inputValue)
		tuneTextRow("占位符", p.inputPlaceholder)
		tuneSwitchRow("只读", p.inputReadOnly)
		tuneSwitchRow("无效", p.inputInvalid)
		tuneSwitchRow("禁用", p.inputDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		placeholder := p.inputPlaceholder.Get()
		readOnly := p.inputReadOnly.Get()
		invalid := p.inputInvalid.Get()
		ui.Column().Style(s.Width(stageWidth(260))).Children(func() {
			vui.Input(p.inputValue, vui.InputProps{
				Placeholder: placeholder,
				ReadOnly:    readOnly,
				Invalid:     invalid,
			}).Disabled(p.inputDisabled)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return "vui.Input(c, &value, " + inputPropsCode(p.inputPlaceholder.Peek(), p.inputReadOnly.Peek(), p.inputInvalid.Peek()) + ")" +
			disabledCode(p.inputDisabled.Peek())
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
		tuneTextRow("值", p.areaValue)
		tuneTextRow("占位符", p.areaPlaceholder)
		tuneSwitchRow("只读", p.areaReadOnly)
		tuneSwitchRow("无效", p.areaInvalid)
		tuneSwitchRow("禁用", p.areaDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		placeholder := p.areaPlaceholder.Get()
		readOnly := p.areaReadOnly.Get()
		invalid := p.areaInvalid.Get()
		ui.Column().Style(s.Width(stageWidth(320))).Children(func() {
			vui.TextArea(p.areaValue, vui.TextAreaProps{
				Placeholder: placeholder,
				ReadOnly:    readOnly,
				Invalid:     invalid,
			}).Disabled(p.areaDisabled)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return "vui.TextArea(c, &text, " + inputPropsCode(p.areaPlaceholder.Peek(), p.areaReadOnly.Peek(), p.areaInvalid.Peek()) + ")" +
			disabledCode(p.areaDisabled.Peek())
	},
	reset: func(g *gallery) { g.play.resetTextArea() },
}

var scrubPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("标题", p.scrubCaption)
		tuneSliderRow("值", p.scrubValue, p.scrubMin.Peek(), p.scrubMax.Peek(), p.scrubStep.Peek(), scrubFormat(p.scrubStep.Peek()))
		tuneSliderRow("下限", p.scrubMin, 0, 50, 5, intFormat)
		tuneSliderRow("上限", p.scrubMax, 50, 400, 10, intFormat)
		tuneSliderRow("步长", p.scrubStep, 0.5, 10, 0.5, scrubFormat(p.scrubStep.Peek()))
		tuneSliderRow("宽度", p.scrubWidth, 0, 240, 20, func(v float64) string {
			if v <= 0 {
				return "自适应"
			}
			return intFormat(v)
		})
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.ScrubLabel(p.scrubValue, p.scrubMin.Get(), p.scrubMax.Get(), p.scrubStep.Get(), vui.ScrubLabelProps{
			Caption: p.scrubCaption.Get(),
			Format:  scrubFormat(p.scrubStep.Get()),
			Width:   stageWidth(float32(p.scrubWidth.Get())),
		}).Label(p.scrubCaption.Get())
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.ScrubLabel(c, &value, %s, %s, %s, vui.ScrubLabelProps{\n\tCaption: %q,\n})",
			numCode(p.scrubMin.Peek()), numCode(p.scrubMax.Peek()), numCode(p.scrubStep.Peek()), p.scrubCaption.Peek())
	},
	reset: func(g *gallery) { g.play.resetScrub() },
}

var searchPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("占位符", p.searchPlaceholder)
		tuneSliderRow("宽度", p.searchWidth, 160, 360, 20, intFormat)
		tuneSwitchRow("禁用", p.searchDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.SearchField(p.searchValue, vui.SearchFieldProps{
			Placeholder: p.searchPlaceholder.Get(),
			Label:       "搜索",
			Width:       stageWidth(float32(p.searchWidth.Get())),
		}).Disabled(p.searchDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.SearchField(c, &query, vui.SearchFieldProps{\n\tPlaceholder: %q,\n\tWidth:       %s,\n})",
			p.searchPlaceholder.Peek(), numCode(p.searchWidth.Peek())) + disabledCode(p.searchDisabled.Peek())
	},
	reset: func(g *gallery) { g.play.resetSearch() },
}

var numberPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("值", p.numberValue, p.numberMin.Peek(), p.numberMax.Peek(), p.numberStep.Peek(), intFormat)
		tuneSliderRow("下限", p.numberMin, 0, 50, 1, intFormat)
		tuneSliderRow("上限", p.numberMax, 50, 200, 1, intFormat)
		tuneSliderRow("步长", p.numberStep, 1, 20, 1, intFormat)
		tuneSliderRow("宽度", p.numberWidth, 120, 260, 10, intFormat)
		tuneSwitchRow("禁用", p.numberDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.NumberField(p.numberValue, p.numberMin.Get(), p.numberMax.Get(), p.numberStep.Get(), vui.NumberFieldProps{
			Label: "数量",
			Width: stageWidth(float32(p.numberWidth.Get())),
		}).Disabled(p.numberDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.NumberField(c, &n, %s, %s, %s, vui.NumberFieldProps{\n\tLabel: \"数量\",\n\tWidth: %s,\n})",
			numCode(p.numberMin.Peek()), numCode(p.numberMax.Peek()), numCode(p.numberStep.Peek()), numCode(p.numberWidth.Peek())) +
			disabledCode(p.numberDisabled.Peek())
	},
	reset: func(g *gallery) { g.play.resetNumber() },
}

var colorPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSelectRow("格式", p.colorFormats, colorFormats)
		tuneSwitchRow("不透明度", p.colorAlpha)
		tuneSwitchRow("预设色板", p.colorSwatches)
		tuneSwitchRow("最近使用", p.colorRecent)
		tuneSwitchRow("对比度", p.colorContrast)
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
		for _, f := range []string{"Hex", "RGB", "HSL"}[:p.colorFormats.Peek()+1] {
			formats = append(formats, fmt.Sprintf("{Format: vui.ColorFormat%s, Label: %q}", f, strings.ToUpper(f)))
		}
		var b strings.Builder
		b.WriteString("vui.ColorField(c, &color, vui.ColorFieldProps{\n")
		b.WriteString("\tLabel: \"颜色\",\n\tWidth: 200,\n")
		b.WriteString("\tPicker: vui.ColorPickerProps{\n")
		fmt.Fprintf(&b, "\t\tFormats: []vui.ColorFormatOption{\n\t\t\t%s,\n\t\t},\n", strings.Join(formats, ",\n\t\t\t"))
		fmt.Fprintf(&b, "\t\tHideAlpha:    %v,\n", !p.colorAlpha.Peek())
		fmt.Fprintf(&b, "\t\tHideSwatches: %v,\n", !p.colorSwatches.Peek())
		fmt.Fprintf(&b, "\t\tShowRecent:   %v,\n", p.colorRecent.Peek())
		fmt.Fprintf(&b, "\t\tShowContrast: %v,\n", p.colorContrast.Peek())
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
		Formats:      all[:p.colorFormats.Get()+1],
		HideAlpha:    !p.colorAlpha.Get(),
		HideSwatches: !p.colorSwatches.Get(),
		Swatches:     playSwatches,
		ShowRecent:   p.colorRecent.Get(),
		ShowContrast: p.colorContrast.Get(),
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
		tuneTextRow("标签", p.checkLabel)
		tuneSwitchRow("选中", p.checkOn)
		tuneSwitchRow("禁用", p.checkDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.Checkbox(p.checkOn, p.checkLabel.Get()).Disabled(p.checkDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Checkbox(c, &checked, %q)", p.checkLabel.Peek()) + disabledCode(p.checkDisabled.Peek())
	},
	reset: func(g *gallery) { g.play.resetCheckbox() },
}

var radioPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSwitchRow("行式选项", p.radioRow)
		ui.Dynamic(func() {
			if !p.radioRow.Get() {
				tuneSwitchRow("横向排列", p.radioHorizontal)
			}
			// The stage changes the same value the select shows, so the select
			// reads the current choice and writes a click back; a change in
			// either place moves the other.
			tuneSelectRow("选中", p.radioPick, radioLabels)
		})
	},
	sample: func(g *gallery) {
		p := &g.play
		// Keep the inspector's index and the stage's value one choice.
		ui.Watch(func() int { return p.radioPick.Get() }, func(v, prev int) {
			if v == prev {
				return
			}
			if v >= 0 && v < len(radioChoices) {
				p.radioValue.Set(radioChoices[v].Value)
			}
		})
		ui.Watch(func() string { return p.radioValue.Get() }, func(v, prev string) {
			if v == prev {
				return
			}
			if i := radioIndexOf(v); i != p.radioPick.Peek() {
				p.radioPick.Set(i)
			}
		})
		options := []vui.RadioOption[string]{
			{Value: "daily", Label: "每天"},
			{Value: "weekly", Label: "每周"},
			{Value: "never", Label: "从不", Disabled: p.radioDisabled.Get()},
		}
		vui.RadioGroup(p.radioValue, options, vui.RadioGroupProps{
			Label:      "同步频率",
			Horizontal: p.radioHorizontal.Get() && !p.radioRow.Get(),
			Row:        p.radioRow.Get(),
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		b.WriteString("vui.RadioGroup(c, &frequency, []vui.RadioOption[string]{\n")
		b.WriteString("\t{Value: \"daily\", Label: \"每天\"},\n")
		b.WriteString("\t{Value: \"weekly\", Label: \"每周\"},\n")
		never := "\t{Value: \"never\", Label: \"从不\"},\n"
		if p.radioDisabled.Peek() {
			never = "\t{Value: \"never\", Label: \"从不\", Disabled: true},\n"
		}
		b.WriteString(never)
		b.WriteString("}, vui.RadioGroupProps{Label: \"同步频率\"")
		if p.radioRow.Peek() {
			b.WriteString(", Row: true")
		} else {
			fmt.Fprintf(&b, ", Horizontal: %v", p.radioHorizontal.Peek())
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
		tuneSwitchRow("开启", p.switchOn)
		tuneSwitchRow("禁用", p.switchDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			vui.Switch(p.switchOn).Label("自动同步").Disabled(p.switchDisabled)
			demoui.InlineLabel("自动同步")
		})
	},
	code: func(g *gallery) string {
		return "vui.Switch(c, &on).Label(\"自动同步\")" + disabledCode(g.play.switchDisabled.Peek())
	},
	reset: func(g *gallery) { g.play.resetSwitch() },
}

var sliderPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("值", p.sliderValue, p.sliderMin.Peek(), p.sliderMax.Peek(), p.sliderStep.Peek(), intFormat)
		tuneSliderRow("最小值", p.sliderMin, 0, 50, 1, intFormat)
		tuneSliderRow("最大值", p.sliderMax, 50, 200, 1, intFormat)
		tuneSliderRow("步长", p.sliderStep, 1, 20, 1, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		lo, hi := p.sliderMin.Get(), p.sliderMax.Get()
		step := p.sliderStep.Get()
		ui.Column().Style(s.Width(stageWidth(320))).Children(func() {
			vui.Slider(p.sliderValue, lo, hi,
				vui.SliderProps{Step: step}).Label("音量")
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Slider(c, &value, %s, %s, vui.SliderProps{Step: %s}).Label(\"音量\")",
			numCode(p.sliderMin.Peek()), numCode(p.sliderMax.Peek()), numCode(p.sliderStep.Peek()))
	},
	reset: func(g *gallery) { g.play.resetSlider() },
}

var chipPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("文字", p.chipText)
		tuneSwitchRow("选中", p.chipSelected)
		tuneSwitchRow("图标", p.chipIcon)
		tuneSwitchRow("圆点", p.chipDot)
		tuneSwitchRow("禁用", p.chipDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		tk := theme.Of()
		vui.Chip(p.chipText.Get(), vui.ChipProps{
			Selected: p.chipSelected.Get(),
			Disabled: p.chipDisabled.Get(),
			DotColor: playDot(p.chipDot.Get(), tk.Info),
			Icon:     playGlyph(p.chipIcon.Get(), "check"),
			OnClick:  func() {},
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var fields []string
		if p.chipSelected.Peek() {
			fields = append(fields, "Selected: true")
		}
		if p.chipDot.Peek() {
			fields = append(fields, "DotColor: tk.Info")
		}
		if p.chipIcon.Peek() {
			fields = append(fields, "Icon: vui.Icon(\"check\")")
		}
		if p.chipDisabled.Peek() {
			fields = append(fields, "Disabled: true")
		}
		fields = append(fields, "OnClick: func() { /* flip the caller's state */ }")
		return fmt.Sprintf("vui.Chip(c, %q, vui.ChipProps{\n\t%s,\n})",
			p.chipText.Peek(), strings.Join(fields, ",\n\t"))
	},
	reset: func(g *gallery) { g.play.resetChip() },
}

var segmentedPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("段数", p.segCountF, 2, 5, 1, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		n := clampInt(int(p.segCountF.Get()), 2, len(segLabels))
		vui.Segmented(p.segIndex, segLabels[:n]).Label("视图")
	},
	code: func(g *gallery) string {
		n := clampInt(int(g.play.segCountF.Peek()), 2, len(segLabels))
		return fmt.Sprintf("vui.Segmented(c, &view, []string{%s}).Label(\"视图\")", quotedList(segLabels[:n]))
	},
	reset: func(g *gallery) { g.play.resetSegmented() },
}

// --- Pickers ---------------------------------------------------------------

var selectPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("占位符", p.selectPlaceholder)
		tuneSliderRow("宽度", p.selectWidth, 140, 320, 20, intFormat)
		tuneSwitchRow("禁用「Durian」", p.selectDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		// The bench starts with nothing chosen, so the placeholder the
		// inspector can edit is visible on the stage. No option holds the
		// empty value, so the trigger falls back to the placeholder.
		disabled := p.selectDisabled.Get()
		options := make([]vui.SelectOption[string], 0, len(fruitOptions))
		for _, name := range fruitOptions {
			options = append(options, vui.SelectOption[string]{
				Value: name, Label: name,
				Disabled: disabled && name == "Durian",
			})
		}
		vui.Select(p.selectValue, options, vui.SelectProps{
			Placeholder: p.selectPlaceholder.Get(),
			Width:       stageWidth(float32(p.selectWidth.Get())),
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var rows []string
		for _, name := range fruitOptions {
			if p.selectDisabled.Peek() && name == "Durian" {
				rows = append(rows, fmt.Sprintf("{Value: %q, Label: %q, Disabled: true}", name, name))
			} else {
				rows = append(rows, fmt.Sprintf("{Value: %q, Label: %q}", name, name))
			}
		}
		return fmt.Sprintf("vui.Select(c, &fruit, []vui.SelectOption[string]{\n\t%s,\n}, vui.SelectProps{Placeholder: %q, Width: %s})",
			strings.Join(rows, ",\n\t"), p.selectPlaceholder.Peek(), numCode(p.selectWidth.Peek()))
	},
	reset: func(g *gallery) { g.play.resetSelect() },
}

var comboboxPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("占位符", p.comboPlaceholder)
		tuneSliderRow("宽度", p.comboWidth, 140, 320, 20, intFormat)
		tuneSwitchRow("禁用", p.comboDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.Combobox(p.comboValue, cityOptions, vui.ComboboxProps{
			Placeholder: p.comboPlaceholder.Get(),
			Width:       stageWidth(float32(p.comboWidth.Get())),
		}).Disabled(p.comboDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Combobox(c, &city, []string{%s}, vui.ComboboxProps{\n\tPlaceholder: %q,\n\tWidth:       %s,\n})",
			quotedList(cityOptions), p.comboPlaceholder.Peek(), numCode(p.comboWidth.Peek())) + disabledCode(p.comboDisabled.Peek())
	},
	reset: func(g *gallery) { g.play.resetCombobox() },
}

var datePlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("宽度", p.dateWidth, 130, 260, 10, intFormat)
		tuneSwitchRow("禁用", p.dateDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.DateField(p.dateValue, vui.DateFieldProps{
			Label: "日期", Width: stageWidth(float32(p.dateWidth.Get())),
		}).Disabled(p.dateDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.DateField(c, &date, vui.DateFieldProps{Label: \"日期\", Width: %s})",
			numCode(p.dateWidth.Peek())) + disabledCode(p.dateDisabled.Peek())
	},
	reset: func(g *gallery) { g.play.resetDate() },
}

var timePlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("宽度", p.timeWidth, 120, 220, 10, intFormat)
		tuneSwitchRow("禁用", p.timeDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.TimeField(p.timeValue, vui.TimeFieldProps{
			Label: "时间", Width: stageWidth(float32(p.timeWidth.Get())),
		}).Disabled(p.timeDisabled)
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.TimeField(c, &clock, vui.TimeFieldProps{Label: \"时间\", Width: %s})",
			numCode(p.timeWidth.Peek())) + disabledCode(p.timeDisabled.Peek())
	},
	reset: func(g *gallery) { g.play.resetTime() },
}

var calendarPlay = playDef{
	params: func(g *gallery) {
		tuneSwitchRow("只浏览不选择", g.play.calendarBrowse)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.Calendar(g.calendar, vui.CalendarProps{
			Label: "月历", Browse: p.calendarBrowse.Get(),
		})
	},
	code: func(g *gallery) string {
		props := "vui.CalendarProps{Label: \"月历\"}"
		if g.play.calendarBrowse.Peek() {
			props = "vui.CalendarProps{Label: \"月历\", Browse: true}"
		}
		return "vui.Calendar(c, &date, " + props + ")"
	},
	reset: func(g *gallery) { g.play.resetCalendar() },
}

// --- Data ------------------------------------------------------------------

var badgePlay = playDef{
	params: func(g *gallery) {
		tuneSelectRow("色调", g.play.badgeTone, tones)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.Badge(enumName(tones, p.badgeTone.Get()), vui.BadgeProps{Tone: toneOf(p.badgeTone.Get())})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Badge(c, %q, vui.BadgeProps{Tone: vui.Tone%s})",
			enumName(tones, p.badgeTone.Peek()), enumName(tones, p.badgeTone.Peek()))
	},
	reset: func(g *gallery) { g.play.resetBadge() },
}

var tagPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("文字", p.tagText)
		tuneSegmentedRow("变体", p.tagVariant, []string{"Outlined", "Filled"})
		tuneSelectRow("色调", p.tagTone, tones)
		tuneSwitchRow("圆点", p.tagDot)
		tuneSwitchRow("图标", p.tagIcon)
		tuneSwitchRow("可移除", p.tagRemove)
	},
	sample: func(g *gallery) {
		p := &g.play
		tk := theme.Of()
		props := vui.TagProps{
			Variant:  vui.TagVariant(clampInt(p.tagVariant.Get(), 0, 1)),
			Tone:     toneOf(p.tagTone.Get()),
			DotColor: playDot(p.tagDot.Get(), tk.Info),
			Icon:     playGlyph(p.tagIcon.Get(), "check"),
		}
		if p.tagRemove.Get() {
			props.OnRemove = func() {}
			props.RemoveLabel = "移除 " + p.tagText.Get()
		}
		vui.Tag(p.tagText.Get(), props)
	},
	code: func(g *gallery) string {
		p := &g.play
		var fields []string
		if p.tagVariant.Peek() == 1 {
			fields = append(fields, "Variant: vui.TagFilled")
		}
		fields = append(fields, fmt.Sprintf("Tone: vui.Tone%s", enumName(tones, p.tagTone.Peek())))
		if p.tagDot.Peek() {
			fields = append(fields, "DotColor: tk.Info")
		}
		if p.tagIcon.Peek() {
			fields = append(fields, "Icon: vui.Icon(\"check\")")
		}
		if p.tagRemove.Peek() {
			fields = append(fields, "OnRemove: remove",
				fmt.Sprintf("RemoveLabel: %q", "移除 "+p.tagText.Peek()))
		}
		return fmt.Sprintf("vui.Tag(c, %q, vui.TagProps{\n\t%s,\n})", p.tagText.Peek(), strings.Join(fields, ",\n\t"))
	},
	reset: func(g *gallery) { g.play.resetTag() },
}

var avatarPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("姓名", p.avatarName)
		tuneSliderRow("尺寸", p.avatarSize, 20, 96, 4, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.Avatar(p.avatarName.Get(), nil, vui.AvatarProps{Size: float32(p.avatarSize.Get())})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Avatar(c, %q, nil, vui.AvatarProps{Size: %s})",
			p.avatarName.Peek(), numCode(p.avatarSize.Peek()))
	},
	reset: func(g *gallery) { g.play.resetAvatar() },
}

// --- Status ----------------------------------------------------------------

var progressPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("进度", p.progressValue, 0, 1, 0.05, func(v float64) string {
			return fmt.Sprintf("%.0f%%", v*100)
		})
		tuneSelectRow("色调", p.progressTone, tones)
	},
	sample: func(g *gallery) {
		p := &g.play
		value := float32(p.progressValue.Get())
		tone := toneOf(p.progressTone.Get())
		ui.Column().Style(s.Width(stageWidth(320))).Children(func() {
			vui.Progress(value,
				vui.ProgressProps{Tone: tone}).Label("上传进度")
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Progress(c, %.2f, vui.ProgressProps{Tone: vui.Tone%s}).Label(\"上传进度\")",
			p.progressValue.Peek(), enumName(tones, p.progressTone.Peek()))
	},
	reset: func(g *gallery) { g.play.resetProgress() },
}

var spinnerPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("尺寸", p.spinnerSize, 12, 64, 4, intFormat)
		tuneSliderRow("骨架宽", p.skeletonWidth, 120, 360, 20, intFormat)
		tuneSliderRow("骨架高", p.skeletonHeight, 8, 48, 4, intFormat)
		tuneSliderRow("骨架行数", p.skeletonLines, 1, 5, 1, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		size := float32(p.spinnerSize.Get())
		width := stageWidth(float32(p.skeletonWidth.Get()))
		height := float32(p.skeletonHeight.Get())
		lines := clampInt(int(p.skeletonLines.Get()), 1, 5)
		ui.Column().Style(s.Width(stageWidth(320)), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				vui.Spinner(size).Label("加载中")
				demoui.InlineLabel(fmt.Sprintf("%.0f DIP", size))
			})
			vui.Skeleton(width, height)
			vui.SkeletonText(lines)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Spinner(c, %s).Label(\"加载中\")\nvui.Skeleton(c, %s, %s)\nvui.SkeletonText(c, %d)",
			numCode(p.spinnerSize.Peek()), numCode(p.skeletonWidth.Peek()), numCode(p.skeletonHeight.Peek()),
			clampInt(int(p.skeletonLines.Peek()), 1, 5))
	},
	reset: func(g *gallery) { g.play.resetLoading() },
}

var emptyPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("标题", p.emptyTitle)
		tuneTextRow("说明", p.emptyDesc)
		tuneSwitchRow("图标", p.emptyIcon)
		tuneSwitchRow("动作", p.emptyAction)
	},
	sample: func(g *gallery) {
		p := &g.play
		icon := ""
		if p.emptyIcon.Get() {
			icon = "package"
		}
		props := vui.EmptyProps{Icon: icon, Title: p.emptyTitle.Get(), Description: p.emptyDesc.Get()}
		if p.emptyAction.Get() {
			props.Action = func() { vui.PrimaryButton("新建项目") }
		}
		ui.Column().Style(s.Height(200), s.Width(s.Fill), s.Dynamic(func() s.Attr {
			tk := theme.Of()
			return s.Of(s.Radius(tk.RadiusLG), s.Background(tk.Surface))
		})).Children(func() {
			vui.Empty(props)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var fields []string
		if p.emptyIcon.Peek() {
			fields = append(fields, "Icon:        \"package\"")
		}
		fields = append(fields, fmt.Sprintf("Title:       %q", p.emptyTitle.Peek()))
		if p.emptyDesc.Peek() != "" {
			fields = append(fields, fmt.Sprintf("Description: %q", p.emptyDesc.Peek()))
		}
		if p.emptyAction.Peek() {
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
		tuneSliderRow("标签数", p.tabCountF, 2, 5, 1, intFormat)
		tuneSwitchRow("禁用最后一个", p.tabDisable)
	},
	sample: func(g *gallery) {
		p := &g.play
		n := clampInt(int(p.tabCountF.Get()), 2, len(tabLabels))
		disabled := make([]bool, n)
		if p.tabDisable.Get() {
			disabled[n-1] = true
		}
		vui.Tabs(p.tabIndex, tabLabels[:n], vui.TabsProps{Disabled: disabled}).Label("示例标签页")
	},
	code: func(g *gallery) string {
		p := &g.play
		n := clampInt(int(p.tabCountF.Peek()), 2, len(tabLabels))
		props := "vui.TabsProps{}"
		if p.tabDisable.Peek() {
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
		tuneSwitchRow("展开", p.collapseOpen)
		tuneSwitchRow("带说明", p.collapseDesc)
	},
	sample: func(g *gallery) {
		p := &g.play
		props := vui.CollapsibleProps{Label: "高级设置"}
		if p.collapseDesc.Get() {
			props.Description = "展开后显示更多选项"
		}
		ui.Column().Style(s.Width(stageWidth(320))).Children(func() {
			vui.Collapsible(p.collapseOpen, props, func() {
				demoui.NoteLine("面板内容：高度由基座动画。")
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		props := "vui.CollapsibleProps{Label: \"高级设置\""
		if p.collapseDesc.Peek() {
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
		tuneSwitchRow("折叠为图标轨道", p.navFolded)
		tuneSliderRow("宽度", p.navWidthF, 180, 320, 10, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		folded := p.navFolded.Get() || compact()
		width := stageWidth(float32(p.navWidthF.Get()))
		ui.Row().Style(s.Height(260), s.Width(s.Fill), s.Gap(16), s.Align(s.Stretch)).Children(func() {
			playNavPane(g.demoNav, folded, width)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(12), s.Gap(6), s.Dynamic(func() s.Attr {
				tk := theme.Of()
				return s.Of(s.Radius(tk.RadiusLG), s.Background(tk.Surface))
			})).Children(func() {
				vui.Hint("侧栏固定宽度、内边距、表面与高度，其余由调用方。")
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.NavPane(c, &selected, vui.NavPaneProps{\n\tWidth:  %s,\n\tLabel:  \"示例侧栏\",\n\tFolded: %v,\n}, func() {\n\t// 分区与条目\n})",
			numCode(p.navWidthF.Peek()), p.navFolded.Peek())
	},
	// The pane keeps a readable width beside its content, which the inspector's
	// neighbour cannot give it.
	wide:  true,
	reset: func(g *gallery) { g.play.resetSideNav() },
}

// playNavPane is the bench's sidebar. The page has its own pane; the bench
// keeps a local copy of the groups so it does not depend on the page's choice.
func playNavPane(selected *ui.Signal[string], folded bool, width float32) {
	groups := []struct {
		title string
		items []struct{ id, label, icon string }
	}{
		{"工作区", []struct{ id, label, icon string }{
			{"home", "主页", "house"},
			{"inbox", "收件箱", "inbox"},
		}},
		{"管理", []struct{ id, label, icon string }{
			{"settings", "设置", "settings"},
			{"about", "关于", "info"},
		}},
	}
	vui.NavPane(selected, vui.NavPaneProps{Label: "示例侧栏", Folded: folded, Width: width}, func() {
		if folded {
			for _, group := range groups {
				for _, item := range group.items {
					vui.NavItem(item.id, item.label, vui.NavItemProps{
						Icon: vui.Icon(item.icon), Selected: selected, Folded: true,
					})
				}
			}
			return
		}
		for _, group := range groups {
			vui.NavSection(group.title, nil, func() {
				for _, item := range group.items {
					vui.NavItem(item.id, item.label, vui.NavItemProps{
						Icon: vui.Icon(item.icon), Selected: selected,
					})
				}
			})
		}
	})
}

// --- Overlays --------------------------------------------------------------

var dialogPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("标题", p.dialogTitle)
		tuneSelectRow("宽度", p.dialogWidth, dialogWidths)
		tuneSwitchRow("说明行", p.dialogDesc)
		tuneSwitchRow("操作按钮", p.dialogFooter)
		tuneSwitchRow("次要按钮", p.dialogSecondary)
		tuneSwitchRow("危险动作", p.dialogDanger)
		tuneSliderRow("最大高度", p.dialogMaxHeightF, 0, 600, 40, func(v float64) string {
			if v <= 0 {
				return "不限"
			}
			return intFormat(v)
		})
	},
	sample: func(g *gallery) {
		p := &g.play
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			vui.SecondaryButton("打开对话框").OnClick(func() {
				p.dialogOpen.Set(true)
			})
			vui.Hint("对话框在窗口级绘制，打开后调整参数即时生效。")
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		b.WriteString("vui.Dialog(c, &open, vui.DialogProps{\n")
		fmt.Fprintf(&b, "\tTitle: %q,\n", p.dialogTitle.Peek())
		if p.dialogDesc.Peek() {
			b.WriteString("\tDescription: \"对话框演示：按 Escape 或点击遮罩关闭。\",\n")
		}
		fmt.Fprintf(&b, "\tWidth: vui.%s,\n", dialogWidthConsts[clampInt(p.dialogWidth.Peek(), 0, 3)])
		if p.dialogDanger.Peek() {
			b.WriteString("\tDanger: true,\n")
		}
		if p.dialogMaxHeightF.Peek() > 0 {
			fmt.Fprintf(&b, "\tMaxHeight: %s,\n", numCode(p.dialogMaxHeightF.Peek()))
		}
		if p.dialogFooter.Peek() {
			b.WriteString("\tPrimary: vui.DialogButton{Label: \"保存\", OnClick: func() {\n\t\t// 提交\n\t}},\n")
			if p.dialogSecondary.Peek() {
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
		tuneSelectRow("方向", p.drawerSide, drawerSides)
		tuneSliderRow("尺寸", p.drawerSize, 240, 480, 20, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			vui.SecondaryButton("打开抽屉").OnClick(func() {
				p.drawerOpen.Set(true)
			})
			vui.Hint("沿用对话框的遮罩与焦点，从选定边缘滑入。")
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		side := []string{"DrawerRight", "DrawerLeft", "DrawerBottom"}[clampInt(p.drawerSide.Peek(), 0, 2)]
		return fmt.Sprintf("vui.Drawer(c, &open, vui.DrawerProps{\n\tSide:  vui.%s,\n\tSize:  %s,\n\tTitle: \"检查器\",\n}, func() {\n\t// 内容\n})",
			side, numCode(p.drawerSize.Peek()))
	},
	reset: func(g *gallery) { g.play.resetDrawer() },
}

var menuPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSwitchRow("复选行", p.menuCheck)
		tuneSwitchRow("子菜单", p.menuSub)
		tuneSwitchRow("快捷键", p.menuShortcut)
		tuneSwitchRow("危险行", p.menuDanger)
	},
	sample: func(g *gallery) {
		vui.MenuButton("打开菜单", playMenuItems(&g.play), func(i int) {
			g.lastAction.Set(fmt.Sprintf("菜单第 %d 行", i+1))
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		b.WriteString("vui.MenuButton(c, \"更多\", []vui.MenuItemProps{\n")
		shortcut := ""
		if p.menuShortcut.Peek() {
			shortcut = ", Shortcut: \"Ctrl N\""
		}
		fmt.Fprintf(&b, "\t{Label: \"新建\"%s},\n", shortcut)
		if p.menuCheck.Peek() {
			b.WriteString("\t{Label: \"显示侧栏\", Checkbox: true, Checked: true},\n")
		}
		b.WriteString("\t{Separator: true},\n")
		if p.menuSub.Peek() {
			b.WriteString("\t{Label: \"更多\", Submenu: []vui.MenuItemProps{{Label: \"导入\"}, {Label: \"导出\"}}},\n")
		}
		if p.menuDanger.Peek() {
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
	if p.menuShortcut.Get() {
		shortcut = "Ctrl N"
	}
	items := []vui.MenuItemProps{{Label: "新建", Shortcut: shortcut}}
	if p.menuCheck.Get() {
		items = append(items, vui.MenuItemProps{Label: "显示侧栏", Checkbox: true, Checked: true})
	}
	items = append(items, vui.MenuItemProps{Separator: true})
	if p.menuSub.Get() {
		items = append(items, vui.MenuItemProps{Label: "更多", Submenu: []vui.MenuItemProps{
			{Label: "导入"}, {Label: "导出"},
		}})
	}
	if p.menuDanger.Get() {
		items = append(items, vui.MenuItemProps{Label: "删除", Danger: true})
	}
	return items
}

var tooltipPlay = playDef{
	params: func(g *gallery) {
		tuneTextRow("文字", g.play.tooltipText)
	},
	sample: func(g *gallery) {
		tip := vui.SecondaryButton("悬停查看提示")
		vui.Tooltip(tip, g.play.tooltipText.Get())
	},
	code: func(g *gallery) string {
		return fmt.Sprintf("target := vui.SecondaryButton(c, \"悬停查看提示\")\nvui.Tooltip(c, target, %q)", g.play.tooltipText.Peek())
	},
	reset: func(g *gallery) { g.play.resetTooltip() },
}

var popoverPlay = playDef{
	params: func(g *gallery) {
		tuneTextRow("标题", g.play.popoverText)
		tuneTextRow("正文", g.play.popoverBody)
	},
	sample: func(g *gallery) {
		p := &g.play
		title := p.popoverText.Get()
		body := p.popoverBody.Get()
		anchor := vui.SecondaryButton("打开弹出层").Style(s.AlignSelf(s.Start))
		anchor.OnClick(func() {
			p.popoverOpen.Set(!p.popoverOpen.Peek())
		})
		vui.Popover(anchor, p.popoverOpen, vui.PopoverProps{Label: title}, func() {
			ui.Column().Style(s.Width(220), s.Gap(8)).Children(func() {
				ui.Text(title).Style(s.FontSize(vui.TitleSize), s.FixedLineHeight(vui.TitleLine), s.TextColor(s.Palette.Text))
				demoui.NoteLine(body)
				ui.Row().Children(func() {
					vui.GhostButton("关闭").OnClick(func() {
						p.popoverOpen.Set(false)
					})
				})
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("anchor := vui.SecondaryButton(c, \"打开弹出层\")\nvui.Popover(c, anchor, &open, vui.PopoverProps{Label: %q}, func() {\n\t// 面板内容\n})", p.popoverText.Peek())
	},
	reset: func(g *gallery) { g.play.resetPopover() },
}

var teachingTipPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("标题", p.tipTitle)
		tuneTextRow("副标题", p.tipSubtitle)
		tuneTextRow("正文", p.tipBody)
		tuneSelectRow("位置", p.tipPlacement, tipPlacements)
		tuneSliderRow("宽度", p.tipWidthF, 240, 420, 20, intFormat)
		tuneSwitchRow("动作按钮", p.tipAction)
		tuneSwitchRow("关闭按钮", p.tipClose)
	},
	sample: func(g *gallery) {
		p := &g.play
		var anchor ui.Element
		ui.Column().Style(s.Gap(8)).Children(func() {
			anchor = vui.SecondaryButton("显示教学提示")
			anchor.OnClick(func() {
				p.tipOpen.Set(!p.tipOpen.Peek())
			})
			vui.Hint("尾部指向这个按钮，翻边时跟着转。")
		})
		vui.TeachingTip(anchor, p.tipOpen, g.teachingTipProps(), func() {
			demoui.NoteLine(p.tipBody.Get())
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		b.WriteString("vui.TeachingTip(c, anchor, &open, vui.TeachingTipProps{\n")
		fmt.Fprintf(&b, "\tTitle:     %q,\n", p.tipTitle.Peek())
		if p.tipSubtitle.Peek() != "" {
			fmt.Fprintf(&b, "\tSubtitle:  %q,\n", p.tipSubtitle.Peek())
		}
		fmt.Fprintf(&b, "\tPlacement: vui.TeachingTip%s,\n", enumName(tipPlacements, p.tipPlacement.Peek()))
		fmt.Fprintf(&b, "\tWidth:     %s,\n", numCode(p.tipWidthF.Peek()))
		if p.tipAction.Peek() {
			b.WriteString("\tActionLabel: \"明白了\",\n\tOnAction:    func() { /* acknowledge */ },\n")
		}
		if p.tipClose.Peek() {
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
		tuneSliderRow("行数", p.tableRows, 3, float64(len(demoFiles)), 1, intFormat)
		tuneSliderRow("行高", p.tableRowHeight, 24, 56, 4, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		rows := clampInt(int(p.tableRows.Get()), 0, len(demoFiles))
		rowHeight := float32(p.tableRowHeight.Get())
		columns := []ui.TableColumn{
			{Title: "名称", ID: "name", Width: 0},
			{Title: "类型", ID: "kind", Width: 90},
			{Title: "大小", ID: "size", Width: 80, Align: s.End},
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(260)).Children(func() {
			vui.DataTable(demoFiles[:rows], func(f demoFile) string { return f.name }, vui.DataTableProps{
				Columns:   columns,
				RowHeight: rowHeight,
				Label:     "文件数据表格",
			}, func(f demoFile, col int) {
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
		rows := clampInt(int(p.tableRows.Peek()), 0, len(demoFiles))
		return fmt.Sprintf("vui.DataTable(c, &files, vui.DataTableProps{\n\tColumns:   columns,\n\tRows:      %d,\n\tRowHeight: %s,\n\tLabel:     \"文件数据表格\",\n}, cell)", rows, numCode(p.tableRowHeight.Peek()))
	},
	reset: func(g *gallery) { g.play.resetTable() },
}

// --- List ------------------------------------------------------------------

var listPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("行数", p.listRows, 3, float64(len(demoFiles)), 1, intFormat)
		tuneSliderRow("行高", p.listRowHeight, 32, 56, 4, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		rows := clampInt(int(p.listRows.Get()), 0, len(demoFiles))
		rowHeight := float32(p.listRowHeight.Get())
		ui.Column().Style(s.Width(s.Fill), s.Height(260)).Children(func() {
			vui.ListView(demoFiles[:rows], func(f demoFile) string { return f.name }, vui.ListViewProps{
				RowHeight: rowHeight,
				Label:     "文件列表",
			}, func(f demoFile, _ ui.ListRow) {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(f.name).Style(s.FontSize(vui.ControlTextSize), s.SingleLine(true), s.TextColor(s.Palette.Text))
					ui.Box().Style(s.Grow(1))
					ui.Text(f.size).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		rows := clampInt(int(p.listRows.Peek()), 0, len(demoFiles))
		return fmt.Sprintf("vui.ListView(c, &files, vui.ListViewProps{\n\tCount:     %d,\n\tRowHeight: %s,\n\tLabel:     \"文件列表\",\n}, func(row ui.ListRow) {\n\t// 行内容\n})", rows, numCode(p.listRowHeight.Peek()))
	},
	reset: func(g *gallery) { g.play.resetList() },
}

// --- Layout ----------------------------------------------------------------

var splitPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSwitchRow("纵向", p.splitVertical)
		tuneSwitchRow("按百分比", p.splitPercent)
		ui.Dynamic(func() {
			if !p.splitPercent.Get() {
				tuneSliderRow("第一栏", p.splitDraft, 80, 480, 20, intFormat)
			}
		})
	},
	sample: func(g *gallery) {
		p := &g.play
		// Keep the pane's own signal and the inspector's draft one value: a
		// slider drag moves the pane, and a divider drag moves the slider.
		ui.Watch(func() float64 { return p.splitDraft.Get() }, func(v, _ float64) {
			p.splitSize.Set(float32(v))
		})
		ui.Watch(func() float32 { return p.splitSize.Get() }, func(v, _ float32) {
			p.splitDraft.Set(float64(v))
		})
		// Switching to the percent unit starts from the middle rather than
		// reading the DIP count as a percentage.
		ui.Watch(func() bool { return p.splitPercent.Get() }, func(percent, prev bool) {
			if percent == prev {
				return
			}
			if percent {
				p.splitSize.Set(50)
			} else {
				p.splitSize.Set(240)
			}
		})
		vertical := p.splitVertical.Get()
		percent := p.splitPercent.Get()
		height := float32(180)
		if vertical {
			height = 300
		}
		// The bench takes the stage's width so the divider has room to travel;
		// a fixed width would overflow the inspector's neighbour on a wide
		// window and hug its content on a narrow one.
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Height(height)).Children(func() {
			vui.SplitPane(p.splitSize, vui.SplitPaneProps{
				Vertical: vertical,
				Percent:  percent,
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
		if p.splitPercent.Peek() {
			unit = "size 以百分比计"
		}
		return fmt.Sprintf("vui.SplitPane(c, &size, vui.SplitPaneProps{\n\tVertical: %v,\n\tPercent:  %v,\n\tReset:    50,\n\t// %s\n}, first, second)",
			p.splitVertical.Peek(), p.splitPercent.Peek(), unit)
	},
	reset: func(g *gallery) { g.play.resetSplit() },
}
