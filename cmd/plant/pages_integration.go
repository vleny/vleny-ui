package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// adapterSnippet is the integration shape the demo actually uses, reduced to
// its essentials. It is shown in the page, not executed.
const adapterSnippet = `tag := bind.NewTag(func(v float64) error {
    return outbox.Enqueue("PT-103", v)
})
tag.Name, tag.Unit = "PT-103", "MPa"
tag.SetNotify(c.Invalidate)

go func() {
    for r := range subscription {
        tag.Publish(bind.Reading[float64]{
            Value:   r.Value,
            Quality: mapQuality(r.Status),
            At:      r.Time,
        })
    }
}()`

const knobSnippet = `industrial.Knob(c, industrial.KnobProps{
    Bind:  tag, // read and write through the same tag
    Min:   0,
    Max:   10,
    Unit:  "MPa",
    Title: "压力设定",
})`

func drawIntegrationPage(g *app, c *ui.Context) {
	tk := theme.Of(c)

	demoui.Section(c, "数据流", "本演示与真实装置只差一个适配器。", func() {
		ui.Column(c).Gap(10).MaxWidth(720).Children(func() {
			steps := []struct {
				title, detail string
			}{
				{"现场设备", "OPC UA、Modbus 或 PLC 客户端留在适配器一侧，库不导入任何协议包。"},
				{"适配器", "轮询或订阅设备，把每次更新 Publish 进 bind.Tag；写回从 NewTag 或 SetSend 给出的函数发出。"},
				{"bind 契约", "Tag 缓存最新 Reading：值、Quality 与源时间。界面只读快照。"},
				{"画面", "Gauge、Tank、Knob 在建帧时 Snapshot，不等待设备，也不伪造读数。"},
			}
			for i, s := range steps {
				ui.Row(c).Key(fmt.Sprintf("flow-%d", i)).FillWidth().Gap(12).
					AlignItems(ui.Start).Children(func() {
					stepNumber(c, i+1)
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, s.title).FontSize(vui.BodySize).
							FixedLineHeight(vui.BodyLine).FontWeight(vui.FontWeightSemibold).
							TextColor(tk.TextPrimary)
						ui.Text(c, s.detail).FontSize(vui.MetaSize).
							FixedLineHeight(vui.MetaLine).TextColor(tk.TextSecondary).
							Wrap().MaxLines(2)
					})
				})
			}
		})
	})

	demoui.Section(c, "适配器骨架", "把仿真循环换成设备订阅即可；本页缩短了错误处理。", func() {
		ui.Column(c).Gap(16).Children(func() {
			codeBlock(c, adapterSnippet)
			codeBlock(c, knobSnippet)
		})
	})

	demoui.Section(c, "接入要点", "这些约束来自 L-027，和本演示的具体页面无关。", func() {
		ui.Column(c).MaxWidth(720).Gap(6).Children(func() {
			demoui.NoteList(c,
				"Source.Snapshot 返回缓存，绝不阻塞；轮询与协议回调都在适配器 goroutine 里。",
				"Tag 零值在读入首帧前报 Bad，启动阶段不会把「还没读到」画成正常的 0。",
				"Quality 由适配器映射；控件只负责置灰、降低填充并标记状态点。",
				"可写控件接收 Binding，只读控件接收 Source；两者可以是同一个 *Tag。",
				"Tag.SetNotify 在每次发布后触发重绘；本演示在每轮扫描后调用 Context.Invalidate，单点适配器也可以直接装进去。",
				"点位表、权限、联锁、报警历史与趋势存储都属于应用，不属于库。",
			)
		})
	})

	demoui.Section(c, "换成真实设备", "从演示走到现场的五步。", func() {
		ui.Column(c).MaxWidth(720).Gap(6).Children(func() {
			demoui.NoteList(c,
				"用设备客户端替换 model.Start 里的仿真循环，保留 250 ms 的扫描节奏或改为订阅推送。",
				"把点表地址写进 Tag.Name，页面不感知地址格式；诊断页继续读快照。",
				"把设备状态映射成 Good、Uncertain、Bad；通信中断时冻结数值并发布 Bad。",
				"把写回函数交给 NewTag 或 SetSend，界面释放旋钮后立即返回，不等设备确认。",
				"用应用自己的存储保存历史与事件；bind 只承诺最新快照。",
			)
		})
	})

	_ = g
}

// stepNumber draws a small numbered disc for the data-flow rows.
func stepNumber(c *ui.Context, n int) {
	tk := theme.Of(c)
	ui.Column(c).Size(24, 24).Shrink(0).Radius(12).
		Background(tk.SurfaceRaised).AlignItems(ui.Center).Justify(ui.Center).
		Children(func() {
			ui.Text(c, fmt.Sprint(n)).FontSize(vui.MetaSize).
				FixedLineHeight(vui.MetaLine).FontWeight(vui.FontWeightSemibold).
				TextColor(tk.TextSecondary).TextAlign(ui.Center)
		})
}

// codeBlock draws a literal snippet in the monospace family. Lines stay short
// enough to fit the page column; a line that does not fit is clipped.
func codeBlock(c *ui.Context, code string) {
	tk := theme.Of(c)
	ui.Column(c).FillWidth().Padding(16).Gap(2).
		Radius(tk.RadiusMD).Background(tk.SurfaceRaised).
		Border(1, tk.BorderHairline).Children(func() {
		for _, line := range splitLines(code) {
			ui.Text(c, line).Font("monospace").FontSize(vui.MetaSize).
				FixedLineHeight(vui.MetaLine).TextColor(tk.TextPrimary).SingleLine()
		}
	})
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}
