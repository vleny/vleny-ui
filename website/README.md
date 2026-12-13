# website

Vleny UI 的文档站，Astro + Bun 构建，产物是纯静态 HTML。

## 开发

需要 Bun 1.4+。

```sh
bun install
bun run dev      # http://localhost:4321，改动热更新
```

构建并预览最终产物：

```sh
bun run build    # astro build（含 pagefind 索引），输出到 dist/
bun run preview
```

根目录的 `just docs` 等同于 `bun run build`，`just website` 构建后在 4321 端口起服务。

## 结构

| 路径 | 内容 |
|---|---|
| `src/content/docs/<family>/<id>.md` | 每个概念一篇：入口表、用法、签名、参数与限制 |
| `src/content/families/<slug>.md` | 十三个家族的导语、预览图与「怎么选」表 |
| `src/data/families.ts` | 家族顺序、名称、摘要、场景表与 SEO 描述 |
| `src/pages/index.astro` | 首页：定位、能力、令牌、边界与快速开始 |
| `src/pages/components/` | 组件目录、家族概览与组件页路由 |
| `src/pages/llms.txt.ts` | 构建时生成 `/llms.txt` |
| `src/components/` | 页头、页脚、侧栏与搜索对话框 |
| `src/layouts/BaseLayout.astro` | 文档页外壳、主题初始化与元信息 |
| `src/lib/docs.ts` | 按家族分组、排序与 URL 生成 |
| `src/styles/tokens.css` | 令牌层，镜像 `../theme/tokens.go` |
| `src/styles/site.css` | 版式与组件样式 |
| `src/scripts/site.ts` | 主题、复制、搜索、筛选与回到顶部 |
| `src/assets/previews/*.png` | 由 `cmd/gallery` 无头渲染的预览图 |
| `public/` | favicon、robots.txt 与 `_headers`（为 `/llms.txt` 补 UTF-8 charset） |

URL 一律使用无扩展名的目录形式，例如 `/components/buttons/button/`。站点配置在 `astro.config.ts`：站点地址、Shiki 双主题与 sitemap。

## 内容

概念页 frontmatter：

```yaml
title: "Button"
summary: "按钮的六种表面与三档尺寸，以及主次、幽灵、危险等预设和外观包装。"
entries:
  - "Button"
  - "PrimaryButton"
  - "DangerButton"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/button.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Button"
```

`entries` 列出本页覆盖的 Go 符号：首屏的入口表、页内锚点、侧栏与目录都读它。正文按 `## 用法` → `## 签名` → `## 参数` → `## 行为与约束` 分节；多个入口的页每个入口一个 `### 符号名`，单入口页直接写正文。

正文用 Markdown；代码块语言写 `go`，标题用 `title="view.go"`，签名块再加 `sig`：

````markdown
```go title="func" sig
func Button(label string, p ButtonProps) ui.Element
```
````

家族导语的 frontmatter 包含 `preview`、`previewAlt`、`previewCaption`、`leadHtml` 与 `noteHtml`，正文是「怎么选」表。

## 预览图

预览图由组件画廊无头渲染，不手绘、不引用外部图片：

```sh
go run ./cmd/gallery -page status -png website/src/assets/previews/status.png
```

`just previews` 重新生成全部。改了控件外观后重跑受影响的页面。

## 搜索与主题

- Pagefind 由 `astro.config.ts` 的集成在 `astro:build:done` 阶段索引 `dist/`，索引失败会让构建失败，不会出现「构建成功但没有索引」；前端按需加载 `pagefind.js`。`Cmd/Ctrl+K` 打开搜索，`/` 聚焦目录筛选。
- 主题跟随系统，切换后写入 `localStorage`；首屏用内联脚本在绘制前定主题，避免闪烁。

## 部署

Cloudflare Workers Builds 直接连接仓库，只部署静态资源：

- Root directory：`website`
- Build command：`bun run build`
- Deploy command：`npx wrangler deploy`
- Build output directory：`dist`（由 `wrangler.jsonc` 的 `assets.directory` 指定）
- 环境变量：`BUN_VERSION=1.4.4`（或与本地一致）

`wrangler.jsonc` 必须随仓库提交。没有这份配置时，Wrangler 的自动配置会往构建里注入 `@astrojs/cloudflare` 适配器；该适配器的新版本要求 `cloudflare.config.ts`，纯静态站会在 `astro:config:setup` 阶段失败。`dist/` 不提交。CI 会跑一次同样的构建，确认内容与依赖可复现。
