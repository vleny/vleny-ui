---
title: "Collapsible"
summary: "一个可展开区块。"
kind: "函数"
order: 8
source: "https://github.com/vleny/vleny-ui/blob/main/ui/collapsible.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Collapsible"
---
可展开区块：触发器是无障碍 disclosure，面板在 `*open` 为真时显示 `body`。点击、Enter 或 Space 切换，箭头从下转为上。面板高度动画由 MyGo 提供；库负责触发器行和面板缩进。

## 签名

```go title="func" sig
func Collapsible(c *ui.Context, open *bool, p CollapsibleProps, body func()) ui.Element
```

## 用法

```go title="view.go"
vui.Collapsible(c, &advancedOpen, vui.CollapsibleProps{
	Label:       "高级选项",
	Description: "平时不需要修改",
}, func() {
	vui.Field(c, vui.FieldProps{Label: "超时"}, func() {
		vui.NumberField(c, &timeout, 1, 120, 1, vui.NumberFieldProps{})
	})
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 触发器文字，也是 disclosure 的无障碍名称；空字符串不命名。 |
| Description | string | 标签下的提示，只作视觉上下文；空字符串不画。 |

- `open` 为 `nil` 时由库保存区块自己的状态，初始折叠；基座本身会解引用空指针，库替你接住。
- `body` 为 `nil` 时画空面板。
- 多个各自开合的区块用 `Accordion`。
