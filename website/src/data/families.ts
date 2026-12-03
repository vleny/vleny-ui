// Family order, names and summaries for the documentation site.
// Concepts are discovered from src/content/docs; this file only decides what
// the catalog shows on its first screen, one card per family.
export type Family = {
  slug: string;
  name: string;
  latin: string;
  blurb: string;
  description: string;
  // The first screen's cards: what a reader comes here to do, and the Go
  // entry (or concept title) that does it. Keep it short; the family page
  // has the full list.
  picks: { task: string; entry: string }[];
};

export const families: Family[] = [
  {
    slug: "page",
    name: "页面骨架",
    latin: "Page frame",
    blurb: "窗口横条、指令带、命令栏与状态带",
    description: "Vleny UI 页面骨架：Shell、TitleBar、Toolbar、CommandBar 与 StatusBar 的用法、参数与行为。",
    picks: [
      { task: "搭出整个窗口外壳", entry: "Shell" },
      { task: "让浮层避开窗口按钮", entry: "TitleBarRoom" },
      { task: "用图标与标签组织命令", entry: "CommandBar" },
      { task: "在窗口底部放状态带", entry: "StatusBar" },
    ],
  },
  {
    slug: "buttons",
    name: "按钮",
    latin: "Buttons",
    blurb: "动作层级、图标与组合按钮",
    description: "Vleny UI 按钮家族：Button、主次动作、幽灵按钮、图标按钮、选择按钮与 SplitButton 的用法、参数与行为。",
    picks: [
      { task: "突出区域里唯一的主操作", entry: "PrimaryButton" },
      { task: "放一个带描边的常规按钮", entry: "SecondaryButton" },
      { task: "只用一个图标做按钮", entry: "ActionIcon" },
      { task: "删除前先弹确认", entry: "DangerButton" },
      { task: "用箭头暗示可展开选择", entry: "PickerButton" },
      { task: "把主动作和相关菜单并排", entry: "SplitButton" },
    ],
  },
  {
    slug: "forms",
    name: "表单",
    latin: "Forms",
    blurb: "文本、数值、日期与选择输入",
    description: "Vleny UI 表单家族：Field、文本输入、搜索、令牌、快捷键录制、数值、日期、颜色、下拉选择、复选、单选与滑块的用法、参数与行为。",
    picks: [
      { task: "给控件加标签与错误行", entry: "Field" },
      { task: "输入或编辑一行文字", entry: "Input" },
      { task: "输入一段多行文字", entry: "TextArea" },
      { task: "从固定列表里选一项", entry: "Select" },
      { task: "录制一个快捷键", entry: "ShortcutRecorder" },
      { task: "在一组互斥选项里选一个", entry: "RadioGroup" },
      { task: "勾选一个或多个选项", entry: "Checkbox" },
      { task: "用字段或色块选颜色", entry: "ColorField" },
    ],
  },
  {
    slug: "overlay",
    name: "浮层与菜单",
    latin: "Overlays",
    blurb: "菜单、对话框、抽屉与提示",
    description: "Vleny UI 浮层与菜单：Popover、TeachingTip、Tooltip、Menu、ContextMenu、Dialog、Confirm、Drawer 与 CommandPalette 的用法、参数与行为。",
    picks: [
      { task: "在元素下方弹出面板", entry: "Popover" },
      { task: "悬停时显示一行说明", entry: "Tooltip" },
      { task: "弹出菜单或右键菜单", entry: "Menu" },
      { task: "打断操作并弹模态框", entry: "Dialog" },
      { task: "从窗口边缘滑出抽屉", entry: "Drawer" },
      { task: "用查询框执行命令", entry: "CommandPalette" },
    ],
  },
  {
    slug: "navigation",
    name: "导航与展开",
    latin: "Navigation",
    blurb: "侧栏、面包屑、标签页、折叠与树",
    description: "Vleny UI 导航与展开：NavPane、NavSection、NavItem、BreadcrumbBar、Tabs、Segmented、Collapsible、Accordion 与 Tree 的用法、参数与行为。",
    picks: [
      { task: "搭一个可折叠的侧栏", entry: "NavPane" },
      { task: "显示当前位置的路径", entry: "BreadcrumbBar" },
      { task: "在几组视图间切换", entry: "Tabs" },
      { task: "展开或收起一块内容", entry: "Collapsible" },
      { task: "浏览多层级的树", entry: "Tree" },
    ],
  },
  {
    slug: "data",
    name: "数据展示",
    latin: "Data",
    blurb: "头像、徽标、列表与表格",
    description: "Vleny UI 数据展示：Badge、Tag、Avatar、ListView、DataTable 与表格件的用法、参数与行为。",
    picks: [
      { task: "用胶囊标状态或数量", entry: "Badge" },
      { task: "显示头像或姓名首字母", entry: "Avatar" },
      { task: "给内容贴一个静态标签", entry: "Tag" },
      { task: "滚动浏览很长的列表", entry: "ListView" },
      { task: "手写表头、行与单元格", entry: "Table" },
    ],
  },
  {
    slug: "feedback",
    name: "状态与反馈",
    latin: "Feedback",
    blurb: "进度、加载、消息、空态与通知",
    description: "Vleny UI 状态与反馈：Tone、MessageBar、InfoBar、Progress、Spinner、Skeleton、Empty 与 ToastViewport 的用法、参数与行为。",
    picks: [
      { task: "用颜色强化状态含义", entry: "Tone" },
      { task: "在页面里放一条消息", entry: "MessageBar" },
      { task: "显示可计算的进度", entry: "Progress" },
      { task: "先占住内容到达前的位置", entry: "Skeleton" },
      { task: "告诉用户这里还没有内容", entry: "Empty" },
      { task: "在角落里堆叠临时提示", entry: "ToastViewport" },
    ],
  },
  {
    slug: "layout",
    name: "布局与文本",
    latin: "Layout",
    blurb: "卡片、分隔、分栏与说明文字",
    description: "Vleny UI 布局与文本：Card、Divider、SplitPane、Keycap、Hint 与 EllipsisText 的用法、参数与行为。",
    picks: [
      { task: "把一组内容放到独立表面", entry: "Card" },
      { task: "并排放两个可拖动分栏", entry: "SplitPane" },
      { task: "分开相邻的两个区块", entry: "Divider" },
      { task: "显示快捷键或省略文字", entry: "Text" },
    ],
  },
  {
    slug: "settings",
    name: "设置",
    latin: "Settings",
    blurb: "设置卡片与展开器",
    description: "Vleny UI 设置：SettingsCard、SettingsItem、SettingsExpander 与 ColumnRule 的用法、参数与行为。",
    picks: [
      { task: "拼出设置页的一行", entry: "SettingsCard" },
      { task: "把一组设置折起来", entry: "SettingsExpander" },
      { task: "在展开面板里放一行", entry: "SettingsItem" },
    ],
  },
  {
    slug: "graph",
    name: "节点图",
    latin: "Node graph",
    blurb: "节点画布、图模型与命令历史",
    description: "Vleny UI 节点图：NodeEditor 画布与节点内控件、连线标签、虚线与自绘、NodeEditorState 视图与编辑动作、组框折叠与成员拖放、事件与运行态覆盖层，以及 ui/graph 的图模型、校验、命令、剪贴板、版本化存档与跨框架类型目录。",
    picks: [
      { task: "在窗口里编辑节点图", entry: "NodeEditor" },
      { task: "在节点里放可编辑控件", entry: "NodeWidget" },
      { task: "给连线加标签或自绘", entry: "EdgeLabel" },
      { task: "把连线画成流动虚线", entry: "EdgeDash" },
      { task: "从工具栏驱动视图与编辑", entry: "NodeEditorState" },
      { task: "对齐、分布与折叠", entry: "AlignSelection" },
      { task: "圈组、折叠与调整组框", entry: "GroupSelection" },
      { task: "监听选中、修改与诊断", entry: "NodeEditorEvents" },
      { task: "保存、读取与迁移图", entry: "Graph" },
      { task: "导出节点类型目录给其他框架", entry: "EncodeCatalog" },
    ],
  },
  {
    slug: "theme",
    name: "主题",
    latin: "Theme",
    blurb: "共享主题、调色板与派生",
    description: "Vleny UI 主题：theme.Of、Theme、LightTheme、暗色与亮色调色板、主题变体、令牌结构、混合、强调色派生与阴影层级。",
    picks: [
      { task: "在控件里取颜色与圆角", entry: "theme.Of" },
      { task: "把主题交给 MyGo 控件", entry: "Theme" },
      { task: "换成自己的品牌色", entry: "theme.WithAccent" },
      { task: "查看全部令牌字段", entry: "theme.Tokens" },
      { task: "给浮层加对应阴影", entry: "Elevation" },
    ],
  },
  {
    slug: "icons",
    name: "图标",
    latin: "Icons",
    blurb: "内嵌 Lucide 图标与取用方式",
    description: "Vleny UI 图标：Icon、IconNames 与 Lucide 的用法、参数与行为；整套 Lucide 图标内嵌在二进制里。",
    picks: [
      { task: "给控件传一枚图标", entry: "Icon" },
      { task: "列出全部图标名", entry: "IconNames" },
      { task: "单独画一枚图标", entry: "Lucide" },
    ],
  },
  {
    slug: "industrial",
    name: "工业与绑定",
    latin: "Industrial",
    blurb: "过程读数、可写设定值与报警",
    description: "Vleny UI 工业与绑定：bind 的 Quality、Reading、Source、Sink、Binding、Tag 与 Local，以及 Gauge、Knob、LED、Tank、Thermometer、SevenSegment、AlarmBanner 的用法、参数与行为。",
    picks: [
      { task: "给控件接读写数据源", entry: "Source" },
      { task: "把设备读数推给控件", entry: "bind.Tag" },
      { task: "用指针表显示读数", entry: "Gauge" },
      { task: "画出液位或温度", entry: "Tank" },
      { task: "按严重程度列报警", entry: "AlarmBanner" },
    ],
  },
  {
    slug: "dock",
    name: "停靠布局",
    latin: "Dock",
    blurb: "可拖动的分栏、标签与浮窗",
    description: "Vleny UI 停靠布局：Dock、DockLayout、DockNode、DockBorder、DockFloat、DockTab 与 DockLabels 的用法、参数与行为。",
    picks: [
      { task: "搭出可拖动的停靠区", entry: "Dock" },
      { task: "自己持有布局树", entry: "DockLayout" },
      { task: "定义分栏或标签组", entry: "DockNode" },
      { task: "配置一个停靠标签", entry: "DockTab" },
    ],
  },
];

export function familyBySlug(slug: string): Family | undefined {
  return families.find((family) => family.slug === slug);
}
