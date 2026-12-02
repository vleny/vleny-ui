---
title: "ColumnRule"
summary: "动作行里的短竖线。"
kind: "函数"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ColumnRule"
---
在一行里分开两组操作：1 DIP 竖线，两侧各留 12。高度取 `ColumnRuleHeight`（18），与行内 32 高控件对齐。

## 签名

```go title="func" sig
func ColumnRule(c *ui.Context)
```

## 用法

```go title="view.go"
ui.Row(c).AlignItems(ui.Center).Children(func() {
	vui.SecondaryButton(c, "预览")
	vui.ColumnRule(c)
	vui.PrimaryButton(c, "保存")
})
```

- 只用于同一行里已有间距的场景；纵向分组用 `Divider` 或 `Section`。
- 宽度固定、不收缩，行太窄时优先压缩文字而不是竖线。
