---
title: "DockTab"
summary: "标签的身份、标题、外观、保活与禁用，以及分组色。"
entries:
  - "DockTab"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockTab"
---

停靠布局里的一个标签。它只带身份与外观，不持有业务状态；正文由 `DockProps.Content` 按标签画出。

## 用法

```go title="view.go"
vui.NewDockTabset(
	vui.DockTab{ID: "files", Title: "文件", Icon: "folder", Pinned: true},
	vui.DockTab{ID: "code", Title: "main.go", Icon: "code", Group: "workspace"},
	vui.DockTab{ID: "output", Title: "输出", Icon: "list", NoClose: true},
)
```

## 签名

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
| KeepAlive | bool | 未被选中时正文仍保持构建并隐藏，滚动、焦点与 `ui.Local` 不会因切换标签而丢。关闭的边缘面板也会为它保留正文；跨标签组移动与最大化仍会重建。 |
| Disabled | bool | 变灰且不接指针与键盘：不能点选、拖动、关闭、弹出或打开菜单。调用方仍可把它设为选中项，正文照常显示。 |

### DockGroup

```go title="type"
type DockGroup struct {
    Color ui.Color
}
```

分组的外观：库在分组标签的标题前画一个该颜色的圆点。名字由 `DockTab.Group` 给出。

## 行为与约束

- 标签是值类型；库只读它，不修改。拖放会搬动整份值，`KeepAlive` 与 `Disabled` 随标签一起走。
- 正文状态（滚动、焦点、`ui.Local`）不放在标签里；默认只构建选中的正文，需要跨选中保留时打开 `KeepAlive`。
