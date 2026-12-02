---
preview: "../../assets/previews/theme.png"
previewAlt: "主题预览：亮色与暗色调色板、表面阶梯与强调色。"
previewCaption: "主题页。颜色只来自 <code>theme.Tokens</code>，控件按表面阶梯取色。"
leadHtml: "所有控件从 <code>theme.Of(c)</code> 取色，放进 <code>Themed</code> 子树就跟着子树走。令牌管颜色、字号基数与圆角；换肤只需新建一份 <code>theme.Tokens</code> 并编译一次。"
noteHtml: "不要改共享的主题指针。要换肤就新建一份 <code>theme.Tokens</code>，用 <code>theme.Compile</code> 编译一次并保留结果。图标见<a href=\"/components/icons/\">图标</a>。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 组件里取颜色与圆角 | `theme.Of(c)` |
| 交给 MyGo 原生控件 | `vui.Theme()`（暗）或 `vui.LightTheme()`（亮） |
| 做一份变体 | 新建 `theme.Tokens`，`theme.Compile` 一次 |
| 换品牌色 | `theme.WithAccent` 一次派生整套 accent ramp |
| 混合两种颜色 | `theme.Mix`，按 alpha 计算权重 |
| 阴影层级 | `Elevation` |
