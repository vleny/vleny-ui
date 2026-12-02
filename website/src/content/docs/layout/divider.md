---
title: "Divider"
summary: "一条横向分隔线。"
kind: "函数"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Divider"
---
横跨可用宽度的 1 DIP 细线，颜色取 `Border`。不参与收缩，父布局变窄时仍是 1 DIP。

## 签名

```go title="func" sig
func Divider(c *ui.Context)
```

## 用法

```go title="view.go"
ui.Text(c, "导出").FontSize(vui.TitleSize)
vui.Divider(c)
vui.PrimaryButton(c, "开始导出")
```

- 只画线，不提供标题或间距；区块请用 `Section`。
