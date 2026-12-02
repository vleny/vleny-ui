---
title: "DockLabels"
summary: "库自己绘制的按钮与菜单文案，全部由调用方提供。"
kind: "类型"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockLabels"
---
dock 自己绘制的按钮与菜单文字。每一项都由调用方提供；空字符串隐藏对应控件，库里没有默认文案。

## 签名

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

## 用法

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

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| CloseTab | func(DockTab) string | 关闭按钮的名称；为 `nil` 时不画。只在同时给了 `DockProps.OnClose` 时使用。 |
| PopoutTab | func(DockTab) string | 弹出到独立窗口的菜单项；为 `nil` 时不画。只在同时给了 `DockProps.OnPopout` 时使用。 |
| FloatTab | func(DockTab) string | 移到浮窗的菜单项。 |
| PinTab / UnpinTab | string | 固定与取消固定的菜单项；任一为空就隐藏该行。 |
| Maximize / Restore | string | 最大化与还原按钮；任一为空就隐藏。 |
| Overflow | string | 放不下的标签列表按钮。 |
| MoveTo | string | 停靠到边缘的子菜单标题。 |
| MoveLeft / Right / Top / Bottom | string | 四个方向的菜单项；`MoveTo` 或对应方向为空时隐藏该行。 |

- 库不写任何默认文案；缺少名称的按钮不会出现，避免出现无名控件。
- 关闭与弹出是报告，不是动作：真正的删除、保存询问与拒绝在应用的回调里完成。
