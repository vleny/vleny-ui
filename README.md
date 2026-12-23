# Vleny UI

基于 MyGo 的 Go 桌面界面库。

- 设计参考 Fluent 2
- 不使用 WebView
- 直接依赖只有 MyGo

![组件画廊](website/src/assets/previews/overview.png)

## 安装

需要 Go 1.27.5+ 和 MyGo v1.0.0-beta.15+。

```sh
go get github.com/vleny/vleny-ui@v1.0.0-beta.1
```

- `v1.0.0-beta.1` 是预发布版，基于 MyGo 1.0；`@latest` 仍指向 `v0.3.0`
- `v0.3.0` 基于 MyGo 0.11，API 不同

## 文档

- [组件文档](https://ui.vleny.com/components/)
- [在线画廊](https://ui-gallery.vleny.com/)
- 本地画廊 `go run ./cmd/gallery`
- [API 参考](https://pkg.go.dev/github.com/vleny/vleny-ui/ui)
- [开发指南](docs/DEVELOPMENT.md)

## 范围

- 只提供控件和窗口外壳
- 页面、导航和业务状态由调用方实现

## 版本

- 当前版本 `v1.0.0-beta.1`
- 预发布期间 API 仍可能调整
- 使用本库的项目应固定具体版本
