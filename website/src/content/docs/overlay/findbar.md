---
title: "FindBar"
summary: "查找栏：搜索框、匹配计数与上一个 / 下一个。"
entries:
  - "FindBar"
order: 7
source: "https://github.com/vleny/vleny-ui/blob/main/ui/findbar.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#FindBar"
---

## 用法

`open` 为真时显示查找栏：搜索框、匹配计数、上一个 / 下一个按钮和 Done。匹配由调用方计算：`matches` 返回当前查询的匹配数，`current` 是当前匹配的下标（从 0 起），库与 MyGo 负责输入、计数跟随、键盘步进和关闭。再次按查找快捷键时调用 `Focus`，回到输入框并全选查询。

```go title="view.go"
finding := ui.NewSignal(false)
query := ui.NewSignal("")
match := ui.NewSignal(0)
found := ui.NewMemo(func() []int { return find(doc.Get(), query.Get()) })

bar := vui.FindBar(finding, query, func() int { return len(found.Get()) }, match)
ui.Shortcut(ui.Cmd, ui.KeyF, func() {
	finding.Set(true)
	bar.Focus()
})
```

## 签名

```go title="func" sig
func FindBar(open *ui.Signal[bool], query *ui.Signal[string], matches func() int, current *ui.Signal[int]) *ui.FindBarElement
```

## 参数

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| open | *ui.Signal[bool] | 是否显示查找栏；nil 是编程错误，会 panic。 |
| query | *ui.Signal[string] | 搜索框里的查询；nil 是编程错误，会 panic。 |
| matches | func() int | 当前查询的匹配数；nil 是编程错误，会 panic。 |
| current | *ui.Signal[int] | 当前匹配下标，从 0 起；nil 是编程错误，会 panic。 |

## 行为与约束

- 搜索框、匹配计数、上一个 / 下一个、Done、焦点与键盘都由 MyGo 的 `FindBar` 提供；库只设表面、分隔线与宽度，并原样返回 `*ui.FindBarElement`，调用方仍可调用 `.Style(...)` 与 `.Focus(...)`。
- Enter 跳到下一个匹配，Shift+Enter 跳到上一个；macOS 上是 Cmd+G / Shift+Cmd+G，其他系统是 F3 / Shift+F3，循环绕回；Escape 与 Done 关闭查找栏。
- 计数文本（`1 of 3`、`No matches`）、工具栏与按钮的无障碍名称使用 MyGo 自带本地化文案，库不提供默认文案。
- 打开时输入框获得焦点并选中上次查询；`Focus` 在已打开时重新聚焦并全选，关闭或未挂载时什么也不做。
- 当前匹配超出匹配数时会被夹回范围内；匹配计算在渲染路径上，保持轻量、无副作用。
