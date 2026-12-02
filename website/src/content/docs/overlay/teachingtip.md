---
title: "TeachingTip"
summary: "指向目标的浮层，尾部随翻转变边。"
entries:
  - "TeachingTip"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/teachingtip.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TeachingTip"
---

在 `*open` 为真时显示一条指向 `target` 的教学提示：标题、副标题、图标、正文与按钮全部来自调用方，尾部三角形对准目标。定位、空间不足时翻到另一侧、Escape 与点击外部由 MyGo 的浮层基座负责；库负责面板表面、尾部与按钮布局。没有 `target` 时显示无尾提示，居中贴在窗口底边上方。

## 用法

```go title="view.go"
save := vui.PrimaryButton(c, "保存")
vui.TeachingTip(c, save, &tipOpen, vui.TeachingTipProps{
	Title:       "保存会写入磁盘",
	Subtitle:    "按 Ctrl S 也能完成同样的动作。",
	Label:       "保存提示",
	Placement:   vui.TeachingTipBottom,
	ActionLabel: "明白了",
	OnAction:    func() { tipOpen = false },
	CloseLabel:  "关闭",
}, func() {
	ui.Text(c, "正文可以放链接、图示或表单。")
})
```

## 签名

```go title="func" sig
func TeachingTip(c *ui.Context, target ui.Element, open *bool, p TeachingTipProps, body func()) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Title | string | 标题，半粗体；空字符串不画标题。 |
| Subtitle | string | 标题下一行；空字符串不画。 |
| Icon | *ui.SVG | 标题左侧的 24 DIP 图标；`nil` 不画。 |
| Label | string | 浮层的无障碍名称；空字符串依次回退到 `Title`、`Subtitle`。 |
| Placement | TeachingTipPlacement | 相对目标的方位，见下表；无 `target` 时忽略。 |
| ActionLabel | string | 页脚动作按钮的文案；空字符串不画。动作不会关闭提示。 |
| OnAction | func() | 动作按钮的回调，可为 `nil`。 |
| CloseLabel | string | 页脚关闭按钮的文案；空字符串不画页脚关闭，改由标题栏 X 关闭。 |
| CloseTitle | string | 标题栏 X 的无障碍名称与 tooltip；X 是唯一关闭按钮时应传。 |
| Width | float32 | 面板宽度，零和负数取 320；上限 336。 |
| HideTail | bool | 隐藏尾部三角形，方位与间距保持不变。 |
| LightDismiss | bool | 按 light-dismiss 提示布局：不画任何按钮，按钮由 `body` 提供。 |

### 方位

| 常量 | 位置 |
| --- | --- |
| TeachingTipAuto | 默认在目标上方，空间不足时翻到下方。 |
| TeachingTipTop / Bottom / Left / Right | 居中挂在目标的一侧。 |
| TeachingTipTopRight / TopLeft / BottomRight / BottomLeft | 挂在目标上/下方，尾部靠近提示的左/右边缘。 |
| TeachingTipLeftTop / LeftBottom / RightTop / RightBottom | 挂在目标左/右侧，尾部靠近提示的上/下边缘。 |
| TeachingTipCenter | 覆盖目标上半部，尾部在面板底边指向目标中心。 |

### 按钮布局

按钮组合与 WinUI 3 的 `TeachingTip` 一致：只有动作时页脚放动作、标题栏画 X；有页脚关闭时 X 消失，动作与关闭并排等宽；只有关闭时页脚占满整行；只有 light dismiss 时不画按钮；三者都没有时只剩标题栏 X。

## 行为与约束

- `open` 为空指针会 panic；`body` 为 `nil` 时不画正文。
- 尾部在绘制阶段读取本帧的锚点，因此面板被翻到另一侧时尾部跟着换边。
- 本库不做 WinUI 的亚克力材质与 1 DIP 顶部高光：令牌表里没有对应项。
- 所有提示都随点击外部与 Escape 关闭，这是浮层基座的行为；`LightDismiss` 只决定按钮布局，不改变关闭方式。
