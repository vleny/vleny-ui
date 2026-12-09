---
title: "Dock"
summary: "画出分栏、标签与浮窗；拖放改写调用方的布局树，并报告生命周期与拖动事件。"
entries:
  - "Dock"
  - "DockLabels"
  - "DockActive"
  - "DockActiveOf"
  - "DockShow"
  - "DockMove"
  - "DockOpenBorder"
  - "DockMaximize"
  - "DockRestore"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Dock"
---

| 入口 | 用途 |
| --- | --- |
| [`Dock`](#dock) | 画出分栏、标签与浮窗；拖放改写调用方的布局树，并报告生命周期与拖动事件。 |
| [`DockLabels`](#docklabels) | 库自己绘制的按钮与菜单文案，全部由调用方提供。 |
| [`DockShow` 等](#布局操作) | 按稳定 ID 选中、移动、开合与最大化，和拖放走同一套规则。 |

## 用法

### Dock

画出一份停靠布局：分栏树、边缘面板与浮窗。布局归调用方所有，拖放只改写调用方给的树；库不保存页面清单、标签标题或业务状态。

```go title="view.go"
layout := &vui.DockLayout{
	Root: vui.NewDockSplit(false, 70,
		vui.NewDockTabset(vui.DockTab{ID: "code", Title: "代码"}),
		vui.NewDockTabset(vui.DockTab{ID: "files", Title: "文件"}),
	),
}

ui.Column().Style(style.Width(style.Fill), style.Height(500), style.Overflow(style.Clip)).Children(func() {
	vui.Dock(layout, vui.DockProps{
		Content: func(tab vui.DockTab) {
			ui.Text(tab.Title)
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

### DockLabels

dock 自己绘制的按钮与菜单文字。每一项都由调用方提供；空字符串隐藏对应控件，库里没有默认文案。

```go title="view.go"
Labels: vui.DockLabels{
	CloseTab:   func(tab vui.DockTab) string { return "关闭 " + tab.Title },
	PopoutTab:  func(tab vui.DockTab) string { return "在新窗口打开 " + tab.Title },
	FloatTab:   func(tab vui.DockTab) string { return "浮动 " + tab.Title },
	PinTab:     "固定到前端",
	UnpinTab:   "取消固定",
	Maximize:   "最大化",
	Restore:    "还原",
	Overflow:   "更多标签",
	MoveTo:     "停靠到",
	MoveLeft:   "停靠到左侧",
	MoveRight:  "停靠到右侧",
	MoveTop:    "停靠到顶部",
	MoveBottom: "停靠到底部",
}
```

### 布局操作

命令面板、快捷键与导航历史需要在不重建视图的情况下操作布局。这些函数按标签或标签组的稳定 ID 操作，规则与拖放一致（`Locked`、`Protected`、`DropAllowed` 与固定标签的顺序），并让正在显示该布局的 dock 立即重画；没有 dock 显示时只改模型，调用方的下一次重建会画出结果。

```go title="commands.go"
vui.DockShow(layout, "terminal")                  // 选中标签；边栏标签会打开面板
vui.DockMove(layout, "main.go", vui.DockDropTarget{Node: right})             // 并入右侧分组
vui.DockMove(layout, "main.go", vui.DockDropTarget{Node: right, Edge: vui.DockBottom}) // 在下方拆出
vui.DockOpenBorder(layout, vui.DockLeft, false) // 收起左侧工具面板
vui.DockMaximize(layout, "editor")              // 只显示这个标签组
vui.DockRestore(layout)                         // 还原
```

活动分组是「命令没有点名标签时作用在哪里」。指针按进某个分组、或选中它的标签时，它成为活动分组；`OnActiveChange` 立即报告，并带上该分组的选中标签与 `Node` / `Border` / `Float` 之一。边栏关上或分组空掉后，活动位置退回到之前的那个分组。`DockActiveOf` 可随时取当前的活动位置。

```go title="view.go"
props.OnActiveChange = func(a vui.DockActive) {
	if a.Tab.ID != "" {
		app.lastEditor = a.Tab.ID
	}
}
```

## 签名

### Dock

```go title="func" sig
func Dock(layout *DockLayout, p DockProps) ui.Element
```

### DockActive

```go title="type" sig
type DockActive struct {
    Tab    DockTab
    Node   *DockNode
    Border *DockBorder
    Float  *DockFloat
}
```

### 布局操作

```go title="func" sig
func DockActiveOf(l *DockLayout) (DockActive, bool)
func DockShow(l *DockLayout, id string) bool
func DockMove(l *DockLayout, id string, target DockDropTarget) bool
func DockOpenBorder(l *DockLayout, edge DockEdge, open bool) bool
func DockMaximize(l *DockLayout, id string) bool
func DockRestore(l *DockLayout) bool
```

### DockLabels

```go title="type" sig
type DockLabels struct {
    CloseTab   func(tab DockTab) string
    PopoutTab  func(tab DockTab) string
    FloatTab   func(tab DockTab) string
    PinTab     string
    UnpinTab   string
    Maximize   string
    Restore    string
    Overflow   string
    MoveTo     string
    MoveLeft   string
    MoveRight  string
    MoveTop    string
    MoveBottom string
}
```

## 参数

### Dock

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Content | func(DockTab) | 画一个标签的正文；`nil` 画空正文。 |
| Empty | func(*DockNode) | 画没有标签的标签组，或没有树的空白区域；可以向标签组加标签，下一帧重画。 |
| TabTrailing | func(DockTab) | 在标签标题之后、关闭按钮之前画装饰，例如未保存点或问题数。 |
| HeaderActions | func(DockDropTarget) | 在标签组标签条末尾、溢出与最大化按钮之前画分组命令；浮窗标题栏同样。边栏分组用按钮条，没有这一行。 |
| OnClose | func(DockTab) | 关闭按钮被选中时调用；删标签、询问保存与拒绝都由调用方决定，库不改模型。 |
| OnPopout | func(DockTab) | 标签被弹出为独立窗口时调用；不提供时不画弹出项。 |
| Labels | DockLabels | 库自己绘制的按钮与菜单文字，全部由调用方提供。 |
| Groups | map[string]DockGroup | 按 `DockTab.Group` 的名字取分组色。 |
| WrapTabs | bool | 标签条放不下时换行，而不是横向滚动。 |
| OnChange | func(*DockLayout) | 布局在一帧结束时被改动（移动、选标签、最大化、开合边缘、移动浮窗）时调用，用于标记待保存。 |
| Locked | bool | 锁定布局：不能拖动、关闭、弹出、拆分、浮动、固定或最大化，分栏也不再有可拖动的分隔线；标签仍可选中，边缘面板仍可从轨道开合。 |
| DropAllowed | func(DockTab, DockDropTarget) bool | 逐次裁决落点；返回 `false` 取消移动，预览也不画。多标签拖动时每个标签都要同意。 |
| CrossWindow | bool | 让标签被拖出窗口，另一个窗口的 dock 接住它。两个窗口都要打开；标签按 ID 迁移，没有 ID 的标签留在原窗口。 |
| OnMount | func(DockTab) | 标签正文第一次构建后调用：布局新加了标签，没有 `KeepAlive` 的标签重新被选中，或标签换了标签组而新建正文。 |
| OnUnmount | func(DockTab) | 标签正文被丢弃后调用：布局删了标签，没有 `KeepAlive` 的标签失去选中，或标签离开原来的标签组。 |
| OnFocus | func(DockTab) | 某个标签组选中的标签变成它时调用；首次绘制不报告。 |
| OnBlur | func(DockTab) | 某个标签组选中的标签离开它时调用。 |
| OnActiveChange | func(DockActive) | 活动分组或它的选中标签变化时调用；首帧、边栏关合等由构建产生的变化在下一次构建后报告。 |
| OnDragStart | func(DockTab) | 标签开始拖动后调用。 |
| OnDragEnd | func(DockTab, bool) | 拖动结束后调用；第二个参数表示这次拖动是否真的移动了标签，Escape 取消为 `false`。 |
| OnResize | func(DockTab, float32, float32) | 标签正文尺寸变化后调用，单位为 DIP；保活但隐藏的正文保留上次尺寸，不报告。 |
| OnDockStateChange | func(DockTab, DockPlacement) | 标签在树、边缘面板与浮窗之间移动后调用。 |

#### DockPlacement

| 取值 | 说明 |
| --- | --- |
| `DockInTree` | 标签在分栏树里。 |
| `DockInBorder` | 标签在贴边面板里。 |
| `DockFloating` | 标签在浮窗里。 |

#### DockDropTarget

| 字段 | 说明 |
| --- | --- |
| `Node` / `Border` / `Float` | 指针所指的接收者；只有落点所在的宿主非空。 |
| `Edge` | 要拆分的一侧；加入标签组、插入标签条或新建浮窗时为空。 |
| `Split` | 这次放下会把目标标签组拆成两组。 |
| `NewFloat` | 这次放下会新建浮窗（拖到 dock 之外）。 |

### DockLabels

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| CloseTab | func(DockTab) string | 关闭按钮的名称；为 `nil` 时不画。只在同时给了 `DockProps.OnClose` 时使用。 |
| PopoutTab | func(DockTab) string | 弹出到独立窗口的菜单项；为 `nil` 时不画。只在同时给了 `DockProps.OnPopout` 时使用。 |
| FloatTab | func(DockTab) string | 移到浮窗的菜单项。 |
| PinTab / UnpinTab | string | 固定与取消固定的菜单项；任一为空就隐藏该行。 |
| Maximize / Restore | string | 最大化与还原按钮；任一为空就隐藏。 |
| Overflow | string | 放不下的标签列表按钮。 |
| MoveTo | string | 停靠到边缘的子菜单标题。 |
| MoveLeft / Right / Top / Bottom | string | 四个方向的菜单项；`MoveTo` 或对应方向为空时隐藏该行。 |

## 行为与约束

### Dock

#### 行为

| 拖动落点 | 结果 |
| --- | --- |
| 标签组正文的中央 | 标签加入该标签组。 |
| 标签组正文的边缘 | 从该标签组拆出，沿边缘新建一组。 |
| 标签条上的某个位置 | 标签移到该位置。 |
| dock 之外 | 标签变成浮窗。 |
| dock 内无人接收的位置 | 取消。 |
| 另一个打开 `CrossWindow` 的窗口的 dock | 标签移到那个窗口；源窗口在系统报告移动后删除它。 |
| `DockNode.Protected` 的标签组正文边缘 | 不拆分；标签组中央仍可接收标签。 |

- dock 填满父元素给的盒子；给它一个高度，例如作为定高列里 `Grow` 的子元素。
- 默认只构建选中标签的正文。给标签设 `KeepAlive` 后，它的正文在未被选中时也保持构建并隐藏，滚动、焦点和组件内的信号状态得以保留；跨标签组移动与最大化仍会重建其他正文。
- `Locked` 只挡住会改布局的指针与键盘操作；选标签、开合边缘与滚动正文不受影响。`Protected` 只保护一个标签组，`Locked` 保护整个布局。
- `layout` 为 `nil`、两个非空标签 ID 相同、同一边出现两个 `DockBorder`，都是编程错误，会 panic；读存档请用 `DockDecode`，它把这类错误变成返回值。
- 拖动、焦点、键盘与无障碍语义由 MyGo 提供；库负责标签条、落点、边框与浮窗的外观。
- `CrossWindow` 打开后，拖动由系统接管：指针可以离开窗口，但拖到 dock 之外不再生成浮窗；浮窗改从标签的右键菜单进入。目标窗口拒绝落点或两个窗口都没有接手时不删除源标签。

#### 内容生命周期

- 默认只构建选中标签的正文。切换标签、把标签移动到另一个分组、最大化或跨窗移动都会重建正文；`KeepAlive` 只保住同一分组里未选中的正文。
- 编辑器光标、选区、滚动位置、终端会话这类状态属于调用方：按标签 ID 存在程序自己的结构里，并在 `Content` 里按 ID 接回。库不持有文档或会话状态。
- 正文离开时先收到 `OnUnmount`，新位置构建后收到 `OnMount`，随后 `OnDockStateChange` 报告新的 `DockPlacement`；跨窗移动时源窗口与目标窗口各收到自己那一侧的事件。

```go title="view.go"
docs := map[string]*editorState{} // the program's own, kept across frames

props.Content = func(tab vui.DockTab) {
	st := docs[tab.ID]
	if st == nil {
		st = &editorState{}
		docs[tab.ID] = st
	}
	drawEditor(st) // scroll, selection and undo history come back with the tab
}
```

### DockLabels

- 库不写任何默认文案；缺少名称的按钮不会出现，避免出现无名控件。
- 关闭与弹出是报告，不是动作：真正的删除、保存询问与拒绝在应用的回调里完成。
