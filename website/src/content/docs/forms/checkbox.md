---
title: "Checkbox"
summary: "复选格，可附标签；另有能表示部分选中的三态形态。"
entries:
  - "Checkbox"
  - "CheckboxState"
order: 15
source: "https://github.com/vleny/vleny-ui/blob/main/ui/checkbox.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Checkbox"
---

| 入口 | 用途 |
| --- | --- |
| [`Checkbox`](#checkbox) | 切换一个布尔值的复选格。 |
| [`CheckboxState`](#checkboxstate) | 三态复选格，用于全选这类「部分选中」的场合。 |

## 用法

源码：`Checkbox` 在 `ui/checkbox.go`，`CheckboxState` 在 `ui/checkboxstate.go`。

### Checkbox

切换 `checked` 信号的复选格，可带标签；标签为空时只画盒子。指针、Space、焦点和状态由 MyGo 提供。

```go title="view.go"
remember := ui.NewSignal(false)
systemWide := ui.NewSignal(false)

vui.Checkbox(remember, "记住这台设备")

// Disable it and explain why.
vui.DisabledTip("需要管理员权限", func() ui.Element {
	return vui.Checkbox(systemWide, "应用到所有用户").Disabled(true)
})
```

### CheckboxState

三态复选格：未选、已选、部分选中。用于全选这类盒子——各行不一致时显示横线，点一下把全部选上。`state` 信号由调用方从各行推导并写入。

```go title="view.go"
selectAll := ui.NewSignal(ui.CheckOff)
ui.Watch(func() ui.CheckState {
	switch {
	case everyRowOn():
		return ui.CheckOn
	case someRowOn():
		return ui.CheckMixed
	default:
		return ui.CheckOff
	}
}, func(state ui.CheckState, _ ui.CheckState) {
	selectAll.Set(state)
})
vui.CheckboxState(selectAll, "全选").OnClick(func() {
	setEveryRow(selectAll.Get() == ui.CheckOn)
})
```

## 签名

### Checkbox

```go title="func" sig
func Checkbox(checked *ui.Signal[bool], label string) ui.Element
```

### CheckboxState

```go title="func" sig
func CheckboxState(state *ui.Signal[ui.CheckState], label string) ui.Element
```

## 行为与约束

### Checkbox

- `checked` 为 nil 信号是编程错误，会 panic。
- 单独的复选格是 Tab 停靠点；一组独立的复选用 `CheckboxGroup`。
- 盒面按 WinUI 的节奏分档：悬停时未选中格提亮底色、边框转 accent，按下再提亮一档并压低边框；已选中格走 `Primary` → `PrimaryHover` → `PrimaryActive`。勾是沿折线画上来的，不是缩放出现。

### CheckboxState

- `state` 为 nil 信号是编程错误，会 panic。
- 点击或 Space：`CheckOn` 变为 `CheckOff`，其余状态（含 `CheckMixed`）变为 `CheckOn`，所以混合态一次点击即全选。
- `Changed()` 只报告这一帧的点击；哪些行跟着变由调用方决定，控件只改 `state`。
- 无障碍读取三种状态：未选、已选、部分选中；标签为空时只画盒子。
- 盒面与 `Checkbox` 同一套节奏；混合态画横向短线而不是勾。`CheckOff` 与 `CheckOn`、`CheckMixed` 之间的切换是连续的填充过渡。
