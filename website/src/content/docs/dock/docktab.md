---
title: "DockTab"
summary: "一个标签从身份到外观：ID、标题、图标、分组色、固定、保活与禁用；正文状态留给程序。"
entries:
  - "DockTab"
  - "DockGroup"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockTab"
---

`DockTab` 是一个标签的身份与外观，不含正文。正文由 `DockProps.Content` 按标签画出；标签本身只回答“我是谁、叫什么、长什么样、能不能被操作”。

## 用法

### DockTab

最小的标签只需要 ID 和标题：

```go title="view.go"
tab := vui.DockTab{
	ID:    "main.go",
	Title: "main.go",
	Icon:  "code",
}
```

`ID` 决定标签在跨帧、存档和跨窗口时的身份。同一个布局里，两个非空 ID 相同会 panic。`Title` 显示在标签条上，也是读屏名称；库不提供默认标题。

没有 ID 的标签按“宿主 + 位置”保留身份：位置不变时正文身份稳定，但标签一移动就会被当成新标签；跨窗口拖动也要求 ID。持久化的工作区应当给每个标签一个稳定 ID。

标签是值类型。拖动时整份值一起搬到新位置，`Pinned`、`KeepAlive`、`Disabled` 都跟着走；库只在固定或取消固定时改写 `Pinned`，其余字段由调用方维护。

### 给标签加上外观

```go title="view.go"
tabs := vui.NewDockTabset(
	vui.DockTab{ID: "files", Title: "文件", Icon: "folder", Pinned: true},
	vui.DockTab{
		ID: "main.go", Title: "main.go", Icon: "code",
		Group: "workspace",
	},
	vui.DockTab{ID: "output", Title: "输出", Icon: "list", NoClose: true},
)
```

- `Icon` 是内嵌 Lucide 图标名；空字符串不画。存档里的未知名字只会丢图标，不会 panic。
- `Pinned` 把标签固定在标签条前端；有图标时只画图标，并隐藏关闭按钮；与普通标签之间有一条分隔线。
- `Group` 指向 `DockProps.Groups` 里的名字，标签条会在标题前画一个该组的圆点。
- `NoClose` 隐藏这个标签的关闭按钮；`NoPopout` 隐藏它的弹出菜单项。
- `Disabled` 让标签变灰，不接点选、键盘选择、拖动、关闭和菜单；如果调用方把它设为选中项，正文仍会显示。
- `MinWidth` / `MinHeight` 抬高它被选中时的最小空间：左右边缘面板用 `MinWidth`，上下边缘面板用 `MinHeight`，浮窗两个方向都用；分隔线与手柄停在库的下限与该视图下限的较大值。

未保存点、问题数这种“标题后面的小标记”放在 `DockProps.TabTrailing`，属于标签条构造的一部分：

```go title="view.go"
TabTrailing: func(tab vui.DockTab) {
	if !app.unsaved[tab.ID] {
		return
	}
	ui.Box().Style(
		style.Width(6), style.Height(6), style.Radius(3),
		style.Background(theme.Primary),
	)
}
```

### DockGroup

分组色由名字查表，标签只存名字：

```go title="view.go"
Groups: map[string]vui.DockGroup{
	"workspace": {Color: theme.Primary},
	"debug":     {Color: theme.Error},
},
```

库在分组标签的标题前画一个该颜色的圆点；`Color` 的 alpha 为 0 时不画。颜色从主题角色取，亮暗主题切换时跟着变；需要自定义时传 `style.RGB` / `style.Hex`，不要把颜色写死在标签里。

名字是普通的字符串键：同一个标签组里可以混用多个分组，也可以把不同标签组的同组标签给同一种颜色。

### 状态放在哪里

| 状态 | 放在哪 | 原因 |
| --- | --- | --- |
| 标签身份、标题、图标 | `DockTab` | 随布局保存，拖动时跟着走。 |
| 固定、分组、是否可关闭 | `DockTab` | 是布局的一部分。 |
| 选中的标签 | `DockNode.Selected` / 边缘分组 / 浮窗 | 是宿主的布局状态。 |
| 未保存标记、问题数 | 程序自己的 map，按标签 ID 查 | 业务状态，随正文变化。 |
| 滚动、光标、撤销历史、会话 | 程序自己的结构，按标签 ID 保存 | 关闭、失去选中或跨窗口会重建正文；库不持久化业务状态。 |
| 标签正文 | `DockProps.Content` | 视图只画，不存。 |

```go title="view.go"
docs := map[string]*editorState{} // 程序的状态，跨帧保留

props.Content = func(tab vui.DockTab) {
	st := docs[tab.ID]
	if st == nil {
		st = &editorState{}
		docs[tab.ID] = st
	}
	drawEditor(st)
}
```

这样即使标签关闭后重新打开、跨窗口移动或从存档恢复，文档本身还在。`KeepAlive` 让同一分组里未选中的正文保持挂载；有 ID 的标签在同一窗口内换宿主时正文也会复用，但跨窗口与存档仍要靠程序按 ID 保存。

### 标签上的操作

| 操作 | 结果 |
| --- | --- |
| 单击标签 | 选中；宿主成为活动宿主。 |
| 双击标签 | 只显示它所在的标签组（树里至少两个组）；固定标签不参与，布局 `Locked` 时无效。 |
| `←` / `→` / `Home` / `End` | 在标签之间移动选择，跳过禁用标签。 |
| `Delete` | 关闭选中的标签；只有关闭按钮本来会显示时才有效。 |
| 右键标签 | 打开菜单：关闭、弹出、固定/取消固定、浮动、停靠到边缘；每一项都受标签与布局规则约束。 |
| 拖动标签 | 换位、并组、拆分或变成浮窗；详见 [`Dock`](/components/dock/dock/#dock)。 |

关闭按钮的显示条件是全部满足：`DockProps.OnClose` 非空、`DockLabels.CloseTab` 非空、标签没有 `Pinned` / `NoClose` / `Disabled`、宿主没有被 `Locked` 或 `Protected` 挡住。

## 签名

### DockTab

```go title="type" sig
type DockTab struct {
    ID        string
    Title     string
    Icon      string
    Pinned    bool
    Group     string
    NoClose   bool
    NoPopout  bool
    KeepAlive bool
    Disabled  bool
    MinWidth  float32
    MinHeight float32
}
```

### DockGroup

```go title="type" sig
type DockGroup struct {
    Color style.Color
}
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| ID | string | 跨帧识别与持久化；整个布局里唯一，两个非空 ID 相同会 panic。没有 ID 的标签按位置保留正文状态，移动后丢失。 |
| Title | string | 标签条上的文字，也是读屏名称；库不提供默认标题。 |
| Icon | string | 内嵌 Lucide 图标名；空字符串不画。布局会被持久化，所以未内嵌的名字（例如别的版本存下的）只丢图标，不 panic。 |
| Pinned | bool | 把标签固定在标签条前端，只画图标，并隐藏关闭按钮。 |
| Group | string | 标签组的名字，取 `DockProps.Groups` 里的颜色；空字符串不分组。 |
| NoClose | bool | 即使 dock 给了 `OnClose` 与关闭文案，也不画这个标签的关闭按钮；固定标签同样不画。 |
| NoPopout | bool | 即使 dock 给了 `OnPopout` 与弹出文案，也不画这个标签的弹出项。 |
| KeepAlive | bool | 未被选中时正文仍保持构建并隐藏，滚动、焦点与组件内的信号状态不会因切换标签而丢。关闭的边缘面板也会为它保留正文；跨标签组移动与最大化仍会重建。 |
| Disabled | bool | 变灰且不接指针与键盘：不能点选、拖动、关闭、弹出或打开菜单。调用方仍可把它设为选中项，正文照常显示。 |
| MinWidth / MinHeight | float32 | 这个视图在边缘面板或浮窗里被选中时的最小宽高（DIP）；零取库的默认下限。 |

### DockGroup

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Color | style.Color | 分组圆点的颜色；alpha 为 0 时不画。 |

## 行为与约束

### 身份规则

- ID 在整个布局里唯一：树、边缘面板、浮窗和标签组共享同一个命名空间。
- 空 ID 不参与匹配，也不会被 `DockShow` / `DockRemoveTab` 命中。
- 标签没有 ID 时，正文身份按“宿主 + 位置”计算；换位置就换了身份，正文状态随之丢失。
- 跨窗口拖动只迁移有 ID 的标签；目标窗口已经有同 ID 标签时会拒绝。

### 固定与顺序

固定标签在视觉上总排在普通标签前面，各组内部保持模型顺序。往标签条插入标签时，固定标签仍在前，非固定标签不会插到它前面。固定标签只显示图标，标题通过 tooltip 和读屏名称保留。

固定标签没有关闭按钮；想关闭它，先取消固定或从调用方删除。

### 保活的范围

`KeepAlive` 保留的是**同一个宿主内、未被选中**的正文：

- 切换标签再切回来，滚动、焦点和组件内信号都在。
- 关闭边缘面板时，带 `KeepAlive` 的标签正文仍构建但隐藏；重新打开不重建。
- 标签移到另一个标签组、边缘面板或浮窗时，旧正文仍会卸载，新正文会挂载。
- 最大化另一个标签组时，其他正文会被丢弃；还原后重新构建。

需要跨宿主保留的状态，按标签 ID 存在程序里，不要依赖 `KeepAlive`。

### 禁用与保护

`Disabled` 是标签级：只挡住这个标签的交互，不影响同组其他标签。`DockNode.Protected` 是组级：整组标签不能拖出、不能从边缘拆分、没有关闭与弹出按钮。`DockProps.Locked` 是布局级：所有会改布局的操作都停下。

被禁用或被保护的标签，调用方仍可通过代码改 `Selected`、移动或删除；这些机制只约束指针与键盘。

### 视图内分屏

`Content` 可以继续放任意控件，包括 `SplitPane`。一个终端标签里左右分屏多个 Shell，就是让这个标签的正文自己画一层分割：

```go title="view.go"
Content: func(tab vui.DockTab) {
	if tab.ID != "terminal" {
		app.drawTab(tab)
		return
	}
	vui.SplitPane(app.shellSize(tab.ID), vui.SplitPaneProps{Percent: true},
		func() { app.shell(tab.ID, 0) },
		func() { app.shell(tab.ID, 1) },
	)
},
```

外层 dock 仍把整个正文当成一个视图：拖动、最大化、`KeepAlive` 都作用在标签上；内层的分割比例与子视图状态由调用方持有。用 `DockDuplicate` 再开一个终端实例时，每个标签 ID 各带一份自己的比例信号。

### 排错速查

| 现象 | 原因 |
| --- | --- |
| 标签切换后滚动位置丢了 | 没有 `KeepAlive`；或标签移到了另一个宿主。 |
| 关闭按钮不显示 | 缺 `OnClose` / `CloseTab`；标签固定或 `NoClose`；标签禁用；布局锁定或分组保护。 |
| 分组圆点不显示 | `Group` 为空、`Groups` 里没有这个名字，或颜色 alpha 为 0。 |
| 拖到另一个窗口失败 | 标签没有 ID，或目标窗口已有同 ID 标签。 |
| 标签不能点选 | `Disabled` 为真；调用方仍可代码选中。 |
