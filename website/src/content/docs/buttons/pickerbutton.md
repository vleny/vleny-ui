---
title: "PickerButton"
summary: "带箭头的选择按钮，以及表示选择已改变页面的圆点版本。"
entries:
  - "PickerButton"
  - "PickerButtonMarked"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#PickerButton"
---

| 入口 | 用途 |
| --- | --- |
| [`PickerButton`](#pickerbutton) | 带箭头的选择按钮，点开列表而不是立即执行。 |
| [`PickerButtonMarked`](#pickerbuttonmarked) | 带变化圆点的选择按钮。 |

## 用法

### PickerButton

带箭头的选择按钮：点开列表，而不是立即执行。箭头由库画，打开什么由调用方决定。

```go title="view.go"
// The caller opens its own menu or picker on click.
filterOpen := ui.NewSignal(false)
vui.PickerButton("筛选").OnClick(func() {
	filterOpen.Set(true)
})
```

### PickerButtonMarked

`PickerButton` 加一个小圆点，表示背后的选择已改变页面内容。`markedName` 是同一事实的文字版本，只在 `marked` 为真时追加到无障碍名称。

```go title="view.go"
vui.PickerButtonMarked("已修改", true, "有未保存更改")
vui.PickerButtonMarked("未修改", false, "")
```

## 签名

### PickerButton

```go title="func" sig
func PickerButton[V ui.StringValue](label V) ui.Element
```

### PickerButtonMarked

```go title="func" sig
func PickerButtonMarked[V ui.StringValue](label V, marked bool, markedName string) ui.Element
```

## 行为与约束

### PickerButton

- 它只管外观和点击，不打开菜单。

### PickerButtonMarked

- `markedName` 为空时，读屏软件读不到这个圆点。
