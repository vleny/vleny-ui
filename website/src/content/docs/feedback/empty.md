---
title: "Empty"
summary: "区域尚无内容时的空状态。"
entries:
  - "Empty"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/empty.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Empty"
---

## 用法

空状态：可选图标、标题、说明和操作，纵向居中堆叠。堆叠填满父布局给的宽度，内容最多 `EmptyMaxWidth`（320）。作为固定高度或填充区域的唯一内容时，在垂直方向居中。

```go title="view.go"
vui.Empty(c, vui.EmptyProps{
	Icon:        "bell",
	Title:       "还没有消息",
	Description: "新消息会出现在这里。",
	Action: func() {
		vui.PrimaryButton(c, "新建")
	},
})
```

## 签名

```go title="func" sig
func Empty(c *ui.Context, p EmptyProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Icon | string | 标题上方的内嵌图标名；空字符串不画。名字可能来自存档，未内嵌的名字只丢图标，不 panic。 |
| Title | string | 标题；空字符串不画。 |
| Description | string | 标题下的说明；空字符串不画。 |
| Action | func() | 底部内容，例如一个按钮；`nil` 不画。 |

## 行为与约束

- 所有字段都为空时什么都不画。
- 图标、标题、说明和按钮文案都来自调用方。
- 堆叠间距 8。
