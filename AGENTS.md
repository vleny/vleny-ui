# AGENTS.md — Vleny UI

基于 MyGo 的 Go 原生界面库，控件代码在 `ui/`（包名 `vlenyui`）。Go 1.27.3；直接依赖只有 `github.com/egoist/mygo v1.0.0-beta.12.0.20261212123027-d740acb08d47`；调用方按 tag 引用。做法见 `docs/DEVELOPMENT.md`，硬边界见 `docs/DECISIONS.md`。

`just check` 跑 gofmt/build/vet/test。根包测试已检查：依赖边界、注释语言、颜色构造、构造器不接收 Context、注释不引用决策编号、文档与 Go 符号同步、站点令牌/家族/预览与版本一致；这些规则不再靠文字保证。

## 硬性规则

- 只测行为、几何与依赖边界：用 `ui.Tester` 驱动交互与布局，不写像素级快照。
- 不做无意义的全量测试：改哪个包就只测哪个包（`go test ./ui -run <Test>`）；改动触及共享令牌或主题时，补测受影响的包。全量 `go test ./...` 只在合并前、发版和 CI 跑。
- 功能改动默认 `git worktree` + PR；单行文档等可直提 `main`。
- 一个 PR 只做一件事。
- 提交标题默认 `scope: summary`（如 `ui: 进度环去掉方块底色`）。只有 `scope: summary` 确实不合适、无法准确表达改动时才用 Conventional Commits（`type(scope): summary`）。
- 提交、PR、文档不加 AI 署名或 `Co-Authored-By`。
- 控件设计对齐 Fluent 2，但不做 1:1 复刻；综合主流框架的空间设计，保留本库 taste。

## 边界（最重要）

- **不导入任何应用或领域包**，只允许标准库、`github.com/egoist/mygo` 与本模块自身。
- **不放业务状态**：业务数据、数据库、会话状态一律不进本库。组件只接收信号、参数与回调。
- **不放页面与 IA**：不提供导航结构、页面清单、菜单项。外壳只给槽位。
- **不写死产品文案**：用户可见字符串（含无障碍名）由调用方传入；默认不得出现产品名、中文提示。
- **不写死颜色/尺寸/字号**：颜色取 `theme` 的包级角色（原生角色是 `s.Palette` token，其余在 `theme/roles.go` 是 `s.LightDark` 对）；字号阶梯与圆角取 `theme/scale.go`；DIP 度量取 `ui/tokens.go`；动效取 `ui/motion.go`。只在自定义调色板、颜色计算或 `Draw`/`DrawOver` 里取 `theme.OfTheme`/`OfPainter` 快照，不要用 `theme.Of()` 快照画静态样式；构造器取构建期度量用 `theme.Snapshot()`，它不建立主题依赖。新增令牌按类别进对应文件，并说明为什么需要新的一档。
- 不重写 MyGo 组件；先确认没有可用件，再加薄封装。

## API 约定

- 视图函数是 `func()`，只在窗口打开时运行一次；之后由信号绑定更新。构造器挂到调用当下的隐式父元素栈，不接收 `*ui.Context`；需要窗口服务（主题、剪贴板、Toast 等）时在视图、handler 或 effect 里取 `ui.Current()`。
- 构造器不能在 handler、绑定或 goroutine 里调用：那里没有当前父元素。handler 只改信号，让 `Show`/`For`/`Dynamic` 建元素。
- 可变值用 `*ui.Signal`（切片、map 等不可比较的值用 `ui.NewSignalFunc` 配等值函数）；单选 / 多选集合用 `*ui.Signal[K]` / `*ui.Set[K]`。两个以上字段用 `Props`；可选回调接受 `nil`。
- 文本与数值参数用 `ui.StringValue` / `ui.FloatValue` 泛型（值、函数、信号、memo、async）；选项列表用 `ui.ListValue[T]`（切片、函数、信号、memo、async），构造器用 `For` 跟随，不要缓存快照。
- `NavPane` 这类 parts 构造器在视图里返回部件：`nav := NavPane(selected, props)` 后，在 `nav.Root.Children` 里用 `nav.Item` / `nav.Section` 建行；顶层 `NavItem`/`NavSection` 已移除。
- 样式用 `style` 包的属性（`s.Width`、`s.Padding`、`s.Background`），颜色只用 `s.RGB`/`s.RGBA`/`s.Hex`；`style.Color{...}` 字面量不设置颜色，会被忽略。
- 零值可用：零宽、零高、空字符串表示「按默认」或「不画」，不要 panic。
- 只有编程错误（如缺失图标名、nil 的信号）可 panic；用户输入永远不能。
- 构造器返回 MyGo 的类型化元素（`*ui.TextInputElement`、`*ui.ListElement[T,K]`、`*ui.SplitElement` 等），让调用方能取基座方法；静态 helper 返回根 `ui.Element`。需要报告是否绘制时用 `bool`（见 `TitleBar`）。

## 新增控件

1. 查 MyGo 基座；有就用，没有才组合。
2. 定 API、取令牌、写英文注释（文档中文）。
3. 不写决策编号。只有「不做就会挡住后来人」的硬边界才进 `docs/DECISIONS.md`；其余理由写在代码注释里。
4. 文档按概念分页，进 `website/src/content/docs/<家族>/<id>.md`；frontmatter 写 `title`、`summary`、`entries`（本页覆盖的 Go 符号）与 `order`。兄弟形态与薄封装并进同一页；只有新家族才动 README 与 `website/src/data/families.ts`。

## 最易错

- MyGo 的基座构造器在调用当下挂到当前父节点；`CollapsibleBase`、`MenuBase` 这类基座必须在 `Children` 闭包里创建。`NavPane` 的 `Root.Children` 也一样，行用 parts 的 `Item`/`Section` 建。集合行走 `items` + `key` + `row` 数据驱动，不暴露列表或网格状态对象。
- 全屏时 `ui.Current().TitleBar().Get().Height == 0`，`TitleBar` 返回 `false`；依附它的状态要复位。
- 组件读 `theme/roles.go` 的包级角色；`theme.Of()`/`Snapshot`/`OfTheme` 是快照，只在自定义调色板、颜色计算和 `Draw`/`DrawOver`（用 `OfPainter`）里用；构造器用 `Snapshot`，绑定里要跟随主题用 `Of`。切换主题用 `theme.Apply`（或 `theme.FollowSystem`），静态角色与 `s.Palette` 在绘制时解析，不需要重建外壳。
- `Theme()` 返回共享指针，调用方不得修改；需要变体时新建配置并 `theme.Compile`。
- 视图只运行一次：普通 `if`/`for` 只跑一次，状态分支与列表用 `Show`/`For`/`Dynamic`；视图体里的 `Get` 只读一次，要跟随就放进绑定。
- 渲染函数里不同步解码或读图；可变长列表每项用 `.Key(...)`；同父重复 Key 会记日志并在 Inspector 报出，不会 panic。
- `Draw` 回调不跟踪它读的信号：用 `Peek` 读，变化时在 `Effect` 里 `Repaint`。MyGo 1.0 的退场 ghost 保留元素，Draw 里回查捕获的 `ui.Element` 不再 panic。
- 禁用控件的 tooltip 由 `DisabledTip` 包一层提供，基座不给禁用元素自己画。
- 深色表面之间只差几档灰，控件靠半透明填充和描边浮出；改色先看 `theme/tokens.go` 阶梯注释，别只改一个值。

## 发布

1. `main` 上 build、vet、test 全过。
2. 打 tag：`git tag v0.x.y && git push origin v0.x.y`。
3. GitHub Release 写变更与破坏性改动；消费方升级单独开 PR 并跑完整检查。

## 文档

README 面向使用者；`docs/DEVELOPMENT.md` 面向贡献者；`docs/DECISIONS.md` 只记硬边界，不是设计史。结构、API 清单从 `go doc` 与代码读，不另写。`llms.txt` 与组件索引由构建生成。
