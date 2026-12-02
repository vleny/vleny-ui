---
title: "Accordion"
summary: "各自独立开合的折叠组。"
kind: "函数"
order: 9
source: "https://github.com/vleny/vleny-ui/blob/main/ui/accordion.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Accordion"
---
堆叠多个各自开合的 disclosure：每个标题都能点击、Enter 或 Space 切换，Up / Down / Home / End 在标题之间移动焦点。行为与面板动画由 MyGo 提供；触发器行和面板与 `Collapsible` 共用。

## 签名

```go title="func" sig
func Accordion(c *ui.Context, items []AccordionItem) ui.Element
```

## 用法

```go title="view.go"
vui.Accordion(c, []vui.AccordionItem{
	{
		Label: "常规",
		Key:   "general",
		Open:  &generalOpen,
		Body:  func() { drawGeneral(c) },
	},
	{
		Label: "网络",
		Key:   "network",
		Body:  func() { drawNetwork(c) }, // nil Open: the section keeps its own state
	},
})
```

## AccordionItem

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 标题文字与无障碍名称；空字符串不命名。 |
| Open | *bool | 区块状态；`nil` 时由库保存，初始折叠。 |
| Key | any | 在兄弟之间标识区块。没有 key 时库按位置保存 `nil Open` 的状态，列表重排后状态会跟错区块。 |
| Body | func() | 展开时显示在标题下方；`nil` 画空面板。 |

- 空 `items` 画空堆叠。
- 某个区块的 `Open` 为 `nil` 时，基座会解引用空指针；库在内部补一个状态，不 panic。
- 区块之间隔 4，因为触发器和标题都会画悬停填充，高亮不能相碰。
