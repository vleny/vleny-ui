---
title: "DisabledTip"
summary: "给禁用控件补一条可读的说明。"
kind: "函数"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DisabledTip"
---
给禁用控件挂一条紧贴它的说明。禁用元素自己不画 tooltip；这个包装保持控件原有的大小与位置。

## 签名

```go title="func" sig
func DisabledTip(c *ui.Context, tip string, control func() ui.Element) ui.Element
```

## 用法

```go title="view.go"
vui.DisabledTip(c, "需要管理员权限", func() ui.Element {
	return vui.PrimaryButton(c, "应用").Disabled(true)
})
```

- `control` 必须返回已经禁用的元素；包装只负责说明。
