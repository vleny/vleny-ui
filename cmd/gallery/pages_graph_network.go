package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/graph"
)

// The gallery's second node editor sample draws a home network. The model is
// still an ordinary graph: a device is a node, a link is an edge, and the
// device's status, address and uplink live in its Data, which the library
// never interprets. Only the appearance is adapted.

type netStatus uint8

const (
	netOnline netStatus = iota
	netWeak
	netOffline
)

const (
	netStatusKey   = "status"
	netAddrKey     = "addr"
	netLinkKey     = "link"
	netWirelessKey = "wireless"
)

const networkDataType graph.DataTypeID = "network"

// The device types differ only in their port shape: the internet has no
// uplink, an access point fans out to three wireless clients, and a leaf only
// receives. The dots stay invisible on this canvas, but their rows still place
// where each wire meets a node.
const (
	netWANType    graph.NodeTypeID = "net/wan"
	netRouterType graph.NodeTypeID = "net/router"
	netSwitchType graph.NodeTypeID = "net/switch"
	netAPType     graph.NodeTypeID = "net/ap"
	netLeafType   graph.NodeTypeID = "net/leaf"
)

func newNetworkDemo() *nodeDemo {
	r := graph.NewRegistry()
	r.RegisterType(graph.DataType{ID: networkDataType, Name: "Network"})

	// The editor paints a port's label inside the node. A topology has no port
	// labels, so every port carries a zero-width name while its key stays
	// readable to the graph and the connection code.
	noLabel := string(rune(0x200b))
	in := []graph.PortSpec{{Key: "in", Name: noLabel, DataType: networkDataType}}
	out := func(keys ...string) []graph.PortSpec {
		specs := make([]graph.PortSpec, len(keys))
		for i, key := range keys {
			specs[i] = graph.PortSpec{Key: key, Name: noLabel, DataType: networkDataType}
		}
		return specs
	}
	register := func(id graph.NodeTypeID, name string, size graph.Size, ins, outs []graph.PortSpec) {
		r.RegisterNode(graph.NodeType{
			ID: id, Name: name, Version: 1, Size: size, Inputs: ins, Outputs: outs,
		})
	}
	// Four columns of 132 read at 1:1 inside the page column the gallery opens
	// at; a narrower window pans, or the page's fit button reframes the graph.
	device := graph.Sz(132, 72)
	access := graph.Sz(132, 96)
	register(netWANType, "Internet", device, nil, out("out"))
	register(netRouterType, "Router", device, in, out("out1", "out2"))
	register(netSwitchType, "Switch", device, in, out("out1", "out2"))
	register(netAPType, "Access point", access, in, out("out1", "out2", "out3"))
	register(netLeafType, "Device", device, in, nil)

	g := graph.New()
	add := func(typeID graph.NodeTypeID, title, status, addr, link string, wireless bool, x, y float64) *graph.Node {
		n := addNode(g, r, typeID, graph.Pt(x, y))
		n.Title = title
		n.Data[netStatusKey] = status
		n.Data[netAddrKey] = addr
		n.Data[netLinkKey] = link
		n.Data[netWirelessKey] = wireless
		return n
	}
	wan := add(netWANType, "互联网", "online", "203.0.113.7", "光纤", false, 12, 228)
	router := add(netRouterType, "主路由", "online", "192.168.1.1", "网关", false, 176, 228)
	sw := add(netSwitchType, "交换机", "online", "192.168.1.2", "千兆", false, 340, 120)
	ap := add(netAPType, "无线接入点", "online", "192.168.1.3", "双频", false, 340, 348)
	nas := add(netLeafType, "NAS", "online", "192.168.1.10", "千兆", false, 504, 24)
	desktop := add(netLeafType, "台式机", "online", "192.168.1.21", "千兆", false, 504, 132)
	laptop := add(netLeafType, "笔记本", "weak", "192.168.1.31", "Wi-Fi 6", true, 504, 252)
	phone := add(netLeafType, "手机", "online", "192.168.1.32", "Wi-Fi 6", true, 504, 348)
	camera := add(netLeafType, "摄像头", "offline", "192.168.1.40", "Wi-Fi", true, 504, 444)

	connect(g, r, wan, "out", router, "in")
	connect(g, r, router, "out1", sw, "in")
	connect(g, r, router, "out2", ap, "in")
	connect(g, r, sw, "out1", nas, "in")
	connect(g, r, sw, "out2", desktop, "in")
	connect(g, r, ap, "out1", laptop, "in")
	connect(g, r, ap, "out2", phone, "in")
	connect(g, r, ap, "out3", camera, "in")

	// The layout above is already at 1:1 world units, so the sample opens
	// without moving the viewport; the page's fit button frames the measured
	// canvas.
	st := vui.NewNodeEditorState()
	st.Selection.AddNode(router.ID)
	return &nodeDemo{g: g, reg: r, st: st, sel: router.ID}
}

func drawNetworkTopology(g *gallery, c *ui.Context) {
	d := g.nodeDemoFor("network", newNetworkDemo)
	tk := theme.Of(c)
	device := func(p *ui.Painter, view vui.NodeView) {
		drawNetworkDevice(p, view, tk)
	}
	link := func(p *ui.Painter, view vui.EdgeView) {
		drawNetworkEdge(p, view, tk)
	}
	devices, offline := netSummary(d.g)
	drawNodeCanvas(c, nodeCanvas{
		demo:  d,
		label: "家庭网络拓扑图",
		band: func() {
			vui.Lucide(c, "house", 16, tk.TextSecondary).AlignSelf(ui.Center)
			ui.Text(c, "家庭网络").FontSize(vui.BodySize).FontWeight(vui.FontWeightSemibold).
				TextColor(tk.TextPrimary)
			vui.Badge(c, fmt.Sprintf("%d 台设备", devices), vui.BadgeProps{})
			if offline > 0 {
				vui.Badge(c, fmt.Sprintf("%d 台离线", offline),
					vui.BadgeProps{Tone: vui.ToneWarning}).AlignSelf(ui.Center)
			}
		},
		renderers: map[graph.NodeTypeID]vui.NodeRenderer{
			netWANType: device, netRouterType: device, netSwitchType: device,
			netAPType: device, netLeafType: device,
		},
		edge: link,
		typeColors: map[graph.DataTypeID]ui.Color{
			// The wire is the link, and the port dot only anchors it, so the
			// dot stays invisible while its hit target and hover ring work.
			networkDataType: ui.RGBA(0, 0, 0, 0),
		},
		hint: func() string { return netDetail(d.g, d.sel) },
	})
}

// netSummary counts the home devices and how many are offline, leaving out the
// internet uplink. The band reports the graph rather than a number the sample's
// copy would have to keep in step.
func netSummary(g *graph.Graph) (devices, offline int) {
	for _, n := range g.Nodes {
		if n.Type == netWANType {
			continue
		}
		devices++
		if netStatusOf(n) == netOffline {
			offline++
		}
	}
	return devices, offline
}

// netDetail names the selected device the way a network panel summarises one,
// and falls back to the gestures the canvas accepts.
func netDetail(g *graph.Graph, id graph.NodeID) string {
	n := g.Nodes[id]
	if n == nil {
		return "点击设备查看详情；拖动空白处平移画布，滚轮或按钮缩放。"
	}
	line := n.Title + " · " + netStatusText(netStatusOf(n))
	if addr := nodeData(n, netAddrKey); addr != "" {
		line += " · " + addr
	}
	return line + " · " + nodeData(n, netLinkKey)
}

func netStatusOf(n *graph.Node) netStatus {
	switch nodeData(n, netStatusKey) {
	case "weak":
		return netWeak
	case "offline":
		return netOffline
	default:
		return netOnline
	}
}

func netWireless(n *graph.Node) bool {
	if n == nil {
		return false
	}
	wireless, _ := n.Data[netWirelessKey].(bool)
	return wireless
}

func netStatusText(s netStatus) string {
	switch s {
	case netWeak:
		return "信号弱"
	case netOffline:
		return "离线"
	default:
		return "在线"
	}
}

// drawNetworkDevice paints a device's body under the editor's title bar: its
// uplink mark, then the status with the link over the address. The body is in
// world units, so every size scales with the viewport.
func drawNetworkDevice(p *ui.Painter, view vui.NodeView, tk *theme.Tokens) {
	body := view.Body
	if body.W <= 0 || body.H <= 0 {
		return
	}
	n := view.Node
	status := netStatusOf(n)

	mark := float32(14)
	cx := float32(body.X) + 11 + mark/2
	cy := float32(body.Center().Y)
	drawLinkMark(p, tk, status, netWireless(n), cx, cy, mark)

	size := float32(vui.MetaSize)
	first := netStatusText(status)
	if link := nodeData(n, netLinkKey); link != "" {
		first += " · " + link
	}
	col := tk.TextSecondary
	if status == netOffline {
		col = tk.TextTertiary
	}
	textX := float32(body.X) + 29
	top := float32(body.Center().Y) - 13
	p.Text(textX, top-size*0.62, first, size, col)
	p.Text(textX, top+13-size*0.62, nodeData(n, netAddrKey), size, tk.TextTertiary)
}

// drawLinkMark paints a device's uplink at cx, cy in a size-sized box: signal
// bars for a wireless device, a plug for a wired one. The status picks the
// color and how many bars light; an offline device is muted and slashed.
func drawLinkMark(p *ui.Painter, tk *theme.Tokens, status netStatus, wireless bool, cx, cy, size float32) {
	col := tk.Success
	switch status {
	case netWeak:
		col = tk.Warning
	case netOffline:
		col = tk.TextTertiary
	}
	if wireless {
		lit := 3
		switch status {
		case netWeak:
			lit = 2
		case netOffline:
			lit = 0
		}
		bottom := cy + size/2
		bar := size * 0.16
		for i, f := range []float32{0.32, 0.55, 0.8} {
			height := size * f
			rect := ui.Rect{X: cx - size/2 + float32(i)*size*0.3, Y: bottom - height, W: bar, H: height}
			barCol := tk.Border
			if i < lit {
				barCol = col
			}
			p.Fill(rect, barCol, bar/2)
		}
	} else {
		plug := ui.Rect{X: cx - size*0.42, Y: cy - size*0.28, W: size * 0.72, H: size * 0.56}
		p.Fill(plug, col, 3)
		p.Line(cx+size*0.3, cy, cx+size*0.5, cy, 1.4, col)
	}
	if status == netOffline {
		var slash ui.Path
		slash.MoveTo(cx-size*0.5, cy+size*0.45)
		slash.LineTo(cx+size*0.5, cy-size*0.45)
		p.StrokePath(&slash, size*0.1, tk.TextTertiary)
	}
}

// drawNetworkEdge paints a link: copper as a solid wire, Wi-Fi as a dashed
// one, and a wire into an offline device muted. Hover and selection still read
// on top of it, as they do on the workflow sample.
func drawNetworkEdge(p *ui.Painter, view vui.EdgeView, tk *theme.Tokens) {
	c := view.Curve
	col := tk.BorderStrong
	width := float32(1.6)
	if view.ToNode != nil && netStatusOf(view.ToNode) == netOffline {
		col = tk.TextTertiary.Alpha(0.6)
	}
	switch {
	case view.Selected || view.Hovered:
		col, width = tk.Accent, 2.2
	case view.Active:
		col, width = tk.Success, 2.2
	}
	zoom := float32(view.Zoom)
	var path ui.Path
	path.MoveTo(float32(c.P0.X), float32(c.P0.Y))
	path.CubeTo(
		float32(c.P1.X), float32(c.P1.Y),
		float32(c.P2.X), float32(c.P2.Y),
		float32(c.P3.X), float32(c.P3.Y),
	)
	if netWireless(view.ToNode) {
		path.Dash(0, 6/zoom, 4/zoom)
	}
	p.StrokePath(&path, width/zoom, col)
}
