---
title: "DockNode"
summary: "分栏树的两种节点：标签组是叶子，分栏把空间分给孩子；比例、固定尺寸、上下界与保护。"
entries:
  - "DockNode"
  - "NewDockTabset"
  - "NewDockSplit"
  - "DockNodeType"
  - "DockSplitUnit"
  - "DockLimits"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockNode"
---

`DockNode` 构成分栏树：**标签组**是叶子，**分栏**把一块空间分给左右或上下两个孩子。树是普通的 Go 结构，可以手写，也可以用 `NewDockSplit` / `NewDockTabset` 构造。

## 用法

### DockNode

一个节点要么是分栏，要么是标签组：

```go title="type"
type DockNode struct {
	Type      DockNodeType
	ID        string
	Vertical  bool
	Ratio     float32
	SplitUnit DockSplitUnit
	Limits    DockLimits
	Protected bool
	First     *DockNode
	Second    *DockNode
	Tabs      []DockTab
	Selected  int
}
```

零值是**没有标签的标签组**：dock 会画出标签条和 `Empty` 槽位，标签条是空的。`Type` 留空时，有 `First` / `Second` 就按分栏，没有就按标签组。

分栏节点忽略 `Tabs`、`Selected` 与 `Protected`；标签组节点忽略 `Vertical`、`Ratio`、`SplitUnit`、`Limits` 与孩子指针。只有标签组需要稳定的 `ID`：它让 `Maximized` 和按标签组定位的命令指得到它。分栏没有自己的 ID。

### NewDockTabset

标签组是树的叶子，一个标签组是一排同位置的标签：

```go title="view.go"
files := vui.NewDockTabset(
	vui.DockTab{ID: "files", Title: "文件", Icon: "folder", Pinned: true},
	vui.DockTab{ID: "search", Title: "搜索", Icon: "search"},
)
files.ID = "explorer" // 让 DockMaximize 和命令能找到这个组
```

`Selected` 是当前选中的下标，零值选第一个。标签组空了以后，`Empty` 槽位仍会画出来，可以往里加标签。标签本身的字段见 [`DockTab`](/components/dock/docktab/)。

### NewDockSplit

分栏把一个盒子分成两块，中间是可拖动的分隔线：

```go title="view.go"
files := vui.NewDockTabset(vui.DockTab{ID: "files", Title: "文件"})
editor := vui.NewDockTabset(vui.DockTab{ID: "main.go", Title: "main.go"})
terminal := vui.NewDockTabset(vui.DockTab{ID: "terminal", Title: "终端"})

right := vui.NewDockSplit(true, 72, editor, terminal) // true：上下
root := vui.NewDockSplit(false, 24, files, right)    // false：左右
```

参数依次是方向、`Ratio`、第一个孩子、第二个孩子。`Vertical` 为 `true` 时第一个孩子在上、第二个在下；为 `false` 时第一个在左、第二个在右。默认单位是百分比：`Ratio` 是**第一个孩子**占的份额，0 或负数按 50。

两个构造器只是便利函数，手写结构体完全等价：

```go title="view.go"
files := &vui.DockNode{Type: vui.DockTabsetNode, ID: "explorer", Tabs: []vui.DockTab{
	{ID: "files", Title: "文件"},
}}
editor := vui.NewDockTabset(vui.DockTab{ID: "main.go", Title: "main.go"})
terminal := vui.NewDockTabset(vui.DockTab{ID: "terminal", Title: "终端"})
root := &vui.DockNode{
	Type: vui.DockSplitNode, Ratio: 24,
	First: files, Second: &vui.DockNode{
		Type: vui.DockSplitNode, Vertical: true, Ratio: 72,
		First: editor, Second: terminal,
	},
}
```

### 三栏工作区

一个常见的三栏布局：左侧资源管理器，右侧上方编辑器、下方终端。

```go title="view.go"
explorer := vui.NewDockTabset(
	vui.DockTab{ID: "files", Title: "资源管理器", Icon: "folder", Pinned: true},
	vui.DockTab{ID: "search", Title: "搜索", Icon: "search"},
)
explorer.ID = "explorer"

editor := vui.NewDockTabset(
	vui.DockTab{ID: "main.go", Title: "main.go", Icon: "code", Group: "workspace"},
	vui.DockTab{ID: "preview", Title: "预览", Icon: "eye", Group: "workspace"},
)
editor.ID = "editor"

terminal := vui.NewDockTabset(
	vui.DockTab{ID: "terminal", Title: "终端", Icon: "terminal"},
	vui.DockTab{ID: "problems", Title: "问题", Icon: "circle-alert"},
)
terminal.ID = "terminal"

layout := &vui.DockLayout{
	Root: vui.NewDockSplit(false, 22,
		explorer,
		vui.NewDockSplit(true, 72, editor, terminal),
	),
}
```

这棵树先把宽度按 22% / 78% 分成左右，再把右侧的高度按 72% / 28% 分成上下。拖动任意一条分隔线都会把新比例写回对应节点的 `Ratio`；双击分隔线回到默认值（百分比分栏是 50）。

编辑区和预览属于同一组，所以它们共享右侧上方的空间；把 `preview` 拖到下方，会新建一组或并入终端组，取决于落点。

### DockSplitUnit

百分比适合随窗口缩放的面板；侧边检查器、底部终端这类通常希望保持固定宽高。`SplitUnit` 决定 `Ratio` 的单位：

```go title="view.go"
mainArea := vui.NewDockTabset(vui.DockTab{ID: "main.go", Title: "main.go"})
inspector := vui.NewDockTabset(vui.DockTab{ID: "properties", Title: "属性"})
terminal := vui.NewDockTabset(vui.DockTab{ID: "terminal", Title: "终端"})

root := vui.NewDockSplit(false, 280, mainArea, inspector)
root.SplitUnit = vui.DockSplitFirst // Ratio 是左侧的 DIP 宽

bottom := vui.NewDockSplit(true, 180, mainArea, terminal)
bottom.SplitUnit = vui.DockSplitSecond // Ratio 是下侧的 DIP 高
```

| 取值 | `Ratio` 的含义 |
| --- | --- |
| `DockSplitPercent` | 第一个孩子的百分比；空值也按百分比处理，两侧同比缩放。 |
| `DockSplitFirst` | 第一个孩子的 DIP 宽或高；第二个拿走剩余空间。 |
| `DockSplitSecond` | 第二个孩子的 DIP 宽或高；第一个拿走剩余空间，适合右侧检查器或底部终端。 |

固定尺寸的一侧不会随窗口缩放；窗口太小、又碰到 `Limits` 时，实际尺寸会被限制。`Ratio` 为 0 或负数时按 `DockSplitFixedSize`（240）处理，双击分隔线也回到 240。

### DockLimits

四个边界都以 DIP 计，不管分栏用哪种单位：

```go title="view.go"
root.Limits = vui.DockLimits{
	FirstMin:  240, // 左侧至少 240
	FirstMax:  520, // 最多 520
	SecondMin: 320, // 编辑区至少 320
}
```

零表示该方向不限制。最小永远压过最大；两者冲突时按最小。拖动分隔线、方向键与窗口缩放都会被限制。布局 `Locked` 时不再绘制分隔线，限制也就不参与——面板按存储的比例排布。

## 签名

### DockNode

```go title="type" sig
type DockNode struct {
    Type      DockNodeType
    ID        string
    Vertical  bool
    Ratio     float32
    SplitUnit DockSplitUnit
    Limits    DockLimits
    Protected bool
    First     *DockNode
    Second    *DockNode
    Tabs      []DockTab
    Selected  int
}
```

### NewDockSplit

```go title="func" sig
func NewDockSplit(vertical bool, ratio float32, first, second *DockNode) *DockNode
```

### NewDockTabset

```go title="func" sig
func NewDockTabset(tabs ...DockTab) *DockNode
```

### DockNodeType

```go title="type" sig
type DockNodeType string
```

### DockSplitUnit

```go title="type" sig
type DockSplitUnit string
```

### DockLimits

```go title="type" sig
type DockLimits struct {
    FirstMin  float32
    FirstMax  float32
    SecondMin float32
    SecondMax float32
}
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Type | DockNodeType | `DockSplitNode` 或 `DockTabsetNode`；零值按“有孩子就是分栏，否则标签组”判断。 |
| ID | string | 标签组跨帧的身份，也让 `Maximized` 指到它；分栏没有自己的 ID。 |
| Vertical | bool | 分栏方向：`true` 为上下，`false` 为左右。 |
| Ratio | float32 | 由 `SplitUnit` 决定含义：默认是第一个孩子占的百分比，零或负数按 50；固定尺寸时是该侧的 DIP，零或负数按 `DockSplitFixedSize`。 |
| SplitUnit | DockSplitUnit | 分栏的计量单位：百分比，或第一侧/第二侧的固定 DIP。空值也按百分比处理。 |
| Limits | DockLimits | 两侧的最小/最大尺寸，单位 DIP；零表示该边界不限制。 |
| Protected | bool | 保护标签组：标签不能拖出，正文边缘不能拆分，不画关闭与弹出按钮；中央仍可接收其他标签。 |
| First / Second | *DockNode | 分栏的两个孩子，First 在左或上。 |
| Tabs | []DockTab | 标签组的标签。 |
| Selected | int | 标签组里被选中的下标。 |

### DockNodeType

| 取值 | 说明 |
| --- | --- |
| DockSplitNode | 沿轴把空间分给 First 与 Second，中间是可拖动的分隔线。 |
| DockTabsetNode | 标签条在上，选中标签的正文在下。 |

### DockSplitUnit

| 取值 | 说明 |
| --- | --- |
| `DockSplitPercent` | `Ratio` 是 First 的百分比；两侧随窗口同比缩放。空值也按此处理。 |
| `DockSplitFirst` | `Ratio` 是 First 的 DIP 宽/高；Second 拿走剩余空间。 |
| `DockSplitSecond` | `Ratio` 是 Second 的 DIP 宽/高；First 拿走剩余空间，适合右侧检查器或底部终端。 |

### DockLimits

| 字段 | 说明 |
| --- | --- |
| FirstMin / FirstMax | 第一个孩子的最小/最大 DIP 尺寸；零表示不限制。 |
| SecondMin / SecondMax | 第二个孩子的最小/最大 DIP 尺寸；零表示不限制。 |

## 行为与约束

### 树的形状

- 分栏只有两个孩子。想放三个面板，就套两层分栏。
- 分栏的一侧为 `nil` 时，绘制前会塌缩成另一个孩子；两侧都为空时，这个节点直接消失。
- 标签组没有孩子；分栏没有 `Tabs`。规范化会清掉标签组的孩子指针，分栏上的 `Tabs` 不参与绘制。
- 树的深度上限是 512 层。超过会被当成编程错误；`DockDecode` 把它变成返回值。

### 身份与持久化

只有标签组需要 `ID`。没有 ID 的标签组仍能正常显示，但：

- `DockMaximize` 不能点名它；点击最大化按钮时库会临时补一个 ID。
- 命名视角、命令式定位和存档后的稳定识别会弱一些。

标签组的 ID 与标签 ID 共享同一个命名空间，重复的非空 ID 是编程错误。分栏的 `Ratio`、`SplitUnit`、`Limits` 都会随布局一起保存。

### 保护与锁定

`Protected` 只作用于一个标签组：

- 组里的标签不能拖出。
- 其他标签落在该组正文边缘时不拆分；落在中央仍可并入。
- 不画关闭与弹出按钮，右键菜单也不提供会改布局的项。

整个布局的 `Locked` 更严格：所有分组都不能拖动、关闭、弹出、拆分、浮动、固定或最大化，分栏也没有分隔线。两者都只约束指针与键盘；调用方仍可显式改写树或调用 `DockRemoveTab`。

### 分隔线的操作

分隔线由 MyGo 的 `Split` 提供，因此拖动、方向键、焦点和读屏语义都是现成的。双击回到 `Reset` 值：百分比分栏是 50，固定尺寸分栏是 240。布局 `Locked` 时使用存储的比例直接排布，没有可拖动的分隔线。

### 排错速查

| 现象 | 原因 |
| --- | --- |
| 分栏只显示一半 | 另一侧节点为 `nil`，绘制前塌缩了。 |
| 面板宽度不随窗口变 | `SplitUnit` 是固定 DIP；改回百分比。 |
| 拖分隔线拖不动 | 布局 `Locked`；或窗口空间被 `Limits` 卡住。 |
| 最大化按钮不起作用 | 树里只有一个标签组；最大化需要至少两个组。 |
| 最大化命令找不到标签组 | 标签组没有 `ID`；需要稳定身份时显式设 `ID`。 |
