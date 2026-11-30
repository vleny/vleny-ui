# website

Vleny UI 的静态站点。纯 HTML、CSS 与少量 JavaScript，无构建步骤、无外部字体、无 CDN、无追踪。

## 预览

```sh
python -m http.server 8000 -d website
```

打开 <http://localhost:8000/>。也可以直接双击 `index.html`，但复制按钮在 `file://` 下走兜底路径；用本地服务器更接近真实环境。

## 结构

| 文件 | 内容 |
|---|---|
| `index.html` | 首页：定位、能力、令牌、边界与快速开始 |
| `components.html` | 组件索引：按家族列出全部导出，条目链接到家族页的具体段落 |
| `components/*.html` | 十个家族页：用途、签名、Go 示例、参数、行为与已知限制 |
| `assets/previews/*.png` | 组件页的预览图由 `cmd/gallery` 无头渲染；`quickstart.png` 是首页快速开始示例程序的实际窗口截图 |
| `assets/site.css` | 令牌层与版式；顶部变量镜像库的令牌 |
| `assets/site.js` | 复制、目录筛选、家族高亮、Go 语法高亮与年份；全部为渐进增强 |
| `assets/favicon.svg` | 站点图标 |
| `llms.txt` | 给 LLM 与 Agent 的站点摘要 |
| `AGENTS.md` | 本目录的编辑规则 |
| `robots.txt` | 允许抓取 |

## 预览图

预览图由组件画廊的无头模式生成，不手绘、不引用外部图片：

```sh
go run ./cmd/gallery -page status -png website/assets/previews/status.png
```

首页的 `quickstart.png` 例外：它是快速开始示例程序在 Windows 上实际运行的窗口截图，含系统窗口按钮，不是无头渲染。改示例代码后要在有窗口的环境重新截取。

画廊页 ID 与文件名的对应关系见 `cmd/gallery`；改了控件外观后重新生成受影响的图。`website/` 内的相对路径都以站点根为准。

## 约束

- 页面在禁用 JavaScript 时仍完整可读；组件条目是静态 HTML，不由脚本生成。
- 组件文档在站内完成：每个导出都有用途、签名、示例与限制；pkg.go.dev 只作逐字核对签名的补充，不作为上手入口。
- 颜色、字号与圆角镜像 `theme/tokens.go`；度量镜像 `ui/tokens.go`；动效镜像 `ui/motion.go`。改库令牌时同步 `assets/site.css` 顶部变量。
- 文案中文，术语保留英文；不写产品名或夸张宣传。
- 不使用内联样式、外部脚本或外部字体。
- 发布新 tag 时同步全部页面的版本徽标、安装命令、JSON-LD 与 `llms.txt`。

## 部署

整个 `website/` 目录就是站点根，所有链接均为相对路径，不需要构建或配置。放到任意静态主机（GitHub Pages、对象存储、Nginx）即可。
