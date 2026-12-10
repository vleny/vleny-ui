package main

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// fieldHalf puts a field in one half of a two-column row, so the pair keeps
// the page column's width instead of overflowing it.
func fieldHalf(body func()) {
	ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(body)
}

func drawInput(g *gallery) {
	nameField := func() {
		vui.Field(vui.FieldProps{Label: "名称", Description: "显示在标题栏"}, func() {
			vui.Input(g.name, vui.InputProps{Placeholder: "输入名称"})
		})
	}
	emailField := func() {
		vui.Field(vui.FieldProps{Label: "邮箱", Error: "请输入有效的邮箱地址"}, func() {
			vui.Input(g.email, vui.InputProps{Placeholder: "name@example.com", Invalid: true})
		})
	}
	ui.Column().Style(style.Gap(12)).Children(func() {
		if compact() {
			// Two half-width fields leave a phone too little room for a
			// placeholder or an error line, so each takes a row.
			ui.Column().Style(style.Gap(12)).Children(func() {
				nameField()
				emailField()
			})
		} else {
			ui.Row().Style(style.Width(style.Fill), style.Gap(16), style.Align(style.Start)).Children(func() {
				fieldHalf(nameField)
				fieldHalf(emailField)
			})
		}
		vui.Field(vui.FieldProps{Label: "只读", Description: "可以选择和复制，但不能编辑"}, func() {
			vui.Input(g.readonly, vui.InputProps{ReadOnly: true})
		})
		vui.DisabledTip("该字段由管理员锁定", func() ui.Element {
			return vui.Input(g.locked, vui.InputProps{Placeholder: "由管理员设置"}).Disabled(true)
		})
	})
}

func drawTextArea(g *gallery) {
	vui.Field(vui.FieldProps{Label: "简介", Description: "多行文本按内容增长"}, func() {
		vui.TextArea(g.bio, vui.TextAreaProps{Placeholder: "写一段简介"})
	})
}

func drawSearch(g *gallery) {
	ui.Column().Style(style.Gap(10)).Children(func() {
		vui.Field(vui.FieldProps{Label: "搜索", Description: "Escape 清除，Enter 提交"}, func() {
			vui.SearchField(g.search, vui.SearchFieldProps{Placeholder: "搜索组件"})
		})
		ui.Show(func() bool { return g.search.Get() == "" }, func() {
			vui.Hint("输入关键字后在这里显示查询结果。")
		}, func() {
			ui.Textf("查询：%q", g.search).Style(
				style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
				style.TextColor(style.Palette.TextMuted))
		})
	})
}

func drawNumber(g *gallery) {
	vui.Field(vui.FieldProps{Label: "数量", Description: "0 到 100，步长 1"}, func() {
		vui.NumberField(g.quantity, 0, 100, 1, vui.NumberFieldProps{Label: "数量", Width: sampleWidth(180)})
	})
}

func drawStepper(g *gallery) {
	tk := theme.Of()
	// The arrows carry no number of their own, so the value sits before them,
	// at a fixed width and the body step, to keep the row still while the
	// digits change.
	value := func() {
		ui.Textf("%.0f", g.step).Style(style.FontSize(vui.BodySize), style.FixedLineHeight(vui.BodyLine), style.TextColor(tk.TextPrimary), style.Width(40), style.TextAlign(style.End))
	}
	vui.Field(vui.FieldProps{
		Label:       "步进",
		Description: "点击走一步，按住连续步进，聚焦后 Up / Down 也步进",
	}, func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			value()
			vui.Stepper(g.step, 0, 20, 1, vui.StepperProps{Label: "步进", Width: 120})
		})
	})
}

func drawToken(g *gallery) {
	vui.Field(vui.FieldProps{Label: "收件人", Description: "输入后回车添加"}, func() {
		vui.TokenField(g.tokens, []string{"ada@example.com", "grace@example.com", "linus@example.com"}, vui.TokenFieldProps{
			Placeholder: "输入邮箱后回车",
			Label:       "收件人",
		})
	})
}

func drawShortcut(g *gallery) {
	conflictsWithSave := func(s vui.Shortcut) bool {
		return len(s) == 1 && s[0].Mods == ui.Ctrl && s[0].Code == ui.CodeKeyS
	}
	single := func() {
		vui.Field(vui.FieldProps{
			Label:       "命令面板",
			Description: "点击后按下组合键，Esc 取消",
		}, func() {
			vui.ShortcutRecorder(g.shortcut, vui.ShortcutRecorderProps{
				Label:         "命令面板快捷键",
				Placeholder:   "未绑定",
				RecordingText: "请按下组合键…",
				Default:       vui.Shortcut{{Mods: ui.Ctrl | ui.Shift, Code: ui.CodeKeyP}},
				Clearable:     true,
				Resettable:    true,
				RecordLabel:   "重新录制快捷键",
				ClearLabel:    "清除快捷键",
				ResetLabel:    "恢复默认快捷键",
				Width:         sampleWidth(280),
				Validate: func(s vui.Shortcut) vui.ShortcutCheck {
					if !g.shortcutOverride.Peek() && conflictsWithSave(s) {
						return vui.ShortcutCheck{
							Status:  vui.ShortcutWarning,
							Message: "与「保存文件」冲突：该组合键已被占用。",
						}
					}
					return vui.ShortcutCheck{}
				},
				ConflictActions: func() {
					vui.Button("仍然使用", vui.ButtonProps{Size: vui.Small}).OnClick(func() {
						g.shortcutOverride.Set(true)
					})
				},
				OnChange: func(vui.Shortcut) { g.shortcutOverride.Set(false) },
				OnRecordingChange: func(on bool) {
					g.shortcutRecording.Set(on)
				},
			})
		})
	}
	chord := func() {
		vui.Field(vui.FieldProps{
			Label:       "两段序列",
			Description: "第一段之后按第二段，等待超时则按单段结束",
		}, func() {
			vui.ShortcutRecorder(g.shortcutChord, vui.ShortcutRecorderProps{
				Label:         "两段序列快捷键",
				MaxChords:     2,
				Placeholder:   "未绑定",
				RecordingText: "请按下组合键…",
				Clearable:     true,
				RecordLabel:   "重新录制序列快捷键",
				ClearLabel:    "清除序列快捷键",
				Width:         sampleWidth(280),
			})
		})
	}
	ui.Column().Style(style.Gap(12)).Children(func() {
		if compact() {
			single()
			chord()
		} else {
			ui.Row().Style(style.Width(style.Fill), style.Gap(16), style.Align(style.Start)).Children(func() {
				fieldHalf(single)
				fieldHalf(chord)
			})
		}
		ui.Text(func() string {
			return "当前值：" + g.shortcut.Get().Text(vui.ShortcutPlatformAuto)
		}).Style(style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
			style.TextColor(style.Palette.TextMuted))
		ui.Text(func() string {
			return "两段序列：" + g.shortcutChord.Get().Text(vui.ShortcutPlatformAuto)
		}).Style(style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
			style.TextColor(style.Palette.TextMuted))
		ui.Show(g.shortcutRecording, func() {
			vui.Hint("录制中：Esc 取消，焦点离开也会取消。")
		})
	})
}

func drawColor(g *gallery) {
	tk := theme.Of()
	picker := vui.ColorPickerProps{
		Formats: []vui.ColorFormatOption{
			{Format: vui.ColorFormatHex, Label: "HEX"},
			{Format: vui.ColorFormatRGB, Label: "RGB"},
			{Format: vui.ColorFormatHSL, Label: "HSL"},
		},
		Swatches: []vui.ColorSwatch{
			{Color: style.Hex("#EF4444"), Label: "红"},
			{Color: style.Hex("#F97316"), Label: "橙"},
			{Color: style.Hex("#EAB308"), Label: "黄"},
			{Color: style.Hex("#22C55E"), Label: "绿"},
			{Color: style.Hex("#14B8A6"), Label: "青"},
			{Color: style.Hex("#3B82F6"), Label: "蓝"},
			{Color: style.Hex("#A855F7"), Label: "紫"},
			{Color: style.Hex("#71717A"), Label: "灰"},
		},
		ShowRecent:   true,
		ShowContrast: true,
		Labels: vui.ColorPickerLabels{
			Area: "饱和度和明度", Hue: "色相", Alpha: "不透明度",
			Value: "颜色值", Format: "颜色格式", Swatches: "预设色板", Recent: "最近使用",
			Channel: func(f vui.ColorFormat, i int) string {
				letters := [][4]string{
					{"", "", "", ""},
					{"红色", "绿色", "蓝色", "不透明度"},
					{"色相", "饱和度", "亮度", "不透明度"},
				}
				if int(f) < len(letters) && i < len(letters[f]) {
					return letters[f][i]
				}
				return ""
			},
		},
	}
	ui.Column().Style(style.Gap(16)).Children(func() {
		ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Start)).Children(func() {
			vui.Field(vui.FieldProps{Label: "颜色", Description: "点击打开取色浮层"}, func() {
				vui.ColorField(g.color, vui.ColorFieldProps{
					Label: "颜色", Width: sampleWidth(200), Picker: picker,
				})
			})
			vui.Field(vui.FieldProps{Label: "紧凑色块", Description: "只占一个方形色块"}, func() {
				vui.ColorWell(g.color, vui.ColorWellProps{
					Label: "紧凑颜色", Picker: picker,
				})
			})
			ui.Dynamic(func() {
				current := g.color.Get()
				ui.Column().Style(style.Gap(4)).Children(func() {
					demoui.InlineLabel("当前值")
					ui.Box().Style(style.Width(120), style.Height(32), style.Radius(tk.RadiusSM), style.Background(current), style.BorderWidth(1), style.BorderColor(tk.Border))
					ui.Text(demoui.HexColor(current)).Style(style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine), style.TextColor(tk.TextTertiary))
				})
			})
		})
		vui.Divider()
		demoui.InlineLabel("内嵌面板")
		inline := picker
		inline.Label = "内嵌取色器"
		vui.ColorPicker(g.color, inline)
	})
}

func drawTextHelp(g *gallery) {
	ui.Column().Style(style.Gap(10)).Children(func() {
		vui.EllipsisText("这是一段很长很长、窄于容器时会被省略并保留完整提示的文字。", 260)
		vui.EllipsisText("同样的文字放进更窄的列，省略得更早，悬停仍读得到全文。", 180)
		vui.Hint("Hint：更安静的解释文字。")
		demoui.NoteLine("NoteLine：次级说明文字，会随列宽自动换行。")
		demoui.NoteList("第一条规则", "第二条规则", "第三条规则")
		ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
			demoui.InlineLabel("快捷键")
			vui.Keycap("Ctrl")
			vui.Keycap("K")
			vui.Keycap("Esc")
		})
	})
}

func drawCheckbox(g *gallery) {
	ui.Column().Style(style.Gap(12)).Children(func() {
		ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
			vui.Checkbox(g.check, "启用通知")
			vui.Checkbox(g.disabledCheck, "禁用选项").Disabled(true)
		})
		vui.CheckboxGroup(g.checks, []vui.CheckboxOption[string]{
			{Value: "sync", Label: "同步设置"},
			{Value: "telemetry", Label: "发送诊断"},
			{Value: "beta", Label: "加入预览"},
		}, vui.CheckboxGroupProps{Label: "偏好", Horizontal: !compact()})
	})
}

func drawRadio(g *gallery) {
	ui.Column().Style(style.Gap(16)).Children(func() {
		ui.Column().Style(style.Gap(10)).Children(func() {
			vui.RadioGroup(g.radio, []vui.RadioOption[string]{
				{Value: "daily", Label: "每天"},
				{Value: "weekly", Label: "每周"},
				{Value: "never", Label: "从不", Disabled: true},
			}, vui.RadioGroupProps{Label: "同步频率", Horizontal: true})
			ui.Textf("当前频率：%s", g.radio).Style(
				style.FontSize(vui.ControlTextSize), style.FixedLineHeight(vui.ControlTextLine),
				style.TextColor(style.Palette.TextMuted), style.Wrap(true))
		})
		// The row look reads as a settings list: the whole row is the target,
		// and a description says what each choice means.
		vui.RadioGroup(g.radioRow, []vui.RadioOption[string]{
			{Value: "daily", Label: "每天", Description: "每天早上同步一次。"},
			{Value: "weekly", Label: "每周", Description: "每周一同步，节省带宽。"},
			{Value: "manual", Label: "手动", Description: "只在点「同步」时运行。"},
		}, vui.RadioGroupProps{Label: "同步频率（行式）", Row: true})
	})
}

func drawSwitch(g *gallery) {
	ui.Column().Style(style.Gap(8)).Children(func() {
		ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
			vui.Switch(g.sync).Label("自动同步")
			demoui.InlineLabel("自动同步")
		})
		ui.Textf("自动同步：%v", g.sync).Style(
			style.FontSize(vui.ControlTextSize), style.FixedLineHeight(vui.ControlTextLine),
			style.TextColor(style.Palette.TextMuted), style.Wrap(true))
	})
}

func drawSlider(g *gallery) {
	ui.Column().Style(style.Gap(4)).Children(func() {
		vui.Field(vui.FieldProps{
			Label:       "音量",
			Description: "拖动调整",
		}, func() {
			vui.Slider(g.volume, 0, 100, vui.SliderProps{Step: 1}).Label("音量")
		})
		ui.Textf("当前值 %.0f%%", g.volume).Style(
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
			style.TextColor(style.Palette.TextMuted))
	})
}

func drawScrub(g *gallery) {
	ui.Column().Style(style.Gap(16)).Children(func() {
		ui.Row().Style(style.Gap(24), style.Align(style.Center)).Children(func() {
			vui.ScrubLabel(g.opacity, 0, 100, 1, vui.ScrubLabelProps{
				Caption: "不透明度",
				Format:  func(v float64) string { return fmt.Sprintf("%.0f%%", v) },
			}).Label("不透明度")
			vui.ScrubLabel(g.blur, 0, 40, 0.5, vui.ScrubLabelProps{
				Caption: "模糊",
				Format:  func(v float64) string { return fmt.Sprintf("%.1f px", v) },
			}).Label("模糊")
		})
		vui.Hint("按住数值左右拖动改值，Shift 精调；聚焦后方向键按步长走，Page Up / Down 走十步。")
	})
}

// scrubFormat writes a scrub label's value the way its Step asks: whole steps
// read as integers, finer ones keep one decimal.
func scrubFormat(step float64) func(float64) string {
	if step >= 1 {
		return func(v float64) string { return fmt.Sprintf("%.0f", v) }
	}
	return func(v float64) string { return fmt.Sprintf("%.1f", v) }
}

func drawRangeSlider(g *gallery) {
	ui.Column().Style(style.Gap(4)).Children(func() {
		vui.Field(vui.FieldProps{
			Label:       "价格区间",
			Description: "拖动两端调整区间",
		}, func() {
			vui.RangeSlider(g.low, g.high, 0, 100, vui.RangeSliderProps{Step: 10, Label: "价格区间"})
		})
		ui.Textf("当前区间 %.0f – %.0f", g.low, g.high).Style(
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
			style.TextColor(style.Palette.TextMuted))
	})
}

func drawChip(g *gallery) {
	ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
		for _, name := range []string{"设计", "工程", "文档", "运营"} {
			ui.Dynamic(func() {
				on := ui.NewSignal(g.chips.Get()[name])
				vui.Chip(name, vui.ChipProps{
					Selected: on,
					OnClick: func() {
						on.Set(!on.Peek())
						g.chips.Update(func(state map[string]bool) map[string]bool {
							next := make(map[string]bool, len(state))
							for key, value := range state {
								next[key] = value
							}
							next[name] = !next[name]
							return next
						})
					},
				})
			})
		}
		vui.Chip("已完成", vui.ChipProps{Icon: vui.Icon("check")})
		vui.Chip("禁用", vui.ChipProps{Disabled: true})
	})
}

func drawSegmented(g *gallery) {
	ui.Column().Style(style.Gap(8)).Children(func() {
		ui.Row().Children(func() {
			vui.Segmented(g.segment, []string{"列表", "网格", "时间线"}).Label("视图")
		})
		ui.Textf("当前视图索引：%d", g.segment).Style(
			style.FontSize(vui.ControlTextSize), style.FixedLineHeight(vui.ControlTextLine),
			style.TextColor(style.Palette.TextMuted), style.Wrap(true))
	})
}

func drawSelect(g *gallery) {
	vui.Field(vui.FieldProps{Label: "水果", Description: "点击触发弹层"}, func() {
		vui.Select(g.fruit, []vui.SelectOption[string]{
			{Value: "apple", Label: "Apple"},
			{Value: "banana", Label: "Banana"},
			{Value: "cherry", Label: "Cherry"},
			{Value: "durian", Label: "Durian", Disabled: true},
		}, vui.SelectProps{Placeholder: "选择水果", Width: sampleWidth(220)})
	})
}

func drawCombobox(g *gallery) {
	vui.Field(vui.FieldProps{Label: "城市", Description: "输入即筛选选项"}, func() {
		vui.Combobox(g.combo, []string{"北京", "上海", "深圳", "杭州", "成都"},
			vui.ComboboxProps{Placeholder: "输入城市", Width: sampleWidth(220)})
	})
}

func drawDateField(g *gallery) {
	ui.Column().Style(style.Gap(4)).Children(func() {
		vui.Field(vui.FieldProps{Label: "日期", Description: "选择日期"}, func() {
			vui.DateField(g.date, vui.DateFieldProps{Label: "日期", Width: sampleWidth(180)})
		})
		ui.Text(func() string { return g.date.Get().Format("2006-01-02") }).Style(
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
			style.TextColor(style.Palette.TextMuted))
	})
}

func drawTimeField(g *gallery) {
	ui.Column().Style(style.Gap(4)).Children(func() {
		vui.Field(vui.FieldProps{Label: "时间", Description: "选择时间"}, func() {
			vui.TimeField(g.clock, vui.TimeFieldProps{Label: "时间", Width: sampleWidth(160)})
		})
		ui.Text(func() string { return g.clock.Get().Format("15:04") }).Style(
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
			style.TextColor(style.Palette.TextMuted))
	})
}

func drawCalendar(g *gallery) {
	tk := theme.Of()
	// The calendar keeps its month grid; at phone width the date it chose
	// goes below it instead of into a column only a few pixels wide.
	details := func() {
		ui.Text(func() string { return g.calendar.Get().Format("2006 年 1 月 2 日") }).Style(
			style.FontSize(vui.TitleSize), style.FixedLineHeight(vui.TitleLine), style.TextColor(tk.TextPrimary))
		demoui.NoteLine("点击选择日期，方向键在日期间移动，Page Up/Down 换月。")
		vui.Hint("月表保留自己的月份与年份名称，包装层只提供分组名。")
	}
	calendar := func() {
		ui.Dynamic(func() {
			vui.Calendar(g.calendar, vui.CalendarProps{Label: "月历", Browse: g.play.calendarBrowse.Get()})
		})
	}
	if compact() {
		ui.Column().Style(style.Gap(12)).Children(func() {
			calendar()
			ui.Column().Style(style.Gap(8)).Children(details)
		})
		return
	}
	ui.Row().Style(style.Width(style.Fill), style.Gap(24), style.Align(style.Start)).Children(func() {
		calendar()
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(8)).Children(details)
	})
}

// drawCheckboxState shows the three-state check box sample.
func drawCheckboxState(g *gallery) {
	ui.Column().Style(style.Gap(12)).Children(func() {
		// The three rows' checks live on the gallery, so a page rebuild keeps
		// them while the select-all box reads all three. MyGo writes the
		// user's choice into the control's signal before OnChange runs, so the
		// handlers copy that choice into the other signals.
		boxes := g.winuiChecks
		on := ui.NewMemo(func() int {
			n := 0
			for _, box := range boxes {
				if box.Get() {
					n++
				}
			}
			return n
		})
		// The select-all box's state derives from the three rows; the
		// watch's apply is where the derived value is written.
		ui.Watch(func() ui.CheckState {
			switch n := on.Get(); {
			case n == len(boxes):
				return ui.CheckOn
			case n > 0:
				return ui.CheckMixed
			default:
				return ui.CheckOff
			}
		}, func(state, _ ui.CheckState) {
			g.selectAll.Set(state)
		})
		vui.CheckboxState(g.selectAll, "全选").OnChange(func() {
			checked := g.selectAll.Peek() == ui.CheckOn
			for _, box := range boxes {
				box.Set(checked)
			}
		})
		ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
			for i, label := range []string{"同步设置", "发送诊断", "加入预览"} {
				vui.Checkbox(boxes[i], label)
			}
		})
		ui.Textf("已选 %d / %d 项", on, len(boxes)).Style(
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine), style.TextColor(style.Palette.TextMuted))
		// The three states side by side, each on a signal of its own, so the
		// mixed state reads even while nothing is selected above.
		sampleRow("三种状态", func() {
			vui.CheckboxState(ui.NewSignal(ui.CheckOff), "未选")
			vui.CheckboxState(ui.NewSignal(ui.CheckMixed), "部分选中")
			vui.CheckboxState(ui.NewSignal(ui.CheckOn), "已选")
		})
		demoui.NoteList(
			"未选：所有子项都未勾选。",
			"部分选中：勾选了一部分，全选框画一条横线。",
			"已选：所有子项都已勾选。",
		)
	})
}

// drawSliderTicks shows the slider with tick marks under the track: one sample
// at the step the ticks follow, a coarser one, and a finer one whose ticks pass
// the cap and so are left out.
func drawSliderTicks(g *gallery) {
	// Every slider keeps its own value on the gallery, so dragging one leaves
	// the others alone.
	fine := g.fine
	ui.Column().Style(style.Gap(12)).Children(func() {
		vui.Field(vui.FieldProps{Label: "音量", Description: "步长 10，轨道下方是刻度"}, func() {
			vui.Slider(g.ticks, 0, 100, vui.SliderProps{Step: 10, Ticks: true}).Label("音量")
		})
		vui.Field(vui.FieldProps{Label: "粗刻度", Description: "步长 25，只画五个刻度"}, func() {
			vui.Slider(g.coarse, 0, 100, vui.SliderProps{Step: 25, Ticks: true}).Label("粗刻度")
		})
		vui.Field(vui.FieldProps{Label: "精细", Description: "步长 0.5，201 个刻度超过上限，不画"}, func() {
			vui.Slider(fine, 0, 100, vui.SliderProps{Step: 0.5, Ticks: true}).Label("精细")
		})
		ui.Textf("当前值 %.0f · %.0f", g.ticks, g.coarse).Style(
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine), style.TextColor(style.Palette.TextMuted))
	})
}

// drawRating shows the rating sample: MyGo's stars and keys, re-tinted by the
// kit, at five and ten stars.
func drawRating(g *gallery) {
	value := func(format string, v *ui.Signal[int]) {
		ui.Textf(format, v).Style(
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine), style.TextColor(style.Palette.TextMuted))
	}
	ui.Column().Style(style.Gap(16)).Children(func() {
		vui.Field(vui.FieldProps{
			Label:       "五星",
			Description: "点击星星设置，再点一次清除",
		}, func() {
			vui.Rating(g.rating, 5, vui.RatingProps{Label: "五星评分"})
			value("当前评分 %d / 5", g.rating)
		})
		vui.Field(vui.FieldProps{
			Label:       "十分制",
			Description: "同一个控件换一个满分",
		}, func() {
			vui.Rating(g.ratingTen, 10, vui.RatingProps{Label: "十分制评分"})
			value("当前评分 %d / 10", g.ratingTen)
		})
		vui.Hint("方向键与 Home / End 也能移动；满分为零时不画星。")
	})
}

// drawPassword shows the password input. The kit carries no copy of its own,
// so the gallery's Chinese labels live in this package.
func drawPassword(g *gallery) {
	ui.Column().Style(style.Gap(12)).Children(func() {
		vui.Field(vui.FieldProps{Label: "密码", Description: "输入内容以遮蔽字符显示"}, func() {
			vui.Input(g.secret, vui.InputProps{Password: true, Placeholder: "输入密码"})
		})
		vui.Field(vui.FieldProps{Label: "确认密码", Description: "两次输入一致才可提交"}, func() {
			vui.Input(g.confirm, vui.InputProps{Password: true, Placeholder: "再次输入密码"})
		})
		ui.Show(func() bool {
			secret, confirm := g.secret.Get(), g.confirm.Get()
			return secret != "" && confirm != "" && secret != confirm
		}, func() {
			demoui.NoteLine("两次输入不一致。")
		})
		vui.Hint("密码框只遮蔽单行输入；辅助技术读不到内容。")
	})
}

// drawDecimal shows the exact decimal input at two steps: an amount written to
// the cent, and a weight stepping by a tenth.
func drawDecimal(g *gallery) {
	ui.Column().Style(style.Gap(12)).Children(func() {
		vui.Field(vui.FieldProps{Label: "金额", Description: "精确到分，不会四舍五入"}, func() {
			vui.DecimalInput(g.amount, vui.DecimalInputProps{
				Lo: "0", Step: "0.01", Width: sampleWidth(220),
			}).Label("金额")
		})
		vui.Field(vui.FieldProps{Label: "重量", Description: "区间 0 到 100，步长 0.1"}, func() {
			vui.DecimalInput(g.weight, vui.DecimalInputProps{
				Lo: "0", Hi: "100", Step: "0.1", Width: sampleWidth(220),
			}).Label("重量")
		})
		ui.Textf("当前值 %q · %q", g.amount, g.weight).Style(
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine), style.TextColor(style.Palette.TextMuted))
		vui.Hint("值按 Step 的位数书写；输入的位数超出步长或越界时保留旧值并标出错误。")
	})
}

// drawAutocomplete shows the autocomplete sample: a live field and the same
// field disabled, so the state reads without typing.
func drawAutocomplete(g *gallery) {
	suggestions := []string{"上海", "北京", "深圳", "杭州", "成都"}
	ui.Column().Style(style.Gap(12)).Children(func() {
		vui.Field(vui.FieldProps{Label: "城市", Description: "输入时在下方给出建议"}, func() {
			vui.Autocomplete(g.city, suggestions,
				vui.AutocompleteProps{Placeholder: "输入城市", Width: sampleWidth(280)}).Label("城市")
		})
		vui.Field(vui.FieldProps{Label: "禁用", Description: "禁用后不再弹出建议"}, func() {
			vui.Autocomplete(g.city, suggestions,
				vui.AutocompleteProps{Placeholder: "输入城市", Disabled: true, Width: sampleWidth(280)}).Label("禁用的城市")
		})
		ui.Textf("当前值 %q", g.city).Style(
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine), style.TextColor(style.Palette.TextMuted))
		vui.Hint("建议随输入筛选；点击或回车采用，Esc 收起。")
	})
}
