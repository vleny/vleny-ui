# AGENTS.md — website

本目录是 Vleny UI 的静态站点。任务开始前先读根目录的 `AGENTS.md`；这里只补站点自己的规则。

## 规则

- 站点产物是纯 HTML、CSS 与少量 JavaScript：无外部依赖、CDN、字体或追踪。
- 内容源在 `src/`：`site.json` 定导航、顺序与摘要；`families/<slug>.html` 是一个家族的开头，用 `<!-- lead -->`、`<!-- preview -->`、`<!-- guide -->`、`<!-- note -->` 四段标记分隔；`docs/<slug>/<id>.html` 是一个组件的正文，小节标题用 `<h2>`。改完运行 `just docs`（或 `go run ./cmd/docsite`），把生成产物一起提交。
- 生成范围是 `components.html`、`components/<family>.html` 与 `components/<family>/<id>.html`。生成器会重建 `components/`，不要手改这些文件。
- 禁用 JavaScript 时页面仍完整可读；脚本只做复制、筛选、高亮与回到顶部。
- 颜色、字号、圆角镜像 `../theme/tokens.go`；DIP 度量镜像 `../ui/tokens.go`；动效镜像 `../ui/motion.go`。改库令牌时同步 `assets/site.css` 顶部变量。
- 语义结构：`header` / `nav` / `main` / `section` / `footer`，每页一个 `h1`；装饰性预览标 `aria-hidden="true"` 并配可见图注。
- 文案中文，技术术语保留英文；不写产品名、夸张宣传或 AI 署名。
- 组件文档在站内：每个组件一个独立页面，含用途、签名、Go 示例、参数表与已知限制。`components.html` 只是索引，条目指向组件页；pkg.go.dev 只作补充链接。
- 增删或改名组件时改 `src/site.json` 与 `src/docs/<slug>/`，重跑生成器，并同步 `index.html` 的能力表与 `llms.txt`；不要只改生成产物。
- 预览图放在 `assets/previews/`，由 `go run ./cmd/gallery -page <id> -png <path>` 生成；不要手绘或引用外部图片。
- 发布新 tag 时改 `src/site.json` 的 `version` 并重跑生成器；再同步 `index.html` 的版本徽标、安装命令、JSON-LD 与 `llms.txt` 的版本号。
- 样式进 `assets/site.css`，脚本进 `assets/site.js`；不写内联样式，不新增页面级脚本。
- 预览：`just website`（先重建组件文档，再在 8000 端口起服务器）。
