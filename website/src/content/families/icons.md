---
preview: "../../assets/previews/icons.png"
previewAlt: "图标预览：按名称排列的 Lucide 内嵌图标。"
previewCaption: "图标页。名字与 Lucide 的文件名一致，去掉扩展名；整套图标内嵌在二进制里。"
leadHtml: "内嵌的 Lucide SVG，按文件名取用；整套图标编进二进制，不读运行时的文件或网络。缺失的名字是编程错误。"
noteHtml: "名字与 Lucide 文件名一致，去扩展名。图标名在构建时是常量；字符串拼出来的名字要先确认存在于 <code>IconNames()</code>。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 按名字拿 SVG | `Icon`（返回 `*ui.SVG`） |
| 直接画一个图标 | `Lucide` |
| 图标选择器 | `IconNames` |
