---
preview: "../../assets/previews/settings.png"
previewAlt: "设置预览：设置卡片、展开器、缩进的设置行与行尾动作。"
previewCaption: "设置页的一行：左侧图标与标题，右侧控件；展开器把一组行折起来。"
leadHtml: "设置页的一行、可折起的一组行，以及行尾的常规与主操作。行由标题、说明、图标和右侧控件组成；展开器以右端箭头为唯一触发器。"
noteHtml: "设置卡片沿用库的 raised 表面、hairline 与 8 圆角。展开器以右端箭头为唯一触发器，好让头部控件对读屏始终可达。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 设置页的一行：标题、说明与右侧控件 | `SettingsCard` |
| 可折起的一组设置行 | `SettingsExpander` 加 `SettingsItem` |
| 展开器里的一行 | `SettingsItem`，缩进到图标列并带顶部分隔线 |
| 行末的常规操作与主操作 | `SecondaryButton` / `PrimaryButton` |
| 同一行里两组操作的分隔 | `ColumnRule` |
