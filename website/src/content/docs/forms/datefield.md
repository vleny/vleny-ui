---
title: "DateField"
summary: "日期字段，打开本库的日历弹层。"
entries:
  - "DateField"
order: 8
source: "https://github.com/vleny/vleny-ui/blob/main/ui/datefield.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DateField"
---

## 用法

触发器按用户区域格式显示 `date`，点击、Enter、Space 或 Down 在下方打开日历：方向键移动游标，Enter / Space 选择当天，Page Up / Page Down 翻月，Escape 关闭。触发器与 `Input` 共用盒子和表面，日历弹层用本库的浮层表面。

指针打开时焦点留在触发器，不显示焦点环；键盘打开时焦点进入日历，方向键可以直接使用。日历网格、按键与无障碍表格由 MyGo 负责。

```go title="view.go"
vui.Field(vui.FieldProps{Label: "截止日期"}, func() {
	vui.DateField(due, vui.DateFieldProps{Width: 160})
})
```

## 签名

```go title="func" sig
func DateField(date *ui.Signal[time.Time], p DateFieldProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Width | float32 | 字段宽度；零值按日期文本与日历图标的宽度收缩。 |
| Disabled | bool | 禁止字段、按键和日历。 |
| Label | string | 无障碍名称；空字符串时用显示的日期命名。 |

## 行为与约束

- 日期按用户区域格式显示，写回时保留原有时分与位置。
- 选择日期或按 Escape 后弹层关闭；Escape 不改变日期。
- `date` 为 nil 信号是编程错误，会 panic。
- 信号可以持有零值 `time.Time`；需要“无日期”状态时由调用方另设标志。
