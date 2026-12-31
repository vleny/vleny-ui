# 设计系统

本文件定义 Vleny UI 的视觉契约：颜色、字体、几何、材质与组件 recipe。改视觉先读这里；与代码冲突时，以本文件为方向、以 `theme/tokens.go`、`theme/scale.go` 与 `ui/tokens.go` 为当前实现，两者在同一次改动中对齐。

硬边界记在 [DECISIONS](DECISIONS.md)，实现细节在代码注释。本文件只写能约束未来改动的规则。

## 定位

**Windows 11 的表面模型，本库自己的签名。**

- 骨架沿用 WinUI 3 / Fluent 2：4px 网格、32 高控件、4/8 圆角、半透明 control fill、单像素渐变控件边、Win11 的 accent 与状态色、WinUI 3 的动效节奏。
- 签名是本库自己的三件事：中性色与表面带冷色偏、accent 同时承担状态与主操作、密度保持 32 而不把桌面应用做成设置页。
- 不做 1:1 复刻：不自己绘制 Mica/Acrylic 模糊（材质由系统窗口提供），不复刻系统浮层的每一档数值，也不走 Linear 式的全黑重写。

一句话：**表面分层，控件半透明，一个 accent 收束主次，文字保持高对比。**

## 五条原则

1. **层级先于装饰。** 先让标题、正文、主操作、容器拉开差距；再谈颜色和阴影。
2. **一个 accent。** accent 只表示状态（选中、焦点、勾选、链接、进度）与主操作（primary 按钮、行主按钮），不做装饰色，也不做品牌色。
3. **边框有档位。** 分隔、控件、强调三档；不再用一个灰色画所有框。
4. **字号五档，字重三档。** 12 / 14 / 20 / 28 / 32；400 / 500 / 600。
5. **一个 PR 一个家族。** 令牌先于 recipe，recipe 先于展示层。

## 视觉预算

| 维度 | 预算 |
|---|---|
| Accent | 1 个色相，每屏最多 2 处，主操作计其中一处 |
| 表面 | canvas / surface / raised / overlay 四级；控件与字段另用半透明 control fill |
| 边框 | hairline / control / control strong 三档，控件边是这两端之间的单像素渐变 |
| 字号 | 12 / 14 / 20 / 28 / 32 |
| 字重 | 400 / 500 / 600 |
| 圆角 | 2（键帽）/ 4（控件）/ 8（卡片、浮层、对话框） |
| 阴影 | overlay / dialog / tooltip 三级；卡片不带阴影 |
| 图标 | 16 / 18 / 20 / 32 四个光学尺寸 |

超出预算的新值必须在 PR 里说明为什么现有档位不够；只加档，不改语义。

## Token 分层

三层，自下而上：

1. **Primitive**：中性阶、accent 阶、状态阶。只在 `theme` 包内使用。
2. **Semantic**：`Surface*`、`Control*`、`Border*`、`Text*`、`Accent*`、`Focus*`。组件只读这一层。
3. **Component**：按钮、输入、导航等 recipe 内的组合。不塞回 token。

不做兼容层：字段直接按语义命名（`Canvas`、`SurfaceRaised`、`BorderHairline`、`TextPrimary`、`Accent`），改名时一次改完所有调用点，由编译器兜底。`theme.Compile` 按 WinUI 的角色给基座主题的每个字段取令牌：`Surface` 取 control fill、`Border` 取 control stroke、`Focus` 取文字色、`Inverse` 取 `SurfaceRaised`，所以 MyGo 原生控件与本库的封装读同一条阶梯，不需要逐个改封装。`Accent` 与 `Selection` 仍指向 accent，原生的勾选、开关、滑块与文本选区随之上色。`SurfaceHover` 与 `SurfacePressed` 保持 subtle fill 阶梯：基座同时用它们画列表、表格、侧栏与日历行的 hover、无焦点时的选中行和令牌字段的 chip，这些本库改不了，而 WinUI 的 control fill 阶梯里没有能同时充当这些角色的档位。

## 颜色

两套调色板都按 Win11 的语义分层：表面是实色，控件是半透明填充，控件边是同一条描边在两端的不同透明度。控件不再各刷一块不透明凹槽。

### Dark

| 角色 | 值 | 说明 |
|---|---|---|
| canvas | `#1F2124` | 窗口底，Win11 `#202020` 的冷色版 |
| surface | `#25282C` | 侧栏、页面块 |
| raised | `#2B2E33` | 卡片、浮层面板 |
| overlay | `#34373D` | 菜单、tooltip |
| input / control fill | `white 5.9%` | 控件与字段共用同一档半透明底 |
| control fill hover | `white 8.2%` | |
| control fill pressed | `white 3.1%` | 按下比静止更暗，Win11 的按钮行为 |
| fill subtle / fill / strong | `white 4 / 7 / 11%` | 行 hover、选中、按下 |
| border / hairline | `white 6%` | 分隔线、浮层边缘 |
| border | `white 8%` | |
| border / strong | `white 14%` | 悬停、选中边缘 |
| control stroke / strong | `white 7% / 10%` | 单像素控件边的两端 |
| border disabled | `white 5%` | |
| text primary | `#FFFFFF` | 正文与标题 |
| text secondary | `#C3C7CD` | 说明、标签 |
| text tertiary | `#969CA4` | 元信息 |
| text description | `#ADB3BB` | 字段说明 |
| text label | `#D6DAE0` | 字段标签 |
| text placeholder | `#8A9098` | 占位符 |
| text disabled | `#71777F` | 禁用 |
| icon | `#AAB0B8` | 与 secondary 同档 |
| icon hover | `#FFFFFF` | |
| accent | `#60CDFF` | Win11 暗色 accent |
| accent hover | `#5ABCE9` | |
| accent active | `#53AAD2` | |
| accent fg | `#000000` | 填充上的字 |
| accent subtle | `accent 12%` | 选中底 |
| accent border | `accent 40%` | 选中边缘 |
| primary | `#60CDFF` | 与 accent 同值 |
| primary hover | `#5ABCE9` | |
| primary active | `#53AAD2` | |
| primary fg | `#000000` | |
| success | `#6CCB5F` | |
| warning | `#FCE100` | |
| error | `#FF99A4` | |
| error fill | `#C42B1C` | 危险确认按钮的实心填充 |
| info | accent | 不再单独维护信息蓝 |

### Light

| 角色 | 值 |
|---|---|
| canvas | `#F2F3F5` |
| surface | `#F8F9FB` |
| raised | `#FFFFFF` |
| overlay | `#FFFFFF` |
| input / control fill | `white 70%` |
| control fill hover | `#F9F9F9 50%` |
| control fill pressed | `#F9F9F9 30%` |
| fill subtle / fill / strong | `black 3.5 / 6 / 9%` |
| border / hairline | `black 6%` |
| border | `black 10%` |
| border / strong | `black 20%` |
| control stroke / strong | `black 6% / 16%` |
| border disabled | `black 5%` |
| text primary | `#1B1D21` |
| text secondary | `#5D626B` |
| text tertiary | `#686D75` |
| text description | `#666B73` |
| text label | `#3D4149` |
| text placeholder | `#6E737B` |
| text disabled | `#A2A6AD` |
| icon | `#5D626B` |
| icon hover | `#1B1D21` |
| accent | `#005FB8` |
| accent hover | `#186DBE` |
| accent active | `#317CC4` |
| accent fg | `#FFFFFF` |
| accent subtle | `accent 10%` |
| accent border | `accent 32%` |
| primary | `#005FB8` |
| primary hover | `#186DBE` |
| primary active | `#317CC4` |
| primary fg | `#FFFFFF` |
| success | `#0F7B0F` |
| warning | `#9D5D00` |
| error | `#C42B1C` |
| error fill | `#C42B1C` |
| info | accent |

亮色不是把深色反相：表面靠白与浅灰分层，控件用 70% 白填充压在浅底上，边框更淡，阴影承担更多深度；accent 换成 Win11 浅色主题的深蓝，保证白底上的对比度。

### Accent 使用地图

只在这些地方出现：

- 选中行：`accent subtle` 底 + 左 3×16 圆角条
- 标签页选中：2px 底边
- checkbox / radio / switch / slider 的选中态
- 文本控件聚焦时的底边（输入框、搜索框、下拉、选择器）
- 链接文字
- progress 的已完成段
- info 消息条
- primary 按钮与行主按钮的填充
- 文本框、下拉、选择器获得焦点或打开时的底边

不出现：普通卡片、标题、装饰性图标、状态栏文字、默认与幽灵按钮。

### 状态色

- 文字与图标用纯色（`success` / `warning` / `error`）。
- 背景用同色 8–12% 的 tint，不再用固定暗 RGB。
- 消息条按 Win11 InfoBar：tint 底 + 1px 同色描边 + 4 圆角，不画左侧色条。
- 危险确认按钮用实心 `error fill` + 白字，不用浅红底 + 深字。
- 暗色状态的纯色取 Win11 系统色（黄、绿、红都比浅色主题亮），深色底上仍保持对比。

### 图表分类色

- 多系列的分类身份取 `theme.ChartSeries(i)`：第 0 档是当前 accent（跟随自定义 accent），后 7 档是固定色相尺，浅暗两套分别调暗/调亮，保证 surface 上对比度不低于 4.7:1 / 5.5:1；超过 8 档循环。
- 状态绿、黄、红只表达反馈语义，不当普通分类色用；调用方在 `ChartSeries.Color` 显式给色时优先。
- 分类色不放进 `Tokens`：它是跨调色板稳定的系列身份尺，换自定义表面色板不应打乱系列色相，也不冻结进 `Tokens` 快照测试。色对只在包初始化建一次，按下标循环复用，不按调用次数新建 `LightDark` 对。

## 字体

- UI：`"Segoe UI Variable, Segoe UI, Microsoft YaHei UI"`。Latin 与数字走 Segoe，中文回退雅黑。
- 等宽：`"Cascadia Code, Consolas, monospace"`。
- 阶梯：

| 名称 | 字号 / 行高 | 字重 | 用途 |
|---|---|---|---|
| Meta | 12 / 18 | 400 | 表头、状态栏、徽标、键帽 |
| Control | 14 / 20 | 500 | 按钮、表格单元格、树行、菜单行 |
| Body | 14 / 22 | 400 | 正文、输入、说明 |
| Subtitle | 20 / 28 | 600 | 区块标题、对话框标题 |
| Title | 28 / 36 | 600 | 页面标题 |
| Display | 32 / 40 | 600 | 指标、空态数字 |

规则：

- 12px 不承载阅读文本，只做元信息。
- 20px 以下不用 600；控件标签用 500，避免中文发糊。
- 指标、表格、状态栏的数字使用 `tnum`。
- 中英混排不加字距；行高按表取值，不逐处微调。

## 几何

- 4px 网格。间距取 4 / 8 / 12 / 16 / 20 / 24 / 32 / 40 / 48。
- 控件高度保持 32（Small 24，Large 40）；这是库的密度主张。
- 圆角：控件与图标按钮 4，卡片、浮层、对话框与停靠窗口 8；2 只留给键帽和行指示条。Win11 不给浮层单独加一档，12 不再使用。
- 分隔线 1px；标题不再默认带通栏 hairline，靠间距分组。
- 页面区块间距 40；页面内边距 32；对话框 16 / 20（上下 / 左右）。

## 材质与浮层

| 级别 | Dark | Light |
|---|---|---|
| card | 无阴影；表面 + hairline | 无阴影；白面 + hairline |
| overlay | `0 8 24 rgba(0,0,0,.30)` + `0 2 6 rgba(0,0,0,.14)` | `0 8 24 rgba(0,0,0,.11)` + `0 2 6 rgba(0,0,0,.05)` |
| dialog | `0 20 48 rgba(0,0,0,.42)` + `0 4 12 rgba(0,0,0,.18)` | `0 20 48 rgba(0,0,0,.18)` + `0 4 12 rgba(0,0,0,.07)` |
| tooltip | `0 4 12 rgba(0,0,0,.24)` + `0 1 3 rgba(0,0,0,.10)` | `0 4 12 rgba(0,0,0,.08)` + `0 1 3 rgba(0,0,0,.04)` |

- 阴影是两层软投影，不是 ring；浮层的边缘由面板自己的 1px `border / hairline` 画出。
- 对话框遮罩：统一 0.60（`DialogScrimAlpha`），不按主题分档。
- 浮层必须先靠表面差与阴影分开，再靠边框；边框不是唯一手段。
- 材质不自绘：窗口开着 MyGo 的 `Vibrancy` 时，标题栏、工具栏、状态栏与导航面板改用半透明 tint 让系统 Mica/Acrylic 透出；没有材质或系统要求降低透明度时回退实色 canvas（`MaterialCanvas`/`MaterialSurface`）。模糊随壁纸与窗口内容变化，超出本库能控制的边界。

## 组件 Recipe

| 组件 | 规则 |
|---|---|
| Button / default | `control fill` 填充 + 1px 渐变控件边（上端 `control stroke strong` → 下端 `control stroke`）；hover 8.2%，pressed 3.1%，按下时边缘退回单色 |
| Button / outline | 1px `border control` + 透明底；只给需要“可见框”的场景 |
| Button / primary | accent 填充 + accent 前景（Dark 黑字，Light 白字）；hover / active 走 accent 阶梯 |
| Button / danger | 实心 `error fill` + 白字；不用浅红底 |
| Input | `control fill` 填充 + 2px 底边（`control stroke` → `control stroke strong`）；悬停时填充提一档（`control fill hover`），边框不变，与 WinUI 的 `TextControlBackgroundPointerOver` 一致；聚焦时底边换 accent，invalid 换 error；只读回到 surface；基座不给文本输入画焦点环，焦点提示就是这条 accent 底边 |
| Field | 标签 12/500，控件 6 下方；说明 12/tertiary，6 下方 |
| Nav | 选中 = accent subtle 底 + 左 3×16 accent 圆角条 + 文字 primary；hover `fill` 中性填充（7%）；图标与文字同档 |
| Focus ring | 文字色 2px、偏移 1，画在控件外侧；按钮、选择控件、标签页、行、步进器、滑块都有，文本输入没有（见 Input）。基座只画主笔；本库自绘的部件（复选、单选、取色器、区间滑块、节点控件）再补 WinUI 的 1px 对比内衬带 |
| Tabs | 选中 = 文字 primary + 2px accent 底边；未选中 = secondary |
| Table | 单元格 14；表头 12/500 secondary；行高 32；hairline 分隔；hover 4%；选中 accent subtle |
| Card | filled：raised 表面 + hairline，8 圆角，16 内边距；outline：透明底 + 1px `border`；subtle：静止无表面，hover `fill`、pressed `fill strong`。预览贴边并由圆角裁剪；头部前置图标 20 或自定义标记，距标题 12，尾端操作 4；标题 14/20 primary，说明 12/18 description 可换行；元信息行距头部 8、项间 8；正文与页脚各距上一段 12；页脚前端内容与尾端动作 8，动作被间隔推到右端。可点击时整卡是 button，hover/pressed 只换填充 |
| SettingsCard | raised 表面 + hairline，8 圆角，16 内边距，最小高 68；图标 20，距标题 20；标题 14/20 primary，说明 12/18 description，控件距标题列 24；可点击时右端 14 动作图标，hover `fill`、pressed `fill strong` |
| SettingsExpander | 头部同 SettingsCard，整行是 disclosure 触发器，hover/pressed 填充整行并取 8 圆角，右侧只留 4 给 32 的箭头；行缩进 56（16+20+20），最小高 52，上下 8，无圆角，顶线 hairline；静态行右内边距 44，可点击行 16 加 14 图标与 14 间距 |
| MessageBar | Win11 InfoBar：tint 底 + 1px 同色描边 + 4 圆角；图标 14；正文由调用方按控件档 14/20 排；不画左侧色条 |
| InfoBar | 同 MessageBar 的表面；开合以 `MotionNormal` 伸缩高度，把下方内容推开或合拢；关闭按钮为尾端 14 图标的边框按钮，名称由调用方给，点击自行收起，`OnClose` 只做通知 |
| Segmented | 轨道用 `fill subtle`，选中 pill 用 `control fill`；pill 内缩 2px 并在项间飞 |
| Dialog | overlay 表面，8 圆角，16/20 内边距；标题 20/600，最多两行；说明 12/secondary；动作行与说明间隔 12，动作之间 8；高度上限 756，超出时正文滚动；dialog 阴影 |
| Popover / Menu | overlay 表面 + hairline，8 圆角，overlay 阴影；行 14，内边距沿用现有行 recipe |
| Toast | overlay 表面 + hairline + overlay 阴影；标题 14，说明 12 |
| Empty | 图标 32 tertiary；标题 14；说明 12/tertiary；最大宽 320 |
| LineChart / BarChart / PieChart | 坐标刻度 12/18 secondary（`NoWrap`），数值轴 hairline 网格；折线 2px、独立面积 14% alpha、堆叠面积 85% alpha；柱/条形圆角 4（端点圆角随正负值）；十字线 `border strong` 1px、高亮点 10（2px raised 环）、横向选中行 `FillSubtle`；饼/环扇区选中径向外扩 3，环形图心 Title 20 + Meta 12，纯饼图用扇区旁浮层；hover 卡 raised + hairline + 4 圆角 + tooltip 阴影，过 60% 翻转避让，全部 `PassThrough`；名称、格式化、合计行标签与无障碍文案全由调用方给 |

## 状态矩阵

每个交互控件都要覆盖：

rest / hover / pressed / focus / disabled / selected / invalid。

- rest / hover / pressed 三者都要能分开；按下可以比静止更暗（Win11 的 control fill pressed 就是更低的透明度），但不能只改文字。
- focus 永远可见，不依赖 hover。
- disabled 降低文字与边框，不降低布局尺寸。
- invalid 同时给边框、tint 与说明文字，不只换边框色。

## 验收

### 五个基准场景

1. 表单：输入、校验、禁用、只读。
2. 数据：表格、筛选、分页、空态。
3. 浮层：菜单、对话框、toast 同屏。
4. 导航：侧栏、标签、树。
5. 概览：指标卡、消息条、空态。

每套场景在 Dark 与 Light 下各出一张 1280×860 的 2x 预览：

```sh
just scenes
```

输出在 `preview/scenes/`（已忽略，不进仓库）。这是人工评审材料，不是像素快照。

### 定量

- 正文与元信息 ≥ 4.5:1；禁用态与占位符 ≥ 3:1；大字 ≥ 3:1；focus ring ≥ 3:1（文字色的环在两套主题的各表面上都远超此值）。
- 相邻表面靠填充、hairline 与阴影分层，不要求最小亮度差：Win11 亮色的 canvas `#F3F3F3` 与 raised `#F9F9F9` 只差约 2 L*，两条 1px 线（hairline 与控件边）才是分开它们的依据。
- 边框与表面的反差控制在 1.1–1.8:1：hairline 只需看得出边界，控件边要比 hairline 重一档。
- 每屏 accent ≤ 2 处；字号 ≤ 5 档。
- 文本对比度与 token 取值由人工表核对；若加自动审计测试，单独评审。

### 定性

1. 第一眼落在标题、主操作还是数据？只能有一个。
2. 去掉所有颜色后，层级还成立吗？
3. 有没有两个元素只差“一点点”却承担不同角色？
4. 这一屏有多少条 1px 线？能减半吗？
5. 浮层是真的浮起来，还是只换了底色？
6. 中英文与数字在同一行时，视觉重量一致吗？

## 变更流程

1. 先改 token，再改 recipe，最后改展示层；每一步单独 PR。
2. 调色板、圆角与字号基数被 `theme/parity_test.go` 冻结。有意的视觉改版必须在同一个 PR 更新期望值，并在 PR 里说明是改版不是漂移。
3. `website/src/styles/tokens.css` 镜像 token；改 token 的 PR 必须同步站点变量。
4. 不做像素快照测试；用基准场景预览做人工评审。
5. 发版说明写清视觉改动与破坏性变化；调用方 API 不变。

## Do / Don't

- Do 用 token；Don't 在组件里写裸色值。
- Do 三档边框；Don't 给每一组都画框。
- Do 用一个 accent 同时表示状态与主操作；Don't 让 accent 出现在装饰、普通卡片或默认按钮上。
- Do 让控件半透明地叠在表面上；Don't 给每个控件单独刷一块不透明底。
- Do 14px 承载控件文字；Don't 用 12px 排正文。
- Do 保持 32 密度；Don't 混用 30 / 34。
- Do 用间距分组；Don't 用通栏 hairline 分组。
- Do 让浮层靠阴影与表面浮起；Don't 靠 1px 白 ring。
- Do 在两种主题下同时验收；Don't 只调深色。
