---
title: "CheckboxGroup"
summary: "一列互不排斥的复选选项。"
entries:
  - "CheckboxGroup"
order: 16
source: "https://github.com/vleny/vleny-ui/blob/main/ui/checkboxgroup.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#CheckboxGroup"
---

## 用法

一组互不排斥的选项，选中值写回 `selected`。每个复选格都是自己的 Tab 停靠点，和单选组“整组一个停靠点”不同。不在 `options` 里的值不会画出。

```go title="view.go"
topics := ui.NewSet("go", "ui")
vui.CheckboxGroup(topics, []vui.CheckboxOption[string]{
	{Value: "go", Label: "Go"},
	{Value: "ui", Label: "界面"},
	{Value: "data", Label: "数据", Disabled: true},
}, vui.CheckboxGroupProps{Label: "关注领域", Horizontal: true})
```

## 签名

```go title="func" sig
func CheckboxGroup[T comparable](selected *ui.Set[T], options []CheckboxOption[T], p CheckboxGroupProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 只用于无障碍命名，不绘制；可见标题留给调用方。 |
| Horizontal | bool | 横向排列选项；零值是纵向。 |
| options[].Value | T | 写进选中集合的可比较值。 |
| options[].Label | string | 行的可见文字和无障碍名称。 |
| options[].Disabled | bool | 禁用该选项。 |

## 行为与约束

- 组不是 MyGo 的 `CheckboxGroup`，因为后者的标题是一个全选盒；需要全选时，调用方用同一个集合自己画 `CheckboxStateBase`。
- `selected` 是 MyGo 的 `ui.Set`：点选写入集合，集合在外部变化时复选框跟着更新。
- 选项非空而 `selected` 为 nil 时会 panic；选项为空时画空组。
