---
preview: "../../assets/previews/data.png"
previewAlt: "数据展示预览：徽标、标签、头像、指标卡与表格。"
previewCaption: "数据展示页。同一个状态色在徽标、标签和表格里读作同一种含义。"
leadHtml: "头像、徽标、标签、指标卡、列表与数据表。内容与选择状态都由调用方给出；列表只构建视口内的行，表格只构建可见行。"
noteHtml: "状态不只靠颜色，文字本身要说出状态。数字和名称由调用方提供。加载、消息与空态见<a href=\"/components/feedback/\">状态与反馈</a>。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 状态或数量的短标记 | `Badge` |
| 静态分类、来源或可移除的标记 | `Tag` |
| 人物或事物的圆形标记 | `Avatar` |
| 大量可选择的行，内容由调用方构建 | `ListView` |
| 数据表（可排序、选行与就地编辑） | `DataTable`；手写布局用 `TableHeader` / `TableRow` / `TableCell` |
| 单元格里的单行省略文本 | `DataText` |
