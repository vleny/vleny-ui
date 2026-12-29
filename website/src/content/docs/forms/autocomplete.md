---
title: "Autocomplete"
summary: "输入时在下方给出建议的文本输入。"
entries:
  - "Autocomplete"
order: 21
source: "https://github.com/vleny/vleny-ui/blob/main/ui/autocomplete.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Autocomplete"
---

## 用法

输入时在下方给出建议的文本输入，对应 WinUI 的 AutoSuggestBox：没有 chevron，建议列表贴在输入框下方。输入、过滤信号、方向键、Enter、Escape、焦点和 combo box 语义由 MyGo 提供；库把输入框画成 `Input` 的样子，弹出层复用 select 的选项行。选中的建议写入 `value`，光标停在末尾，用户可以继续输入。`suggestions` 可以是切片，也可以是函数、signal、memo 或 async 列表，弹出层跟随其变化。

```go title="view.go"
vui.Autocomplete(city, cities, vui.AutocompleteProps{
	Placeholder: "输入城市",
	Width:       240,
}).Label("城市")
```

## 签名

```go title="func" sig
func Autocomplete[L ui.ListValue[string]](value *ui.Signal[string], suggestions L, p AutocompleteProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Placeholder | string | 输入为空时的提示；空字符串不画。 |
| Disabled | bool | 禁用输入、按键和弹出层。 |
| Width | float32 | 输入框宽度；零值跟随父布局。 |

## 行为与约束

- 用返回元素的 `Label` 命名；库不提供可见文字。
- 与 `Combobox` 不同：没有 chevron，弹出层只在用户输入时出现。
- 文本去掉首尾空格后为空时，弹出层没有内容，不出现。
- 与文本相同的建议（忽略大小写）不再给出，所以输入完整值后不会再看到与它相同的建议。
- 点击建议或按 Enter 取当前高亮的建议，整段写入 `value`；光标停在末尾而非全选，下一次击键接着追加。
- 没有匹配项时弹出层直接消失，不画空结果行。
- 匹配忽略大小写和首尾空格；以查询开头的建议排在前面。
- 建议文本可以重复：相同的建议各画一行，调用方无需去重。
- 弹出层与输入框留 4 DIP 的间距，与窗口边缘留 8 DIP；窗口下方空间不足时向上翻转。
- 建议高度超过 504 或超出可用空间时内部滚动，不会被窗口边缘裁切。
- 建议超过 50 项时启用虚拟滚动，只构建可视区域内的行；一旦超过阈值，筛选后变少仍保持虚拟列表。
- `value` 为 nil 信号是编程错误，会 panic。
