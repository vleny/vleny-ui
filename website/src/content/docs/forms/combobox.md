---
title: "Combobox"
summary: "可输入并筛选的下拉。"
entries:
  - "Combobox"
order: 14
source: "https://github.com/vleny/vleny-ui/blob/main/ui/combobox.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Combobox"
---

## 用法

可输入并筛选的下拉，编辑 `text`。输入、过滤、方向键、Enter、Escape 和 combo box 角色由 MyGo 提供；库把触发器画成 select 的样子，并复用选项行。选中的选项会整体替换 `text` 并保持选中，下一次击键替换它而不是追加。`options` 可以是切片，也可以是函数、signal、memo 或 async 列表，弹出层跟随其变化。

```go title="view.go"
vui.Combobox(city, cities, vui.ComboboxProps{
	Placeholder: "输入城市",
	Width:       240,
}).Label("城市")
```

## 签名

```go title="func" sig
func Combobox[L ui.ListValue[string]](text *ui.Signal[string], options L, p ComboboxProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Placeholder | string | 输入为空时的提示；空字符串不画。 |
| Disabled | bool | 禁用输入、按键和弹出层。 |
| Width | float32 | 触发器宽度；零值跟随父布局。 |

## 行为与约束

- 用返回元素的 `Label` 命名；库不提供可见文字。
- 弹出层显示时，点击输入框不会关闭它；Escape、失焦或选择选项才关闭。
- 没有匹配项时弹出层直接消失，不画空结果行。
- 匹配忽略大小写和首尾空格；以查询开头的选项排在前面。
- 选项文本可以重复：相同的选项各画一行，调用方无需去重。
- 弹出层与输入框留 4 DIP 的间距，与窗口边缘留 8 DIP；窗口下方空间不足时向上翻转。
- 选项高度超过 504 或超出可用空间时内部滚动，不会被窗口边缘裁切。
- 选项超过 50 项时启用虚拟滚动，只构建可视区域内的行；一旦超过阈值，筛选后变少仍保持虚拟列表。
