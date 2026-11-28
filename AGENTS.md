# AGENTS.md — Vleny UI

基于 MyGo 的界面库。Go 1.27，依赖 MyGo 与 Lobe MyGo，不引入 WebView / JS / Python。调用方按 tag 引用本库；本库不承载任何具体应用的业务。

## 硬性规则

- 只测纯逻辑层与依赖边界，不写像素级快照；`go build ./...`、`go vet ./...`、`go test ./...` 必须通过。
- 开发默认用 `git worktree` + PR；确无必要时（如单行文档改动）才直接提交 `main` 并推送。
- 一个 PR 只做一件事。
- 提交信息用中文，前缀 `feat:` `fix:` `refactor:` `perf:` `test:` `docs:` `style:` `chore:`。
- 提交、PR、文档不加 AI 署名或 `Co-Authored-By`。
- 代码注释英文，文档中文。

## 边界（最重要）

- **不导入任何应用或领域包**，只允许标准库、`github.com/egoist/mygo`、`github.com/lobehub/lobe-mygo`。`dependency_test.go` 会失败。
- **不放业务状态**：业务数据、数据库、会话状态一律不进本库。组件只接收参数和 `*ui.Context`。
- **不放页面与 IA**：不提供导航结构、页面清单、菜单项。外壳只给槽位（L-004）。
- **不写死产品文案**：用户可见字符串（含无障碍名）由调用方传入；默认不得出现具体产品名、中文提示。
- **不写死颜色/尺寸/字号**：取自 `tokens.go` 或 `theme.TokensOf(c)`。新增令牌先进 `tokens.go`，并说明为什么需要新的一档。
- 不重写基座已有组件；先确认没有可用件，再加薄封装。

## API 约定

- 函数首参固定 `*ui.Context`；两个以上字段用 `Props` 结构体；可选回调接受 `nil`。
- 零值应可用：零宽、零高、空字符串表示「按默认」或「不画」，不要 panic。
- 只有编程错误（缺失图标名、重复 Key）可以 panic；用户输入永远不能。
- 组件返回 `ui.Element`；需要报告是否绘制时用 `bool`（见 `TitleBar`）。
- 新 API 有第二个真实场景才加参数；单消费者定制的形状不进库。

## 最易错

- 全屏时 `c.TitleBar().Height == 0`，标题栏不画；依附它的状态要在 `TitleBar` 返回 `false` 时复位。
- `Theme()` 返回共享指针，任何调用方都不得修改；需要变体时新建配置，不要改返回值。
- 渲染函数里不同步解码或读图；可变长列表每项给 `c.Key`；重复 Key 在 Tester 里 panic。
- 禁用控件的 tooltip 由 `DisabledTip` 包一层提供，基座不会给禁用元素自己画。
- 深色令牌被刻意调低对比；改色时先看 `tokens.go` 的阶梯注释，别只改一个值。

## 发布

1. `main` 上 build、vet、test 全过。
2. 打 tag：`git tag v0.x.y && git push origin v0.x.y`。
3. 在 GitHub Release 写变更与破坏性改动。
4. 消费方升级要单独开 PR 并跑该软件完整检查。

## 文档维护

- `docs/DECISIONS.md` 记录为什么，编号（`L-xxx`）被代码注释引用。结构、API 清单从代码读，不另写文档。
- 本文件 ≤ 3,000 字符；每次任务都要用的规则才写进来。
