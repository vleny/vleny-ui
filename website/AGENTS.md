# AGENTS.md — website

本目录是 Vleny UI 的静态站点。任务开始前先读根目录的 `AGENTS.md`；这里只补站点自己的规则。

## 规则

- 纯 HTML、CSS、少量 JavaScript：无构建、无依赖、无 CDN、无外部字体、无追踪。
- 禁用 JavaScript 时页面仍完整可读；组件条目、代码与说明都是静态 HTML，脚本只做复制、筛选和高亮。
- 颜色、字号、圆角镜像 `../theme/tokens.go`；DIP 度量镜像 `../ui/tokens.go`；动效镜像 `../ui/motion.go`。改库令牌时同步 `assets/site.css` 顶部变量。
- 语义结构：`header` / `nav` / `main` / `section` / `footer`，每页一个 `h1`；装饰性预览标 `aria-hidden="true"` 并配可见图注。
- 文案中文，技术术语保留英文；不写产品名、夸张宣传或 AI 署名。
- 组件名称链接到 pkg.go.dev；增删或改名组件时同步 `components.html`、`index.html` 的能力表与 `llms.txt`。
- 发布新 tag 时同步两页的版本徽标、安装命令、JSON-LD 与 `llms.txt` 的版本号。
- 样式进 `assets/site.css`，脚本进 `assets/site.js`；不写内联样式，不新增页面级脚本。
- 预览：`python -m http.server 8000 -d website`。
