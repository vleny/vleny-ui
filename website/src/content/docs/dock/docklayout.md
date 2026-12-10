---
title: "DockLayout"
summary: "分栏树、边缘面板与浮窗的完整结构，以及存档、迁移、校验、克隆与删标签。"
entries:
  - "DockLayout"
  - "DockEdgeAlign"
  - "DockEncode"
  - "DockSchemaVersion"
  - "DockMigration"
  - "DockMigrations"
  - "DockDecode"
  - "DockValidate"
  - "DockClone"
  - "DockRemoveTab"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockLayout"
---

`DockLayout` 是 dock 的全部状态，也是需要保存的工作区数据。它不带运行时状态，可以直接用 `encoding/json` 序列化；库另外提供版本化的 `DockEncode` / `DockDecode`，负责校验、迁移和修复。分栏节点与标签的字段分别见 [`DockNode`](/components/dock/docknode/) 和 [`DockTab`](/components/dock/docktab/)。

## 用法

### DockLayout

一份布局由树、边缘面板、浮窗与最大化状态组成，都是普通值：

```go title="view.go"
layout := &vui.DockLayout{
	Root: vui.NewDockSplit(false, 24,
		vui.NewDockTabset(
			vui.DockTab{ID: "files", Title: "文件", Icon: "folder"},
		),
		vui.NewDockSplit(true, 70,
			vui.NewDockTabset(
				vui.DockTab{ID: "editor", Title: "main.go", Icon: "code"},
			),
			vui.NewDockTabset(
				vui.DockTab{ID: "terminal", Title: "终端", Icon: "terminal"},
			),
		),
	),
	Borders: []vui.DockBorder{{
		Edge: vui.DockLeft,
		Tabs: []vui.DockTab{{ID: "outline", Title: "大纲", Icon: "panel-right"}},
	}},
	Floating: []vui.DockFloat{{
		ID: "preview-window", X: 320, Y: 80, W: 420, H: 300,
		Tabs: []vui.DockTab{{ID: "preview", Title: "预览", Icon: "eye"}},
	}},
}
```

`Root` 是分栏树；`nil` 表示没有树，dock 仍然画边缘面板与浮窗。`Borders` 每边最多一个，内部还可以放多个工具分组。`Floating` 按绘制顺序排列，`AlwaysOnTop` 的浮窗总在普通浮窗之上。`Maximized` 存单独显示的宿主 ID：树里标签组的 ID、边缘工具分组的 ID 或浮窗 ID；空字符串表示不最大化。

`EdgeAlign` 决定四条边在拐角处谁让位：默认的 `DockEdgeAlignSide` 让左右面板通顶通底，上下面板夹在中间；`DockEdgeAlignBar` 反过来，让底部和顶部通左通右，适合长日志或宽面板；`DockEdgeAlignAuto` 按 dock 当前盒子的宽高自动选择，宽大于等于高时用侧栏通高，否则用横栏通宽。

布局指针要长期持有。拖放、菜单、键盘和命令都会改写它；传给 `Dock` 的应当是这个指针，而不是每帧新建的副本。

### DockEncode

保存布局，同时完成校验、规范化与版本号写入：

```go title="save.go"
func saveLayout(layout *vui.DockLayout) error {
	data, err := vui.DockEncode(layout)
	if err != nil {
		return err // 重复 ID、重复边、负版本号等
	}
	return os.WriteFile(app.layoutPath, data, 0o644)
}
```

`DockEncode` 写出的是 `DockClone` 后再规范化的结果，所以：

- 编码在副本上进行规范化，不会把规范化后的布局替换调用方持有的指针。
- 重复的非空 ID、同边两个 `DockBorder`、负版本号会返回错误，而不是写出读不回来的文档。边缘面板的 `Groups` 内层切片在克隆里仍与原件共享（见 `DockClone`），规范化可能写回分组比例或选中项。
- 输出总是 `DockSchemaVersion`；`Version == 0` 只出现在旧文档里。

### DockSchemaVersion

当前布局格式的版本号。`DockEncode` 写入它，`DockDecode` 把旧文档升到它：

```go title="type"
const DockSchemaVersion = 1
```

`Version` 为 `0` 的文档是“编号之前的旧形态”，形状与版本 1 相同，读取时按 1 处理。不要自己把 `Version` 改成更大的数；比当前新的文档会被拒绝。

### DockMigration

迁移函数把一份解码后的 JSON 对象从**它的版本**推进到下一个版本。它工作在 `DockLayout` 解码之前，所以新版本删掉的字段在这里仍然读得到：

```go title="type"
type DockMigration func(raw map[string]any) (map[string]any, error)
```

输入是 `map[string]any`，返回值也必须是 `map[string]any`；返回 `nil` 会报错。函数只处理“当前版本 → 当前版本 + 1”这一步，不需要一次跳到最新。

### DockMigrations

按源版本登记迁移步骤：

```go title="type"
type DockMigrations map[int]DockMigration
```

键是文档**保存时的版本**。`DockDecode` 从文档版本开始，逐步执行到 `DockSchemaVersion`：

```go title="migrate.go"
// 将来格式从 1 升到 2 时，登记键 1。
migrations := vui.DockMigrations{
	1: func(raw map[string]any) (map[string]any, error) {
		// 例如把旧的 "dock" 字段搬到 "root"。
		if old, ok := raw["dock"]; ok {
			raw["root"] = old
			delete(raw, "dock")
		}
		return raw, nil
	},
}
```

缺步骤会报错，旧文档不会只迁移一半就被读进来。文档已经是当前版本时，传 `nil` 即可。

### DockDecode

读取存档，按需迁移，然后校验并规范化：

```go title="load.go"
func loadLayout() *vui.DockLayout {
	data, err := os.ReadFile(app.layoutPath)
	if err == nil {
		if layout, err := vui.DockDecode(data, app.migrations); err == nil {
			return layout
		}
	}
	return defaultLayout()
}
```

实际的程序通常在读档失败时回退到默认布局：

```go title="load.go"
layout, err := vui.DockDecode(data, nil)
if err != nil {
	layout = defaultLayout()
}
app.layout = layout
app.layoutRevision.Update(func(n int) int { return n + 1 }) // 让 Dynamic 重建
```

`DockDecode` 会拒绝：JSON 损坏、版本比当前新、缺少迁移步骤、迁移返回错误或 `nil`、重复的非空 ID、同边两个 `DockBorder`。它也会修正能修正的值：节点类型、比例、选中下标、边缘面板尺寸、浮窗尺寸与坐标，并删掉没有标签的浮窗。

### DockValidate

只检查“真正画不出来”的问题，不修改布局：

```go title="func" sig
func DockValidate(l *DockLayout) error
```

报告的只有：

- `l` 为 `nil`；
- 版本号为负；
- 非空 ID 重复（标签、标签组、浮窗、边缘分组都算）；
- 同一条边有两个 `DockBorder`；
- 树深超过 512 层（通常是节点指向自己）。

选中下标越界、比例越界、尺寸为零这类可修复的值**不是**错误。`DockEncode`、`DockWorkspaceEncode` 都会先调用它；直接手写布局后想确认，也可以调用它。

### DockClone

深拷贝一份布局，用于命名视角、“重置为默认”或修改前的快照：

```go title="view.go"
defaultLayout := vui.DockClone(layout)

// 恢复默认：克隆再换指针，避免两份布局共享节点。
app.layout = vui.DockClone(defaultLayout)
app.layoutRevision.Update(func(n int) int { return n + 1 })
```

`nil` 克隆为 `nil`。树节点与树里的标签切片逐层复制；直接复制 `*layout` 做不到这一点，根节点和顶层切片仍然共享。注意：边缘面板的 `Groups` 内层切片目前仍与原件共享，带多个工具分组的快照需要手动重建，或只把克隆用于树。

### DockRemoveTab

从树、边缘面板或浮窗里删掉一个标签，返回是否找到：

```go title="view.go"
vui.Dock(layout, vui.DockProps{
	OnClose: func(tab vui.DockTab) {
		if app.ConfirmDiscard(tab) {
			vui.DockRemoveTab(layout, tab.ID)
		}
	},
})
```

规则：

- 标签组空了就离开树，父分栏把空间让给另一个孩子。
- 浮窗空了就离开布局。
- 边缘面板空了会保留，等待调用方重新放标签。
- 当前帧仍按删除前读到的标签列表继续画；下一次构建画缩短后的布局。
- 正在显示的 dock 会立即重画；没有 dock 显示时只改模型。

`DockRemoveTab` 是“接受关闭”时调用的函数，不是关闭按钮本身。库只通过 `OnClose` 报告意图。

## 签名

### DockLayout

```go title="type" sig
type DockLayout struct {
    Version   int
    Root      *DockNode
    EdgeAlign DockEdgeAlign
    Borders   []DockBorder
    Floating  []DockFloat
    Maximized string
}
```

### DockEdgeAlign

```go title="type" sig
type DockEdgeAlign string

const (
    DockEdgeAlignSide DockEdgeAlign = "side"
    DockEdgeAlignBar  DockEdgeAlign = "bar"
    DockEdgeAlignAuto DockEdgeAlign = "auto"
)
```

### DockEncode

```go title="func" sig
func DockEncode(l *DockLayout) ([]byte, error)
```

### DockSchemaVersion

```go title="const" sig
const DockSchemaVersion = 1
```

### DockMigration

```go title="type" sig
type DockMigration func(raw map[string]any) (map[string]any, error)
```

### DockMigrations

```go title="type" sig
type DockMigrations map[int]DockMigration
```

### DockDecode

```go title="func" sig
func DockDecode(data []byte, m DockMigrations) (*DockLayout, error)
```

### DockValidate

```go title="func" sig
func DockValidate(l *DockLayout) error
```

### DockClone

```go title="func" sig
func DockClone(l *DockLayout) *DockLayout
```

### DockRemoveTab

```go title="func" sig
func DockRemoveTab(l *DockLayout, id string) bool
```

## 参数

### DockLayout

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Version | int | 存档的 schema 版本。`0` 表示编号之前的旧形态，按当前版本读取；`DockEncode` 写 `DockSchemaVersion`。 |
| Root | *DockNode | 分栏与标签组的树；`nil` 时 dock 只画边缘与浮窗。 |
| EdgeAlign | DockEdgeAlign | 拐角让位规则：`DockEdgeAlignSide`（默认）让左右通高，`DockEdgeAlignBar` 让上下通宽，`DockEdgeAlignAuto` 按宽高自动选择。 |
| Borders | []DockBorder | 贴边的面板；每边最多一个。 |
| Floating | []DockFloat | 浮窗，按顺序画在树与边缘之上。 |
| Maximized | string | 单独显示的宿主 ID：标签组、边缘工具分组或浮窗；空字符串表示不最大化。 |

### DockMigrations

| 键 | 值 | 说明 |
| --- | --- | --- |
| 源版本 | DockMigration | 把文档推进到下一个版本的一步；从文档版本开始按序执行。 |

### DockRemoveTab

| 参数 | 说明 |
| --- | --- |
| `l` | 要修改的布局；`nil` 或空 ID 返回 `false`。 |
| `id` | 标签的稳定 ID；空 ID 不匹配任何标签。 |
| 返回值 | 是否找到并删除了这个标签。 |

## 行为与约束

### 谁拥有布局

库不保存布局副本。`Dock` 收到指针后直接读写调用方给的结构；拖动标签、开合面板、移动浮窗都会落在同一个指针上。因此：

- 不要每帧新建 `DockLayout`，否则上一帧的改动会丢。
- 不要在视图的普通 `if` / `for` 里根据信号替换布局指针；视图只运行一次。换指针后必须用 `ui.Dynamic` 重建；`DockShow` 这类命令只对仍在显示同一个指针的 dock 触发重画。
- 需要快照时用 `DockClone`，不要浅拷贝结构体。

### 版本与迁移

| 情况 | 结果 |
| --- | --- |
| `Version == 0` | 按版本 1 读取，不需要迁移。 |
| `Version == DockSchemaVersion` | 直接解码。 |
| `Version < DockSchemaVersion` | 从该版本开始逐步执行 `DockMigrations`；缺步骤报错。 |
| `Version > DockSchemaVersion` | 拒绝，提示文档比库新。 |
| 版本不是非负整数 | 拒绝。 |

迁移步骤拿到的是原始 JSON 对象，可以读、改、删字段。执行完所有步骤后才解码成 `DockLayout`，再做 `DockValidate` 与规范化。

### 校验与修复

| 值 | 处理 |
| --- | --- |
| 空的 `DockNode.Type` | 有孩子按分栏、没有孩子按标签组。 |
| `Ratio` 为 0、负数或大于 100（百分比） | 改成 50。 |
| 固定尺寸的 `Ratio <= 0` | 改成 `DockSplitFixedSize`（240）。 |
| 未知的 `SplitUnit` | 按百分比，比例越界改成 50。 |
| 未知的 `EdgeAlign` | 改成零值（`DockEdgeAlignSide`）。 |
| 未知的 `DockBorder.Rail` | 改成零值（`DockRailOuter`，贴 dock 边缘）。 |
| `Selected` 越界 | 夹到合法下标；没有标签时为 0。 |
| `DockBorder.Size <= 0` | 改成 `DockBorderSize`（240）。 |
| `DockBorder.Edge` 不是 right/top/bottom | 按 left。 |
| `DockBorderGroup.Ratio` 小于 0 或大于 100 | 改成 0（按打开组数均分的权重参与分配）。 |
| 空 `DockFloat.ID` | 自动补一个稳定 ID。 |
| `DockFloat.W/H <= 0` | 改成默认宽高。 |
| `DockFloat.X/Y < 0` | 改成 0。 |
| 没有标签的 `DockFloat` | 从布局里删掉。 |
| 空分栏的一侧为 `nil` | 分栏塌缩成另一个孩子。 |
| `Maximized` 指向不存在的宿主 | 清空；树标签组、边缘分组与浮窗按 ID 一起找。 |
| 重复的非空 ID、同边两个边缘面板、过深的树 | 错误；`Dock` 会 panic，`DockDecode` / `DockValidate` 返回错误。 |
| 负版本号 | `DockEncode` / `DockValidate` / `DockDecode` 返回错误；`Dock` 不检查 `Version`，不会因此 panic。 |

`DockEncode` 写出的是规范化后的克隆，所以“读进来再写出去”通常得到稳定的文档；不要依赖内存里零值的原始写法。

### 边缘对齐

四条边在拐角处不能同时占满，`EdgeAlign` 决定谁通到底：

| 值 | 左右面板 | 上下面板 | 适合 |
| --- | --- | --- | --- |
| `DockEdgeAlignSide`（零值） | 通顶通底 | 从左右面板之间穿过 | 宽屏，侧栏常驻 |
| `DockEdgeAlignBar` | 从上下栏之间穿过 | 通左通右 | 长日志、宽底栏，需要整行宽度 |
| `DockEdgeAlignAuto` | 盒宽 ≥ 盒高时通顶通底 | 盒宽 < 盒高时通左通右 | 窗口尺寸不固定，宽屏优先 |

覆盖（`Overlay`）面板的尺寸仍由 `Size` 决定，位置跟着它所属的边，不受 `EdgeAlign` 影响。`EdgeAlign` 只改拐角归属，不改变轨道贴边、面板在轨道内侧的规则。

### 空布局与空标签组

- `Root == nil` 时，dock 画其余部分，并给空白区域一个可以接住拖放的落点；`Empty` 槽位也可以在空白区域里创建第一组标签。
- 一个没有标签的标签组仍然有标签条和 `Empty` 槽位；标签组不会因为构建而自动消失，删除要经过 `DockRemoveTab` 或拖走最后一个标签。
- 空边缘面板保留一条空轨道，仍占轨道宽度或高度（左右 32 DIP，上下 28 DIP），但不展开面板。

### 删除标签后的状态

`DockRemoveTab` 会保留其余标签的选中状态；如果删除的是选中项，选择会落到后面的标签，没有后面的就落到前面的。分栏因此变空时，父分栏被另一个孩子替换；树空了，`Root` 变成 `nil`，`Maximized` 一并清空。

浮窗删除最后一个标签后立即离开布局。边缘面板删除最后一个标签后仍然存在，只是不显示；再次给它标签即可重新出现。

### 排错速查

| 现象 | 原因 |
| --- | --- |
| `DockDecode` 报 “no migration from version” | 文档版本旧，但没有在 `DockMigrations` 里登记对应步骤。 |
| `DockDecode` 报 “newer than” | 文档来自更新版本的库；不要强行降级读取。 |
| 保存后再读，零值变了 | `DockEncode` 写的是规范化后的克隆，这是预期行为。 |
| “重置为默认”后两处布局互相影响 | 用了浅拷贝；用 `DockClone`。 |
| 读回布局但界面没更新 | 换了指针但没有重建视图；放进 `Dynamic` 或调用命令函数。 |
