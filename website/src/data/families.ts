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
    blurb: "窗口横条、指令带与状态带",
    description: "Vleny UI 页面骨架：Shell、TitleBar、Toolbar 与 StatusBar 的用法、参数与行为。",
    picks: [
      { task: "一次叠出整个窗口外壳", entry: "Shell" },
      { task: "浮层要避开窗口按钮", entry: "TitleBarRoom" },
      { task: "底部状态带", entry: "StatusBar" },
    ],
  },
  {
    slug: "buttons",
    name: "按钮",
    latin: "Buttons",
    blurb: "动作层级、图标与组合按钮",
    description: "Vleny UI 按钮家族：Button、主次动作、幽灵按钮、图标按钮、选择按钮与 SplitButton 的用法、参数与行为。",
    picks: [
      { task: "区域里唯一的主操作", entry: "PrimaryButton" },
      { task: "常规操作", entry: "SecondaryButton" },
      { task: "只有图标的操作", entry: "ActionIcon" },
      { task: "破坏性操作，先问一句", entry: "DangerButton" },
      { task: "带箭头的选择入口", entry: "PickerButton" },
      { task: "主动作与相关动作并排", entry: "SplitButton" },
    ],
  },
  {
    slug: "forms",
    name: "表单",
    latin: "Forms",
    blurb: "文本、数值、日期与选择输入",
    description: "Vleny UI 表单家族：Field、文本输入、搜索、令牌、数值、日期、颜色、下拉选择、复选、单选与滑块的用法、参数与行为。",
    picks: [
      { task: "标签、控件、说明与错误行", entry: "Field" },
      { task: "单行文本", entry: "Input" },
      { task: "多行文本", entry: "TextArea" },
      { task: "固定列表或可输入的下拉", entry: "Select" },
      { task: "复选、开关、互斥选项", entry: "Checkbox" },
      { task: "颜色输入", entry: "ColorField" },
    ],
  },
  {
    slug: "overlay",
    name: "浮层与菜单",
    latin: "Overlays",
    blurb: "菜单、对话框、抽屉与提示",
    description: "Vleny UI 浮层与菜单：Popover、TeachingTip、Tooltip、Menu、ContextMenu、Dialog、Confirm、Drawer 与 CommandPalette 的用法、参数与行为。",
    picks: [
      { task: "锚定面板", entry: "Popover" },
      { task: "悬停说明", entry: "Tooltip" },
      { task: "菜单与右键菜单", entry: "Menu" },
      { task: "模态对话框", entry: "Dialog" },
      { task: "贴边抽屉", entry: "Drawer" },
      { task: "命令面板", entry: "CommandPalette" },
    ],
  },
  {
    slug: "navigation",
    name: "导航与展开",
    latin: "Navigation",
    blurb: "侧栏、面包屑、标签页、折叠与树",
    description: "Vleny UI 导航与展开：NavPane、NavSection、NavItem、BreadcrumbBar、Tabs、Segmented、Collapsible、Accordion 与 Tree 的用法、参数与行为。",
    picks: [
      { task: "导航侧栏", entry: "NavPane" },
      { task: "从根到当前页的路径", entry: "BreadcrumbBar" },
      { task: "切换视图", entry: "Tabs" },
      { task: "可展开区块", entry: "Collapsible" },
      { task: "层级列表", entry: "Tree" },
    ],
  },
  {
    slug: "data",
    name: "数据展示",
    latin: "Data",
    blurb: "头像、徽标、列表与表格",
    description: "Vleny UI 数据展示：Badge、Tag、Avatar、ListView、DataTable 与表格件的用法、参数与行为。",
    picks: [
      { task: "状态或数量的小胶囊", entry: "Badge" },
      { task: "人或事物的头像", entry: "Avatar" },
      { task: "静态标签", entry: "Tag" },
      { task: "长列表与数据表", entry: "ListView" },
      { task: "手写表格", entry: "Table" },
    ],
  },
  {
    slug: "feedback",
    name: "状态与反馈",
    latin: "Feedback",
    blurb: "进度、加载、消息、空态与通知",
    description: "Vleny UI 状态与反馈：Tone、MessageBar、InfoBar、Progress、Spinner、Skeleton、Empty 与 ToastViewport 的用法、参数与行为。",
    picks: [
      { task: "状态含义色", entry: "Tone" },
      { task: "消息条", entry: "MessageBar" },
      { task: "确定进度", entry: "Progress" },
      { task: "内容到达前的占位", entry: "Skeleton" },
      { task: "空状态", entry: "Empty" },
      { task: "角上的提示堆栈", entry: "ToastViewport" },
    ],
  },
  {
    slug: "layout",
    name: "布局与文本",
    latin: "Layout",
    blurb: "分隔、分栏与说明文字",
    description: "Vleny UI 布局与文本：Divider、SplitPane、Keycap、Hint 与 EllipsisText 的用法、参数与行为。",
    picks: [
      { task: "两个可拖动调整的工作区", entry: "SplitPane" },
      { task: "区块之间的分隔", entry: "Divider" },
      { task: "快捷键、说明与省略文字", entry: "Text" },
    ],
  },
  {
    slug: "settings",
    name: "设置",
    latin: "Settings",
    blurb: "设置卡片与展开器",
    description: "Vleny UI 设置：SettingsCard、SettingsItem、SettingsExpander 与 ColumnRule 的用法、参数与行为。",
    picks: [
      { task: "设置页的一行", entry: "SettingsCard" },
      { task: "可折起的一组行", entry: "SettingsExpander" },
      { task: "同一行里两组操作的分隔", entry: "Divider" },
    ],
  },
  {
    slug: "theme",
    name: "主题",
    latin: "Theme",
    blurb: "共享主题、调色板与派生",
    description: "Vleny UI 主题：theme.Of、Theme、LightTheme、暗色与亮色调色板、主题变体、令牌结构、混合、强调色派生与阴影层级。",
    picks: [
      { task: "组件里取颜色与圆角", entry: "theme.Of" },
      { task: "交给 MyGo 原生控件", entry: "Theme" },
      { task: "换品牌色", entry: "Palette" },
      { task: "令牌结构", entry: "theme.Tokens" },
      { task: "阴影层级", entry: "Elevation" },
    ],
  },
  {
    slug: "icons",
    name: "图标",
    latin: "Icons",
    blurb: "内嵌 Lucide 图标与取用方式",
    description: "Vleny UI 图标：Icon、IconNames 与 Lucide 的用法、参数与行为；整套 Lucide 图标内嵌在二进制里。",
    picks: [
      { task: "交给接受图标的控件", entry: "Icon" },
      { task: "列全集、做选择器", entry: "IconNames" },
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
      { task: "控件按需取用的读写契约", entry: "Source" },
      { task: "适配器推入、控件读缓存", entry: "bind.Tag" },
      { task: "指针表、旋钮与状态灯", entry: "Gauge" },
      { task: "液位与温度的外形", entry: "Tank" },
      { task: "报警列", entry: "AlarmBanner" },
    ],
  },
  {
    slug: "dock",
    name: "停靠布局",
    latin: "Dock",
    blurb: "可拖动的分栏、标签与浮窗",
    description: "Vleny UI 停靠布局：Dock、DockLayout、DockNode、DockBorder、DockFloat、DockTab 与 DockLabels 的用法、参数与行为。",
    picks: [
      { task: "画出分栏、标签与浮窗", entry: "Dock" },
      { task: "调用方持有的布局树", entry: "DockLayout" },
      { task: "分栏或标签组的一个节点", entry: "DockNode" },
      { task: "标签的身份与外观", entry: "DockTab" },
    ],
  },
];

export function familyBySlug(slug: string): Family | undefined {
  return families.find((family) => family.slug === slug);
}
