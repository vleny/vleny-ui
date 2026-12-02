---
title: "DockFloat"
summary: "dock 内的浮窗，坐标相对 dock 左上角，可始终置顶。"
entries:
  - "DockFloat"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockFloat"
---

## 用法

dock 盒子里的一个浮窗。坐标相对 dock 左上角；库把窗口留在盒子内，超出部分不改变窗口尺寸。

```go title="view.go"
layout.Floating = append(layout.Floating, vui.DockFloat{
	ID:   "preview-window",
	X:    320, Y:    80,
	W:    420, H:    300,
	Tabs: []vui.DockTab{{ID: "preview", Title: "预览", Icon: "eye"}},
})
```

## 签名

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

- 标签拖出 dock 之外会变成一个 `DockFloat`，位置与尺寸由库写回调用方的布局。
- 浮窗没有标签后离开布局；`DockRemoveTab` 会处理这一步。
- 锁定布局后浮窗不能拖动或缩放，但仍可通过按下提升层级。
