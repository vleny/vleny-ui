---
title: "BreadcrumbBar"
summary: "从根到当前页的路径，长路径折进省略号。"
entries:
  - "BreadcrumbBar"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/breadcrumb.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#BreadcrumbBar"
---

## 用法

一行从根到当前页的路径。除最后一层外都是链接，点击或按 Enter 把该层下标交给 `onPick`；最后一层是当前页，只读。给了 `Width` 而路径放不下时，靠前的层级折进省略号，省略号打开菜单列出被折起的层级，当前页始终保留。链接、菜单、焦点与键盘由 MyGo 提供；库负责盒子、箭头与颜色。

```go title="view.go"
path := []string{"项目", "vleny-ui", "ui", "breadcrumb.go"}
vui.BreadcrumbBar(path, func(i int) {
	app.open(path[:i+1])
}, vui.BreadcrumbBarProps{Label: "文件路径"})

// 窄容器里限制宽度，前几层折进省略号。
vui.BreadcrumbBar(path, nil, vui.BreadcrumbBarProps{
	Label:    "文件路径",
	Width:    320,
	Overflow: "显示上层",
})
```

## 签名

```go title="func" sig
func BreadcrumbBar(items []string, onPick func(i int), p BreadcrumbBarProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 导航地标（landmark）的无障碍名；空字符串不命名。 |
| Width | float32 | 路径可占的宽度上限。放不下时折起靠前的层级，当前页按剩余宽度截断；零值画完整路径、永不折叠。 |
| Overflow | string | 省略号按钮的无障碍名。空字符串不命名；`Width` 可能导致折叠时应传入。 |
| onPick | func(i int) | 点击链接或在其上按 Enter 时报告该层在 `items` 里的下标；`nil` 时链接仍可聚焦、导航，只是不报告。 |

## 行为与约束

- 最后一层是当前页（`RoleText` + `aria-current="page"`），不可点击、不接收焦点；`onPick` 永远不会收到它的下标。
- 每个上层链接都是独立的 Tab 停靠点，Enter 触发链接，Space 不触发（与网页链接一致）。WinUI 的 BreadcrumbBar 是单一停靠点并用左右键移动；本库跟随 MyGo 链接的逐项聚焦做法，没有方向键漫游。
- `Width` 是构建时按量出的标签宽计算的预算，不是布局回读；条带保持内容宽度，不拉满父容器，所以实际通常窄于预算。宽度变化不会自动重算折叠：在 `ui.Dynamic` 里用新的 `Width` 重建，或重新挂载条带。
- 省略号自己也占宽度，折起很窄的几层可能让路径反而更宽；这种情形不折，改为截断当前页的标签。宽度小到截断也放不下时，路径按自然宽度画出。
- 折叠后省略号菜单按原顺序列出被折起的层级；选择某一项报告它在完整路径里的下标，与直接点击该链接得到的下标一致。
- 空 `items` 只画一个零高度的导航地标；不会 panic。
- 从右到左阅读时路径从右端开始，箭头改用 `chevron-left`，折起的靠前层级与省略号位于右端。
