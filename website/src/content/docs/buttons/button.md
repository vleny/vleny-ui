---
title: "Button"
summary: "按钮的六种表面与三档尺寸，以及主次、幽灵、危险等预设和外观包装。"
entries:
  - "Button"
  - "StyleButton"
  - "PrimaryButton"
  - "SecondaryButton"
  - "GhostButton"
  - "SmallGhostButton"
  - "GhostButtonColor"
  - "DangerButton"
  - "DangerConfirmButton"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/button.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Button"
---

| 入口 | 用途 |
| --- | --- |
| [`Button`](#button) | 基础按钮，六种表面与三档尺寸。 |
| [`StyleButton`](#stylebutton) | 把任意按钮元素套上 Button 的外观。 |
| [`PrimaryButton`](#primarybutton) | 区域里的主操作。 |
| [`SecondaryButton`](#secondarybutton) | 常规操作，带描边。 |
| [`GhostButton`](#ghostbutton) | 无边框按钮，悬停时出现填充。 |
| [`SmallGhostButton`](#smallghostbutton) | 小一号的幽灵按钮，放在区块标题行。 |
| [`GhostButtonColor`](#ghostbuttoncolor) | 指定文字颜色的幽灵按钮。 |
| [`DangerButton`](#dangerbutton) | 破坏性操作的入口，通常打开确认框。 |
| [`DangerConfirmButton`](#dangerconfirmbutton) | 直接提交破坏性动作，红色保留三态。 |

## 用法

源码：`Button` 与 `StyleButton` 在 `ui/button.go`，各预设按钮在 `ui/widgets.go`。

### Button

基础按钮，显示 `label`，外观由 `ButtonProps` 决定。点击用 `OnClick` 注册回调；需要自定义内容时给空字符串标签，再用 `Children` 放子元素。

```go title="view.go"
vui.Button("保存", vui.ButtonProps{Variant: vui.Primary}).OnClick(func() {
	save()
})

// A blank label lets children draw the content.
vui.Button("", vui.ButtonProps{}).Children(func() {
	vui.Lucide("plus", vui.IconSize, theme.TextPrimary)
	ui.Text("新建")
})
```

### StyleButton

把任意按钮元素 `b` 套上 `Button` 的外观。菜单触发器这类自己产生按钮元素、但需要库的表面的场合用它。

```go title="view.go"
// Menu returns only the trigger; it has no surface of its own.
trigger := vui.Menu(menuOpen, items, pick)
vui.StyleButton(trigger, "更多操作", vui.ButtonProps{})
```

### PrimaryButton

区域里的主操作。一页或一个对话框通常只用一个。

```go title="view.go"
vui.PrimaryButton("保存").OnClick(func() {
	save()
})
```

### SecondaryButton

常规操作：取消、重置、打开次级面板。带描边，重量低于主操作。

```go title="view.go"
vui.PrimaryButton("保存")
vui.SecondaryButton("取消")
```

### GhostButton

无边框按钮：静止时没有表面，指针经过才出现填充。用于指令带、区块标题和密集的行。

```go title="view.go"
vui.GhostButton("更多")
vui.GhostButton("刷新")
```

### SmallGhostButton

24 高的小号幽灵按钮，放在区块标题行也不会把标题撑高。

```go title="view.go"
// Sits on the section-title row, beside the title.
vui.SmallGhostButton("查看全部")
```

### GhostButtonColor

指定文字颜色的幽灵按钮，用于只用文字色强调的警示操作。

```go title="view.go"
vui.GhostButtonColor("移除", theme.Error)
vui.GhostButtonColor("稍后处理", theme.Warning)
```

### DangerButton

破坏性操作的入口。它自己不执行动作，点击后通常打开 `Confirm` 再确认一次。

```go title="view.go"
confirmOpen := ui.NewSignal(false)
vui.DangerButton("删除项目").OnClick(func() {
	confirmOpen.Set(true)
})
vui.Confirm(confirmOpen, vui.ConfirmProps{
	Title:        "删除这个项目？",
	Description:  "项目及其历史会被移除，且无法恢复。",
	ConfirmLabel: "删除",
	CancelLabel:  "取消",
	Danger:       true,
}, func() {
	remove()
})
```

### DangerConfirmButton

直接执行破坏性操作的按钮。红色保留静止、悬停与按下三种状态，所以不套主按钮；至少 80 宽。

```go title="view.go"
// The final submit in the footer after the first prompt.
vui.DangerConfirmButton("永久删除").OnClick(func() {
	remove()
})
```

## 签名

### Button

```go title="func" sig
func Button[V ui.StringValue](label V, p ButtonProps) ui.Element
```

### StyleButton

```go title="func" sig
func StyleButton[V ui.StringValue](b ui.Element, label V, p ButtonProps) ui.Element
```

### PrimaryButton

```go title="func" sig
func PrimaryButton[V ui.StringValue](label V) ui.Element
```

### SecondaryButton

```go title="func" sig
func SecondaryButton[V ui.StringValue](label V) ui.Element
```

### GhostButton

```go title="func" sig
func GhostButton[V ui.StringValue](label V) ui.Element
```

### SmallGhostButton

```go title="func" sig
func SmallGhostButton[V ui.StringValue](label V) ui.Element
```

### GhostButtonColor

```go title="func" sig
func GhostButtonColor[V ui.StringValue](label V, col style.Color) ui.Element
```

### DangerButton

```go title="func" sig
func DangerButton[V ui.StringValue](label V) ui.Element
```

### DangerConfirmButton

```go title="func" sig
func DangerConfirmButton[V ui.StringValue](label V) ui.Element
```

## 参数

### Button

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Variant | ButtonVariant | 表面样式；零值 `Default` 是带描边的常规按钮。 |
| Size | Size | 尺寸阶梯；零值 `Middle`。 |

#### ButtonVariant

| 取值 | 外观 | 说明 |
| --- | --- | --- |
| Default | 半透明填充 + 渐变描边 | 常规操作，零值。 |
| Primary | accent 实心 | 区域里唯一的主操作。 |
| Dashed | 虚线描边 | 添加或占位动作。 |
| Filled | 次级实心 | 比描边更强，比主操作弱。 |
| Text | 无表面 | 只有指针填充，和 Ghost 系列同类。 |
| Link | accent 文字、无内边距 | 文字链接形态；悬停与按下出现由弱到强的填充。 |

#### Size

| 取值 | 高度 | 说明 |
| --- | --- | --- |
| Middle | 32 | 默认；和输入框、下拉触发器同高。 |
| Small | 24 | 紧凑行，例如区块标题旁。 |
| Large | 40 | 强调的主操作或触控场景。 |

## 行为与约束

### Button

- 零值是常规描边按钮，中等尺寸；不需要初始化。
- `label` 可以是字符串、函数、信号、memo 或 async；文字随值更新，空字符串只留子元素。
- `OnClick` 的回调在帧间运行，只能改信号，不能在里面新建元素。
- 禁用用 `.Disabled(true)`；禁用的按钮不画 tooltip，解释交给 `DisabledTip`（见 [浮层页](/components/overlay/tooltip/#disabledtip)）。
- 文案、图标和动作都来自调用方。

### StyleButton

- 它不创建按钮，只改传入元素的高度、内边距、圆角、字体和随状态变化的颜色。
- 标签只在 `label` 非空时绘制；触发器自己的内容会保留。
- `p` 与 `Button` 相同，见上节的 `ButtonVariant` 与 `Size`。

### PrimaryButton

- 等价于 `Button(label, ButtonProps{Variant: Primary})`。
- 多与 `SecondaryButton` 并排放在页头、区块底部或对话框页脚。

### GhostButtonColor

- 颜色取 `theme` 的包级角色（如 `theme.Error`、`theme.Warning`），不要写裸色值；明暗切换时角色在绘制中解析。
- 颜色只是强化；文字本身要说清楚动作。

### DangerConfirmButton

- 用于确认对话框的最终提交；首次入口用 `DangerButton` 打开 `Confirm`。
