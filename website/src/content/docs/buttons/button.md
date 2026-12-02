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

### Button

基础按钮，显示 `label`，外观由 `ButtonProps` 决定。`Clicked()` 只在点击发生的帧为真。需要自定义内容时给空字符串标签，再用 `Children` 放子元素。

```go title="view.go"
btn := vui.Button(c, "保存", vui.ButtonProps{Variant: vui.Primary})
if btn.Clicked() {
	save()
}

// A blank label lets children draw the content.
vui.Button(c, "", vui.ButtonProps{}).Children(func() {
	vui.Lucide(c, "plus", vui.IconSize, theme.Of(c).TextPrimary)
	ui.Text(c, "新建")
})
```

### StyleButton

把任意按钮元素 `b` 套上 `Button` 的外观。菜单触发器这类自己产生按钮元素、但需要库的表面的场合用它。

```go title="view.go"
// Menu returns only the trigger; it has no surface of its own.
trigger := vui.Menu(c, &menuOpen, items, pick)
vui.StyleButton(c, trigger, "更多操作", vui.ButtonProps{})
```

### PrimaryButton

区域里的主操作。一页或一个对话框通常只用一个。

```go title="view.go"
if vui.PrimaryButton(c, "保存").Clicked() {
	save()
}
```

### SecondaryButton

常规操作：取消、重置、打开次级面板。带描边，重量低于主操作。

```go title="view.go"
vui.PrimaryButton(c, "保存")
vui.SecondaryButton(c, "取消")
```

### GhostButton

无边框按钮：静止时没有表面，指针经过才出现填充。用于指令带、区块标题和密集的行。

```go title="view.go"
vui.GhostButton(c, "更多")
vui.GhostButton(c, "刷新")
```

### SmallGhostButton

24 高的小号幽灵按钮，放在区块标题行也不会把标题撑高。

```go title="view.go"
// Sits on the section-title row, beside the title.
vui.SmallGhostButton(c, "查看全部")
```

### GhostButtonColor

指定文字颜色的幽灵按钮，用于只用文字色强调的警示操作。

```go title="view.go"
vui.GhostButtonColor(c, "移除", theme.Of(c).Error)
vui.GhostButtonColor(c, "稍后处理", theme.Of(c).Warning)
```

### DangerButton

破坏性操作的入口。它自己不执行动作，点击后通常打开 `Confirm` 再确认一次。

```go title="view.go"
if vui.DangerButton(c, "删除项目").Clicked() {
	confirmOpen = true
}
vui.Confirm(c, &confirmOpen, vui.ConfirmProps{
	Title:        "删除这个项目？",
	Description:  "项目及其历史会被移除，且无法恢复。",
	ConfirmLabel: "删除",
	CancelLabel:  "取消",
	Danger:       true,
})
```

### DangerConfirmButton

直接执行破坏性操作的按钮。红色保留静止、悬停与按下三种状态，所以不套主按钮；至少 80 宽。

```go title="view.go"
// The final submit in the footer after the first prompt.
if vui.DangerConfirmButton(c, "永久删除").Clicked() {
	remove()
}
```

## 签名

### Button

```go title="func" sig
func Button(c *ui.Context, label string, p ButtonProps) ui.Element
```

### StyleButton

```go title="func" sig
func StyleButton(c *ui.Context, b ui.Element, label string, p ButtonProps) ui.Element
```

### PrimaryButton

```go title="func" sig
func PrimaryButton(c *ui.Context, label string) ui.Element
```

### SecondaryButton

```go title="func" sig
func SecondaryButton(c *ui.Context, label string) ui.Element
```

### GhostButton

```go title="func" sig
func GhostButton(c *ui.Context, label string) ui.Element
```

### SmallGhostButton

```go title="func" sig
func SmallGhostButton(c *ui.Context, label string) ui.Element
```

### GhostButtonColor

```go title="func" sig
func GhostButtonColor(c *ui.Context, label string, col ui.Color) ui.Element
```

### DangerButton

```go title="func" sig
func DangerButton(c *ui.Context, label string) ui.Element
```

### DangerConfirmButton

```go title="func" sig
func DangerConfirmButton(c *ui.Context, label string) ui.Element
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
| Link | 无表面、无内边距 | 文字链接形态。 |

#### Size

| 取值 | 高度 | 说明 |
| --- | --- | --- |
| Middle | 32 | 默认；和输入框、下拉触发器同高。 |
| Small | 24 | 紧凑行，例如区块标题旁。 |
| Large | 40 | 强调的主操作或触控场景。 |

## 行为与约束

### Button

- 零值是常规描边按钮，中等尺寸；不需要初始化。
- `Clicked()` 只在点击所在的帧为真，不要把它存起来跨帧使用。
- 禁用用 `.Disabled(true)`；禁用的按钮不画 tooltip，解释交给 `DisabledTip`（见 [浮层页](/components/overlay/tooltip/#disabledtip)）。
- 文案、图标和动作都来自调用方。

### StyleButton

- 它不创建按钮，只改传入元素的高度、内边距、圆角、字体和随状态变化的颜色。
- 标签只在 `label` 非空时绘制；触发器自己的内容会保留。
- `p` 与 `Button` 相同，见上节的 `ButtonVariant` 与 `Size`。

### PrimaryButton

- 等价于 `Button(c, label, ButtonProps{Variant: Primary})`。
- 多与 `SecondaryButton` 并排放在页头、区块底部或对话框页脚。

### GhostButtonColor

- 颜色取 `theme.Of(c)` 的令牌，不要写裸色值。
- 颜色只是强化；文字本身要说清楚动作。

### DangerConfirmButton

- 用于确认对话框的最终提交；首次入口用 `DangerButton` 打开 `Confirm`。
