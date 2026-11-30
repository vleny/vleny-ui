# 设计系统

本文件定义 Vleny UI 的视觉契约：颜色、字体、几何、材质与组件 recipe。改视觉先读这里；与代码冲突时，以本文件为方向、以 `theme/tokens.go` 与 `ui/tokens.go` 为当前实现，两者在同一次改动中对齐。

长期取舍记在 [DECISIONS](DECISIONS.md)，实现细节在代码注释。本文件只写能约束未来改动的规则。

## 定位

**Fluent 2 的骨架，本库自己的签名。**

- 骨架沿用 Fluent 2：4px 网格、32 高控件、4/8 圆角、状态与层级模型、WinUI 3 的动效节奏。
- 签名是本库自己的三件事：冷中性表面、单一 Fluent 蓝 accent、高对比中性主按钮。
- 不做 1:1 复刻（L-013），也不走 Linear 式的全黑重写。

一句话：**文字提亮，结构退后，表面分层，色彩收敛。**

## 五条原则

1. **层级先于装饰。** 先让标题、正文、主操作、容器拉开差距；再谈颜色和阴影。
2. **一个 accent。** accent 只表示状态（选中、焦点、勾选、链接），不承担品牌填充。
3. **边框有档位。** 分隔、控件、强调三档；不再用一个灰色画所有框。
4. **字号六档，字重三档。** 12 / 13 / 14 / 16 / 20 / 28；400 / 500 / 600。
5. **一个 PR 一个家族。** 令牌先于 recipe，recipe 先于展示层。

## 视觉预算

| 维度 | 预算 |
|---|---|
| Accent | 1 个色相，每屏最多 2 处 |
| 表面 | canvas / surface / raised / overlay 四级，另有 input 凹槽 |
| 边框 | hairline / control / strong 三档透明度 |
| 字号 | 12 / 13 / 14 / 16 / 20 / 28 |
| 字重 | 400 / 500 / 600 |
| 圆角 | 2（键帽）/ 4（控件）/ 8（面板）/ 12（浮窗） |
| 阴影 | card / overlay / dialog 三级 |
| 图标 | 16 / 18 / 20 / 32 四个光学尺寸 |

超出预算的新值必须在 PR 里说明为什么现有档位不够；只加档，不改语义。

## Token 分层

三层，自下而上：

1. **Primitive**：中性阶、accent 阶、状态阶。只在 `theme` 包内使用。
2. **Semantic**：`Surface*`、`Border*`、`Text*`、`Accent*`、`Focus*`。组件只读这一层。
3. **Component**：按钮、输入、导航等 recipe 内的组合。不塞回 token。

不做兼容层：字段直接按语义命名（`Canvas`、`SurfaceRaised`、`BorderHairline`、`TextPrimary`、`Accent`），改名时一次改完所有调用点，由编译器兜底。`theme.Compile` 把基座的 `Accent`、`Selection`、`Focus` 指向 accent，MyGo 原生的勾选、开关、滑块与焦点环随之上色，不需要逐个改封装。

## 颜色

### Dark

| 角色 | 值 | 说明 |
|---|---|---|
| canvas | `#0E1015` | 窗口底 |
| surface | `#16191F` | 侧栏、页面块 |
| raised | `#1F232B` | 卡片、浮层面板 |
| overlay | `#2A2F38` | 菜单、tooltip |
| input | `#12151B` | 输入凹槽，低于 surface |
| border / hairline | `white 6%` | 分隔线 |
| border / control | `white 10%` | 输入、次要按钮 |
| border / strong | `white 16%` | 悬停、选中边缘 |
| text primary | `#E6E8ED` | 正文与标题 |
| text secondary | `#A7ACB6` | 说明、标签 |
| text tertiary | `#7C828D` | 元信息、占位 |
| text description | `#9AA0AA` | 字段说明 |
| text label | `#C3C7CF` | 字段标签 |
| text placeholder | `#6E747E` | 占位符 |
| text disabled | `#565C66` | 禁用 |
| icon | `#9AA0AA` | 与 secondary 同档 |
| icon hover | `#E6E8ED` | |
| accent | `#4CC2FF` | Fluent 蓝 |
| accent hover | `#6BD2FF` | |
| accent active | `#2FA8E0` | |
| accent fg | `#061724` | 填充上的字 |
| accent subtle | `accent 10%` | 选中底 |
| accent border | `accent 45%` | 选中边缘 |
| primary | `#E8EAEE` | 近白主按钮 |
| primary hover | `#F2F3F6` | |
| primary active | `#D2D5DB` | |
| primary fg | `#0E1015` | |
| success | `#57C98A` | |
| warning | `#E3B25C` | |
| error | `#EC6A70` | |
| info | accent | 不再单独维护信息蓝 |

### Light

| 角色 | 值 |
|---|---|
| canvas | `#F0F2F5` |
| surface | `#FFFFFF` |
| raised | `#FFFFFF` |
| overlay | `#FFFFFF` |
| input | `#FFFFFF` |
| border / hairline | `black 7%` |
| border / control | `black 14%` |
| border / strong | `black 22%` |
| text primary | `#171A1F` |
| text secondary | `#5B616B` |
| text tertiary | `#7E848E` |
| text description | `#666C76` |
| text label | `#3C424B` |
| text placeholder | `#8A9099` |
| text disabled | `#A6ABB3` |
| icon | `#5B616B` |
| icon hover | `#171A1F` |
| accent | `#0F6CBD` |
| accent hover | `#115EA3` |
| accent active | `#0C4A82` |
| accent fg | `#FFFFFF` |
| accent subtle | `accent 8%` |
| accent border | `accent 35%` |
| primary | `#1A1D23` |
| primary hover | `#2A2E35` |
| primary active | `#0E1015` |
| primary fg | `#FFFFFF` |
| success | `#1F7A46` |
| warning | `#8A5A12` |
| error | `#B02A33` |
| info | accent |

亮色不是把深色反相：表面靠白与浅灰分层，边框更淡，阴影承担更多深度；accent 换成更深的 Fluent 蓝，保证白底上的对比度。

### Accent 使用地图

只在这些地方出现：

- focus ring（2px，offset 2）
- 选中行：`accent subtle` 底 + 左 2px 实色条
- 标签页选中：2px 底边
- checkbox / radio / switch / slider 的选中态
- 链接文字
- progress 的已完成段
- info 消息条

不出现：主按钮填充、普通卡片、标题、装饰性图标、状态栏文字。

### 状态色

- 文字与图标用纯色（`success` / `warning` / `error`）。
- 背景用同色 8–10% 的 tint，不再用固定暗 RGB。
- 消息条：tint 底 + 左侧 2px 实色条，无边框。
- 危险确认按钮用更深的 error 填充 + 白字，不用浅红底 + 深字。

## 字体

- UI：`"Segoe UI Variable, Segoe UI, Microsoft YaHei UI"`。Latin 与数字走 Segoe，中文回退雅黑。
- 等宽：`"Cascadia Code, Consolas, monospace"`。
- 阶梯：

| 名称 | 字号 / 行高 | 字重 | 用途 |
|---|---|---|---|
| Meta | 12 / 16 | 400 | 表头、状态栏、徽标、键帽 |
| Control | 13 / 18 | 500 | 按钮、表格单元格、树行、菜单行 |
| Body | 14 / 22 | 400 | 正文、输入、说明 |
| Title | 16 / 24 | 600 | 区块标题、对话框标题 |
| Page | 20 / 28 | 600 | 页面标题 |
| Display | 28 / 36 | 600 | 指标、空态数字 |

规则：

- 12px 不承载阅读文本，只做元信息。
- 16px 以下不用 600；用 500 区分控件标签，避免中文发糊。
- 指标、表格、状态栏的数字使用 `tnum`。
- 中英混排不加字距；行高按表取值，不逐处微调。

## 几何

- 4px 网格。间距取 4 / 8 / 12 / 16 / 20 / 24 / 28 / 32 / 40 / 48。
- 控件高度保持 32（Small 24，Large 40）；这是库的密度主张。
- 圆角：控件 4，卡片与面板 8，浮窗 12；2 只留给键帽。现有的 6 收进 4 或 8。
- 分隔线 1px；标题不再默认带通栏 hairline，靠间距分组。
- 页面区块间距 28；页面内边距 32；对话框 20 / 24。

## 材质与浮层

| 级别 | Dark | Light |
|---|---|---|
| card | 无阴影；表面 + hairline | 无阴影；白面 + hairline |
| overlay | `0 8 24 rgba(0,0,0,.32)` | `0 8 24 rgba(0,0,0,.12)` |
| dialog | `0 24 64 rgba(0,0,0,.50)` | `0 24 64 rgba(0,0,0,.20)` |
| tooltip | `0 4 12 rgba(0,0,0,.28)` | `0 4 12 rgba(0,0,0,.10)` |

- 去掉 1px 白 18% 的 ring；浮层的边缘用 `border / hairline`。
- 对话框遮罩：Dark 0.60，Light 0.35。
- 浮层必须先靠表面差与阴影分开，再靠边框；边框不是唯一手段。

## 组件 Recipe

| 组件 | 规则 |
|---|---|
| Button / default | 无边框，`white 5%` 填充；hover 8%，pressed 12%。不再像输入框 |
| Button / outline | 1px `border control` + 透明底；只给需要“可见框”的场景 |
| Button / primary | 高对比中性填充（Dark 近白，Light 近黑），不用 accent |
| Button / danger | 深 error 填充 + 对比色文字；不用浅红底 |
| Input | input 凹槽 + 1px `border control`；hover `strong`；focus accent ring；error 用 error 边框 + 8% tint |
| Field | 标签 12/500，控件 6 下方；说明 12/tertiary，6 下方 |
| Nav | 选中 = accent subtle 底 + 左 2px accent + 文字 primary；hover 5% 中性填充；图标与文字同档 |
| Tabs | 选中 = 文字 primary + 2px accent 底边；未选中 = secondary |
| Table | 单元格 13；表头 12/500 secondary；行高 32；hairline 分隔；hover 4%；选中 accent subtle |
| MetricCard | raised 表面，8 圆角，20 内边距；数字 28/600 tnum；标签 13/500；说明 12/tertiary；可点击时 hover 4% |
| MessageBar | tint 底，无边框，左 2px 实色条；图标 14；文字 13 |
| Dialog | overlay 表面，8 圆角，20/24 内边距；标题 16/600；说明 13/secondary；dialog 阴影 |
| Popover / Menu | overlay 表面，8 圆角，overlay 阴影；行 13，内边距沿用现有行 recipe |
| Toast | overlay 表面 + hairline + overlay 阴影；标题 13/500，说明 12 |
| Empty | 图标 32 tertiary；标题 14/500；说明 13/secondary；最大宽 320 |

## 状态矩阵

每个交互控件都要覆盖：

rest / hover / pressed / focus / disabled / selected / invalid。

- hover 与 pressed 的差至少两档填充；不能只改文字。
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

- 正文对比度 ≥ 4.5:1；大字 ≥ 3:1；focus ring ≥ 3:1。
- 相邻表面亮度差 ≥ 3 L*；边框与表面的反差控制在 1.3–1.8:1。
- 每屏 accent ≤ 2 处；字号 ≤ 6 档。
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
2. 调色板、圆角与字号基数被 `theme/parity_test.go` 冻结（L-009）。有意的视觉改版必须在同一个 PR 更新期望值，并在 PR 里说明是改版不是漂移。
3. `website/assets/site.css` 镜像 token；改 token 的 PR 必须同步站点变量。
4. 不做像素快照测试；用基准场景预览做人工评审。
5. 发版说明写清视觉改动与破坏性变化；调用方 API 不变。

## Do / Don't

- Do 用 token；Don't 在组件里写裸色值。
- Do 三档边框；Don't 给每一组都画框。
- Do 一个 accent；Don't 用 accent 填主按钮。
- Do 13px 承载控件文字；Don't 用 12px 排正文。
- Do 保持 32 密度；Don't 混用 30 / 34。
- Do 用间距分组；Don't 用通栏 hairline 分组。
- Do 让浮层靠阴影与表面浮起；Don't 靠 1px 白 ring。
- Do 在两种主题下同时验收；Don't 只调深色。
