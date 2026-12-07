---
preview: "../../assets/previews/inputs.png"
previewAlt: "表单预览：字段、单行输入、只读、多行文本、搜索与选择控件。"
previewCaption: "表单。字段的标签、说明与错误行都由 <code>Field</code> 组织。"
leadHtml: "文本、搜索、令牌、数值、日期、颜色、下拉选择、复选、单选与滑块。可变值以信号传入；编辑、焦点、输入法与无障碍语义由 MyGo 提供，库统一盒子、表面、描边与无效态。"
noteHtml: "信号为空是编程错误，除特别说明外会 panic。控件不保存状态。弹层选项的焦点、Escape 与点击外部由基座负责。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 标签、控件、说明与错误行 | `Field` 包住任意控件 |
| 单行文本 | `Input` |
| 多行文本 | `TextArea` |
| 带清除和提交语义的搜索 | `SearchField` |
| 一组标签（收件人、关键词） | `TokenField` |
| 数值，带减加按钮 | `NumberField` |
| 只要一对箭头 | `Stepper` |
| 标签上按住左右拖动改值 | `ScrubLabel` |
| 连续值 | `Slider` |
| 区间 | `RangeSlider` |
| 日期、时间或独立月历 | `DateField`、`TimeField`、`Calendar` |
| 颜色，触发器加浮层 | `ColorField` |
| 常驻的取色面板 | `ColorPicker` |
| 紧凑色块 | `ColorWell` |
| 固定列表或可输入的列表 | `Select`、`Combobox` |
| 复选、开关、互斥选项 | `Checkbox`、`CheckboxGroup`、`Switch`、`RadioGroup` |
| 可切换的筛选胶囊 | `Chip` |
