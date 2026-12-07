---
title: "Divider"
summary: "横向分隔线，以及动作行里分开两组操作的短竖线。"
entries:
  - "Divider"
  - "ColumnRule"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Divider"
---

| 入口 | 用途 |
| --- | --- |
| [`Divider`](#divider) | 一条横向分隔线。 |
| [`ColumnRule`](#columnrule) | 动作行里的短竖线。 |

## 用法

### Divider

横跨可用宽度的 1 DIP 细线，颜色取主题的边框色。不参与收缩，父布局变窄时仍是 1 DIP。它带 separator 角色，辅助技术读作分隔线；几何与颜色沿用原来的值。

```go title="view.go"
ui.Text("导出").Style(style.FontSize(vui.TitleSize))
vui.Divider()
vui.PrimaryButton("开始导出")
```

### ColumnRule

在一行里分开两组操作：1 DIP 竖线，两侧各留 12。高度取 `ColumnRuleHeight`（18），与行内 32 高控件对齐。

```go title="view.go"
ui.Row().Style(style.Align(style.Center)).Children(func() {
	vui.SecondaryButton("预览")
	vui.ColumnRule()
	vui.PrimaryButton("保存")
})
```

## 签名

### Divider

```go title="func" sig
func Divider() ui.Element
```

### ColumnRule

```go title="func" sig
func ColumnRule() ui.Element
```

## 行为与约束

### Divider

- 只画线，不提供标题或间距；区块请用 `Section`。
- 返回根元素，可以继续 `.Style(...)`；底层是 MyGo 的分隔线，带 separator 角色。

### ColumnRule

- 只用于同一行里已有间距的场景；纵向分组用 `Divider` 或 `Section`。
- 宽度固定、不收缩，行太窄时优先压缩文字而不是竖线。
