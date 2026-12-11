---
title: "Expander"
summary: "卡片式展开器：整行标题开合下方或上方的内容。"
entries:
  - "Expander"
  - "ExpanderDirection"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/expander.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Expander"
---

## 用法

卡片式展开器：头部始终显示可选的图标、标题与箭头，内容在 `open` 为真时展开。整行头部都是触发器，点击、Enter 或 Space 都能切换；无障碍语义是 disclosure，展开时报告为已展开。头部 48 高并从起始边内缩 16，内容区四边各 16，与 WinUI 3 的 Expander 一致。头部用卡片的 raised 填充，内容区用低一档的 surface，中间由 1 DIP hairline 分开；整张卡取 WinUI 的 4 圆角。头部本身悬停与按下都不改底色；只有箭头背后的 32 方形随之变化，悬停取一档淡填充，按下再退到更淡的一档，两者都即时切换、不做颜色渐变，与 WinUI 3 相同。

```go title="view.go"
advanced := ui.NewSignal(false)
vui.Expander(advanced, vui.ExpanderProps{
	Header: "高级设置",
	Icon:   vui.Icon("sliders-horizontal"),
}, func() {
	vui.Field(vui.FieldProps{Label: "超时", Description: "秒"}, func() {
		vui.NumberField(timeout, 1, 120, 1, vui.NumberFieldProps{})
	})
})
```

需要向上展开时用 `vui.ExpanderUp`：面板出现在头部上方，头部落到卡片底部，箭头在收起时朝上、展开后朝下，与 WinUI 的 `ExpandDirection="Up"` 一致。

```go title="view.go"
vui.Expander(logOpen, vui.ExpanderProps{
	Header:    "日志",
	Direction: vui.ExpanderUp,
}, func() {
	vui.Hint("最近的构建输出。")
})
```

## 签名

```go title="func" sig
func Expander(open *ui.Signal[bool], p ExpanderProps, content func()) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Header | string | 头部标题，也是 disclosure 的无障碍名称；空字符串不命名。 |
| Icon | *ui.SVG | 头部起始边的图标；`nil` 不画。 |
| Direction | ExpanderDirection | 面板展开的方向，零值是 `ExpanderDown`；`ExpanderUp` 把面板放到头部上方。 |
| Disabled | bool | 禁用头部与内容；用 `DisabledTip` 说明原因。 |

`ExpanderDirection` 的两个值：

| 值 | 面板位置 |
| --- | --- |
| `ExpanderDown` | 头部下方，零值，与 WinUI 默认相同。 |
| `ExpanderUp` | 头部上方，头部落到底部。 |

## 行为与约束

- 整个头部是触发器，所以头部只放标题与图标；需要交互控件时放进内容区。头部本身要带控件或链接的设置页用 `SettingsExpander`。
- `open` 为 `nil` 时由库保存展开器自己的状态，初始收起；该状态的生命周期与构建它的视图相同，父级重建会重新收起。需要在重建间保留时传入信号。基座会解引用 nil 信号，库替你补一个。
- `content` 为 `nil` 时画空面板。
- 面板动效取 WinUI 3 的 Expander 时间：展开 333ms 与 (0,0,0,1) 曲线，收起 167ms 与 (1,1,0,1) 曲线；面板在这个节奏里开合空间，内容同时从自身高度外滑回位（向上展开时从下方）。箭头在面板展开时延后 167ms 再以同样时长翻转，与 `AnimatedIcon` 的节奏一致。
- 卡片最小宽度取 WinUI 的 `FlyoutThemeMinWidth`（96）；再窄会先丢标题，不是本库的意图。
- 禁用后头部不接受点击与键盘焦点，内容区里的控件也一并禁用。
