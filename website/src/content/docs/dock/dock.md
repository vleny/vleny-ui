---
title: "Dock"
summary: "画出分栏、标签与浮窗；拖放改写调用方的布局树，并报告生命周期与拖动事件。"
kind: "函数"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Dock"
---
画出一份停靠布局：分栏树、边缘面板与浮窗。布局归调用方所有，拖放只改写调用方给的树；库不保存页面清单、标签标题或业务状态。

## 签名

```go title="func" sig
func Dock(c *ui.Context, layout *DockLayout, p DockProps) ui.Element
```

## 用法

```go title="view.go"
layout := &vui.DockLayout{
	Root: vui.NewDockSplit(false, 70,
		vui.NewDockTabset(vui.DockTab{ID: "code", Title: "代码"}),
		vui.NewDockTabset(vui.DockTab{ID: "files", Title: "文件"}),
	),
}

ui.Column(c).FillWidth().Height(500).Clip().Children(func() {
	vui.Dock(c, layout, vui.DockProps{
		Content: func(c *ui.Context, tab vui.DockTab) {
			ui.Text(c, tab.Title)
		},
		Labels: vui.DockLabels{
			CloseTab: func(tab vui.DockTab) string { return "关闭 " + tab.Title },
		},
		OnClose: func(tab vui.DockTab) {
			vui.DockRemoveTab(layout, tab.ID)
		},
	})
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Content | func(*ui.Context, DockTab) | 画一个标签的正文；`nil` 画空正文。 |
| Empty | func(*ui.Context, *DockNode) | 画没有标签的标签组，或没有树的空白区域；可以向标签组加标签，下一帧重画。 |
| OnClose | func(DockTab) | 关闭按钮被选中时调用；删标签、询问保存与拒绝都由调用方决定，库不改模型。 |
| OnPopout | func(DockTab) | 标签被弹出为独立窗口时调用；不提供时不画弹出项。 |
| Labels | DockLabels | 库自己绘制的按钮与菜单文字，全部由调用方提供。 |
| Groups | map[string]DockGroup | 按 `DockTab.Group` 的名字取分组色。 |
| WrapTabs | bool | 标签条放不下时换行，而不是横向滚动。 |
| OnChange | func(*DockLayout) | 布局在一帧结束时被改动（移动、选标签、最大化、开合边缘、移动浮窗）时调用，用于标记待保存。 |
| Locked | bool | 锁定布局：不能拖动、关闭、弹出、拆分、浮动、固定或最大化，分栏也不再有可拖动的分隔线；标签仍可选中，边缘面板仍可从轨道开合。 |
| DropAllowed | func(DockTab, DockDropTarget) bool | 逐次裁决落点；返回 `false` 取消移动，预览也不画。多标签拖动时每个标签都要同意。 |
| OnMount | func(DockTab) | 标签正文第一次构建后调用：布局新加了标签，没有 `KeepAlive` 的标签重新被选中，或标签换了标签组而新建正文。 |
| OnUnmount | func(DockTab) | 标签正文被丢弃后调用：布局删了标签，没有 `KeepAlive` 的标签失去选中，或标签离开原来的标签组。 |
| OnFocus | func(DockTab) | 某个标签组选中的标签变成它时调用；首次绘制不报告。 |
| OnBlur | func(DockTab) | 某个标签组选中的标签离开它时调用。 |
| OnDragStart | func(DockTab) | 标签开始拖动后调用。 |
| OnDragEnd | func(DockTab, bool) | 拖动结束后调用；第二个参数表示这次拖动是否真的移动了标签，Escape 取消为 `false`。 |
| OnResize | func(DockTab, float32, float32) | 标签正文尺寸变化后调用，单位为 DIP；保活但隐藏的正文保留上次尺寸，不报告。 |
| OnDockStateChange | func(DockTab, DockPlacement) | 标签在树、边缘面板与浮窗之间移动后调用。 |

## DockPlacement

| 取值 | 说明 |
| --- | --- |
| `DockInTree` | 标签在分栏树里。 |
| `DockInBorder` | 标签在贴边面板里。 |
| `DockFloating` | 标签在浮窗里。 |

## DockDropTarget

| 字段 | 说明 |
| --- | --- |
| `Node` / `Border` / `Float` | 指针所指的接收者；只有落点所在的宿主非空。 |
| `Edge` | 要拆分的一侧；加入标签组、插入标签条或新建浮窗时为空。 |
| `Split` | 这次放下会把目标标签组拆成两组。 |
| `NewFloat` | 这次放下会新建浮窗（拖到 dock 之外）。 |

## 行为

| 拖动落点 | 结果 |
| --- | --- |
| 标签组正文的中央 | 标签加入该标签组。 |
| 标签组正文的边缘 | 从该标签组拆出，沿边缘新建一组。 |
| 标签条上的某个位置 | 标签移到该位置。 |
| dock 之外 | 标签变成浮窗。 |
| dock 内无人接收的位置 | 取消。 |
| `DockNode.Protected` 的标签组正文边缘 | 不拆分；标签组中央仍可接收标签。 |

- dock 填满父元素给的盒子；给它一个高度，例如作为定高列里 `Grow` 的子元素。
- 默认只构建选中标签的正文。给标签设 `KeepAlive` 后，它的正文在未被选中时也保持构建并隐藏，滚动、焦点和 `ui.Local` 得以保留；跨标签组移动与最大化仍会重建其他正文。
- `Locked` 只挡住会改布局的指针与键盘操作；选标签、开合边缘与滚动正文不受影响。`Protected` 只保护一个标签组，`Locked` 保护整个布局。
- `layout` 为 `nil`、两个非空标签 ID 相同、同一边出现两个 `DockBorder`，都是编程错误，会 panic；读存档请用 `DockDecode`，它把这类错误变成返回值。
- 拖动、焦点、键盘与无障碍语义由 MyGo 提供；库负责标签条、落点、边框与浮窗的外观。
