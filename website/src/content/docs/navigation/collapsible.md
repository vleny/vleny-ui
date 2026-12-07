---
title: "Collapsible"
summary: "一个可展开区块，以及各自独立开合的折叠组。"
entries:
  - "Collapsible"
  - "Accordion"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/collapsible.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Collapsible"
---

| 入口 | 用途 |
| --- | --- |
| [`Collapsible`](#collapsible) | 一个可展开区块。 |
| [`Accordion`](#accordion) | 各自独立开合的折叠组。 |

## 用法

源码：`Collapsible` 在 `ui/collapsible.go`，`Accordion` 在 `ui/accordion.go`。

### Collapsible

可展开区块：触发器是无障碍 disclosure，面板在 `open` 为真时显示 `body`。点击、Enter 或 Space 切换，箭头从下转为上。面板高度动画由 MyGo 提供；库负责触发器行和面板缩进。

```go title="view.go"
vui.Collapsible(advancedOpen, vui.CollapsibleProps{
	Label:       "高级选项",
	Description: "平时不需要修改",
}, func() {
	vui.Field(vui.FieldProps{Label: "超时"}, func() {
		vui.NumberField(timeout, 1, 120, 1, vui.NumberFieldProps{})
	})
})
```

### Accordion

堆叠多个各自开合的 disclosure：每个标题都能点击、Enter 或 Space 切换，Up / Down / Home / End 在标题之间移动焦点。行为与面板动画由 MyGo 提供；触发器行和面板与 `Collapsible` 共用。

```go title="view.go"
vui.Accordion([]vui.AccordionItem{
	{
		Label: "常规",
		Key:   "general",
		Open:  generalOpen,
		Body:  func() { drawGeneral() },
	},
	{
		Label: "网络",
		Key:   "network",
		Body:  func() { drawNetwork() }, // nil Open: the section keeps its own state for this view
	},
})
```

## 签名

### Collapsible

```go title="func" sig
func Collapsible(open *ui.Signal[bool], p CollapsibleProps, body func()) ui.Element
```

### Accordion

```go title="func" sig
func Accordion(items []AccordionItem) ui.Element
```

## 参数

### Collapsible

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 触发器文字，也是 disclosure 的无障碍名称；空字符串不命名。 |
| Description | string | 标签下的提示，只作视觉上下文；空字符串不画。 |

### Accordion

#### AccordionItem

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 标题文字与无障碍名称；空字符串不命名。 |
| Open | *ui.Signal[bool] | 区块状态；`nil` 时由库保存，初始折叠。 |
| Key | any | 在兄弟之间标识区块，供 `For` 与元素标识使用；开合状态不随它持久化。 |
| Body | func() | 展开时显示在标题下方；`nil` 画空面板。 |

## 行为与约束

### Collapsible

- `open` 为 `nil` 时由库保存区块自己的状态，初始折叠；该状态的生命周期与构建它的视图相同，父级重建会重新折叠。需要在重建间保留时传入信号。基座本身会解引用 nil 信号，库替你补一个。
- `body` 为 `nil` 时画空面板。
- 多个各自开合的区块用 `Accordion`。

### Accordion

- 空 `items` 画空堆叠。
- 某个区块的 `Open` 为 `nil` 时，基座会解引用 nil 信号；库在内部补一个状态，不 panic。该状态随构建它的视图存在，父级重建会重新折叠；需要跨重建保留时传入信号。
- 区块之间隔 4，因为触发器和标题都会画悬停填充，高亮不能相碰。
