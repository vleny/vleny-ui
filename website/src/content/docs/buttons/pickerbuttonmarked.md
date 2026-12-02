---
title: "PickerButtonMarked"
summary: "带变化圆点的选择按钮。"
kind: "函数"
order: 13
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#PickerButtonMarked"
---
`PickerButton` 加一个小圆点，表示背后的选择已改变页面内容。`markedName` 是同一事实的文字版本，只在 `marked` 为真时追加到无障碍名称。

## 签名

```go title="func" sig
func PickerButtonMarked(c *ui.Context, label string, marked bool, markedName string) ui.Element
```

## 用法

```go title="view.go"
vui.PickerButtonMarked(c, "已修改", true, "有未保存更改")
vui.PickerButtonMarked(c, "未修改", false, "")
```

- `markedName` 为空时，读屏软件读不到这个圆点。
