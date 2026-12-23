---
title: "Popover"
summary: "锚定在元素下方的浮层面板。"
entries:
  - "Popover"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/popover.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Popover"
---

## 用法

在 `anchor` 下方显示 `body`，`open` 为真时可见。定位、靠近窗口底部时翻到上方、Escape 和点击外部由 MyGo 提供；库提供抬高面板与间距。

```go title="view.go"
trigger := vui.SecondaryButton("选项")
vui.Popover(trigger, popoverOpen, vui.PopoverProps{Label: "选项"}, func() {
	vui.Checkbox(showGrid, "显示网格")
	vui.Checkbox(showRuler, "显示标尺")
})
```

## 签名

```go title="func" sig
func Popover(anchor ui.Element, open *ui.Signal[bool], p PopoverProps, body func())
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 面板的无障碍名称；空字符串不命名。 |
| SwallowOutside | bool | 为真时，点击面板外的关闭操作被面板吞掉，不会再传给下面的控件或对话框；零值让点击继续传到下面。 |

## 行为与约束

- `anchor` 必须在本帧已经构建；零元素是编程错误。
- `open` 为nil 信号会 panic。
- `body` 为 `nil` 时画空面板。
- 默认点击面板外只关闭面板，同一次点击还会落到下方的控件上，与网页 popover 一致；放在对话框里且不希望误触对话框中的按钮时，设 `SwallowOutside: true`。
