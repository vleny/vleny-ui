// Family order, names and summaries for the documentation site.
// Components are discovered from src/content/docs.
export type Family = {
  slug: string;
  name: string;
  latin: string;
  blurb: string;
  description: string;
};

export const families: Family[] = [
  {
    slug: "page",
    name: "页面骨架",
    latin: "Page frame",
    blurb: "窗口横条、指令带与状态带",
    description: "Vleny UI 页面骨架：Shell、TitleBar、Toolbar 与 StatusBar 的用法、参数与行为。",
  },
  {
    slug: "buttons",
    name: "按钮",
    latin: "Buttons",
    blurb: "动作层级、图标与组合按钮",
    description: "Vleny UI 按钮家族：Button、主次动作、幽灵按钮、图标按钮、选择按钮与 SplitButton 的用法、参数与行为。",
  },
  {
    slug: "forms",
    name: "表单",
    latin: "Forms",
    blurb: "文本、数值、日期与选择输入",
    description: "Vleny UI 表单家族：Field、文本输入、搜索、令牌、数值、日期、颜色、下拉选择、复选、单选与滑块的用法、参数与行为。",
  },
  {
    slug: "overlay",
    name: "浮层与菜单",
    latin: "Overlays",
    blurb: "菜单、对话框、抽屉与提示",
    description: "Vleny UI 浮层与菜单：Popover、TeachingTip、Tooltip、Menu、ContextMenu、Dialog、Confirm、Drawer 与 CommandPalette 的用法、参数与行为。",
  },
  {
    slug: "navigation",
    name: "导航与展开",
    latin: "Navigation",
    blurb: "侧栏、面包屑、标签页、折叠与树",
    description: "Vleny UI 导航与展开：NavPane、NavSection、NavItem、BreadcrumbBar、Tabs、Segmented、Collapsible、Accordion 与 Tree 的用法、参数与行为。",
  },
  {
    slug: "data",
    name: "数据展示",
    latin: "Data",
    blurb: "头像、徽标、列表与表格",
    description: "Vleny UI 数据展示：Badge、Tag、Avatar、ListView、DataTable 与表格件的用法、参数与行为。",
  },
  {
    slug: "feedback",
    name: "状态与反馈",
    latin: "Feedback",
    blurb: "进度、加载、消息、空态与通知",
    description: "Vleny UI 状态与反馈：Tone、MessageBar、InfoBar、Progress、Spinner、Skeleton、Empty 与 ToastViewport 的用法、参数与行为。",
  },
  {
    slug: "layout",
    name: "布局与文本",
    latin: "Layout",
    blurb: "分隔、分栏与说明文字",
    description: "Vleny UI 布局与文本：Divider、SplitPane、Keycap、Hint 与 EllipsisText 的用法、参数与行为。",
  },
  {
    slug: "settings",
    name: "设置",
    latin: "Settings",
    blurb: "设置卡片与展开器",
    description: "Vleny UI 设置：SettingsCard、SettingsItem、SettingsExpander 与 ColumnRule 的用法、参数与行为。",
  },
  {
    slug: "theme",
    name: "主题",
    latin: "Theme",
    blurb: "共享主题、调色板与派生",
    description: "Vleny UI 主题：theme.Of、Theme、LightTheme、暗色与亮色调色板、主题变体、令牌结构、混合、强调色派生与阴影层级。",
  },
  {
    slug: "icons",
    name: "图标",
    latin: "Icons",
    blurb: "内嵌 Lucide 图标与取用方式",
    description: "Vleny UI 图标：Icon、IconNames 与 Lucide 的用法、参数与行为；整套 Lucide 图标内嵌在二进制里。",
  },
  {
    slug: "industrial",
    name: "工业与绑定",
    latin: "Industrial",
    blurb: "过程读数、可写设定值与报警",
    description: "Vleny UI 工业与绑定：bind 的 Quality、Reading、Source、Sink、Binding、Tag 与 Local，以及 Gauge、Knob、LED、Tank、Thermometer、SevenSegment、AlarmBanner 的用法、参数与行为。",
  },
  {
    slug: "dock",
    name: "停靠布局",
    latin: "Dock",
    blurb: "可拖动的分栏、标签与浮窗",
    description: "Vleny UI 停靠布局：Dock、DockLayout、DockNode、DockBorder、DockFloat、DockTab 与 DockLabels 的用法、参数与行为。",
  },
];

export function familyBySlug(slug: string): Family | undefined {
  return families.find((family) => family.slug === slug);
}
