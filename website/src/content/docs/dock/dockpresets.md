---
title: "DockPresets"
summary: "命名布局预设与默认布局：保存、切换、重命名、删除、存档、一键重置与全局/项目作用域。"
entries:
  - "DockPresets"
  - "DockPreset"
  - "DockPresetsVersion"
  - "DockPresetsEncode"
  - "DockPresetsDecode"
  - "DockApply"
  - "DockScopedLayouts"
  - "DockScopedLayoutsVersion"
  - "DockScopedEncode"
  - "DockScopedDecode"
order: 7
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock_presets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockPresets"
---

`DockPresets` 是一组命名布局：Coding、Debugging、Review、双屏各存一份，随时切回。集合属于调用方，库只提供保存、查找、改名、删除与存档，不替程序决定菜单里列哪些预设。

## 用法

### 保存与切换

```go title="presets.go"
app.presets = &vui.DockPresets{
	Default: "default",
	Presets: []vui.DockPreset{
		{Name: "default", Layout: vui.DockClone(defaultLayout)},
	},
}

// 保存当前布局为命名预设
app.presets.Save("coding", app.layout)

// 切换：原地替换，持有 app.layout 指针的 dock 会重画
if p := app.presets.Find("debugging"); p != nil {
	vui.DockApply(app.layout, p.Layout)
}
```

`Save` 存的是克隆，之后继续拖动 `app.layout` 不会改动已保存的预设。同名再保存即覆盖。

### 重命名与删除

```go title="presets.go"
app.presets.Rename("workspace-1", "Review")
app.presets.Delete("old")
```

两个方法都拒绝 `Default` 指向的预设，用户不会把兜底布局删掉。

### 一键重置

```go title="presets.go"
if p := app.presets.Find(app.presets.Default); p != nil {
	vui.DockApply(app.layout, p.Layout)
}
```

`DockApply` 把源布局克隆后整体写入目标，指针不变，所以命令面板、窗口与 `dockLive` 里的记录都继续有效。

### 存档

```go title="presets.go"
func savePresets(p *vui.DockPresets) error {
	data, err := vui.DockPresetsEncode(p)
	if err != nil {
		return err
	}
	return os.WriteFile(app.presetsPath, data, 0o644)
}

func loadPresets() *vui.DockPresets {
	data, err := os.ReadFile(app.presetsPath)
	if err != nil {
		return builtinPresets()
	}
	p, err := vui.DockPresetsDecode(data, nil)
	if err != nil {
		return builtinPresets()
	}
	return p
}
```

布局作用域由调用方决定：全局只读写一份预设文件；项目级把文件放进项目目录，或按项目各存一份 `DockPresets`。

## 签名

### DockPreset

```go title="type" sig
type DockPreset struct {
    Name   string
    Layout *DockLayout
}
```

### DockPresets

```go title="type" sig
type DockPresets struct {
    Version int
    Default string
    Presets []DockPreset
}

func (p *DockPresets) Find(name string) *DockPreset
func (p *DockPresets) Save(name string, l *DockLayout) bool
func (p *DockPresets) Rename(from, to string) bool
func (p *DockPresets) Delete(name string) bool
```

### DockPresetsVersion

```go title="const" sig
const DockPresetsVersion = 1
```

### DockPresetsEncode

```go title="func" sig
func DockPresetsEncode(p *DockPresets) ([]byte, error)
```

### DockPresetsDecode

```go title="func" sig
func DockPresetsDecode(data []byte, m DockMigrations) (*DockPresets, error)
```

### DockApply

```go title="func" sig
func DockApply(l, src *DockLayout) bool
```

### DockScopedLayouts

```go title="type" sig
type DockScopedLayouts struct {
    Version  int
    Shared   *DockLayout
    Projects map[string]*DockLayout
}

func (s *DockScopedLayouts) LayoutFor(project string) *DockLayout
func (s *DockScopedLayouts) Assign(project string, l *DockLayout) bool
func (s *DockScopedLayouts) Forget(project string) bool
```

### DockScopedLayoutsVersion

```go title="const" sig
const DockScopedLayoutsVersion = 1
```

### DockScopedEncode

```go title="func" sig
func DockScopedEncode(s *DockScopedLayouts) ([]byte, error)
```

### DockScopedDecode

```go title="func" sig
func DockScopedDecode(data []byte, m DockMigrations) (*DockScopedLayouts, error)
```

## 参数

### DockPresets

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Version | int | 存档版本；`DockPresetsEncode` 写当前版本，`DockPresetsDecode` 拒收更新的文档。 |
| Default | string | 内置预设名；空字符串表示没有受保护的默认布局。 |
| Presets | []DockPreset | 命名布局，按程序展示的顺序排列。 |

### 方法

| 方法 | 参数 | 说明 |
| --- | --- | --- |
| Find | name | 返回预设指针；找不到为空。名字为空也返回空。 |
| Save | name, layout | 新增或覆盖非默认预设，存克隆；空名、空布局与默认名返回 `false`。 |
| Rename | from, to | 改名；名字为空、重名、预设不存在或涉及默认名时返回 `false`。 |
| Delete | name | 删除非默认预设；默认名、空名或不存在时返回 `false`。 |
| DockApply | target, source | 用克隆替换目标内容并请求重画；任一为空返回 `false`，同一指针直接返回 `true`。 |

### DockScopedLayouts

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Version | int | 存档版本，由 `DockScopedEncode` 写入。 |
| Shared | *DockLayout | 项目没有自己的布局时使用的共享布局。 |
| Projects | map[string]*DockLayout | 每个项目自己的布局，按项目名索引。 |

| 方法 | 参数 | 说明 |
| --- | --- | --- |
| LayoutFor | project | 返回项目自己的布局；没有则返回 `Shared`；两者都没有时为空。 |
| Assign | project, layout | 存克隆；`project` 为空时替换 `Shared`；`layout` 为 `nil` 时删除该项并回退到共享布局。 |
| Forget | project | 删掉项目的独立布局，让它重新读 `Shared`；返回是否删掉了。 |

## 行为与约束

### 默认预设不可改

`Default` 指向的预设不能 `Save` 覆盖、`Rename` 改名或 `Delete` 删除。它是用户把界面拖乱后的兜底；要更新默认布局，改 `Default` 字段指向另一个名字，而不是就地覆盖。

编码时 `Default` 必须指向集合里存在的预设，否则 `DockPresetsEncode` 返回错误。空 `Default` 合法，表示这组预设没有兜底。

### 克隆边界

- `Save` 和 `DockApply` 都克隆布局，预设与实时布局不共享节点、切片或 `ViewSizes`。
- `Find` 返回指向集合内部元素的指针；之后 `Save` 新增预设可能让切片扩容，旧指针随之失效，跨帧保存请存名字而不是指针。
- 预设的布局在编码时经过 `DockValidate` 与规范化，重复 ID 或同边两个边缘面板会返回错误，不写出读不回来的文档。

### 版本与迁移

`DockPresetsDecode` 从文档版本开始执行传入的 `DockMigrations`，每份布局都走 `DockDecode` 的同一套迁移与校验。缺步骤、迁移失败、重复名字、空名字、缺失的默认预设都会被拒绝；比 `DockPresetsVersion` 新的文档也会被拒绝。

### 作用域

全局与项目级两种策略用 `DockScopedLayouts` 表达：

```go title="scopes.go"
app.scopes = &vui.DockScopedLayouts{
	Shared: vui.DockClone(app.layout), // 全局共享的布局
}

// 项目级：为 project 保存一份自己的布局
app.scopes.Assign(project, app.layout)

// 读回：有独立布局用自己的，否则回退到 Shared
if l := app.scopes.LayoutFor(project); l != nil {
	vui.DockApply(app.layout, l)
}

// 回到全局策略：删掉项目的独立布局
app.scopes.Forget(project)
```

`Assign` 存克隆，之后继续拖动实时布局不会改动存档。编码用 `DockScopedEncode`，解码用 `DockScopedDecode`，内部每份布局都走与 `DockDecode` 相同的迁移与校验。库不读写文件；放全局配置文件还是项目目录，由调用方决定。

### 排错速查

| 现象 | 原因 |
| --- | --- |
| `Save("default", ...)` 总返回 `false` | 目标是默认预设，默认布局不覆盖；改用别的名字或调整 `Default`。 |
| 切换预设后界面没变 | 用了新的布局指针而不是 `DockApply`；视图只在指针不变时重画。 |
| 读档后预设少了一个 | 编码时拒绝了不合法的布局，或解码时版本/名字校验失败。 |
| 改实时布局把预设也改了 | 直接赋值了 `Layout` 指针；用 `Save` 或 `DockClone`。 |
