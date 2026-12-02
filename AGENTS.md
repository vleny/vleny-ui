# AGENTS.md — Vleny UI

基于 MyGo 的 Go 原生界面库，控件代码在 `ui/`（包名 `vlenyui`）。Go 1.27.3；直接依赖只有 `github.com/egoist/mygo v0.10.1-0.20261201050417-1272cd35872c`；调用方按 tag 引用。做法见 `docs/DEVELOPMENT.md`，长期理由见 `docs/DECISIONS.md`。

## 硬性规则

- 只测行为、几何与依赖边界：用 `ui.Tester` 驱动交互与布局，不写像素级快照。
- 不做无意义的全量测试：改哪个包就只测哪个包（`go test ./ui -run <Test>`）；改动触及共享令牌或主题时，补测受影响的包。全量 `go test ./...` 只在合并前、发版和 CI 跑。
- 功能改动默认 `git worktree` + PR；单行文档等可直提 `main`。
- 一个 PR 只做一件事。
- 提交、PR、文档不加 AI 署名或 `Co-Authored-By`。
- 代码注释英文，文档中文。
- 控件设计对齐 Fluent 2，但不做 1:1 复刻；综合主流框架的空间设计，保留本库 taste。

## 边界（最重要）

- **不导入任何应用或领域包**，只允许标准库、`github.com/egoist/mygo` 与本模块自身。`dependency_test.go` 会失败（L-006）。
- **不放业务状态**：业务数据、数据库、会话状态一律不进本库。组件只接收参数和 `*ui.Context`。
- **不放页面与 IA**：不提供导航结构、页面清单、菜单项。外壳只给槽位（L-004）。
- **不写死产品文案**：用户可见字符串（含无障碍名）由调用方传入；默认不得出现产品名、中文提示（L-008）。
- **不写死颜色/尺寸/字号**：颜色、字号基数、圆角取 `theme/tokens.go` 或 `theme.Of(c)`；DIP 度量与字号阶梯取 `ui/tokens.go`；动效取 `ui/motion.go`。新增令牌按类别进对应文件，并说明为什么需要新的一档。
- 不重写 MyGo 组件；先确认没有可用件，再加薄封装（L-010）。

## API 约定

- 首参固定 `*ui.Context`；两个以上字段用 `Props`；可选回调接受 `nil`。
- 零值可用：零宽、零高、空字符串表示「按默认」或「不画」，不要 panic。
- 只有编程错误（如缺失图标名、重复 Key）可 panic；用户输入永远不能。
- 组件返回 `ui.Element`；需要报告是否绘制时用 `bool`（见 `TitleBar`）。

## 新增控件

1. 查 MyGo 基座；有就用，没有才组合。
2. 定 API、取令牌、写英文注释。
3. 只有跨控件的长期选择才写 `docs/DECISIONS.md`。
4. 文档按概念分页，进 `website/src/content/docs/<家族>/<id>.md`；frontmatter 写 `title`、`summary`、`entries`（本页覆盖的 Go 符号）与 `order`。兄弟形态与薄封装并进同一页；只有新家族才动 README 与 `website/src/data/families.ts`。

完整步骤见 `docs/DEVELOPMENT.md`。

## 最易错

- MyGo 的基座构造器在调用当下挂到当前父节点；`CollapsibleBase`、`TreeParts.Item` 必须在 `Children` 闭包里创建。
- 全屏时 `c.TitleBar().Height == 0`，`TitleBar` 返回 `false`；依附它的状态要复位。
- `Theme()` 返回共享指针，调用方不得修改；需要变体时新建配置并 `theme.Compile`。
- 渲染函数里不同步解码或读图；可变长列表每项给 `c.Key`；重复 Key 在 Tester 里 panic。
- `Draw` 回调里别回查捕获的 `ui.Element`：浮层退场的 ghost 用旧 pass 重放，元素过期即 panic（L-030）。
- 禁用控件的 tooltip 由 `DisabledTip` 包一层提供，基座不给禁用元素自己画。
- 深色表面之间只差几档灰，控件靠半透明填充和描边浮出；改色先看 `theme/tokens.go` 阶梯注释，别只改一个值。

## 发布

1. `main` 上 build、vet、test 全过。
2. 打 tag：`git tag v0.x.y && git push origin v0.x.y`。
3. GitHub Release 写变更与破坏性改动；消费方升级单独开 PR 并跑完整检查。

## 文档维护

- README 面向使用者；`docs/DEVELOPMENT.md` 面向贡献者；`docs/DECISIONS.md` 只记仍约束未来的决定；本文件只写每次任务都要用的规则（≤3,000 字符）。
- 结构、API 清单从代码读（`go doc`），不另写文档。
- 改 API 时同一提交内更新文档：取消导出、改名、改签名或改行为，都要处理 `website/src/content/docs/` 的页面与 `entries`、`website/src/data/families.ts` 的家族摘要与场景表，以及首页 `website/src/pages/index.astro` 的能力表；删掉的符号从 `entries` 移除，清空的页面整页删除，符号换了归属页则补 `website/src/data/legacy-redirects.mjs`。`llms.txt` 与组件索引由构建生成，不手改。只改代码不改文档算未完成。
