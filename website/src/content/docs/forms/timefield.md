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

触屏上，手指点中某一段时，基座会为该段弹出数字键盘，输入的数字直接写入该段；点按半天段会切换上下午。鼠标与硬件键盘的用法不变。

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
| Width | float32 | 字段宽度；零值按内容宽度（小时、分钟和半天三段）。 |
| Disabled | bool | 禁止字段、按键和分段。 |
| Label | string | 无障碍名称；基座会给每段追加名称，例如“提醒时间 小时”。 |

## 行为与约束

- 点击字段任意位置（含内边距与段间空白）都会聚焦第一个可编辑段：24 小时制是小时，12 小时制中半天写在前面时是半天；直接点某一段仍聚焦该段。
- 聚焦的段用库的安静填充与主文字色（`FillSubtle` 底、`TextPrimary` 字），不用基座的强调色填充；段间分隔符取第三档文字色 `TextTertiary`。切换地区格式或语言后这些样式保持不变。
- `tm` 为 nil 信号是编程错误，会 panic。
- 值按用户的小时制显示，但写回的仍是完整时间。
