---
title: "DateField"
summary: "日期输入，日历由基座弹出。"
entries:
  - "DateField"
order: 8
source: "https://github.com/vleny/vleny-ui/blob/main/ui/datefield.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DateField"
---

通过 MyGo 的日期输入编辑 `*date`。点击、Enter 或 Space 打开日历：方向键移动游标，Enter / Space 选择当天，Page Up / Page Down 翻月，Escape 关闭。字段与 `Input` 共用盒子和表面。

## 用法

```go title="view.go"
vui.Field(c, vui.FieldProps{Label: "截止日期"}, func() {
	vui.DateField(c, &due, vui.DateFieldProps{Width: 160})
})
```

## 签名

```go title="func" sig
func DateField(c *ui.Context, date *time.Time, p DateFieldProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Width | float32 | 字段宽度；零值保留基座 130 的最小宽度，更窄的值会被夹到该宽度。 |
| Disabled | bool | 禁止字段、按键和日历。 |
| Label | string | 无障碍名称；空字符串时基座用显示的日期命名。 |

> **已知限制：**日历弹层保留 MyGo 的面板外观，而不是库的 `applyPanel` 表面。基座自己构建这个弹层，没有暴露改样式的把手，所以库不再画第二个日历。

## 行为与约束

- 日期按用户区域格式显示，写回时保留原有时分与位置。
- `date` 为空指针是编程错误，会 panic。
- 指针可以指向零值 `time.Time`；需要“无日期”状态时由调用方另设标志。
