---
title: "DockBorder"
summary: "贴边工具面板：收起时只留轨道，同一侧可叠放多个分组，可挤压布局或覆盖在上面。"
entries:
  - "DockBorder"
  - "DockBorderGroup"
  - "DockEdge"
  - "DockRailPlace"
  - "DockBorderSize"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockBorder"
---

`DockBorder` 是贴着布局某一边的工具区：常驻的按钮轨道加可开合的面板。它适合放“按需出现、收起后只占一条边”的内容，例如源代码管理、扩展、大纲或属性检查器。

## 用法

### DockBorder

一条边、一个工具分组：

```go title="view.go"
layout.Borders = []vui.DockBorder{{
	Edge: vui.DockLeft,
	Size: 260,
	Open: false,
	Tabs: []vui.DockTab{
		{ID: "git", Title: "源代码管理", Icon: "git-branch"},
	},
}}
```

结果：dock 左边缘有一条 32 DIP 宽的轨道；点击轨道上的按钮展开 260 DIP 宽的面板，再点一次收起。`Open` 是当前展开状态：布局用它初始化，按钮、命令和自动收起会改写它。

轨道默认贴在 dock 边缘、面板在轨道内侧；左右边可以用 `Rail` 把轨道移到侧栏内部的面板上方或下方。拐角处谁占满由 `DockLayout.EdgeAlign` 决定：默认左右面板通高、上下面板夹在中间；设成 `DockEdgeAlignBar` 则相反。

`Size` 为 0 时取 `DockBorderSize`（240）。展开后拖动面板与布局之间的分隔线，会把新宽度或高度写回 `Size`；拖动不会小于 48 DIP。只有非 `Overlay` 的边有这条分隔线；覆盖面板没有分隔线，尺寸由 `Size` 决定。

### 按视图记忆尺寸

默认一条边只有一个深度，切换视图后沿用上一个视图的宽度。`RememberSizes` 让每个视图记住自己上次的深度：

```go title="view.go"
layout.Borders = []vui.DockBorder{{
	Edge: vui.DockLeft, Size: 260, Open: true, RememberSizes: true,
	Tabs: []vui.DockTab{
		{ID: "files", Title: "文件"},
		{ID: "diff", Title: "Git Diff"},
	},
}}
```

把“文件”拖到 200 DIP，“Git Diff”拖到 520 DIP，之后来回切换会各自恢复。记忆写在 `ViewSizes`，按标签 ID 保存，随布局一起存档；没有 ID 的标签不记忆。只展开一个分组时生效；同边叠放多个分组时它们共享一个深度。

### 收起与自动收起

- `Open: false` 时只留轨道，不展开面板；轨道仍占 32 DIP（左右）或 28 DIP（上下）。
- `AutoHide: true` 时，指针离开覆盖面板后，所有打开的分组一起收起；它用于 `Overlay` 边，挤压布局的边没有可收起的浮出层。
- `Overlay: true` 时，面板覆盖在布局上，不挤压布局；用轨道点击时，一次只展开一个分组。
- `AutoHide` 与 `Overlay` 可以一起用：由轨道按钮打开，指针离开后自动收起。

```go title="view.go"
layout.Borders = append(layout.Borders, vui.DockBorder{
	Edge: vui.DockRight, Size: 240,
	Open: true, Overlay: true, AutoHide: true,
	Tabs: []vui.DockTab{
		{ID: "outline", Title: "大纲", Icon: "panel-right"},
	},
})
```

指针从轨道移入覆盖面板时，面板的进入会取消收起；离开面板后，收起在指针移动结束时发生，不是按下瞬间。

### DockBorderGroup

同一条边可以叠放多个工具分组。轨道按顺序列出所有分组，打开的面板沿边叠放，中间有可拖动的分隔条：

```go title="view.go"
layout.Borders = []vui.DockBorder{{
	Edge: vui.DockLeft,
	Size: 280,
	Groups: []vui.DockBorderGroup{
		{
			ID: "changes", Open: true, Ratio: 60,
			Tabs: []vui.DockTab{
				{ID: "git", Title: "源代码管理", Icon: "git-branch"},
			},
		},
		{
			ID: "extensions", Open: true, Ratio: 40,
			Tabs: []vui.DockTab{
				{ID: "ext", Title: "扩展", Icon: "puzzle"},
			},
		},
	},
}}
```

- `Groups` 的顺序就是轨道的顺序，也是面板从上到下（或从左到右）的叠放顺序。
- 打开的分组分享这条边给面板的空间。`Ratio` 是它在这部分空间里的百分比；为 0、负数或大于 100 时，按“打开组数均分”的权重参与分配。
- 拖动分组之间的分隔条会把新比例写回 `Ratio`。原本没有比例的分组会先被写上当前实际份额，再跟随拖动，这样拖动的结果和看到的一致。
- 每个分组有自己的 `ID`、`Selected` 与 `Open`。`ID` 让命令和焦点在重建后仍找得到它；没有 ID 时按位置命名。
- 关闭其中一个分组的轨道按钮只收起这个分组，其他分组保持不变。

旧布局没有 `Groups`，使用边自己的 `Tabs` / `Selected` / `Open`，会被当作一个分组。两种写法不要混用：`Groups` 非空时以它为准，旧的 `Tabs` 被忽略；旧文档不需要迁移。

### DockEdge

| 取值 | 说明 |
| --- | --- |
| `DockLeft` | 左边；空值也按左处理。 |
| `DockRight` | 右边。 |
| `DockTop` | 上边。 |
| `DockBottom` | 下边。 |

`Edge` 不是 right/top/bottom 时按 left 处理。每一边最多一个 `DockBorder`；同边出现第二个是编程错误，会 panic。

上下边的面板高度使用 `Size`，轨道是横向的按钮条；左右边的面板宽度使用 `Size`，轨道是纵向的按钮列。横向轨道上的按钮带标题，纵向轨道只显示图标，用 tooltip 显示标题。

### DockBorderSize

```go title="type"
const DockBorderSize float32 = 240
```

`DockBorder.Size` 为 0 时使用它。`Size` 是面板的宽或高，不含轨道；轨道本身固定 32 DIP（左右边）或 28 DIP（上下边）。拖动分隔线时不会小于 48 DIP，避免面板被拖到不可用。

## 签名

### DockBorder

```go title="type" sig
type DockBorder struct {
    Edge          DockEdge
    Size          float32
    Groups        []DockBorderGroup
    Tabs          []DockTab
    Selected      int
    Open          bool
    AutoHide      bool
    Overlay       bool
    RememberSizes bool
    ViewSizes     map[string]float32
    HideRail      bool
    Rail          DockRailPlace
}
```

### DockBorderGroup

```go title="type" sig
type DockBorderGroup struct {
    ID       string
    Tabs     []DockTab
    Selected int
    Open     bool
    Ratio    float32
}
```

### DockEdge

```go title="type" sig
type DockEdge string
```

### DockRailPlace

```go title="type" sig
type DockRailPlace string

const (
    DockRailOuter  DockRailPlace = ""
    DockRailTop    DockRailPlace = "top"
    DockRailBottom DockRailPlace = "bottom"
)
```

## 参数

### DockBorder

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Edge | DockEdge | 停靠的边；空值也按 `DockLeft` 处理。 |
| Size | float32 | 打开时面板的宽或高；零取 `DockBorderSize`（240）。 |
| Groups | []DockBorderGroup | 边上的工具分组；打开的分组沿边叠放，`Ratio` 为零或负数时按打开组数均分的权重参与分配。 |
| Tabs / Selected / Open | []DockTab / int / bool | 旧版布局的单分组字段；没有 `Groups` 时作为一个分组使用。 |
| AutoHide | bool | 覆盖面板在指针离开时自动收回所有分组；用于 `Overlay` 边。 |
| Overlay | bool | 正文覆盖布局，而不是挤压布局。 |
| RememberSizes | bool | 按视图记住各自的深度；只在一个分组展开时生效。 |
| ViewSizes | map[string]float32 | 各视图上次的深度，按标签 ID 保存；`RememberSizes` 关闭时保留但不使用。 |
| HideRail | bool | 隐藏轨道，适合由应用自己的活动栏打开工具窗；面板与命令照常可用。 |
| Rail | DockRailPlace | 左右边的轨道位置：`DockRailOuter`（默认，贴 dock 边缘）、`DockRailTop` 或 `DockRailBottom`（放在侧栏内部面板的上/下方）。 |

### DockBorderGroup

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| ID | string | 分组跨帧的身份，也让命令找得到它；没有 ID 时按位置命名。 |
| Tabs | []DockTab | 分组里的标签。 |
| Selected | int | 被选中的标签下标。 |
| Open | bool | 是否展开这个分组的面板。 |
| Ratio | float32 | 在打开分组分享的空间里占的百分比；0、负数或大于 100 按“打开组数均分”的权重参与分配。 |

### DockEdge

| 取值 | 说明 |
| --- | --- |
| DockLeft | 左边；空值也按左处理。 |
| DockRight | 右边。 |
| DockTop | 上边。 |
| DockBottom | 下边。 |

### DockRailPlace

| 取值 | 说明 |
| --- | --- |
| DockRailOuter | 默认；轨道贴在 dock 边缘。 |
| DockRailTop | 左右边的轨道横放在侧栏内部、面板上方。 |
| DockRailBottom | 左右边的轨道横放在侧栏内部、面板下方。 |

## 行为与约束

### 轨道位置

`Rail` 只对左右边生效：`DockRailTop` / `DockRailBottom` 把按钮条横放在侧栏内部，面板占满侧栏宽度，分隔线仍然调整整条侧栏的深度。上下面板的轨道本来就在 dock 边缘，`Rail` 被忽略；`Overlay` 边与收起状态也保持贴边轨道。取其他值时按 `DockRailOuter` 处理。

### 隐藏轨道

`HideRail` 为真时这条边不画按钮轨道，也不占轨道的宽度或高度。开放的面板照常显示，`DockOpenBorder`、`DockShow` 与 `DockMaximize` 仍能打开、选中与最大化这条边的分组；没有应用自己的入口时，用户无法从边上重新打开收起的分组。

### 显示与占位

- 没有标签的边保留一条空轨道，按默认密度仍占 32 DIP（左右）或 28 DIP（上下），但不展开面板；重新给它标签后出现按钮。`DockProps.Compact` 时轨道收窄到 28/24 DIP。
- 有标签但全部收起时，只占轨道的宽度或高度。
- 打开的分组面板占据 `Size`；`Overlay` 为真时改为覆盖，不占布局空间。
- 覆盖面板画在布局之上，与其他浮层一样有阴影；它的层级在浮窗之下。
- 上边和下边的面板只延伸到左右面板之间；左右面板先占位。

### 开合规则

| 操作 | 结果 |
| --- | --- |
| 点击轨道上未打开的标签 | 选中它、展开所在分组；`Overlay` 边同时收起其他分组。 |
| 点击轨道上已打开的标签 | 收起所在分组；其他分组不受影响。 |
| 指针离开 `AutoHide` 覆盖面板 | 所有打开的分组一起收起。 |
| `DockShow` 指向边栏标签 | 选中并展开；`Overlay` 边只留下这个分组。 |
| `DockOpenBorder` | 一次开合这条边的所有分组。 |
| 关闭活动分组 | 活动宿主回退到前一个宿主。 |

### 最大化

标签右键菜单里的最大化把整个工具分组移到工作区单独显示：面板离开边缘，轨道保留，分组里的其他标签在自己的标签条上切换。关闭的分组会先展开。再次触发菜单里的还原或调用 `DockRestore`，会回到原来的 `Open`、`Size` 与叠放顺序。

`DockMaximize` 也可以按分组 `ID` 触发；分组没有 ID 时，右键菜单会为它生成一个。

### 拖放

边缘面板是完整的拖放宿主：

- 标签可以拖出到树、另一个边缘面板或浮窗；拖到 dock 之外会变成浮窗。
- 拖到轨道上并入**第一个分组**；拖到某个分组的面板上并入**那个分组**。
- `DockMove` 的 `DockDropTarget{Border: b}` 也并入第一个分组，放在标签条末尾。
- 整个布局 `Locked` 时不能拖动、关闭、弹出或接收落点，但轨道仍可开合面板。

### 正文与保活

与标签组一样，边缘面板只构建当前选中标签的正文。关闭分组时：

- 默认正文被丢弃，重新打开会重建。
- 标签带 `KeepAlive` 时正文保持构建但隐藏，重新打开不重建。

同一个分组里切换标签的行为与普通标签组一致，见 [`DockTab`](/components/dock/docktab/#保活的范围)。

### 尺寸写回

- 拖动面板与布局之间的分隔线写回 `DockBorder.Size`。
- `RememberSizes` 为真且只展开一个分组时，同一次拖动还把深度写进当前视图的 `ViewSizes`。
- 拖动同边分组之间的分隔条写回 `DockBorderGroup.Ratio`。
- 两种拖动都会触发 `OnChange`，可以直接标记待保存。

### 排错速查

| 现象 | 原因 |
| --- | --- |
| 边缘只剩一条空轨道 | 边上没有标签；空边保留轨道，但不展开面板。 |
| 只看到轨道，没有面板 | 所有分组都 `Open: false`；点击轨道按钮展开。 |
| 同一侧只显示一个分组 | `Overlay` 边用轨道点击时一次只展开一个；命令 `DockOpenBorder` 会同时开合。 |
| 面板盖住了编辑区 | `Overlay: true` 的预期行为；需要挤压布局时关掉它。 |
| 面板一移开就收起 | `AutoHide: true` 的预期行为。 |
| 拖动标签进不了边栏 | 布局 `Locked`，或 `DropAllowed` 拒绝。 |
| 旧布局的分组信息丢了 | 同时写了 `Groups` 和旧的 `Tabs`；`Groups` 优先。 |
