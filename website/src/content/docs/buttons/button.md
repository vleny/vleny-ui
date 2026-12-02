---
title: "Button"
summary: "基础按钮，六种表面与三档尺寸。"
kind: "函数"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/button.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Button"
---
基础按钮，显示 `label`，外观由 `ButtonProps` 决定。`Clicked()` 只在点击发生的帧为真。需要自定义内容时给空字符串标签，再用 `Children` 放子元素。

## 签名

```go title="func" sig
func Button(c *ui.Context, label string, p ButtonProps) ui.Element
```

## 用法

```go title="view.go"
btn := vui.Button(c, "保存", vui.ButtonProps{Variant: vui.Primary})
if btn.Clicked() {
	save()
}

// A blank label lets children draw the content.
vui.Button(c, "", vui.ButtonProps{}).Children(func() {
	vui.Lucide(c, "plus", vui.IconSize, theme.Of(c).Text)
	ui.Text(c, "新建")
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Variant | ButtonVariant | 表面样式；零值 `Default` 是带描边的常规按钮。 |
| Size | Size | 尺寸阶梯；零值 `Middle`。 |

## ButtonVariant

| 取值 | 外观 | 说明 |
| --- | --- | --- |
| Default | 半透明填充 + 渐变描边 | 常规操作，零值。 |
| Primary | accent 实心 | 区域里唯一的主操作。 |
| Dashed | 虚线描边 | 添加或占位动作。 |
| Filled | 次级实心 | 比描边更强，比主操作弱。 |
| Text | 无表面 | 只有指针填充，和 Ghost 系列同类。 |
| Link | 无表面、无内边距 | 文字链接形态。 |

## Size

| 取值 | 高度 | 说明 |
| --- | --- | --- |
| Middle | 32 | 默认；和输入框、下拉触发器同高。 |
| Small | 24 | 紧凑行，例如区块标题旁。 |
| Large | 40 | 强调的主操作或触控场景。 |

## 行为与约束

- 零值是常规描边按钮，中等尺寸；不需要初始化。
- `Clicked()` 只在点击所在的帧为真，不要把它存起来跨帧使用。
- 禁用用 `.Disabled(true)`；禁用的按钮不画 tooltip，解释交给 `DisabledTip`（见 [浮层页](/components/overlay/disabledtip/)）。
- 文案、图标和动作都来自调用方。
