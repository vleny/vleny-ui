---
title: "DockWorkspace"
summary: "多窗口工作区存档：把每个窗口的布局与窗口框存成一份版本化文档，换屏幕后把窗口拉回可见区域。"
entries:
  - "DockWorkspace"
  - "DockWindow"
  - "DockScreen"
  - "DockWorkspaceVersion"
  - "DockWorkspaceEncode"
  - "DockWorkspaceDecode"
  - "DockRecoverWorkspace"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock_workspace.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockWorkspace"
---

多窗口应用通常每个窗口各有一份 `DockLayout`。如果分别保存，窗口与布局的对应关系、窗口位置和屏幕变化都要自己拼起来。`DockWorkspace` 把“窗口 ID、窗口框、该窗口的布局”放进一份版本化文档，一次存、一次读；`DockRecoverWorkspace` 在启动时用当前屏幕列表把跑到屏幕外的窗口拉回来。

## 用法

### DockWorkspace

一份工作区就是一组窗口：

```go title="workspace.go"
ws := &vui.DockWorkspace{
	Windows: []vui.DockWindow{
		{ID: "main", X: 0, Y: 0, W: 1280, H: 800, Layout: mainLayout},
		{ID: "tools", X: 1280, Y: 0, W: 640, H: 500, Layout: toolsLayout},
	},
}
```

`Version` 由编码函数写入，平时留 0 即可。`Windows` 的顺序就是保存时的顺序；库不创建窗口，也不负责把窗口摆到屏幕上，它只读写这份文档。

一个程序通常只保存一份工作区，而不是每个窗口再单独保存一份 `DockLayout`。否则两份数据会漂移，恢复时也无法判断哪个窗口该用哪份布局。

### DockWindow

每个窗口记录自己的身份、屏幕盒子和布局：

```go title="type"
type DockWindow struct {
	ID     string
	Layout *DockLayout
	X, Y, W, H float32
	Scale  float32
}
```

- `ID` 在重启后把布局送回同一个窗口；同一个工作区里不能重复。窗口没有停靠区时 `Layout` 留 `nil`。
- `X` / `Y` / `W` / `H` 是窗口在屏幕坐标里的位置与大小，单位为 DIP，按应用的窗口系统报告的值填写。
- `Scale` 是保存时窗口所在屏幕的 DPI 缩放比，例如 1.5；零表示未知。恢复落在另一块缩放比的屏幕上时用它保持窗口的物理大小。
- 窗口 ID 是空字符串时不会参与重复检查，但恢复时也没有稳定身份；需要布局跟着窗口走时，给每个窗口一个固定 ID。

### DockScreen

启动恢复时，把当前屏幕列表传给库：

```go title="type"
type DockScreen struct {
	X, Y, W, H float32
	Scale      float32
}
```

`screens` 的每一项是一块屏幕在屏幕坐标里的盒子，单位为 DIP；`Scale` 是该屏的 DPI 缩放比，零按 1 读。多显示器可以有负坐标；库只做矩形相交计算，不关心主屏是谁。

屏幕列表由应用的窗口系统提供，库不枚举显示器。启动时取一次；系统报告显示器变化时可以再取一次并重新恢复。

### 保存工作区

保存时，为每个窗口准备当前的 `DockLayout`，用窗口系统给出的位置与大小填 `DockWindow`，再编码写入文件；写入失败时保留旧文件。

```go title="save.go"
func saveWorkspace(windows []*appWindow) error {
	ws := &vui.DockWorkspace{}
	for _, win := range windows {
		x, y, w, h := win.Frame() // 应用的窗口系统，单位 DIP
		ws.Windows = append(ws.Windows, vui.DockWindow{
			ID:     win.ID,
			Layout: win.DockLayout,
			X: x, Y: y, W: w, H: h,
		})
	}
	data, err := vui.DockWorkspaceEncode(ws)
	if err != nil {
		return err
	}
	return os.WriteFile(app.workspacePath, data, 0o644)
}
```

### DockWorkspaceEncode

编码会逐窗口校验布局，并写出当前工作区版本：

- 非空窗口 ID 重复是错误。
- 某个窗口的布局有错（重复 ID、同边两个边缘面板、负版本、树过深）时返回错误，不写出读不回来的文档。
- 每个非空布局都会被复制、规范化，并写成 `DockSchemaVersion`；`Groups` 的共享细节同 `DockClone`。
- 空布局保持 `nil`。

```go title="func" sig
func DockWorkspaceEncode(w *DockWorkspace) ([]byte, error)
```

### DockWorkspaceDecode

读取工作区，并把每个窗口的布局交给 `DockDecode`：

```go title="load.go"
func loadWorkspace() (*vui.DockWorkspace, error) {
	data, err := os.ReadFile(app.workspacePath)
	if err != nil {
		return nil, err
	}
	return vui.DockWorkspaceDecode(data, app.layoutMigrations)
}
```

- 文档版本比当前工作区版本新时拒绝，避免用旧程序读坏新格式。
- 版本 0 的旧文档可以读；工作区自身的格式没有单独的迁移钩子。
- 每个窗口的布局按 `DockDecode` 的规则迁移；`m` 就是传给它的 `DockMigrations`，用于旧布局。
- 非空窗口 ID 重复、布局损坏、JSON 损坏都会返回错误。
- 返回新的 `DockWorkspace` 与新的布局指针；把它们交给窗口，而不是继续用旧指针。

```go title="func" sig
func DockWorkspaceDecode(data []byte, m DockMigrations) (*DockWorkspace, error)
```

### DockWorkspaceVersion

```go title="type"
const DockWorkspaceVersion = 1
```

这是**工作区文档**的版本，与 `DockSchemaVersion`（每个窗口内部布局的版本）互相独立。编码写入 `DockWorkspaceVersion`，读取时拒绝比它新的文档；版本 0 按当前格式读取。

### DockRecoverWorkspace

启动时用当前屏幕列表修正窗口框：

```go title="startup.go"
ws, err := vui.DockWorkspaceDecode(data, migrations)
if err != nil {
	ws = defaultWorkspace()
}
if vui.DockRecoverWorkspace(ws, app.Screens()) {
	// 位置被修正过；可以马上保存，避免下次再修正。
	app.MarkWorkspaceDirty()
}
for _, win := range ws.Windows {
	app.OpenWindow(win.ID, win.X, win.Y, win.W, win.H, win.Layout)
}
```

规则：

| 情况 | 处理 |
| --- | --- |
| 窗口与所有屏幕都不相交 | 放到第一块屏幕左上角内侧 40 DIP，并保证完整落在屏幕内。 |
| 窗口与某块屏幕相交 | 以相交面积最大的屏幕为准，把它夹回该屏幕内。 |
| 窗口的 `Scale` 与所在屏不同 | 按 `旧Scale / 新Scale` 缩放 `W` / `H`，保持物理大小，再夹位置；旧 `Scale` 为零时只记录新屏的缩放比。 |
| 窗口比所在屏幕大 | 先缩到屏幕大小，再夹位置。 |
| `W` 或 `H` 小于等于 0 | 跳过，不猜尺寸。 |
| 屏幕列表为空 | 什么都不做，返回 `false`。 |

只要它移动或缩放了任意一个窗口，就返回 `true`；可以用这个结果决定是否立即重新保存。它只改窗口框，不改布局内部状态。

```go title="func" sig
func DockRecoverWorkspace(w *DockWorkspace, screens []DockScreen) bool
```

### 保存与恢复示例

```go title="workspace.go"
// 退出时
ws := &vui.DockWorkspace{}
for _, w := range app.Windows() {
	ws.Windows = append(ws.Windows, vui.DockWindow{
		ID: w.ID, Layout: w.DockLayout,
		X: w.X, Y: w.Y, W: w.W, H: w.H, Scale: w.Scale,
	})
}
data, err := vui.DockWorkspaceEncode(ws)
if err == nil {
	_ = os.WriteFile(path, data, 0o644)
}

// 启动时
ws, err = vui.DockWorkspaceDecode(data, nil)
if err == nil {
	vui.DockRecoverWorkspace(ws, screens)
	for _, win := range ws.Windows {
		app.OpenWindow(win.ID, win.X, win.Y, win.W, win.H, win.Layout)
	}
}
```

## 签名

### DockWorkspace

```go title="type" sig
type DockWorkspace struct {
    Version int
    Windows []DockWindow
}
```

### DockWindow

```go title="type" sig
type DockWindow struct {
    ID     string
    Layout *DockLayout
    X, Y, W, H float32
}
```

### DockScreen

```go title="type" sig
type DockScreen struct {
    X, Y, W, H float32
}
```

### DockWorkspaceVersion

```go title="const" sig
const DockWorkspaceVersion = 1
```

### DockWorkspaceEncode

```go title="func" sig
func DockWorkspaceEncode(w *DockWorkspace) ([]byte, error)
```

### DockWorkspaceDecode

```go title="func" sig
func DockWorkspaceDecode(data []byte, m DockMigrations) (*DockWorkspace, error)
```

### DockRecoverWorkspace

```go title="func" sig
func DockRecoverWorkspace(w *DockWorkspace, screens []DockScreen) bool
```

## 参数

### DockWindow

| 字段 | 说明 |
| --- | --- |
| ID | 窗口在工作区里的名字，重启后布局据此回到同一个窗口；同一个工作区里非空 ID 不能重复。 |
| Layout | 该窗口的停靠布局；没有停靠区的窗口留 `nil`。 |
| X / Y / W / H | 窗口在屏幕坐标里的位置与大小，单位为 DIP。 |

### DockScreen

| 字段 | 说明 |
| --- | --- |
| X / Y / W / H | 一块屏幕在屏幕坐标里的位置与大小，单位为 DIP；可以是负坐标。 |

## 行为与约束

### 谁拥有窗口

库只读写工作区文档，不创建窗口、不移动窗口、不持有业务状态。窗口的位置来自应用的窗口系统，恢复后的结果还要由应用真正应用到窗口上。

同样，布局里的标签正文仍由各窗口自己的 `Dock` 与 `DockProps.Content` 画出；工作区只搬布局，不搬正文状态。

### 保存什么，不保存什么

| 数据 | 是否在工作区里 |
| --- | --- |
| 每个窗口的 `DockLayout` | 是。 |
| 窗口的屏幕位置与大小 | 是。 |
| 窗口 ID | 是。 |
| 标签正文、滚动、光标、撤销历史 | 否；程序自己保存。 |
| 主题、缩放比例、窗口装饰 | 否。 |

### 版本与迁移

- 工作区版本和工作区里的布局版本是两层：外层管窗口清单，内层管每份布局。
- 读取时外层版本过新直接拒绝；内层每个布局通过 `DockDecode` 迁移，缺步骤会报错。
- 编码会规范化每个布局，所以读回来再写出去通常得到稳定文档。
- 工作区没有自己的按版本迁移函数；如果只是布局格式变化，把步骤放进传给 `DockWorkspaceDecode` 的 `DockMigrations`。

### 屏幕变化

`DockRecoverWorkspace` 只处理两类问题：窗口完全不在任何屏幕上，以及窗口框超出所在屏幕。它不会重新排列窗口，也不会避免窗口之间重叠。

如果希望“恢复后立即保存修正结果”，检查返回值：

```go title="startup.go"
changed := vui.DockRecoverWorkspace(ws, screens)
if changed {
	app.SaveWorkspaceSoon()
}
```

这样下次启动时不会再次修正同一组窗口。显示器拔掉后窗口回到第一块屏幕左上角内侧 40 DIP，通常足够让用户看见并拖动。

### 排错速查

| 现象 | 原因 |
| --- | --- |
| 布局回到了错误的窗口 | 窗口 ID 为空或不稳定；用持久化 ID。 |
| 保存报重复窗口 ID | 两个 `DockWindow` 用了同一个非空 ID。 |
| 读取报 “newer than” | 工作区来自更新版本的程序；不要强行降级读取。 |
| 读取报布局错误 | 某个窗口的布局重复 ID、同边两个边缘面板或树过深；先修布局。 |
| 启动后窗口不见了 | 没有调用 `DockRecoverWorkspace`，或屏幕列表为空；也可能窗口尺寸小于等于 0。 |
| 窗口被拉到了别的屏幕 | 它与原屏幕不再相交，或相交面积最大的屏幕变了；这是恢复规则。 |
| 修改了布局但存档没变 | 退出前没有重新编码工作区，或改的是已经替换掉的旧布局指针。 |
