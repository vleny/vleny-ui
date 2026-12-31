---
title: "FileDrop"
summary: "让任意元素接收或旁观从其他应用拖来的文件。"
entries:
  - "FileDropTarget"
  - "FileDropHover"
  - "FileDropProps"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/filedrop.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#FileDropTarget"
---

## 用法

`FileDropTarget` 让任意元素接收从 Finder、Explorer 等文件管理器拖来的文件：命中、拖放与悬停由 MyGo 处理，库只把回调接到元素上，并原样返回元素，调用方继续给它设样式。`FileDropHover` 只旁观文件拖动，不接收文件，适合用来高亮或展开一个投放区。

```go title="view.go"
over := ui.NewSignal(false)
drop := vui.FileDropTarget(ui.Box().Style(
	s.Width(s.Fill), s.Height(160), s.Radius(theme.RadiusMD),
	s.Dynamic(func() s.Attr {
		if over.Get() {
			return s.Of(s.BorderWidth(2), s.BorderColor(theme.Accent))
		}
		return s.Of(s.BorderWidth(1), s.BorderColor(theme.BorderHairline))
	}),
), vui.FileDropProps{
	OnDrop: func(files []string) { openFiles(files) },
})

// 只高亮、不接收：拖动经过子元素也算悬停。
vui.FileDropHover(drop, over.Set)
```

## 签名

```go title="func" sig
func FileDropTarget(target ui.Element, p FileDropProps) ui.Element

func FileDropHover(target ui.Element, fn func(over bool)) ui.Element

type FileDropProps struct {
	OnDrop     func(files []string)
	OnDragOver func(over bool)
	OnDragMove func(at ui.Point)
}
```

## 参数

### FileDropProps

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| OnDrop | func(files []string) | 文件放到目标上时触发，收到文件路径。`nil` 时目标不接收文件。 |
| OnDragOver | func(over bool) | 文件进入目标上方时为 `true`，离开或被放下时为 `false`。只在设置了 `OnDrop` 时生效。 |
| OnDragMove | func(at ui.Point) | 文件在目标上方移动时的窗口坐标。只在设置了 `OnDrop` 时生效。 |

### 目标与旁观

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| target | ui.Element | 接收或旁观文件拖动的元素；`FileDropHover` 传入 `nil` 回调会移除旁观。 |
| fn | func(over bool) | 文件拖动经过目标或其子元素时为 `true`，离开、被遮挡、禁用或放下后为 `false`。 |

## 行为与约束

- 命中测试、拖放与窗口级文件接收都由 MyGo 负责；库只转发回调，不画覆盖层，也不接管目标原有的事件。
- `FileDropTarget` 与 `FileDropHover` 返回传入的元素，可以继续链式 `.Style(...)`。
- `OnDrop` 为 `nil` 时目标不接收文件；`OnDragOver` 与 `OnDragMove` 不会单独生效。
- 旁观不协商复制或移动，也不读取文件内容；它跟随布局、裁剪、禁用与缩放变化。
- 无效或未挂载的元素是编程错误，会 panic。
