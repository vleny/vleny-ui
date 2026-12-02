---
title: "DockNode"
summary: "分栏或标签组的一个节点；支持百分比/固定尺寸、最小最大约束与保护。"
entries:
  - "DockNode"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockNode"
---

## 用法

停靠树的一个节点：左右或上下分栏，或者一组标签。零值是空标签组；分栏的 `Ratio` 是第一个子节点占的百分比。

```go title="view.go"
root := vui.NewDockSplit(false, 30,
	vui.NewDockTabset(vui.DockTab{ID: "files", Title: "文件"}),
	vui.NewDockSplit(true, 70,
		vui.NewDockTabset(vui.DockTab{ID: "code", Title: "代码"}),
		vui.NewDockTabset(vui.DockTab{ID: "output", Title: "输出"}),
	),
)
```

## 签名

```go title="type" sig
type DockNode struct {
    Type      DockNodeType
    ID        string
    Vertical  bool
    Ratio     float32
    SplitUnit DockSplitUnit
    Limits    DockLimits
    Protected bool
    First     *DockNode
    Second    *DockNode
    Tabs      []DockTab
    Selected  int
}

func NewDockSplit(vertical bool, ratio float32, first, second *DockNode) *DockNode
func NewDockTabset(tabs ...DockTab) *DockNode
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Type | DockNodeType | `DockSplitNode` 或 `DockTabsetNode`；零值按标签组处理。 |
| ID | string | 标签组跨帧的身份，也让 `Maximized` 指到它；分栏没有自己的 ID。 |
| Vertical | bool | 分栏方向：`true` 为上下，`false` 为左右。 |
| Ratio | float32 | 由 `SplitUnit` 决定含义：默认是第一个子节点占的百分比，零或负数按 50 处理；固定尺寸时是该侧的 DIP，零或负数按 `DockSplitFixedSize`。 |
| SplitUnit | DockSplitUnit | 分栏的计量单位：百分比，或第一侧/第二侧的固定 DIP。零值是百分比。 |
| Limits | DockLimits | 两侧的最小/最大尺寸，单位 DIP；零表示该边界不限制。 |
| Protected | bool | 保护标签组：标签不能拖出，正文边缘不能拆分，不画关闭与弹出按钮；中央仍可接收其他标签。 |
| First / Second | *DockNode | 分栏的两个子节点，First 在左或上。 |
| Tabs | []DockTab | 标签组的标签。 |
| Selected | int | 标签组里被选中的下标。 |

### DockNodeType

| 取值 | 说明 |
| --- | --- |
| DockSplitNode | 沿轴把空间分给 First 与 Second，中间是可拖动的分隔线。 |
| DockTabsetNode | 标签条压在被选中标签的正文上。 |

### DockSplitUnit

| 取值 | 说明 |
| --- | --- |
| `DockSplitPercent` | `Ratio` 是 First 的百分比；两侧随窗口同比缩放。零值即此。 |
| `DockSplitFirst` | `Ratio` 是 First 的 DIP 宽/高；Second 拿走剩余空间。 |
| `DockSplitSecond` | `Ratio` 是 Second 的 DIP 宽/高；First 拿走剩余空间，适合右侧检查器或底部终端。 |

### DockLimits

```go title="type"
type DockLimits struct {
    FirstMin  float32
    FirstMax  float32
    SecondMin float32
    SecondMax float32
}
```

四个边界都以 DIP 计，与分栏自身的单位无关；最小永远压过最大。拖动分隔线、方向键与窗口缩放都会被限制。锁定布局时不再绘制分隔线，限制也就不参与。

## 行为与约束

- `NewDockSplit` 与 `NewDockTabset` 只是构造便利函数，可以手写结构体。
- 分栏的 `ID` 不参与身份；只有标签组需要跨帧稳定的 ID。
- 保护只约束指针与键盘能做的事；调用方仍可显式改写树或用 `DockRemoveTab` 删标签。
