---
title: "Dock"
summary: "一份布局指针驱动分栏、工具面板与浮窗；拖放改写模型，事件报告生命周期，命令按 ID 操作。"
entries:
  - "Dock"
  - "DockProps"
  - "DockLabels"
  - "DockDropTarget"
  - "DockActive"
  - "DockActiveOf"
  - "DockShow"
  - "DockMove"
  - "DockDuplicate"
  - "DockOpenBorder"
  - "DockMoveBorder"
  - "DockMaximize"
  - "DockRestore"
  - "DockPlacement"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Dock"
---

`Dock` 画出一份停靠布局，并把拖放、键盘和菜单的结果写回调用方的结构。布局、交互与事件都由调用方持有的 `DockLayout` 驱动；库不保存页面清单、标签标题或业务状态。分栏节点与标签字段分别见 [`DockNode`](/components/dock/docknode/) 和 [`DockTab`](/components/dock/docktab/)。

三个前提：

- **布局归调用方所有。** `DockLayout` 是一个可序列化的结构体，里面是分栏、标签组、边缘面板和浮窗。
- **`Dock` 只负责绘制与改写。** 它按结构体画出画面，把拖放、键盘和菜单的结果写回同一个结构体，再报告事件。
- **业务状态不进库。** 文档内容、未保存标记、会话状态放在程序自己的结构里，按标签 ID 接回正文。

## 用法

### Dock

最小的停靠区只有一组标签，没有分栏、关闭按钮或需要提供的文案：

```go title="view.go"
layout := &vui.DockLayout{
	Root: vui.NewDockTabset(
		vui.DockTab{ID: "welcome", Title: "欢迎"},
	),
}

ui.Column().
	Style(style.Width(style.Fill), style.Height(500), style.Overflow(style.Clip)).
	Children(func() {
		vui.Dock(layout, vui.DockProps{
			Content: func(tab vui.DockTab) {
				ui.Text(tab.Title).Style(style.Padding(16))
			},
		})
	})
```

三个容易踩空的点：

- `Dock` 填满父元素给的盒子，**自己不带高度**。放在定高列里，或作为 `Grow` 的子元素；Dock 自己会裁剪浮窗，外层按需要再加 `Overflow(Clip)`。
- `layout` 必须是**长期持有的指针**。拖放会改写它；如果每次构建视图都新建一份，用户刚拖好的位置会在下一帧消失。
- `Content` 画被选中的标签；`KeepAlive` 让同一宿主里未选中的正文保持挂载。有 ID 的标签跨宿主移动、最大化与还原时正文不重建，详见 [`DockTab`](/components/dock/docktab/#docktab)。

布局的结构：

```text
DockLayout
├─ Root       *DockNode        分栏树：DockSplitNode 或 DockTabsetNode
├─ Borders    []DockBorder     每边最多一个；内部可放多个分组
├─ Floating   []DockFloat      浮在树和边缘之上的浮窗
└─ Maximized  string           只显示这个标签组；空表示不最大化
```

### DockProps

`DockProps` 是程序与 dock 之间的全部接口：画什么、叫什么、允许什么、报告什么。常用的回调与字段如下：

```go title="view.go"
props := vui.DockProps{
	Content: drawTab,
	OnClose: func(tab vui.DockTab) {
		// 库只报告“用户想关”；删不删、要不要先保存，由程序决定。
		if app.confirmClose(tab) {
			vui.DockRemoveTab(app.layout, tab.ID)
		}
	},
	OnChange: func(*vui.DockLayout) {
		app.dirty.Set(true) // 下一帧或退出时保存
	},
	Labels: vui.DockLabels{
		CloseTab: func(tab vui.DockTab) string { return "关闭 " + tab.Title },
	},
}
```

其余事件按需接入。回调里只改信号与模型，不要在回调里调用 `Dock` 或其他构造器——那一刻没有当前父元素。

`OnPopout` 与 `OnTearOff` 是库自己不做、只回报的两件事：前者由标签菜单触发，后者由系统拖动落空触发（落回窗口内的非接收区也可能触发）；开窗口与删标签都由程序完成。两者可以共用一个“把标签移到新窗口”的函数。

`OnChange` 在布局确实改变后运行，例如构建结束时，或浮窗移动、缩放松手时：选标签、拖动、最大化、开合边缘面板、固定标签、移动或缩放浮窗都会触发。它是标记“待保存”的位置，不是渲染入口。

### DockLabels

dock 自己画的按钮和菜单没有内置文案。凡是需要库画出来的控件，都由 `DockLabels` 提供名字。字符串字段为空、函数字段为 `nil` 时，对应控件不出现；函数字段返回空字符串时仍会画出一个没有名字的控件，调用方要保证返回值非空。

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

只给用户语言需要的项。比如暂时不做弹出窗口，就把 `PopoutTab` 和 `OnPopout` 一起留空，标签菜单里不会出现这一行。关闭按钮同理：`OnClose` 与 `CloseTab` 缺一个就不画。

### DockDropTarget

拖放、菜单移动和 `DockMove` 共用一套落点描述。它不要求调用方先计算坐标，而是回答“这个标签将落在哪”：

| 字段 | 含义 |
| --- | --- |
| `Node` | 落在树里的某个标签组。 |
| `Border` | 落在某个边缘工具组。 |
| `Float` | 落在某个浮窗。 |
| `Edge` | 要沿哪条边拆开；并入、插队或新建浮窗时为空。 |
| `Split` | 这次落下会把目标标签组拆成两组。 |
| `NewFloat` | 这次落下会新建浮窗（拖到 dock 之外）。 |

`Node`、`Border`、`Float` 至多一个非空，表示落点宿主；`Border` 指的是整条边，落到它上面时并入这条边的第一个分组。`Edge` 只对树里的标签组拆分有效；对边缘面板和浮窗，标签总是并入末尾。用户在正文上的落点按位置决定：**中间的 50% 区域并组，靠近四边各 25% 的区域分栏**；角落按更近的边算。拖到标签条上是插入到某个位置，拖到 dock 外是新建浮窗（开了 `CrossWindow` 时改走 `OnTearOff`）。

`DropAllowed` 每落一次都会收到这个结构，可以用它做业务规则：

```go title="view.go"
DropAllowed: func(tab vui.DockTab, target vui.DockDropTarget) bool {
	// 例如：设置页不允许离开主分组。
	return tab.ID != "settings" || target.Node == settingsGroup
}
```

返回 `false` 时移动被取消，连落点预览也不画。拖动整个分组时，每个标签都要同意。

### DockActive

命令面板、快捷键和“关闭当前标签”这类操作通常不点名标签，而是作用于**活动宿主**：最近被按下或最近选过标签的那个分组。`DockActive` 描述这个位置：

```go title="type"
type DockActive struct {
	Tab    DockTab
	Node   *DockNode
	Border *DockBorder
	Float  *DockFloat
}
```

`Tab` 是该宿主当前显示的标签；`Node`、`Border`、`Float` 只有一个是非空的，表示它住在树、边缘面板还是浮窗里。

活动宿主会随手势和选择移动：按下某个分组的正文或标签、打开边缘面板、在浮窗里选标签，都会让它成为活动宿主。宿主关闭或空掉后，位置回退到之前用过的宿主；没有可回退的就落在第一个有标签的宿主上。

### DockActiveOf

随时读取当前活动宿主：

```go title="commands.go"
if active, ok := vui.DockActiveOf(app.layout); ok {
	// 例如把“关闭当前标签”接到活动宿主上。
	vui.DockRemoveTab(app.layout, active.Tab.ID)
}
```

没有 dock 正在显示这份布局，或布局里没有任何带标签的宿主时，第二个返回值为 `false`。这个函数只读，不触发重画。

### DockShow

按稳定 ID 选中标签；标签在边缘面板里时顺带打开那个面板，在浮窗里时把它提到同层最前。它还会让对应宿主成为活动宿主，并在树分组里把标签条滚到可见位置。

```go title="commands.go"
vui.DockShow(app.layout, "terminal")   // 选中终端
vui.DockShow(app.layout, "outline")    // 选中边栏标签并展开边栏
vui.DockShow(app.layout, "preview")    // 选中浮窗标签并提升浮窗
```

返回是否找到这个标签。没有 dock 显示布局时只改模型，下一次构建才看得到。

### DockMove

按 ID 把标签移到另一个宿主。有 dock 正在显示这份布局时，`Locked`、`DropAllowed`、`Protected` 与固定标签的顺序都生效；没有 dock 显示时只按布局本身执行，`Locked` 与 `DropAllowed` 不会参与，`Protected` 与固定标签顺序仍然有效。

```go title="commands.go"
// 并入右侧分组，放在标签条末尾。
vui.DockMove(app.layout, "main.go", vui.DockDropTarget{Node: right})

// 从右侧分栏的下方拆出一组。
vui.DockMove(app.layout, "main.go", vui.DockDropTarget{Node: right, Edge: vui.DockBottom})

// 移到某个边缘工具组的末尾。
vui.DockMove(app.layout, "problems", vui.DockDropTarget{Border: problemsBorder})

// 移到浮窗。
vui.DockMove(app.layout, "preview", vui.DockDropTarget{Float: previewFloat})
```

`Edge` 只对树里的标签组拆分；对边缘面板和浮窗，标签总是并入末尾。目标是空标签组时不拆，直接放进去。

### DockDuplicate

复制一个标签到另一个宿主，返回新标签的 ID。拖拽默认是**移动**；终端、编辑器这类允许多实例的视图用这个命令再开一个，原标签留在原处。

```go title="commands.go"
// 在底部面板里再开一个终端实例，原终端留在编辑器里。
id, ok := vui.DockDuplicate(app.layout, "terminal", vui.DockDropTarget{Node: panel})
if ok {
	app.instances[id] = newTerminalProcess()
}
```

零值 `DockDropTarget{}` 表示复制到原宿主末尾。目标为树标签组时始终并入末尾，`Edge` 不会拆出新组；复制的是视图，不是移动。锁定、禁用标签与 `DropAllowed` 都可能拒绝复制。

### DockOpenBorder

按边开合工具面板；一次作用于这条边的所有分组（点击轨道上的按钮一次只切换一个分组）。

```go title="commands.go"
vui.DockOpenBorder(app.layout, vui.DockLeft, true)   // 展开左侧
vui.DockOpenBorder(app.layout, vui.DockRight, false) // 收起右侧
```

返回这条边是否有面板。收起后活动宿主若正好在里面，会自动回退到前一个宿主。

### DockMoveBorder

把整条边移到另一侧，例如主侧边栏左右互换、底栏移到右侧。空边名按 `DockLeft` 读，和 `DockBorder.Edge` 的零值一致。

```go title="commands.go"
vui.DockMoveBorder(app.layout, vui.DockLeft, vui.DockRight)  // 侧边栏换到右边
vui.DockMoveBorder(app.layout, vui.DockBottom, vui.DockRight) // 底栏移到右侧
```

目标边已有面板时，移动过去的分组合并到它的末尾：目标保留自己的 `Size`、`AutoHide`、`Overlay` 与尺寸记忆，被移动的边从 `Borders` 里消失。移动只重排已有分组，不新增 ID，所以不会与布局里的其他标签冲突。返回布局里是否有源边；移到同一条边不改变任何东西，返回 `true`。

### DockMaximize

只显示一个宿主：树里的标签组、边缘工具分组或浮窗。其他分栏暂时让位，边缘面板的轨道保留；被最大化的边缘分组把面板从边上移到工作区，被最大化的浮窗暂时离开浮层。参数是宿主的 `ID`（`DockNode.ID`、`DockBorderGroup.ID` 或 `DockFloat.ID`），不是标签 ID。

```go title="commands.go"
vui.DockMaximize(app.layout, "editor")       // 树标签组的 DockNode.ID
vui.DockMaximize(app.layout, "tools/outline") // 边缘工具分组的 ID
vui.DockMaximize(app.layout, "preview-float") // 浮窗 ID
vui.DockMaximize(app.layout, "")              // 等价于 DockRestore
```

双击标签、标签的右键菜单与标签条上的最大化按钮走同一条路径。树里只有一个标签组时双击与按钮不动作；边缘分组与浮窗不受这一限制。最大化一个关闭的边缘分组会先展开它。命令本身不受 `Locked` 限制；`Locked` 只挡住指针和键盘触发的最大化。

### DockRestore

取消最大化，回到原来的分栏：

```go title="commands.go"
if vui.DockRestore(app.layout) {
	// 之前确实处于最大化
}
```

返回是否真的还原了布局。

### DockPlacement

标签在树、边缘面板和浮窗之间移动时，`OnDockStateChange` 会报告它现在住在哪：

| 取值 | 说明 |
| --- | --- |
| `DockInTree` | 在分栏树里。 |
| `DockInBorder` | 在贴边工具面板里。 |
| `DockFloating` | 在浮窗里。 |

```go title="view.go"
OnDockStateChange: func(tab vui.DockTab, placement vui.DockPlacement) {
	app.tabPlacement[tab.ID] = placement
}
```

它报告的是“位置换了”，不是每次构建。同一位置内的选择变化用 `OnFocus` / `OnBlur`。

## 签名

### Dock

```go title="func" sig
func Dock(layout *DockLayout, p DockProps) ui.Element
```

### DockActiveOf

```go title="func" sig
func DockActiveOf(l *DockLayout) (DockActive, bool)
```

### DockShow

```go title="func" sig
func DockShow(l *DockLayout, id string) bool
```

### DockMove

```go title="func" sig
func DockMove(l *DockLayout, id string, target DockDropTarget) bool
```

### DockDuplicate

```go title="func" sig
func DockDuplicate(l *DockLayout, id string, target DockDropTarget) (string, bool)
```

### DockOpenBorder

```go title="func" sig
func DockOpenBorder(l *DockLayout, edge DockEdge, open bool) bool
```

### DockMoveBorder

```go title="func" sig
func DockMoveBorder(l *DockLayout, edge, to DockEdge) bool
```

### DockMaximize

```go title="func" sig
func DockMaximize(l *DockLayout, id string) bool
```

### DockRestore

```go title="func" sig
func DockRestore(l *DockLayout) bool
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

### DockDropTarget

```go title="type" sig
type DockDropTarget struct {
    Node     *DockNode
    Border   *DockBorder
    Float    *DockFloat
    Edge     DockEdge
    Split    bool
    NewFloat bool
}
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

### DockProps

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Content | func(DockTab) | 画一个标签的正文；`nil` 画空正文。 |
| Empty | func(*DockNode) | 画没有标签的标签组，或没有树的空白区域；可以向标签组加标签，下一帧重画。 |
| TabTrailing | func(DockTab) | 在标签标题之后、关闭按钮之前画装饰，例如未保存点或问题数。 |
| HeaderActions | func(DockDropTarget) | 在标签组标签条末尾画分组命令；树分组在溢出与最大化按钮之前，浮窗在标题栏末尾。边栏分组用轨道按钮，没有这一行。 |
| OnClose | func(DockTab) | 关闭按钮被选中时调用；删标签、询问保存与拒绝都由调用方决定，库不改模型。 |
| OnPopout | func(DockTab) | 标签被弹出为独立窗口时调用；不提供时不画弹出项。 |
| OnTearOff | func([]DockTab, ui.Point) | 打开 `CrossWindow` 后，标签在系统拖动中松手、没有 dock 接住时调用；参数是这次拖动携带的全部标签与松手的屏幕坐标。库不改模型，开窗口与删标签由调用方完成，也可以先判断落点是否真的在窗口外。Escape 取消不报告，被其他 dock 接住也不报告。 |
| Labels | DockLabels | 库自己绘制的按钮与菜单文字，全部由调用方提供。 |
| Groups | map[string]DockGroup | 按 `DockTab.Group` 的名字取分组色。 |
| WrapTabs | bool | 标签条放不下时换行，而不是横向滚动。 |
| Compact | bool | dock 自己的 chrome 用紧凑密度：更矮的标签行、更窄的轨道与更小的图标和内边距；正文尺寸不变。 |
| OnChange | func(*DockLayout) | 布局确实被改动（移动、选标签、最大化、开合边缘、固定标签、移动浮窗）时调用，用于标记待保存；构建结束、分隔条拖动、浮窗移动或缩放松手时都会报告。 |
| Locked | bool | 锁定布局：不能拖动、关闭、弹出、拆分、浮动、固定或最大化，分栏也不再有可拖动的分隔线；标签仍可选中，边缘面板仍可从轨道开合。 |
| DropAllowed | func(DockTab, DockDropTarget) bool | 逐次裁决落点；返回 `false` 取消移动，预览也不画。多标签拖动时每个标签都要同意。 |
| CrossWindow | bool | 让标签被拖出窗口，另一个窗口的 dock 接住它。两个窗口都要打开；标签按 ID 迁移，没有 ID 的标签留在原窗口。没有 dock 接住时交给 `OnTearOff`，可以据此开一个独立窗口。 |
| OnMount | func(DockTab) | 标签正文挂载后调用：布局新加了标签，没有 `KeepAlive` 的标签重新被选中，或标签进入另一个宿主。有 ID 的标签换宿主时正文复用，事件仍按换宿主报告。 |
| OnUnmount | func(DockTab) | 标签正文卸载后调用：布局删了标签，没有 `KeepAlive` 的标签失去选中，或标签离开原来的宿主。 |
| OnFocus | func(DockTab) | 某个宿主的选中标签变成它时调用；首次绘制不报告。 |
| OnBlur | func(DockTab) | 某个宿主的选中标签离开它时调用。 |
| OnActiveChange | func(DockActive) | 活动分组或它的选中标签变化时调用；首帧、边栏关合等由构建产生的变化在构建结束后报告。 |
| OnDragStart | func(DockTab) | 标签开始拖动后调用。 |
| OnDragEnd | func(DockTab, bool) | 拖动结束后调用；第二个参数表示库是否真的移动了标签，Escape 取消为 `false`。拖出成新窗口也为 `false`，即使 `OnTearOff` 已把标签移走，因为移动由调用方完成。 |
| OnResize | func(DockTab, float32, float32) | 标签正文尺寸变化后调用，单位为 DIP；保活但隐藏的正文保留上次尺寸，不报告。 |
| OnDockStateChange | func(DockTab, DockPlacement) | 标签在树、边缘面板与浮窗之间移动后调用。 |

### DockDropTarget

| 字段 | 说明 |
| --- | --- |
| `Node` / `Border` / `Float` | 指针所指的接收者；只有落点所在的宿主非空。 |
| `Edge` | 要拆分的一侧；只对树里的标签组有效，加入标签组、插入标签条或新建浮窗时为空。 |
| `Split` | 这次放下会把目标标签组拆成两组。 |
| `NewFloat` | 这次放下会新建浮窗（拖到 dock 之外）。 |

### DockLabels

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| CloseTab | func(DockTab) string | 关闭按钮的名称；为 `nil` 时不画。只在同时给了 `DockProps.OnClose` 时使用。 |
| PopoutTab | func(DockTab) string | 弹出到独立窗口的菜单项；为 `nil` 时不画。只在同时给了 `DockProps.OnPopout` 时使用。 |
| FloatTab | func(DockTab) string | 移到浮窗的菜单项。 |
| PinTab / UnpinTab | string | 固定与取消固定的菜单项；分别控制对应的行，为空的那一行不出现。 |
| Maximize / Restore | string | 最大化与还原按钮；`Maximize` 为空时不画，处于最大化且 `Restore` 为空时沿用 `Maximize`。 |
| Overflow | string | 放不下的标签列表按钮。 |
| MoveTo | string | 停靠到边缘的子菜单标题。 |
| MoveLeft / Right / Top / Bottom | string | 四个方向的菜单项；`MoveTo` 或对应方向为空时隐藏该行。 |

### DockPlacement

| 取值 | 说明 |
| --- | --- |
| `DockInTree` | 标签在分栏树里。 |
| `DockInBorder` | 标签在贴边面板里。 |
| `DockFloating` | 标签在浮窗里。 |

## 行为与约束

### 拖放会落到哪里

| 拖动落点 | 结果 |
| --- | --- |
| 标签组正文的中央 | 标签加入该标签组。 |
| 标签组正文的边缘 | 从该标签组拆出，沿边缘新建一组；角落按更近的边。 |
| 标签条上的某个位置 | 标签移到该位置；固定标签仍排在非固定标签前面。 |
| dock 之外（未开 `CrossWindow`） | 标签变成浮窗。 |
| dock 之外（开了 `CrossWindow`） | 没有 dock 接住时交给 `OnTearOff`；没有回调则原地不动。 |
| dock 内无人接收的位置 | 取消，不产生浮窗。 |
| 另一个打开 `CrossWindow` 的窗口的 dock | 标签移到那个窗口；源窗口在系统报告移动后删除它。 |
| `DockNode.Protected` 的标签组正文边缘 | 不拆分；标签组中央仍可接收标签。 |

拖动标签条末尾的空白处会搬动**整个标签组**，组里的标签一起走。指针移动 6 DIP 以内仍算点击，超过后才开始拖动；拖动中的标签、边缘面板轨道上的标签和标题栏的副本都是不透明的浮起卡片（`SurfaceRaised`、细边、圆角与浮层阴影），不是默认的半透明虚影。拖到自己的树里或自己身上没有意义，会被忽略。拖走最后一个标签后，分组从树里消失，浮窗空了以后从布局里消失；空边缘面板保留一条空轨道，仍占 32 DIP（左右）或 28 DIP（上下），但不展开面板，调用方重新给它标签后出现按钮。

### 锁定、保护与逐次裁决

| 机制 | 挡什么 | 不挡什么 |
| --- | --- | --- |
| `DockProps.Locked` | 拖动、关闭、弹出、拆分、浮动、固定、最大化；分栏树不再画可拖动的分隔线，也不画关闭按钮。 | 选标签、滚动正文、从轨道开合边缘面板、按下浮窗提升层级。 |
| `DockNode.Protected` | 该组的标签拖出、正文边缘拆分、关闭与弹出按钮。 | 其他标签并入该组；调用方直接改树。 |
| `DockTab.Disabled` | 该标签的点选、键盘选择、拖动、关闭、菜单。 | 调用方把它设为选中项；正文仍显示。 |
| `DockProps.DropAllowed` | 返回 `false` 的那一次落点及其预览。 | 其他落点；不影响命令式调用以外的模型修改。 |

`Locked` 保护整个布局，`Protected` 只保护一个标签组。两者都只约束指针与键盘；`DockShow`、`DockMove`、`DockRemoveTab` 等命令里，只有 `DockMove` 会重新走 `DropAllowed` 与锁定规则。

### 正文生命周期

默认只构建选中标签的正文。正文挂载一次，`Content` 在该标签的正文挂载时调用。下面这些动作会丢弃正文，再次显示时重新调用 `Content`：

- 切换到另一个标签（离开的标签没有 `KeepAlive`）。
- 标签没有 ID 且被移到另一个宿主；有 ID 的标签按 ID 保留正文，跨标签组、边缘面板、浮窗移动以及最大化还原都不重建。
- 关闭边缘面板（除非其中的标签是 `KeepAlive`）。
- 关闭标签后同一个 ID 再次加入。

`KeepAlive` 让**同一宿主里未被选中**的正文保持挂载（隐藏）：切换标签再切回来，滚动、焦点和组件内信号都还在。有 ID 的标签移到别的宿主时正文元素一起移动，状态继续保留；没有 ID 的标签按位置保存，移动会重建。跨窗口移动、标签关闭后重建，以及需要写进存档的状态——编辑器文档、撤销历史、终端会话——仍由程序按标签 ID 保存，在 `Content` 里接回：

```go title="view.go"
docs := map[string]*editorState{} // 程序自己的状态

props.Content = func(tab vui.DockTab) {
	st := docs[tab.ID]
	if st == nil {
		st = &editorState{}
		docs[tab.ID] = st
	}
	drawEditor(st)
}
```

### 事件顺序

一次构建**产生**的事件按固定顺序报告：

1. `OnUnmount`：正文卸载。
2. `OnMount`：正文挂载。
3. `OnBlur` / `OnFocus`：某个宿主的选中标签换了。
4. `OnActiveChange`：活动宿主或它的选中标签变了。
5. `OnDockStateChange`：标签换了家。
6. `OnDragEnd`：拖动结束，附带是否真的移动了标签。
7. `OnChange`：布局确实改了。

按下另一个分组、在标签条上选择标签时，`OnActiveChange` 会立即报告，不等这次构建；其余的构建后事件在构建结束时统一报告。首帧不会报告 `OnFocus` / `OnBlur`，因为没有“之前”，但会报告一次 `OnActiveChange`，说明命令默认作用于哪里。拖动开始的 `OnDragStart` 在按下并开始拖动时立即报告，早于上面的构建后事件。

### 什么时候会重画

- dock 自己完成的操作会立即重画：拖放、选择标签、开合边缘、最大化、移动浮窗、右键菜单。
- 在 dock 调用的 handler 里改模型也会重画，例如 `OnClose` 里调用 `DockRemoveTab`。
- `DockShow`、`DockMove`、`DockDuplicate`、`DockOpenBorder`、`DockMoveBorder`、`DockMaximize`、`DockRestore` 会找到正在显示这份布局的 dock 并让它重画；没有 dock 显示时只改模型。
- 在其他地方直接改模型（例如启动时换了一份存档、批量改标签）不会触发重画。把调用 `Dock` 的子树放进 `ui.Dynamic`，并在换指针或改完后更新信号：

```go title="view.go"
ui.Dynamic(func() {
	app.layoutRevision.Get() // 换布局或批量改模型后更新
	vui.Dock(app.layout, props)
})
```

### 跨窗口拖动

两个窗口的 dock 都打开 `CrossWindow` 后，拖动交给系统：指针可以离开窗口，目标窗口的 dock 接住标签。

- 标签按 `ID` 迁移，**两个窗口的标签都必须有 ID**；没有 ID 的标签留在原窗口。
- 目标窗口只接住自己的布局里还没有的 ID；重复 ID、禁用标签都会拒绝。
- 系统接管后，拖到本窗口的 dock 之外不再生成浮窗。`OnTearOff` 在任何没有 dock 接住的系统拖动松手时报告，落回窗口内的非接收区也可能触发；调用方先按落点判断是否真的在窗口外，再开窗口并删掉源标签。只想在 dock 内浮动时，从标签右键菜单进入。
- 目标拒绝或没有窗口接手、调用方又不处理 `OnTearOff` 时，源标签保持原位，不会丢失。

```go title="tearoff.go"
props.OnTearOff = func(tabs []vui.DockTab, at ui.Point) {
	// 落回本窗口的空白处也会报告；只有真的在窗口外才开新窗口。
	r := app.window.Bounds()
	if int(at.X) >= r.X && int(at.X) < r.X+r.Width &&
		int(at.Y) >= r.Y && int(at.Y) < r.Y+r.Height {
		return
	}
	// dock 只报告；开窗口与删标签是程序的事。
	moved := slices.Clone(tabs)
	for _, t := range moved {
		vui.DockRemoveTab(app.layout, t.ID)
	}
	app.OpenWindowAt(moved, at) // 应用的窗口系统
}
```

### 五种视图形态

同一个视图可以在下面几种形态间切换；形态写在调用方的布局里，库只按它绘制与回报。

| 形态 | 表达方式 | 占位与恢复 |
| --- | --- | --- |
| 停靠固定 | 树里的标签组；或边缘面板 `Open` 且非 `Overlay` | 占布局空间，失焦或切换其他分组时保持可见 |
| 停靠自动隐藏 | `Overlay` + `AutoHide` | 只在激活时覆盖布局；指针离开面板后收起，正文按 `KeepAlive` 保留 |
| 窗口内浮动 | `DockFloat`，或标签拖出 dock 后成为浮窗 | 不占网格，画在正文之上；超出 dock 的坐标在每次构建时被夹回盒内 |
| 随主窗浮动的窗口 | 应用在 `OnPopout` / `OnTearOff` 里开一个有父窗口的窗口，每个窗口画自己的 `DockLayout` | 窗口归应用；`DockWindow` 记录位置，`DockWorkspaceEncode` / `DockWorkspaceDecode` 整体存档 |
| 完全独立窗口 | 同上，不开父窗口 | 同上；窗口坐标以 DIP 记录，DPI 换算由窗口系统负责 |

多显示器变化后用 `DockRecoverWorkspace` 收尾：它按当前的 `[]DockScreen` 把每个窗口夹回可用区域，屏幕被拔掉的窗口回到第一块屏幕。浮窗不需要这一步，它相对 dock 的盒定位，构建时自行夹紧。

### 工作区外壳

`Dock` 只负责停靠区与编辑区。标题栏、工具栏与状态栏是 `Shell` 的槽位，四边活动栏是边缘面板的轨道：

```go title="workspace.go"
vui.Shell(vui.ShellProps{
	TitleBar: &vui.TitleBarProps{Title: "Workbench", Context: project},
	Toolbar:  app.toolbar, // 调用方自己的命令带
	Status:   app.status,  // 调用方自己的状态带
}, func() {
	vui.Dock(app.layout, app.dockProps)
})
```

外壳只提供位置，不知道页面与菜单；工具栏与状态栏的内容全部由调用方给。

### 复合独立窗口

副屏工作台不需要额外的组装 API：第二个窗口的 `Dock` 同样打开 `CrossWindow`，它就能接住第一个窗口拖来的标签；标签落在它的正文四边时照常拆组、落在中心时并组。于是可以把几个工具窗与编辑组拖到副屏，组成一套独立工作台；`DockWindow` 与 `DockWorkspace` 负责把两个窗口的布局一起存档。

同一窗口内正文跨宿主移动（树、边缘、浮窗、最大化还原）会复用已挂载的正文；跨窗口移动与关闭后重建会重新调用 `Content`。需要跨窗口或存档保留的状态，放在应用里，用 `OnUnmount` / `OnMount` 存取。

### 编程错误与修复

这些是编程错误，会 panic：`layout` 为空、非空 ID 重复（标签、标签组、边缘分组、浮窗）、同一条边出现两个 `DockBorder`、树深超过 512 层（通常是指向自己的节点）。

存档读取请用 `DockDecode`，它把同样的错误变成返回值。绘制前库会修复能修复的值：空的节点类型、越界的比例与选中下标、负的浮窗坐标、零尺寸的边缘面板与浮窗。布局里的未知图标名只会丢图标，不会 panic——布局是数据，代码里的字面量才是编程错误。

### 排错速查

| 现象 | 常见原因 |
| --- | --- |
| dock 不显示，或高度为 0 | 父元素没有给它高度；用定高列或 `Grow`。 |
| 拖动后下一帧恢复原样 | 每帧新建了 `DockLayout`，或直接改了另一个副本。持有同一个指针。 |
| 关闭按钮不出现 | 缺 `OnClose` 或 `Labels.CloseTab`；标签是 `Pinned` / `NoClose` / `Disabled`；布局 `Locked` 或分组 `Protected`。 |
| 菜单里没有“浮动”或“停靠到” | 缺少对应的 `Labels` 文案；`DropAllowed` 拒绝；布局 `Locked` 或分组 `Protected`。 |
| 最大化按钮点了没反应 | 树里只有一个标签组；或布局被 `Locked`。 |
| 切换标签后滚动位置丢了 | 没有开 `KeepAlive`；或标签没有 ID 且被移到了另一个宿主；或跨窗口移动。 |
| 启动时读回布局但画面没变 | 换了布局指针却没有重建视图；把 `Dock` 放进 `Dynamic` 并更新信号。 |
