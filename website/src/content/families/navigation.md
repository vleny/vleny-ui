---
preview: "../../assets/previews/navigation.png"
previewAlt: "导航与展开预览：面包屑、标签页、折叠、树与侧栏骨架。"
previewCaption: "导航。左侧是 <code>NavPane</code>，页面内是面包屑、标签页、折叠与树。"
leadHtml: "在页面之间切换，或把一页折成几层。库给框架与行；页面清单、导航结构和顺序由调用方决定。键盘、焦点、首字母跳转和树语义由 MyGo 提供。"
noteHtml: "库不保存折叠状态、选中页或树的展开状态；这些指针都在调用方手里。折叠时 <code>Section</code> 请传空标题。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 常驻的导航侧栏 | `NavPane` 的 `Root` + `Section` + `Item` |
| 折叠成图标轨，并跟随窗口宽度 | `NavFoldButton`、`NavAutoFolded` |
| 标出从根到当前页的位置 | `BreadcrumbBar` |
| 互斥的页面或视图标签 | `Tabs` |
| 两三个视图模式之间的开关 | `Segmented` |
| 一个可展开的区块 | `Collapsible` |
| 多个各自开合的区块 | `Accordion` |
| 卡片式展开器，标题与内容各成一块 | `Expander` |
| 有层级的列表或文件树 | `Tree` |
