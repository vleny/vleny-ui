---
title: "TimeField"
summary: "一天中的时间输入。"
entries:
  - "TimeField"
order: 9
source: "https://github.com/vleny/vleny-ui/blob/main/ui/timefield.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TimeField"
---

## 用法

编辑 `tm` 的一天中的时间。字段按用户的 12 / 24 小时制显示；小时、分钟和半天各自可获得焦点，Up / Down 循环步进聚焦的段，输入数字直接设置，Left / Right 在段之间移动。日期和位置保持不变。

触屏优先的设备（如手机）上，字段画成显示时间的触发器，点开 MyGo 的滚轮选择器：基座的分段只认硬件按键，触屏上不弹软键盘，无法输入。

```go title="view.go"
vui.Field(vui.FieldProps{Label: "提醒时间"}, func() {
	vui.TimeField(alarm, vui.TimeFieldProps{Width: 120})
})
```

## 签名

```go title="func" sig
func TimeField(tm *ui.Signal[time.Time], p TimeFieldProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Width | float32 | 字段宽度；零值按内容宽度（鼠标环境是小时、分钟和半天三段，触屏是时间文本）。 |
| Disabled | bool | 禁止字段、按键和分段。 |
| Label | string | 无障碍名称；基座会给每段追加名称，例如“提醒时间 小时”。 |

## 行为与约束

> **已知限制：**基座用强调色填充聚焦的段（浅色底、深色字），且没有暴露段元素，库无法改这些段的样式。触屏选择器的 12 小时制滚轮用 MyGo 固定的 AM / PM 文案，不随界面语言变化。

- 鼠标环境中，点击字段任意位置（含内边距与段间空白）都会聚焦第一个可编辑段：24 小时制是小时，12 小时制中半天写在前面时是半天；直接点某一段仍聚焦该段。
- 返回值是一个稳定的外层盒子：指针偏好从鼠标切到触屏时，内部控件重建，但外层元素、焦点与外层尺寸都不换；因此可以安全地把它挂到布局里。
- `tm` 为 nil 信号是编程错误，会 panic。
- 值按用户的小时制显示，但写回的仍是完整时间。
