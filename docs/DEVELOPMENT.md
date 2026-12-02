# 开发指南

面向修改本库的人。使用方式见 [README](../README.md)，长期约束见 [DECISIONS](DECISIONS.md)，Agent 速查见 [AGENTS](../AGENTS.md)。

## 环境

Go 1.27.3+。直接依赖只有 `github.com/egoist/mygo v0.10.1-0.20261201050417-1272cd35872c`。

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
| `ui/`（包 `vlenyui`） | 页面骨架、通用控件、布局辅助 |
| `ui/bind/` | 读数契约：`Quality`、`Reading`、`Source`/`Sink`/`Binding`、`Tag`；不含任何控件 |
| `ui/industrial/` | 工业读数控件：Gauge、Knob、LED、Tank、Thermometer、SevenSegment、AlarmBanner |
| `theme/` | 调色板、主题编译、`theme.Of(c)`、阴影层级 |
| `ui/icons/` | 内嵌的常用 Lucide SVG 图标 |
| `ui/tokens.go` | DIP 度量、字号/行高阶梯、共享主题 `Theme()` 与 `LightTheme()` |
| `theme/tokens.go` | 颜色、字号基数、圆角、主题编译设置 |
| `ui/motion.go` | 时长、曲线、入场位移 |
| `cmd/gallery/` | 演示程序：组件画廊，不属于库 API |
| `cmd/plant/` | 演示程序：工业 HMI 与过程仿真，不属于库 API |
| `website/` | 文档站：Astro + Bun，内容在 `src/content/`，不属于库 API |
| 根 `dependency_test.go` | 遍历模块内所有包，守住依赖边界 |

不维护逐文件清单；以 `go doc` 和源码为准。

## 演示程序

仓库里有两个演示，都不属于库 API：

```sh
go run ./cmd/gallery   # 组件画廊，按控件家族分页；多数控件带参数调试台
go run ./cmd/plant     # 工业 HMI，R-101 反应釜仿真
```

无头渲染单页 PNG，用于评审或站点预览图：

```sh
go run ./cmd/gallery -page data -png gallery-data.png
go run ./cmd/plant -page trends -png plant-trends.png
```

画廊侧栏与命令面板共用同一套模糊匹配（`internal/match`）：既接受中英文子串，也接受单个词内按顺序跳过一两个字符的匹配；查询按空格分词，每个词都要命中。两者还共用 `cmd/gallery/search.go` 的 `searchAliases` 关联词，所以中英文同义词补一次就够。新增控件时把读者可能输入的同义词补进 `searchAliases`；家族级的词会保留整个家族，指向单个控件的词只放在那个控件上，命令面板也靠它找到该控件。

### 在浏览器运行

MyGo 自带 web 后端，画廊可以跑在浏览器里。开发时用 dev 命令：它编译成 WebAssembly，在 `http://localhost:5174` 起静态服务并打开页面，Go 代码变化后自动重编译、刷新：

```sh
go run github.com/egoist/mygo/cmd/mygo@v0.10.1-0.20261201050417-1272cd35872c dev -web ./cmd/gallery
```

端口冲突时加 `-port 5185` 换成别的端口。

构建可部署的静态站：

```sh
go run github.com/egoist/mygo/cmd/mygo@v0.10.1-0.20261201050417-1272cd35872c build -platform web ./cmd/gallery
```

产物在 `cmd/gallery/dist/web/`：`index.html`、`wasm_exec.js` 和约 15 MB 的 `*.wasm`。这是纯静态目录，可以交给任意 Web 服务器；需要保证 `.wasm` 以 `application/wasm` 返回，否则 `WebAssembly.instantiateStreaming` 会拒绝加载，浏览器还需要支持 WebGL 2。部署时建议对 wasm 开启 gzip，传输体积会明显下降。`.github/workflows/pages.yml` 在 `cmd/gallery/` 变更时自动构建并部署到 GitHub Pages。

浏览器后端还有几处限制，画廊已针对它们做了适配：

- 没有应用标题栏，`c.TitleBar().Height` 为 0，`TitleBar` 不绘制；画廊把导航折叠按钮放进工具栏。
- 没有桌面通知、原生文件对话框和全局快捷键。
- 读屏软件读不到画布里的原生 UI。
- 宽度小于 720 时导航折叠成图标轨道，状态栏和工具栏的次要动作也会收起；内容页一次只画族里的一个组件（页头下方用下拉切换），调试台默认折起，图标页按批加载，让滚动时每帧的重建只承担一屏的量。

### 工业 HMI 演示

`cmd/plant` 内置 R-101 反应釜单元的仿真，六个页面：总览（工艺流程图、现场仪表、报警横幅）、趋势（1/5/15 分钟窗口，坏值断线）、控制（旋钮与设备开关，700 ms 设备确认，高温联锁）、报警（活动列表、确认与事件日志）、诊断（测点质量、通信断开、故障注入）、接入（适配器骨架与换真实协议的步骤）。

演示自带 250 ms 扫描循环，把读数 `Publish` 进 `bind.Tag`；画面只读缓存快照，过程时间加速 4 倍。断开通信会冻结读数并发布 `Bad`；注入故障可观察控件的置灰与状态点。真实协议只需替换适配器，页面不用改。

## 新增控件

1. **先找基座**：MyGo 是否已有行为、焦点、键盘与无障碍？有就薄封装。
2. **决定封装方式**（L-010）：能从返回元素改外观就薄封装；基座把外观写死时才用 Element 组合纯视觉外壳。不要复制基座行为。
3. **定 API**：首参 `*ui.Context`；两个以上字段用 `Props`；可选回调接受 `nil`；零值可用；只有编程错误可以 panic；需要报告是否绘制时返回 `bool`。
4. **取令牌**：颜色、字号基数、圆角用 `theme.Of(c)`；DIP 度量用 `ui/tokens.go`；动效用 `ui/motion.go`。不要写裸值；新增一档先说明理由。
5. **写注释**：英文，解释为什么和边界，不重复代码。调用方须知写进导出函数的 doc comment。
6. **记决策**：只有会约束未来代码的跨控件选择才写进 `docs/DECISIONS.md`；不写实现细节、PR 编号或变更史。
7. **更新文档**：文档按概念分页，写在 `website/src/content/docs/<家族>/<id>.md`；frontmatter 的 `entries` 列出该页覆盖的全部 Go 符号，正文首屏给摘要与入口表，下面按入口分节。兄弟形态与薄封装并进同一页；符号换页时补 `website/src/data/legacy-redirects.mjs`。只有出现新的控件家族或改变定位的能力，才动 README 与 `website/src/data/families.ts`；不要加文件表。

### 基座构造器的挂载位置

MyGo 的基座构造器在调用当下就把节点挂到当前父节点。`CollapsibleBase`、`TreeParts.Item` 一类会同时产出触发器和面板的基座，必须在 `Children` 闭包里创建；否则触发器挂到调用方的父级，面板跑到触发器上方，返回元素也不含触发器。

### 薄封装与纯组合

- 薄封装：`ui.Progress`、`ui.Spinner`、`ui.TooltipBase`、`ui.SelectBase`、`ui.MenuBase` 等，基座允许从返回元素上改外观。
- 纯组合：`ui.Badge`、`ui.Avatar` 在构建时写死外观；用 Element 组合外壳，照搬角色与名称语义，但不重写行为。
- 没有基座对应物的 `Empty`、`Skeleton` 同样纯组合；`Skeleton` 不做脉冲动画。

## 令牌

- 颜色、字号基数、圆角：`theme/tokens.go`，通过 `theme.Of(c)` 读取。`Of` 与 `Theme()` 都返回共享值，只读；需要变体时新建 `theme.Tokens` 并 `theme.Compile`。
- DIP 度量与字号/行高：`ui/tokens.go`，按家族分块。
- 动效：`ui/motion.go`。
- 组件内只保留以调用方尺寸为基准的比例与插值（如 `avatarInitialScale`、`radioDotRectState`），它们不是独立的一档。
- 改颜色前先读 `docs/DESIGN.md` 的预算与阶梯，再看 `theme/tokens.go` 的注释；不要只改一个值。

## 测试

- 行为与几何：`ui.Tester` 驱动点击、键盘、布局；断言状态、回调、度量。
- 纯逻辑：表驱动测试。
- 不写像素级快照。
- 可变长列表每项给 `c.Key`；重复 Key 在 Tester 里 panic。
- 渲染函数里不同步解码或读图。
- build、vet、test 必须全过。
- 新增或改动控件后跑 `go run ./cmd/gallery` 看它和邻居是否一致；`-page` 与 `-png` 可渲染单页给评审看，不当作像素快照。

## 动效

- 时长用 `MotionFaster`、`MotionFast`、`MotionNormal`；曲线用 `EaseEnter`、`EaseExit`、`EaseOut`、`EaseStandard`。
- 只给改变含义的变化加动效；循环动画只保留 `Spinner`。
- 浮层进入用 `overlayEnter`；关闭时 MyGo 把离开的元素复制成 ghost，退出动画在 ghost 上播放（L-014）。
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
- `docs/DECISIONS.md`：只记仍约束未来的决定；细节在代码注释。
- `AGENTS.md`：Agent 每次任务都要用的规则，≤3,000 字符。
- 代码示例一律以 `vui` 别名引用本包（`vui "github.com/vleny/vleny-ui/ui"`），不直接写包名 `vlenyui`。
