# website

Vleny UI 的静态站点。产物是纯 HTML、CSS 与少量 JavaScript，无外部字体、无 CDN、无追踪。

## 生成

组件文档从 `src/` 生成；生成产物已提交，部署时不需要再构建：

```sh
go run ./cmd/docsite   # 或 just docs
```

## 预览

```sh
python -m http.server 8000 -d website   # 或 just website（先重建）
```

打开 <http://localhost:8000/>。也可以直接双击 `index.html`，但复制按钮在 `file://` 下走兜底路径；用本地服务器更接近真实环境。

## 结构

| 文件 | 内容 |
|---|---|
| `index.html` | 首页：定位、能力、令牌、边界与快速开始 |
| `src/site.json` | 导航顺序、家族名称、组件摘要与版本 |
| `src/families/*.html` | 十个家族的开头：导语、预览图与「怎么选」表 |
| `src/docs/<family>/*.html` | 每个组件的正文：签名、用法、参数与限制 |
| `components.html` | 生成的组件索引：按家族列出全部组件 |
| `components/<family>.html` | 生成的家族概览：预览、选型表与全部组件 |
| `components/<family>/<id>.html` | 生成的组件页，侧边栏按家族展开 |
| `assets/previews/*.png` | 由 `cmd/gallery` 无头渲染的预览图，每页一张 |
| `assets/site.css` | 令牌层与版式；顶部变量镜像库的令牌 |
| `assets/site.js` | 复制、目录筛选、家族高亮、Go 语法高亮、回到顶部与年份；全部为渐进增强 |
| `assets/favicon.svg` | 站点图标 |
| `llms.txt` | 给 LLM 与 Agent 的站点摘要 |
| `AGENTS.md` | 本目录的编辑规则 |
| `robots.txt` | 允许抓取 |

## 源文件

- `families/<slug>.html` 的开头内容用四段注释分隔：`<!-- lead -->`、`<!-- preview -->`、`<!-- guide -->`、`<!-- note -->`。
- `docs/<slug>/<id>.html` 是组件正文，直接写 HTML；页头已有 `h1`，小节标题用 `h2`。
- 组件顺序、名称、类型与摘要都在 `site.json`；文件名就是 URL 中的 id。

## 预览图

预览图由组件画廊的无头模式生成，不手绘、不引用外部图片：

```sh
go run ./cmd/gallery -page status -png website/assets/previews/status.png
```

画廊页 ID 与文件名的对应关系见 `cmd/gallery`；改了控件外观后重新生成受影响的图。`website/` 内的相对路径都以站点根为准。

## 约束

- 页面在禁用 JavaScript 时仍完整可读；组件条目是静态 HTML，不由脚本生成。
- 组件文档在站内完成：每个组件一个页面，都有用途、签名、示例与限制；pkg.go.dev 只作逐字核对签名的补充，不作为上手入口。
- 颜色、字号与圆角镜像 `theme/tokens.go`；度量镜像 `ui/tokens.go`；动效镜像 `ui/motion.go`。改库令牌时同步 `assets/site.css` 顶部变量。
- 文案中文，术语保留英文；不写产品名或夸张宣传。
- 不使用内联样式、外部脚本或外部字体。
- 发布新 tag 时改 `src/site.json` 的 `version` 并重跑生成器，再同步 `index.html` 的版本徽标、安装命令、JSON-LD 与 `llms.txt`。

## 部署

整个 `website/` 目录就是站点根，所有链接均为相对路径，不需要构建或配置。放到任意静态主机（GitHub Pages、对象存储、Nginx）即可。
