---
title: "PickerButton"
summary: "带箭头的选择按钮，点开列表而不是立即执行。"
kind: "函数"
order: 12
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#PickerButton"
---
带箭头的选择按钮：点开列表，而不是立即执行。箭头由库画，打开什么由调用方决定。

## 签名

```go title="func" sig
func PickerButton(c *ui.Context, label string) ui.Element
```

## 用法

```go title="view.go"
// The caller opens its own menu or picker on click.
if vui.PickerButton(c, "筛选").Clicked() {
	filterOpen = true
}
```

- 它只管外观和点击，不打开菜单。
