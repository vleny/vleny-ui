---
title: "ShortcutRecorder"
summary: "像 VS Code 一样录制快捷键：组合键、两段序列、清除、重置与冲突提示。"
entries:
  - "ShortcutRecorder"
  - "ShortcutRecorderProps"
  - "Shortcut"
  - "KeyChord"
  - "ShortcutCheck"
  - "ShortcutPlatform"
  - "ShortcutStatus"
order: 20
source: "https://github.com/vleny/vleny-ui/blob/main/ui/shortcut.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ShortcutRecorder"
---

## 用法

点击控件主体，或聚焦后按 Enter / Space，进入录制。按下第一个带修饰键的主键即完成；`MaxChords` 大于 1 时，第一段之后还会等待下一段。Esc 取消，焦点离开也取消。录完的值写回指针，并在控件下方显示校验器给出的非阻塞提示。

```go title="view.go"
vui.Field(vui.FieldProps{
	Label:       "命令面板",
	Description: "点击后按下组合键，Esc 取消",
}, func() {
	vui.ShortcutRecorder(app.paletteKeys, vui.ShortcutRecorderProps{
		Label:         "命令面板快捷键",
		Placeholder:   "未绑定",
		RecordingText: "请按下组合键…",
		Clearable:     true,
		RecordLabel:   "重新录制快捷键",
		ClearLabel:    "清除快捷键",
		Resettable:    true,
		ResetLabel:    "恢复默认快捷键",
		Default:       vui.Shortcut{{Mods: ui.Ctrl | ui.Shift, Code: ui.CodeKeyP}},
		Validate: func(s vui.Shortcut) vui.ShortcutCheck {
			if conflicts(s) {
				return vui.ShortcutCheck{
					Status:  vui.ShortcutWarning,
					Message: "与「保存文件」冲突",
				}
			}
			return vui.ShortcutCheck{}
		},
		ConflictActions: func() {
			vui.Button("仍然使用").OnClick(func() {
				app.allowConflict = true
			})
		},
		OnRecordingChange: func(recording bool) {
			// 宿主在这里暂停 / 恢复自己的全局快捷键调度器。
			app.shortcutsSuspended = recording
		},
	})
})
```

两段序列就是 `MaxChords: 2`：

```go title="view.go"
vui.ShortcutRecorder(keys, vui.ShortcutRecorderProps{
	Label:         "两段序列",
	MaxChords:     2,
	ChordTimeout:  1500 * time.Millisecond,
	RecordingText: "请按下组合键…",
})
```

## 签名

```go title="func" sig
func ShortcutRecorder(value *ui.Signal[Shortcut], p ShortcutRecorderProps) ui.Element

type Shortcut []KeyChord

type KeyChord struct {
	Mods ui.Modifiers
	Code ui.KeyCode
}
```

`value` 为 nil 时控件自己持有值，初始值取 `Default`，每次变化经 `OnChange` 报告；非 nil 时由调用方持有，控件从它同步，录制完成时写回，录制期间不碰调用方的值。

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| MaxChords | int | 一段快捷键最多几段。0 和负数按 1；2 即 Ctrl+K Ctrl+C。 |
| ChordTimeout | time.Duration | 两段之间等待多久。0 和负数取 1500ms。 |
| AllowSingleKey | bool | 允许不带修饰键的字符键（字母、数字、标点、空格）。默认只允许 F1–F24、方向键、Enter、Tab、Delete 等功能与导航键。 |
| AllowEscape | bool | 允许把 Esc 本身录成快捷键。关闭时 Esc 取消录制。 |
| Clearable | bool | 有值时在悬停或聚焦时显示清除按钮。 |
| Resettable | bool | 值不等于 `Default` 时在悬停或聚焦时显示重置按钮。 |
| Default | Shortcut | 重置目标；`value` 为 nil 时也是初始值。 |
| Platform | ShortcutPlatform | 键帽写法：`Auto` 跟随系统，`Mac` 用 ⌃⌥⇧⌘，`Windows` / `Linux` 用文字。 |
| Placeholder | string | 无值时的占位文字。空字符串不画。 |
| RecordingText | string | 等待第一个键时的提示。空字符串不画。 |
| Label | string | 控件本体的无障碍名称。库不画可见标题。 |
| RecordLabel | string | 录制按钮的无障碍名称与 tooltip。 |
| ClearLabel | string | 清除按钮的无障碍名称与 tooltip。 |
| ResetLabel | string | 重置按钮的无障碍名称与 tooltip。 |
| Width | float32 | 控件宽度；零值交给父布局。 |
| Disabled | bool | 禁用控件和两个动作按钮。 |
| OnChange | func(Shortcut) | 录制完成、清除或重置后触发，收到一份拷贝。 |
| OnRecordingChange | func(bool) | 进入 / 离开录制态时触发。宿主据此暂停 / 恢复全局快捷键。 |
| OnPreview | func(Shortcut, ui.Modifiers) | 录制中已录到的段与当前按住的修饰键变化时触发。 |
| Validate | func(Shortcut) ShortcutCheck | 对已完成的值做校验。只在有值时于渲染路径调用，保持轻量、无副作用。 |
| RenderConflict | func(ShortcutCheck) ui.Element | 替换默认冲突栏。 |
| ConflictActions | func() | 在默认冲突栏里追加动作，例如「仍然使用」。 |
| RenderKeycap | func(KeyChord, string) ui.Element | 替换键帽渲染。`string` 是该修饰键或主键的显示名。 |

`ShortcutPlatform` 的取值为 `ShortcutPlatformAuto`、`ShortcutPlatformMac`、`ShortcutPlatformWindows`、`ShortcutPlatformLinux`；`ShortcutStatus` 为 `ShortcutValid`、`ShortcutWarning`、`ShortcutError`。

## 行为与约束

- `Shortcut.Equal` 按段与顺序比较两个快捷键，`nil` 与空切片都表示未绑定；可直接作为 `ui.NewSignalFunc` 的等值函数。
- 键位存的是物理位置 `ui.KeyCode`，不是当前布局输入的字符。切换输入法或键盘布局后，录下的组合仍然落在同一个键位上。展示名按 ANSI US 位置给出；Shift 会把数字与标点显示为上层字符（`!`、`{`、`?` 等），其他布局的字符不猜测。
- 修饰键在渲染和 `Shortcut.Text` 里始终按 Ctrl → Alt → Shift → Super 排列，与按下顺序无关。macOS 显示 ⌃⌥⇧⌘，Windows 显示 Ctrl / Alt / Shift / Win，Linux 显示 Ctrl / Alt / Shift / Super。
- 长按产生的重复按键（`Repeat`）被忽略；录制期间文本、输入法组合与编辑菜单命令都被吞掉，不会进入控件后面的页面。
- Esc 默认取消并保留原值。`Delete`、`Backspace` 不会被解释成清空：要清空请用独立按钮或显式配置。
- 两段序列在第一段后等待 `ChordTimeout`。等待期间按 Enter（无修饰键）按单段结束；超时也按单段结束。按第二段组合键则完成两段。
- 焦点离开、窗口失去键盘、或点击控件外部都会结束录制并恢复原值。禁用控件时也会结束。
- 冲突栏不阻塞录入：值已经写入，提示只说明冲突。`Validate` 返回 `ShortcutWarning` 或 `ShortcutError` 且 `Message` 非空时显示；`RenderConflict` 可整体替换，`ConflictActions` 在默认栏里追加动作。
- 悬停或控件有焦点时，右侧出现录制（铅笔）按钮；有值时按配置再出现清除与重置。没有这些动作时键帽占满整行。需要固定宽度时给 `Width`。

## 无障碍

- 本体是按钮，Tab 可聚焦，Enter / Space 进入录制；辅助技术读到的值是当前快捷键或已录到的段，描述是录制提示或冲突信息。
- 进入录制、录到每一段、完成与清除都会通过 `Context.Announce` 通知读屏软件；冲突栏是 `RoleStatus` 的 live region，文字变化时会被读出。
- 录制、清除与重置按钮的无障碍名称分别由 `RecordLabel`、`ClearLabel`、`ResetLabel` 给出；为空时按钮没有名字，读屏用户无法分辨，务必填写。

## 边界

> **注意：**录制期间控件能拦住的是焦点链和页面留给它的按键。窗口级快捷键（`OnWindowShortcut` 注册的）与系统快捷键会在控件之前拿到按键；宿主必须在 `OnRecordingChange` 里暂停自己的调度器。模态浮层注册的 Esc 也可能先关闭浮层。这个库不提供「暂停全部窗口快捷键」的开关，因为那会越过调用方的调度边界。

- `Validate` 是同步的；需要异步校验时，由调用方在结果到达后更新自己的状态并触发重建。
- 录制时控件调用 `InputMethod(false)`，并吞掉文本与组合事件；浏览器后端无法真正关闭输入法，但仍不会把组合中的文字录成快捷键。
