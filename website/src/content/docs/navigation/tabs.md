---
title: "Tabs"
summary: "标签页条，选择跟随方向键。"
kind: "函数"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/tabs.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Tabs"
---
一排标签页，`*selected` 是选中项的下标。点击选择，聚焦时方向键、Home / End 也移动选择（跳过禁用项），焦点跟随选择。行为与 tab 角色由 MyGo 提供；库负责条带的盒子和颜色。

## 签名

```go title="func" sig
func Tabs(c *ui.Context, selected *int, labels []string, p TabsProps) ui.Element
```

## 用法

```go title="view.go"
tab := 0
vui.Tabs(c, &tab, []string{"常规", "高级", "关于"}, vui.TabsProps{
	Disabled: []bool{false, true},
}).Label("设置分类")
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Disabled | []bool | 与标签同下标的禁用标志；切片较短时，余下的标签保持可用。 |

- 条带非空时，基座会把 `*selected` 夹到标签范围内。
- 返回元素用调用方的 `Label` 命名；库不提供可见或无障碍文字。
- 条带宽度随标签内容，`Column` 不会把它拉满。
