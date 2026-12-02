---
title: "CommandPalette"
summary: "查询框加命令列表，只筛选与绘制。"
entries:
  - "CommandPalette"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/commandpalette.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#CommandPalette"
---

## 用法

`*open` 为真时，在查询框下列出匹配的命令。面板贴着窗口顶部、水平居中；Up / Down / Home / End 移动高亮，Enter 或点击运行并关闭，Escape 或点遮罩关闭且不运行。查询按空格分词，每个词都要匹配标签或关键词，忽略大小写：既接受中英文子串，也接受词内按顺序跳过一两个字符的宽松匹配（`btn` 找到 Button，`础钮` 找到基础按钮）；`Literal` 关闭宽松匹配，只按整段子串查。标签里命中的字符用强调色标出；相邻的同组命令共用一条组标题。命中顺序默认沿用 `Commands`；`Order` 在过滤后按调用方的规则重排，例如最近使用优先。**面板不保存状态**：开合、查询和光标都由调用方持有。

```go title="view.go"
vui.CommandPalette(c, &paletteOpen, vui.CommandPaletteProps{
	Label:       "命令面板",
	InputLabel:  "搜索命令",
	Placeholder: "输入页面或命令名",
	EmptyText:   "没有匹配的命令",
	Query:       &paletteQuery,
	Cursor:      &paletteCursor,
	Commands: []vui.Command{
		{ID: "settings", Label: "打开设置", Keywords: "偏好 选项", Icon: vui.Icon("settings")},
		{ID: "save", Label: "保存", Shortcut: "Ctrl S"},
	},
}, func(id string) {
	runCommand(c, id)
})
```

## 签名

```go title="func" sig
func CommandPalette(c *ui.Context, open *bool, p CommandPaletteProps, run func(id string)) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 面板的无障碍名称。 |
| InputLabel | string | 查询框的无障碍名称。 |
| Placeholder | string | 查询框为空时的提示。 |
| EmptyText | string | 没有匹配命令时的说明；空字符串不画。 |
| Query | *string | 已输入的查询；空指针是编程错误，会 panic。 |
| Cursor | *int | 高亮项在匹配结果中的下标；空指针会 panic，库会夹取并把变化后的查询移到第一个匹配。 |
| Commands | []Command | 按默认顺序排列的命令。 |
| Order | func(query string, matches []Command) []Command | 过滤后重排命中，用于最近使用、相关度等依赖业务状态的规则；按返回顺序绘制。必须返回传入的命令：重复项只画一次，未返回的命中仍按 `Commands` 顺序接在后面。`nil` 保持 `Commands` 顺序；只改顺序，不改命中集合、光标与 `run` 语义。在渲染路径上调用，应保持轻量且无副作用。 |
| Literal | bool | 为真时只把整段查询当作不区分大小写的子串匹配，不分词，也不走词内顺序的宽松匹配；零值保留宽松匹配。 |
| Width | float32 | 面板宽度；零或负数取 `DialogWidthWide`。 |
| MaxHeight | float32 | 列表高度上限；零或负数取 `CommandPaletteMaxHeight`。窗口剩下的空间不够时按空间收窄，列表在面板内滚动。 |

### Command

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| ID | string | 传给 `run` 的标识；同一个 ID 共用行身份，必须唯一。 |
| Label | string | 行文字与无障碍名称。 |
| Keywords | string | 额外匹配词，例如同义词或分类。 |
| Group | string | 所属分组；相邻且同组的命中项共用一条组标题，空字符串不画标题。分组只影响显示，不改变命中顺序、光标或 `run` 语义。 |
| Icon | *ui.SVG | 行首图标；`nil` 不画。 |
| Shortcut | string | 行尾的快捷键提示；已按平台写好，空字符串不画。 |
| Disabled | bool | 行调暗，不能运行。 |

## 行为与约束

- `run` 为 `nil` 时行仍可选中，但 Enter 和点击什么都不做。
- `Order` 只决定绘制顺序：光标下标、组标题的相邻判断和 Enter 执行的对象都按重排后的列表走；它拿不到未命中的命令，也不能借此增加或隐藏行。
- 组标题是小号次级文字，只画在相邻同组命中的第一行之前；它不占光标、不进无障碍树，方向键仍只在命令行之间移动。
- 命中高亮只标 `Label` 里真正匹配的字符：靠 `Keywords` 命中的行没有标签高亮；`Literal` 只标整段子串的位置，宽松匹配标出按顺序命中的字符。高亮不改变排序与运行语义。
- 列表高度按命令行与组标题累计，取不超过上限的完整行或标题块；分组多时一屏显示的命令会少于 `CommandPaletteMaxHeight / InlineHeight`。
- 遮罩、焦点陷阱、Escape 和 dialog 角色由 MyGo 提供；库把面板从居中改挂到顶部，并画行。
- 面板不居中：查询每变一次，列表高度就变一次，居中的面板会按变化量的一半上下跳。
- 进场与关闭的动效与 `Dialog` 一致：先以 1.05 倍出现、250ms 收到原尺寸，83ms 淡入；关闭时放大回 1.05 倍并淡出。`*open` 为 `false` 时照常调用，退场才播得出来。
- 打开面板的快捷键属于调用方；在按住 Ctrl/Cmd + K 时把 `paletteOpen` 置真，并清空查询与光标。
