---
title: "PrimaryButton"
summary: "区域里的主操作。"
kind: "函数"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#PrimaryButton"
---
区域里的主操作。一页或一个对话框通常只用一个。

## 签名

```go title="func" sig
func PrimaryButton(c *ui.Context, label string) ui.Element
```

## 用法

```go title="view.go"
if vui.PrimaryButton(c, "保存").Clicked() {
	save()
}
```

- 等价于 `Button(c, label, ButtonProps{Variant: Primary})`。
- 多与 `SecondaryButton` 并排放在页头、区块底部或对话框页脚。
