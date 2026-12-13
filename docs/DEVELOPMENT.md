# 开发指南

面向修改本库的人。使用方式见 [README](../README.md)，硬边界见 [DECISIONS](DECISIONS.md)，Agent 速查见 [AGENTS](../AGENTS.md)。

## 环境

Go 1.27.3+。直接依赖只有 `github.com/egoist/mygo v1.0.0-beta.12.0.20261213015612-eb38d5f9144b`。

```sh
go build ./...
go vet ./...
go test ./...
gofmt -l .
```

CI（`.github/workflows/ci.yml`）在 push 和 PR 上跑 build、vet、test，再用 Bun 构建文档站，确认内容能通过 Astro 与 Pagefind。

根目录的 `justfile` 把常用命令收成一组 recipe，`just --list` 列出全部：

```sh
just check    # fmt-check、build、vet、test，合并前的完整门槛
just gallery  # 打开组件画廊
just png data out.png  # 渲染单页 PNG，尾部可再给宽高
just previews # 重新生成 website/src/assets/previews/
just docs     # 构建文档站到 website/dist
just website  # 构建文档站并在 http://localhost:4321 预览
just web      # 浏览器里跑画廊（mygo dev）
```

`just check` 比 CI 多一道 `gofmt` 检查。CI 不依赖 just，仍直接调用 `go`。脚本 recipe 以 sh 运行，Windows 上需要 PATH 里有 sh（Git Bash 自带）。

## 代码分工

| 位置 | 职责 |
|---|---|
| `ui/`（包 `vlenyui`） | 一个扁平包：页面骨架、通用控件、布局辅助、停靠布局与节点编辑器 |
| `ui/graph/`（包 `graph`） | 节点编辑器的图模型、选择、命令与序列化；只依赖标准库，不依赖 `ui` |
| `theme/tokens.go` | `Tokens` 结构与 `Dark()` / `Light()` 两套调色板值 |
| `theme/scale.go` | 字号/行高阶梯、圆角阶梯、字号基数与对话框视觉策略 |
| `theme/roles.go` | 包级角色颜色：原生角色取 `s.Palette`，其余是 `s.LightDark` 对 |
| `theme/theme.go` | `Compile` 把令牌映射到 MyGo 主题；`Of` / `OfTheme` / `OfPainter` 取令牌快照；混合、对比度与阴影 |
| `theme/apply.go` | `Theme` / `LightTheme` 共享主题，`Apply` / `FollowSystem` 运行时切换，`Dynamic` 与原生控件的主题变体 |
| `ui/icons/` | 内嵌的常用 Lucide SVG 图标 |
| `ui/tokens.go` | DIP 度量、字号阶梯常量的兼容转发、共享主题 `Theme()` / `LightTheme()` 的薄转发 |
| `ui/motion.go` | 时长、曲线、入场位移 |
| `internal/match/` | 模糊匹配；画廊侧栏与命令面板共用 |
| `internal/repo/` | 仓库级检查：依赖边界、源码规则、文档与符号同步、版本与令牌镜像 |
| `cmd/gallery/` | 演示程序：组件画廊，不属于库 API |
| `cmd/internal/demoui/` | 画廊共用的展示辅助件，不属于库 API |
| `website/` | 文档站：Astro + Bun，内容在 `src/content/`，不属于库 API |

不维护逐文件清单；以 `go doc` 和源码为准。

## 分层与令牌流

`ui` 是一个扁平包：所有控件都在 `vlenyui` 下，`ui/graph` 是唯一子包，且只做图模型，不依赖界面。扁平结构让控件、令牌和薄封装共享同一个包作用域，也避免 MyGo 1.0 的隐式父元素模型被层层包装打散；`theme` 与 `ui/graph` 都能单独理解，前者不导入 `vlenyui`，后者只依赖标准库。

颜色分三层，改一处不会要求全仓替换：

1. **调色板值**：`theme/tokens.go` 的 `Tokens` 与 `Dark()` / `Light()` 是唯一数值来源；字号阶梯与圆角在 `theme/scale.go`。
2. **包级角色**：`theme/roles.go` 给每个语义角色起名。原生角色（`Canvas`、`ControlFill`、`TextPrimary`、`Accent`、`Success` 等）直接是 `s.Palette` token，跟随窗口或 `Themed` 子树的主题；组件自己的中性色与状态色是 `s.LightDark` 对，在绘制时按外观解析。组件样式直接读这些角色，不取 `theme.Of()` 快照。
3. **动态出口**：只有自定义调色板必须改变、静态角色又表达不了的角色才用 `theme.Dynamic`。需要颜色计算、读自定义调色板或写 `Draw`/`DrawOver` 时，用 `theme.OfTheme`；`Draw` 里用 `theme.OfPainter`，它取画笔实际使用的主题（含 `Themed` 子树与非活动窗口的弱化 accent）。构造器取构建期度量用 `theme.Snapshot`：它不建立主题依赖，在视图体与 `DynamicOn` 构建函数里读取是安全的。

`theme.Compile` 把一份 `Tokens` 映射成 MyGo 的主题，并登记这份调色板供 `OfTheme` 查找；`theme.Apply` 是运行时切换的推荐入口，它把窗口的原生主题与库令牌一起更新：原生控件读编译后的 `ui.Theme`，本库角色读同一份令牌。`Theme()` / `LightTheme()` 返回共享编译主题，只读。系统外观用 `theme.FollowSystem()`。

一次视觉改动的路径是：先确认现有阶梯能否表达；不能才在 `theme/tokens.go` 或 `theme/scale.go` 加值，再在 `theme/roles.go` 给它一个语义名，最后让 recipe 读角色。不要在组件里写裸值，也不要把 `theme.Of()` 的值存进长期变量——那会冻结外观。

## 演示程序

仓库里有一个演示，不属于库 API：

```sh
go run ./cmd/gallery   # 组件画廊，按控件家族分页；多数控件带参数调试台
```

无头渲染单页 PNG，用于评审或站点预览图：

```sh
go run ./cmd/gallery -page data -png gallery-data.png
```

画廊侧栏与命令面板共用同一套模糊匹配（`internal/match`）：既接受中英文子串，也接受单个词内按顺序跳过一两个字符的匹配；查询按空格分词，每个词都要命中。两者还共用 `cmd/gallery/search.go` 的 `searchAliases` 关联词，所以中英文同义词补一次就够。新增控件时把读者可能输入的同义词补进 `searchAliases`；家族级的词会保留整个家族，指向单个控件的词只放在那个控件上，命令面板也靠它找到该控件。

### 在浏览器运行

MyGo 自带 web 后端，画廊可以跑在浏览器里。开发时用 dev 命令：它编译成 WebAssembly，在 `http://localhost:5174` 起静态服务并打开页面，Go 代码变化后自动重编译、刷新：

```sh
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.12.0.20261213015612-eb38d5f9144b dev -web ./cmd/gallery
```

端口冲突时加 `-port 5185` 换成别的端口。

构建可部署的静态站：

```sh
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.12.0.20261213015612-eb38d5f9144b build -platform web ./cmd/gallery
```

产物在 `cmd/gallery/dist/web/`：`index.html`、`wasm_exec.js` 和约 15 MB 的 `*.wasm`。这是纯静态目录，可以交给任意 Web 服务器；需要保证 `.wasm` 以 `application/wasm` 返回，否则 `WebAssembly.instantiateStreaming` 会拒绝加载，浏览器还需要支持 WebGL 2。部署时建议对 wasm 开启 gzip，传输体积会明显下降。`.github/workflows/pages.yml` 在 `cmd/gallery/` 变更时自动构建并部署到 GitHub Pages。

浏览器后端还有几处限制，画廊已针对它们做了适配：

- 没有应用标题栏，`ui.Current().TitleBar().Get().Height` 为 0，`TitleBar` 不绘制；画廊把导航折叠按钮放进工具栏。
- 没有桌面通知、原生文件对话框和全局快捷键。
- 读屏软件读不到画布里的原生 UI。
- 宽度小于 720 时导航折叠成图标轨道，状态栏和工具栏的次要动作也会收起；内容页一次只画族里的一个组件（页头下方用下拉切换），调试台默认折起，图标页按批加载，让滚动时只重建一屏的行。

## 新增控件

1. **先找基座**：MyGo 是否已有行为、焦点、键盘与无障碍？有就薄封装。
2. **决定封装方式**：能从返回元素改外观就薄封装；基座把外观写死时才用 Element 组合纯视觉外壳。不要复制基座行为。
3. **定 API**：构造器不接收 `*ui.Context`，它挂到调用当下的隐式父元素栈；需要窗口服务时在视图或 handler 里取 `ui.Current()`。文本/数值参数用 `ui.StringValue` / `ui.FloatValue`；选项列表用 `ui.ListValue`；多选用 `*ui.Set`，单选用 `*ui.Signal`；两个以上字段用 `Props`；可选回调接受 `nil`；零值可用；只有编程错误可以 panic；需要基座方法时返回类型化元素，静态 helper 返回根 `ui.Element`，需要报告是否绘制时返回 `bool`。
4. **取令牌**：颜色读 `theme/roles.go` 的包级角色；字号与圆角用 `theme/scale.go`；DIP 度量用 `ui/tokens.go`；动效用 `ui/motion.go`。只有自定义调色板、颜色计算或 `Draw`/`DrawOver` 才用 `theme.OfTheme`/`OfPainter` 快照。不要写裸值；新增一档先说明理由。
5. **写注释**：英文，解释为什么和边界，不重复代码。调用方须知写进导出函数的 doc comment。
6. **不记决策编号**：为什么这样做写在代码注释里，调用方须知写进站点文档。只有「不做就会挡住后来人」的硬边界才进 `docs/DECISIONS.md`，那里不写实现细节、PR 编号或变更史。
7. **更新文档**：文档按概念分页，写在 `website/src/content/docs/<家族>/<id>.md`；frontmatter 的 `entries` 列出该页覆盖的全部 Go 符号，正文首屏给摘要与入口表，下面按入口分节。兄弟形态与薄封装并进同一页；符号换页时更新两边页面的 `entries`。只有出现新的控件家族或改变定位的能力，才动 README 与 `website/src/data/families.ts`；不要加文件表。

### 基座构造器的挂载位置

MyGo 的基座构造器在调用当下就把节点挂到当前父节点。`CollapsibleBase`、`AccordionBase`、`MenuBase` 一类会同时产出多个部件或依赖父节点的基座，必须在 `Children` 闭包里创建；否则部件挂到调用方的父级，面板跑到触发器上方，返回元素也不含触发器。本库的 `NavPane` 同理：先拿 `*NavPaneParts`，再在 `nav.Root.Children` 里用 `nav.Item` / `nav.Section` 建行，行才落在侧栏里。

### 薄封装与纯组合

- 薄封装：`ui.ProgressBar`、`ui.Spinner`、`ui.TooltipBase`、`ui.SelectBase`、`ui.MenuBase` 等，基座允许从返回元素上改外观。
- 纯组合：`ui.Badge`、`ui.Avatar` 在构建时写死外观；用 Element 组合外壳，照搬角色与名称语义，但不重写行为。
- 没有基座对应物的 `Empty`、`Skeleton` 同样纯组合；`Skeleton` 不做脉冲动画。

## 令牌

- 颜色：`theme/tokens.go` 存调色板值，`theme/roles.go` 给出组件读取的包级角色。组件只读角色；`theme.Of()` / `Snapshot` / `OfTheme` / `OfPainter` 返回快照，只用于自定义调色板、颜色计算与 `Draw`。构造器取构建期度量用 `Snapshot`，绑定里要跟随主题用 `Of`。
- 字号阶梯、圆角与字号基数：`theme/scale.go`。
- DIP 度量：`ui/tokens.go`，按家族分块；字号/行高阶梯：`theme/scale.go`。
- 动效：`ui/motion.go`。
- 运行时切换：`theme.Apply(tokens)` 同时更新原生主题与令牌；`theme.FollowSystem()` 跟随系统。二者都在视图、handler 或 effect 里调用。原生控件主题用 `theme.Compile` 编译，`Theme()` / `LightTheme()` 返回共享只读主题。
- 组件内只保留以调用方尺寸为基准的比例与插值（如 `avatarInitialScale`、`radioDotRectState`），它们不是独立的一档。
- 节点主体内的控件按画布密度排版：24 高的值行、`MetaSize` 字号，完整尺寸的控件放进 `Popover`；细则见 `website/src/content/docs/graph/nodeeditor.md` 的「节点内控件」。
- 改颜色前先读 `docs/DESIGN.md` 的预算与阶梯，再看 `theme/tokens.go` 与 `theme/roles.go` 的注释；不要只改一个值。

## 显示缩放

布局、字号与描边都按 DIP 走；显示器缩放与 `WM_DPICHANGED` 由 MyGo 处理，视图不用跟着改。只有按设备像素生成的资源——解码的位图、缓存的路径几何——需要当前缩放：构建期读 `ui.Current().Scale()`，放进 `Effect` 里，换屏时重建。

```go
scale := ui.Current().Scale()
ui.Effect(func() {
	icon = decodeIcon(16 * scale.Get()) // 1x、1.25x、1.5x、2x
})
```

`Painter.Scale()` 只在绘制期可用，那时元素已经建好，不能拿它补救构建期资源。`ui.Tester.SetScale` 模拟换屏；回归见 `ui/acceptance_test.go` 的 `TestViewRebuildsForDisplayScale`。

## 测试

- 行为与几何：`ui.Tester` 驱动点击、键盘、布局；断言状态、回调、度量。
- 纯逻辑：表驱动测试。
- 不写像素级快照。
- 可变长列表每项给元素 `.Key(...)`；同父重复 Key 会记日志并在 Inspector 报出，不 panic。
- 渲染函数里不同步解码或读图。
- build、vet、test 必须全过。
- 新增或改动控件后跑 `go run ./cmd/gallery` 看它和邻居是否一致；`-page` 与 `-png` 可渲染单页给评审看，不当作像素快照。

## 动效

- 时长用 `MotionFaster`、`MotionFast`、`MotionNormal`；曲线用 `EaseEnter`、`EaseExit`、`EaseOut`、`EaseStandard`。
- 只给改变含义的变化加动效；循环动画只保留 `Spinner`。
- 浮层进入用 `overlayEnter`；关闭时 MyGo 把离开的元素复制成 ghost，退出动画在 ghost 上播放。
- 减少动态时让 MyGo 直接落位。

## 提交与 PR

- 功能改动默认 `git worktree` + PR；单行文档等可直接提交 `main`。
- 一个 PR 只做一件事。
- 提交、PR、文档不加 AI 署名或 `Co-Authored-By`。
- 合并前跑 `just check`（即 `gofmt -l .`、build、vet、test）并全过；CI 会再跑一遍 build、vet、test。

## 发布

1. `main` 上 build、vet、test 全过。
2. 打 tag：`git tag v0.x.y && git push origin v0.x.y`。
3. GitHub Release 写变更与破坏性改动；消费方升级单独开 PR，一次只改一个软件，跑该软件的完整检查。临时 `replace` 在合并前去掉。

## 文档

- `README.md`：使用者。仓库宣传、安装、快速开始、文档与演示入口、范围与版本；细节交给文档站和本文件。
- `docs/DEVELOPMENT.md`：贡献者。本文件。
- `docs/DESIGN.md`：视觉契约。颜色、字体、几何、材质与组件 recipe；改视觉前先读。
- `docs/DECISIONS.md`：只记硬边界；实现理由写在代码注释与站点文档。
- `AGENTS.md`：Agent 每次任务都要用的规则，保持精简。
- 代码示例一律以 `vui` 别名引用本包（`vui "github.com/vleny/vleny-ui/ui"`），不直接写包名 `vlenyui`。
