# AGENTS.md — website

本目录是 Vleny UI 的文档站：Astro + Bun，构建为纯静态 HTML，部署在 Cloudflare Pages。任务开始前先读根目录的 `AGENTS.md`；这里只补站点自己的规则。

## 规则

- 项目按 ESM 运行（`package.json` 的 `type: module`），配置与脚本用 TypeScript：`astro.config.ts`、`src/**/*.ts`；不新增 `.js` 或 `.mjs`。
- 内容与呈现分离：页面由 `src/pages/` 的路由生成，内容只写在 `src/content/`，不要手写生成的 HTML，也不要提交 `dist/`。
- 一个概念一篇 Markdown：`src/content/docs/<家族>/<id>.md`。概念是一个控件连同它的兄弟形态与薄封装（如 Button 与它的各种预设，Table 与它的行、单元格）。frontmatter 固定 `title`、`summary`、`entries`、`order`，可选 `source`、`api`；`entries` 列出本页覆盖的全部 Go 符号，决定页内锚点与目录。文件名就是 URL 的最后一段。
- 正文按 `## 用法` → `## 签名` → `## 参数` → `## 行为与约束` 分节。多个入口的页，每节按入口分 `### 符号名`；单入口页直接写正文，不重复入口名。每节只放自己的内容：用法放导语与示例，参数放字段/取值表，行为、零值、panic 与限制统一进 `## 行为与约束`。首屏只给 `summary` 与入口表，正文不再重复摘要。
- 家族顺序、名称与摘要只在 `src/data/families.ts`；家族导语在 `src/content/families/<slug>.md`，预览图用 frontmatter 的 `preview` 引用 `src/assets/previews/`，由 `astro:assets` 在构建时优化。
- 组件页必须含签名、用法、参数表与已知限制；pkg.go.dev 只作补充链接。组件索引与 `llms.txt` 由构建生成，不手改。
- 增删或改名组件时同步页面文件与 frontmatter、首页 `src/pages/index.astro` 的能力表；新增家族才动 `families.ts`、README 与根 `AGENTS.md`。
- 禁用 JavaScript 时页面仍完整可读；`src/scripts/site.ts` 只做主题、复制、搜索、筛选与回到顶部等渐进增强。
- 颜色、字号、圆角镜像 `../theme/tokens.go`，写在 `src/styles/tokens.css`；DIP 度量镜像 `../ui/tokens.go`；动效镜像 `../ui/motion.go`。亮暗主题用 `light-dark()`，不要写死单一色值。
- 语义结构：`header` / `nav` / `main` / `section` / `footer`，每页一个 `h1`；装饰性预览配可见图注。
- 文案中文，技术术语保留英文；不写产品名、夸张宣传或 AI 署名。
- 版本号只在 `package.json`；首页、页脚与 `llms.txt` 构建时读取，不另抄。
- 样式进 `src/styles/`，脚本进 `src/scripts/`；不写内联样式，不新增页面级脚本。
- Pagefind 只索引正文：`<main>` 标 `data-pagefind-body`，导航、侧栏、筛选工具标 `data-pagefind-ignore`。
- 预览：`just website`（构建后在 4321 端口起服务），开发时用 `cd website && bun run dev`。
