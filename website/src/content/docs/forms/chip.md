---
title: "Chip"
summary: "可切换的胶囊按钮，用于筛选与快捷过滤。"
entries:
  - "Chip"
order: 19
source: "https://github.com/vleny/vleny-ui/blob/main/ui/chip.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Chip"
---

## 用法

胶囊形状的切换按钮：分类筛选、标签选择、快捷过滤。button 角色、Space / Enter、焦点和 checked 状态由 MyGo 提供；胶囊外观、圆点与颜色由库提供。`Selected` 是调用方的信号，由调用方在 `OnClick` 里翻转；胶囊在绘制时读取它。

```go title="view.go"
active := ui.NewSignalFunc([]string{"go"}, slices.Equal)

for _, f := range filters {
	f := f
	ui.Dynamic(func() {
		on := ui.NewSignal(slices.Contains(active.Get(), f.ID))
		vui.Chip(f.Label, vui.ChipProps{
			Selected: on,
			DotColor: f.Color,
			OnClick: func() {
				on.Set(!on.Peek())
				active.Update(func(ids []string) []string {
					if slices.Contains(ids, f.ID) {
						return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return id == f.ID })
					}
					return append(slices.Clone(ids), f.ID)
				})
			},
		})
	})
}
```

## 签名

```go title="func" sig
func Chip[V ui.StringValue](text V, p ChipProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Selected | *ui.Signal[bool] | 保留按下填充，并向辅助技术报告选中状态；`nil` 视为未选中。 |
| Disabled | bool | 禁止指针与按键；用 `DisabledTip` 解释。 |
| DotColor | style.Color | 文字前的小圆点，与别处的颜色对应；零颜色不画。 |
| Icon | *ui.SVG | 圆点之后的图标；`nil` 不画。 |
| OnClick | func() | 点击时运行；`nil` 时胶囊仍可获得焦点，但不响应点击。 |

## 行为与约束

- 零值是未按下的胶囊，没有圆点和图标；`Selected` 为 `nil` 时按未选中绘制。
- `text` 可以是字符串、函数、信号、memo 或 async，文字随值更新。
- 选中的胶囊用填充色，未选中只有描边。
- 空文字不画文字，但仍保留圆点和图标；只有图标的胶囊要从外层获得无障碍名称。
- `OnClick` 为 `nil` 时可聚焦但不响应点击；要么给回调，要么禁用并说明。
