---
title: "Calendar"
summary: "独立月历面板。"
entries:
  - "Calendar"
order: 10
source: "https://github.com/vleny/vleny-ui/blob/main/ui/calendar.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Calendar"
---

## 用法

独立月历，选择 `date`：按窗口语言显示，周的起始日跟随区域。点击选日，方向键移动，Page Up / Page Down 或按钮翻月，Home / End 到当月首尾。网格、按键与表格语义由 MyGo 提供；库补抬高表面。

```go title="view.go"
vui.Calendar(day, vui.CalendarProps{Label: "选择日期"})

// The popup calendar: keys and paging move the cursor, not the choice.
vui.Calendar(day, vui.CalendarProps{Label: "选择日期", Browse: true})
```

## 签名

```go title="func" sig
func Calendar(date *ui.Signal[time.Time], p CalendarProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 命名整个分组；月表自己的年月名保留。 |
| Browse | bool | 让按键和翻月按钮只移动游标、不选日，适合选中后立即关闭的弹出层；点击仍然选日。 |

## 行为与约束

- 零值是无名、点击选日的月历。
- `date` 为 nil 信号是编程错误，会 panic。
- 独立月历需要一层抬高表面；`DateField` 在自己的弹层里放同一个网格，不再套第二层表面。
