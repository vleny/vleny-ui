---
title: "DockWorkspace"
summary: "把多个窗口的停靠布局与窗口框一起保存；屏幕变了以后把窗口拉回可见区域。"
entries:
  - "DockWorkspace"
  - "DockWindow"
  - "DockScreen"
  - "DockWorkspaceEncode"
  - "DockWorkspaceDecode"
  - "DockRecoverWorkspace"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock_workspace.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockWorkspace"
---

## 用法

多窗口工作台通常每个窗口一份 `DockLayout`。`DockWorkspace` 把「窗口 ID、窗口框、该窗口的布局」放在一份版本化文档里，和布局一起保存；`DockRecoverWorkspace` 在启动时用当前的屏幕列表把跑到屏幕外的窗口拉回来。

```go title="workspace.go"
ws := &vui.DockWorkspace{Windows: []vui.DockWindow{
	{ID: "main", X: 0, Y: 0, W: 1280, H: 800, Layout: mainLayout},
	{ID: "tools", X: 1280, Y: 0, W: 640, H: 500, Layout: toolsLayout},
}}
data, err := vui.DockWorkspaceEncode(ws)

// 启动时：
ws, err = vui.DockWorkspaceDecode(data, nil)
vui.DockRecoverWorkspace(ws, []vui.DockScreen{
	{X: 0, Y: 0, W: 1920, H: 1080},
})
for _, win := range ws.Windows {
	openWindow(win.ID, win.X, win.Y, win.W, win.H, win.Layout)
}
```

## 签名

```go title="func" sig
func DockWorkspaceEncode(w *DockWorkspace) ([]byte, error)
func DockWorkspaceDecode(data []byte, m DockMigrations) (*DockWorkspace, error)
func DockRecoverWorkspace(w *DockWorkspace, screens []DockScreen) bool
```

```go title="type" sig
type DockWorkspace struct {
    Version int
    Windows []DockWindow
}

type DockWindow struct {
    ID     string
    Layout *DockLayout
    X, Y, W, H float32
}

type DockScreen struct {
    X, Y, W, H float32
}
```

## 参数

### DockWindow

| 字段 | 说明 |
| --- | --- |
| ID | 窗口在工作区里的名字，重启后布局据此回到同一个窗口；同一个工作区里不能重复。 |
| Layout | 该窗口的停靠布局；没有停靠区的窗口留 `nil`。 |
| X / Y / W / H | 窗口在屏幕坐标里的位置与大小，单位为 DIP。 |

### DockScreen

| 字段 | 说明 |
| --- | --- |
| X / Y / W / H | 一块屏幕在屏幕坐标里的位置与大小，单位为 DIP。 |

## 行为与约束

- `DockWorkspaceEncode` 写出当前版本，逐窗口校验布局；窗口 ID 重复或布局有错时返回错误，不写出无法再读回的文档。
- `DockWorkspaceDecode` 拒绝比当前版本更新的文档；每个窗口的布局仍走 `DockDecode`，旧布局需要的迁移函数由参数 `m` 提供。
- `DockRecoverWorkspace` 只改落在所有屏幕之外的窗口与超过所在屏幕的窗口框：前者放到第一块屏幕的左上角内侧，后者缩到屏幕大小，并保证窗口框留在屏幕内。屏幕列表为空时什么都不做。
- 窗口本身由调用方创建和移动；库只读写这份存档，不持有窗口或业务状态。
