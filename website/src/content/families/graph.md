---
preview: "../../assets/previews/graph.png"
previewAlt: "节点图预览：两个 Source 节点经端口连到 Add，再连到 Display。"
previewCaption: "节点编辑器页。拖动、端口连线、框选与缩放都由控件处理，图与历史留在调用方。"
leadHtml: "节点画布与纯模型分包：`ui/graph` 管节点、端口、边、命令与存档，`NodeEditor` 只负责投影与输入。"
noteHtml: "控件不提供导航、页面清单或节点类型；类型、连接规则、运行态与执行引擎由调用方给出。"
---
## 页面分工

[NodeEditor](nodeeditor) 覆盖画布、节点控件与连线外观；[状态与视图](state) 覆盖工具栏、程序化编辑与撤销；[事件与覆盖层](events) 覆盖回调与运行态；[图模型](model) 覆盖无界面的建图、校验、命令与剪贴板；[存档格式](archive) 与[类型目录](catalog) 覆盖文件与跨框架读取。扎带与触屏在 NodeEditor 页内单独成节。

## 怎么选

| 场景 | 入口 |
| --- | --- |
| 接一张可编辑的画布 | [NodeEditor 的「最小接入」](nodeeditor#最小接入) |
| 在窗口里编辑节点图 | `NodeEditor` |
| 双击空白画布搜索并添加节点 | `NodeEditorBehavior.AddSearch` |
| 在节点主体里放可编辑控件 | `NodeWidget`、`NodeWidgets` |
| 给连线加标签或自绘连线 | `EdgeLabel`、`EdgeRenderer` |
| 在右下角小地图上总览并定位视图 | `NodeEditorBehavior.Minimap` |
| 从工具栏或快捷键驱动视图与编辑 | `NodeEditorState` |
| 保存、读取、校验与迁移图 | `Graph`、`Registry`、`Encode` / `Decode` |
| 把类型定义导出给其他框架读取 | `EncodeCatalog` / `DecodeCatalog` |
| 监听选中、图的修改、诊断与右键 | `NodeEditorEvents` |
| 对齐、分布、禁用、折叠或收进子图 | `AlignSelection`、`DistributeSelection`、`CollapseSelection` |
| 运行态高亮、断点与端口值（不写存档） | `Runtime` |
