---
title: "DockFloat"
summary: "dock 盒子里的小窗口：位置、尺寸、拖动、缩放、层级与始终置顶。"
entries:
  - "DockFloat"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockFloat"
---

`DockFloat` 是 dock 内部的一个浮动标签组：有自己的标题栏、标签条和正文，浮在分栏树与边缘面板之上。它不会离开 dock 的盒子，因此适合“临时放一下、随时拖回分组”的内容。

## 用法

### DockFloat

在布局里直接放一个浮窗：

```go title="view.go"
layout.Floating = append(layout.Floating, vui.DockFloat{
	ID:   "preview-window",
	X:    320, Y: 80,
	W:    420, H: 300,
	Tabs: []vui.DockTab{
		{ID: "preview", Title: "预览", Icon: "eye"},
	},
})
```

`X` / `Y` 是左上角相对 **dock 左上角**的 DIP 坐标，不是窗口坐标；`W` / `H` 是浮窗尺寸。浮窗的正文、标签条、关闭与弹出行为都和其他宿主一致。

创建浮窗有三条路：

| 来源 | 结果 |
| --- | --- |
| 布局里写 `DockFloat` | 启动时直接出现，位置尺寸按字段。 |
| 把标签拖到 dock 盒子之外 | 新浮窗出现在指针附近；从标签右键菜单选“浮动”则按级联位置摆放。 |
| `DockShow` 指向浮窗里的标签 | 选中标签并把浮窗提到同层最前。 |

打开 `CrossWindow` 后，系统接管跨窗口拖动；拖到 dock 外不再生成浮窗。拖出窗口后要成为独立窗口，设 `DockProps.OnTearOff`；只想在 dock 内浮动时，从标签右键菜单进入。

### 坐标、尺寸与裁剪

- `X` / `Y` 为负时按 0 处理。绘制前库会把左上角夹回 dock 盒子内，并把夹过的值写回 `X` / `Y`；`W` / `H` 不改。
- `W` / `H` 为 0 或负数时取默认尺寸（360 × 260）。
- dock 比浮窗小时，绘制尺寸按 dock 宽高封顶，内容被裁剪；库**不会**改写模型里的 `W` / `H`。拖动标题栏时按可见盒子限制位置，缩放手柄也按可见边缘计算，所以窄窗口里仍能缩放。
- 从拖动新建的浮窗会按 dock 的当前大小夹一次尺寸；布局里已有的浮窗保留调用方写入的尺寸。

```go title="view.go"
// 让浮窗占满 dock 的右下角区域；dock 变小时仍然保留这个尺寸。
layout.Floating = append(layout.Floating, vui.DockFloat{
	ID: "inspector", X: 620, Y: 40, W: 360, H: 420,
	Tabs: []vui.DockTab{{ID: "properties", Title: "属性", Icon: "sliders-horizontal"}},
})
```

### 移动与缩放

- **移动**：按住标题栏的空白处拖动。按在标签或操作按钮上不会移动窗口，那些位置留给标签自身。
- **缩放**：浮窗四边和四角共有八个手柄；最小尺寸是 180 × 140。手柄跟随可见盒子，窗口比 dock 大时也能抓到。
- 移动和缩放会即时写回 `DockFloat.X/Y/W/H`；松手时触发一次 `OnChange`。
- 布局 `Locked` 时不能移动或缩放，但按下仍会把浮窗提到同层最前。

### 层级与始终置顶

普通浮窗按 `Floating` 的顺序绘制，后面的在上面。按下某个浮窗会把它移到同层最后，并立即生效，不需要重建。

`AlwaysOnTop` 把浮窗放进更高的一层：

```go title="view.go"
layout.Floating = append(layout.Floating, vui.DockFloat{
	ID: "preview-window", X: 320, Y: 80, W: 420, H: 300,
	AlwaysOnTop: true,
	Tabs: []vui.DockTab{{ID: "preview", Title: "预览", Icon: "eye"}},
})
```

- 所有 `AlwaysOnTop` 浮窗画在所有普通浮窗之上。
- 普通浮窗之间、置顶浮窗之间仍按顺序和最近按下提升层级。
- 普通浮窗按得再多也不会盖住置顶浮窗。
- 提升层级会实际重排 `Floating` 切片，所以顺序会随布局一起保存。

### 关闭与空浮窗

- 浮窗里的标签可以关闭、弹出、固定或拖回树和边缘面板。
- 最后一个标签被删掉后，浮窗在下一帧离开布局；`DockRemoveTab` 会处理这一步。
- 按住标签条空白处可以拖动整个浮窗标题栏，但不会把浮窗“拖成”另一个浮窗；浮窗的移动只改坐标。
- 浮窗标题栏没有最大化与溢出按钮；标签的右键菜单提供最大化，命令 `DockMaximize` 也可以按浮窗 ID 最大化。

## 签名

### DockFloat

```go title="type" sig
type DockFloat struct {
    ID          string
    X           float32
    Y           float32
    W           float32
    H           float32
    Tabs        []DockTab
    Selected    int
    AlwaysOnTop bool
}
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| ID | string | 浮窗身份；空字符串时库会补一个，重排切片也不会丢。 |
| X / Y | float32 | 左上角相对 dock 左上角的 DIP 坐标。 |
| W / H | float32 | 窗口尺寸；库不因越界改写它们。 |
| Tabs | []DockTab | 浮窗里的标签。 |
| Selected | int | 被选中的标签下标。 |
| AlwaysOnTop | bool | 始终画在其他浮窗之上；普通浮窗之间仍按切片顺序与最近一次按下提升层级。 |

## 行为与约束

### 坐标系

浮窗坐标相对 dock，而不是相对于窗口或屏幕：

- dock 移动时浮窗跟着移动。
- dock 外层的滚动、裁剪和布局变化会影响浮窗可见的部分。
- 需要“离开窗口”的面板，用 `OnPopout` 创建真正的独立窗口，而不是 `DockFloat`。

### 尺寸与位置修复

| 情况 | 处理 |
| --- | --- |
| `ID` 为空 | 自动生成一个稳定 ID，避免重排切片后丢身份。 |
| `X` / `Y` 为负 | 按 0。 |
| `W` / `H` 为 0 或负数 | 取默认 360 × 260。 |
| `Selected` 越界 | 夹到合法下标。 |
| 没有标签 | 从 `Floating` 里删掉。 |
| 左上角超出 dock | 绘制时把左上角夹回盒子内，并写回 `X` / `Y`；尺寸不变。 |
| dock 比浮窗小 | 绘制尺寸按 dock 宽高封顶，内容被裁剪；不改 `W` / `H`。 |

### 拖动与事件

- 移动或缩放浮窗会在松手时触发一次 `OnChange`，但拖动过程中不会触发。
- 浮窗里的标签选中、关闭、移动仍走普通标签事件：`OnFocus`、`OnBlur`、`OnClose`、`OnDockStateChange`。
- `OnDockStateChange` 在标签进入浮窗时报告 `DockFloating`，离开时报告新位置。
- 按下浮窗提升层级本身不是布局尺寸变化，但会重排 `Floating`；`OnChange` 会在顺序真的改变时触发。

### 置顶与保存

`AlwaysOnTop` 与切片顺序一起保存。读回布局后，置顶浮窗仍在普通浮窗之上；按普通浮窗不会改变这个分层，只会改变普通浮窗之间的顺序。

### 排错速查

| 现象 | 原因 |
| --- | --- |
| 浮窗跑出 dock 外面 | 浮窗只活在 dock 盒子里；检查外层是否给它足够的尺寸与裁剪。 |
| 窄窗口里浮窗被裁剪 | 绘制尺寸按 dock 封顶，属于正常裁剪；模型 `W` / `H` 未变。 |
| 按下浮窗没有盖住置顶浮窗 | `AlwaysOnTop` 是独立层级，普通浮窗不会越过去。 |
| 拖动浮窗时没有触发 `OnChange` | 只在松手时触发一次；拖动过程改的是信号。 |
| 浮窗关掉最后一个标签后还在 | 下一次构建会移除；外部改模型后触发一次重建即可。 |
| 读档后浮窗位置变了 | 负数坐标和越界左上角会被夹回 dock；这是可绘制的保证。 |
