---
title: "Dialog"
summary: "模态对话框、其中的带标题区块与确认框。"
entries:
  - "Dialog"
  - "DialogSection"
  - "Confirm"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dialog.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Dialog"
---

| 入口 | 用途 |
| --- | --- |
| [`Dialog`](#dialog) | 带遮罩与焦点陷阱的对话框。 |
| [`DialogSection`](#dialogsection) | 对话框里的带标题区块。 |
| [`Confirm`](#confirm) | 确认对话框，提交时运行回调。 |

## 用法

### Dialog

`open` 为真时显示模态对话框：调暗遮罩上加一块带页头和动作行的抬高面板，`body` 填充中间。点击遮罩或按 Escape 会把 `open` 置为 `false`。

```go title="view.go"
vui.Dialog(renameOpen, vui.DialogProps{
	Title:       "重命名",
	Description: "名称会显示在标题栏。",
	Primary: vui.DialogButton{Label: "保存", OnClick: func() {
		commit()
	}},
	Close: vui.DialogButton{Label: "取消"},
}, func() {
	vui.Field(vui.FieldProps{Label: "名称"}, func() {
		vui.Input(draftName, vui.InputProps{})
	})
})
```

模态遮罩与 Escape 只把 `open` 置为 `false`；需要回滚草稿时用 `ui.Watch` 跟随该信号。

### DialogSection

给对话框内容分块：标题旁一条横线把它与上一组分开，长对话框因此分成几段。

```go title="view.go"
vui.Dialog(open, vui.DialogProps{Title: "导出"}, func() {
	vui.DialogSection("范围", func() {
		vui.RadioGroup(scope, scopes, vui.RadioGroupProps{})
	})
	vui.DialogSection("格式", func() {
		vui.Select(format, formats, vui.SelectProps{})
	})
})
```

### Confirm

`open` 为真时显示确认对话框。建在 `DialogBase` 而不是 `ui.AlertDialog` 上，用库自己的表面绘制。提交按钮被点击时运行 `onConfirm`，并把 `open` 置为 `false`；取消、Escape 和点击遮罩只关闭，不运行回调。

```go title="view.go"
vui.Confirm(deleteOpen, vui.ConfirmProps{
	Title:        "删除这个项目？",
	Description:  "项目及其历史会被移除，且无法恢复。",
	ConfirmLabel: "删除",
	CancelLabel:  "取消",
	Danger:       true,
}, func() {
	removeProject()
})
```

## 签名

### Dialog

```go title="func" sig
func Dialog(open *ui.Signal[bool], p DialogProps, body func())
```

### DialogSection

```go title="func" sig
func DialogSection(title string, body func()) ui.Element
```

### Confirm

```go title="func" sig
func Confirm(open *ui.Signal[bool], p ConfirmProps, onConfirm func())
```

## 参数

### Dialog

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Title | string | 面板标题；空字符串不画标题行。 |
| Description | string | 标题下方的一行；空字符串不画。 |
| Width | float32 | 面板宽度；零或负数取 `DialogWidthDefault`。 |
| MaxHeight | float32 | 面板高度上限；零或负数取 `DialogMaxHeight`（756）。窗口更矮时取窗口高度。 |
| Primary | DialogButton | 提交动作，画在最左，用主题色填充；`Danger` 为真时用错误色。`Label` 为空不画。 |
| Secondary | DialogButton | 第二个继续执行的动作，画在中间；`Label` 为空不画。 |
| Close | DialogButton | 安全退出的动作，画在最右，用控件底色。`Label` 为空不画。 |
| Danger | bool | 把 `Primary` 标成破坏性动作。 |

#### DialogButton

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 动作文字；空字符串不画这个按钮。 |
| Disabled | bool | 禁用后不响应指针与键盘。原因写进正文，`DisabledTip` 打不开在模态之上。 |
| OnClick | func() | 按下时执行，此时对话框已经把 `open` 置为 `false`；`nil` 只关闭。 |

### Confirm

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Title | string | 标题；空字符串不画。 |
| Description | string | 说明；空字符串不画。 |
| ConfirmLabel | string | 提交动作的文字；空字符串不画提交按钮。 |
| CancelLabel | string | 退出的文字；空字符串不画取消按钮。 |
| Danger | bool | 把提交标成破坏性动作，用错误色。 |

## 行为与约束

### DialogSection

- 返回区块根元素，可以继续 `.Style(...)`；`body` 为 `nil` 时只画标题与分隔线。
- 标题为空仍画出分隔线，所以只想要一条分组线时也可以用它。

### Dialog

- 三个动作按 Windows 的次序排：提交在左，退出在右。
- 标题最多两行，超出的部分截断：标题无限换行会把正文一行行往下推，最后什么也说不了。
- 正文超过高度上限时只有正文滚动，标题留在上方、动作行留在下方，都不会跑出窗口。
- 对话框打开时焦点进入面板；回车按下的是当前获得焦点的那个按钮，和普通按钮一致。
- 正文里的字段用 `AutoFocus()` 抢在动作行之前拿到焦点，表单类对话框因此直接落在第一个输入框。
- 进场照 WinUI 3 的 ContentDialog：面板先以 1.05 倍出现，用 `MotionNormal`（250ms）收到原尺寸；不透明度另走一条 `MotionFaster`（83ms）的线性淡入，所以表面先实、缩放后停。没有位移。
- 关闭不是瞬间消失：面板放大回 1.05 倍、遮罩同步淡出，播完一个 `MotionFast`（167ms）后才返回空元素；这期间面板不接收输入。`open` 为 `false` 时照常调用 `Dialog`，退场才播得出来。
- 遮罩或 Escape 只把 `open` 置回 `false`，不运行任何按钮的 `OnClick`。
- `open` 为 nil 信号会 panic。

### Confirm

- 零值没有标题、没有说明、没有按钮；调用方必须提供文字。
- 提交画在最左、退出画在最右，和 `Dialog` 的动作行同一套次序。确认框只是 `Dialog` 的薄封装，认准这两个槽位。
- 提交按钮被点击时运行 `onConfirm`；点击遮罩或按 Escape 只关闭，不运行回调。
- 宽度固定为 `DialogWidthConfirm`（420）。
