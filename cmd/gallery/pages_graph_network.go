package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/graph"
)

// The gallery's second node editor sample draws a home network as a live map:
// each device is a node, each link an edge, and the device's status, address
// and uplink live in its Data, which the library never interprets. The sample
// adapts the look and, in the edge renderer, runs each link's dashes towards
// the device downstream.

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
	netKindKey     = "kind"
)

const networkDataType graph.DataTypeID = "network"

// The device types differ only in their port shape: the internet has no
// uplink, the router and the switch fan out, an access point feeds its
// wireless clients, and a leaf only receives. A port row is also where the
// wire meets the node.
const (
	netWANType    graph.NodeTypeID = "net/wan"
	netRouterType graph.NodeTypeID = "net/router"
	netSwitchType graph.NodeTypeID = "net/switch"
	netAPType     graph.NodeTypeID = "net/ap"
	netLeafType   graph.NodeTypeID = "net/leaf"
)

// netDevices are the kinds a device tile can draw, one glyph each.
const (
	netCloud   = "cloud"
	netRouter  = "router"
	netSwitch  = "switch"
	netAP      = "ap"
	netNAS     = "nas"
	netDesktop = "desktop"
	netLaptop  = "laptop"
	netPhone   = "phone"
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
	// Four tiers of 136-wide cards read at 1:1 inside the page column the
	// gallery opens at, the network flowing from the uplink at the top down to
	// the devices at the bottom; a narrower window pans, or the page's fit
	// button reframes the graph.
	device := graph.Sz(136, 78)
	register(netWANType, "Internet", device, nil, out("out"))
	register(netRouterType, "Router", device, in, out("out1", "out2", "out3"))
	register(netSwitchType, "Switch", device, in, out("out1", "out2"))
	register(netAPType, "Access point", device, in, out("out"))
	register(netLeafType, "Device", device, in, nil)

	g := graph.New()
	type deviceSpec struct {
		kind, title, status, addr, link string
		wireless                        bool
		x, y                            float64
	}
	add := func(typeID graph.NodeTypeID, d deviceSpec) *graph.Node {
		n := addNode(g, r, typeID, graph.Pt(d.x, d.y))
		n.Title = d.title
		n.Data[netKindKey] = d.kind
		n.Data[netStatusKey] = d.status
		n.Data[netAddrKey] = d.addr
		n.Data[netLinkKey] = d.link
		n.Data[netWirelessKey] = d.wireless
		return n
	}
	wan := add(netWANType, deviceSpec{
		kind: netCloud, title: "互联网", status: "online", addr: "203.0.113.7", link: "光纤",
		x: 260, y: 32,
	})
	router := add(netRouterType, deviceSpec{
		kind: netRouter, title: "主路由", status: "online", addr: "192.168.1.1", link: "网关",
		x: 260, y: 158,
	})
	sw := add(netSwitchType, deviceSpec{
		kind: netSwitch, title: "交换机", status: "online", addr: "192.168.1.2", link: "千兆",
		x: 94, y: 284,
	})
	apStudy := add(netAPType, deviceSpec{
		kind: netAP, title: "书房 AP", status: "online", addr: "192.168.1.3", link: "Wi-Fi 6",
		x: 342, y: 284,
	})
	apLiving := add(netAPType, deviceSpec{
		kind: netAP, title: "客厅 AP", status: "online", addr: "192.168.1.4", link: "Wi-Fi 6",
		x: 507, y: 284,
	})
	nas := add(netLeafType, deviceSpec{
		kind: netNAS, title: "NAS", status: "online", addr: "192.168.1.10", link: "千兆",
		x: 12, y: 410,
	})
	desktop := add(netLeafType, deviceSpec{
		kind: netDesktop, title: "台式机", status: "online", addr: "192.168.1.21", link: "千兆",
		x: 177, y: 410,
	})
	laptop := add(netLeafType, deviceSpec{
		kind: netLaptop, title: "笔记本", status: "weak", addr: "192.168.1.31", link: "Wi-Fi 6",
		wireless: true, x: 342, y: 410,
	})
	phone := add(netLeafType, deviceSpec{
		kind: netPhone, title: "手机", status: "offline", addr: "192.168.1.32", link: "Wi-Fi",
		wireless: true, x: 507, y: 410,
	})

	connect(g, r, wan, "out", router, "in")
	connect(g, r, router, "out1", sw, "in")
	connect(g, r, router, "out2", apStudy, "in")
	connect(g, r, router, "out3", apLiving, "in")
	connect(g, r, sw, "out1", nas, "in")
	connect(g, r, sw, "out2", desktop, "in")
	connect(g, r, apStudy, "out", laptop, "in")
	connect(g, r, apLiving, "out", phone, "in")

	// The layout above is already at 1:1 world units, so the sample opens
	// without moving the viewport; the page's fit button frames the measured
	// canvas.
	st := vui.NewNodeEditorState()
	st.Selection.AddNode(router.ID)
	return &nodeDemo{g: g, reg: r, st: st, sel: ui.NewSignal(router.ID)}
}

func drawNetworkTopology(g *gallery) {
	d := g.nodeDemoFor("network", newNetworkDemo)
	tk := theme.Of()
	device := func(p *ui.Painter, view vui.NodeView) {
		drawNetworkDevice(p, view, tk)
	}
	link := func(p *ui.Painter, view vui.EdgeView) {
		drawNetworkEdge(p, view, tk)
	}
	devices, offline := netSummary(d.g)
	drawNodeCanvas(nodeCanvas{
		g:     g,
		demo:  d,
		label: "家庭网络拓扑图",
		bg:    g.nodeBg,
		behavior: vui.NodeEditorBehavior{
			ZoomOnWheel: true,
			AutoPan:     true,
			CutWires:    true,
		},
		band: func() {
			vui.Lucide("house", 16, tk.TextSecondary).Style(style.AlignSelf(style.Center))
			ui.Text("家庭网络").Style(style.FontSize(vui.BodySize), style.FontWeight(style.Weight(vui.FontWeightSemibold)), style.TextColor(tk.TextPrimary))
			vui.Badge(fmt.Sprintf("%d 台设备", devices), vui.BadgeProps{})
			if offline > 0 {
				vui.Badge(fmt.Sprintf("%d 台离线", offline),
					vui.BadgeProps{Tone: vui.ToneWarning}).Style(style.AlignSelf(style.Center))
			}
		},
		renderers: map[graph.NodeTypeID]vui.NodeRenderer{
			netWANType: device, netRouterType: device, netSwitchType: device,
			netAPType: device, netLeafType: device,
		},
		edge:  link,
		route: netEdgeRoute,
		typeColors: map[graph.DataTypeID]style.Color{
			// The renderer paints the wire, and the port dot the editor would
			// draw under it would only crowd a device's edge, so it stays
			// invisible while its hit target and hover ring still work.
			networkDataType: style.RGBA(0, 0, 0, 0),
		},
		hint: func() string { return netDetail(d.g, d.sel.Get()) },
	})
}

// netSummary counts the home devices and how many are offline, leaving out the
// internet uplink. The band reports the graph rather than a number the sample's
// copy would have to keep in step.
func netSummary(g *graph.Graph) (devices, offline int) {
	for _, n := range g.Nodes() {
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
// and otherwise spells out the map's wire styles.
func netDetail(g *graph.Graph, id graph.NodeID) string {
	n := g.Node(id)
	if n == nil {
		return "长虚线为有线、短虚线为 Wi-Fi；虚线流向即数据方向，停住的虚线表示离线；点击设备查看详情，右键拖动平移画布，滚轮缩放，拖动空白处框选。"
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

func netKind(n *graph.Node) string {
	if n == nil {
		return ""
	}
	kind, _ := n.Data[netKindKey].(string)
	return kind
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

func netStatusColor(tk *theme.Tokens, s netStatus) style.Color {
	switch s {
	case netWeak:
		return tk.Warning
	case netOffline:
		return tk.TextTertiary
	default:
		return tk.Success
	}
}

// drawNetworkDevice paints a device tile under the editor's title bar: the
// device's glyph on a tile tinted by its status, then the status with the link
// over the address. The body is in world units, so every size scales with the
// viewport.
func drawNetworkDevice(p *ui.Painter, view vui.NodeView, tk *theme.Tokens) {
	body := view.Body
	if body.W <= 0 || body.H <= 0 {
		return
	}
	n := view.Node
	status := netStatusOf(n)

	mark := float32(28)
	cx := float32(body.X) + 11 + mark/2
	cy := float32(body.Center().Y)
	drawDeviceGlyph(p, tk, netKind(n), cx, cy, mark, status)

	size := float32(vui.MetaSize)
	first := netStatusText(status)
	if link := nodeData(n, netLinkKey); link != "" {
		first += " · " + link
	}
	col := tk.TextSecondary
	if status == netOffline {
		col = tk.TextTertiary
	}
	textX := float32(body.X) + 48
	top := float32(body.Center().Y) - 16
	textStyle := style.Of(style.FontSize(size))
	p.Text(p.ShapeText(first, textStyle, 0), textX, top-size*0.62, col)
	p.Text(p.ShapeText(nodeData(n, netAddrKey), textStyle, 0), textX, top+16-size*0.62, tk.TextTertiary)
}

// drawDeviceGlyph paints one device kind in a 20-unit box at cx, cy, on a tile
// tinted by the status. Only the geometry is drawn here; the data that decides
// the kind stays in the node.
func drawDeviceGlyph(p *ui.Painter, tk *theme.Tokens, kind string, cx, cy, size float32, status netStatus) {
	col := tk.TextSecondary
	if status == netOffline {
		col = tk.TextTertiary
	}
	// A quiet tile behind the mark, tinted by the status, so a device reads as
	// an object on the map and its health as the tile's color.
	box := ui.Rect{X: cx - size/2 - 3, Y: cy - size/2 - 3, W: size + 6, H: size + 6}
	p.Fill(box, netStatusColor(tk, status).Alpha(0.12), 6)
	u := size / 20
	switch kind {
	case netCloud:
		p.Fill(ui.Rect{X: cx - 9*u, Y: cy + u, W: 18 * u, H: 6 * u}, col, 3*u)
		p.Fill(ui.Rect{X: cx - 10*u, Y: cy - u, W: 8 * u, H: 8 * u}, col, 4*u)
		p.Fill(ui.Rect{X: cx - 3*u, Y: cy - 6*u, W: 11 * u, H: 11 * u}, col, 5.5*u)
		p.Fill(ui.Rect{X: cx + 3*u, Y: cy - u, W: 8 * u, H: 8 * u}, col, 4*u)
	case netRouter:
		p.Border(ui.Rect{X: cx - 8*u, Y: cy - u, W: 16 * u, H: 7 * u}, col, 1.5*u, 2*u)
		p.Line(cx-5*u, cy-u, cx-8.5*u, cy-8*u, 1.5*u, col)
		p.Line(cx+5*u, cy-u, cx+8.5*u, cy-8*u, 1.5*u, col)
	case netSwitch:
		p.Border(ui.Rect{X: cx - 8*u, Y: cy - 4*u, W: 16 * u, H: 8 * u}, col, 1.5*u, 2*u)
		for i := range 4 {
			x := cx - 5*u + float32(i)*3*u
			p.Fill(ui.Rect{X: x, Y: cy - u, W: 2 * u, H: 2 * u}, col, 0)
		}
	case netAP:
		p.Fill(ui.Rect{X: cx - 5*u, Y: cy + 2*u, W: 10 * u, H: 5 * u}, col, 1.5*u)
		for _, radius := range []float32{5, 8.5} {
			var arc ui.Path
			const steps = 12
			for i := 0; i <= steps; i++ {
				a := math.Pi + 0.35 + (math.Pi-0.7)*float64(i)/steps
				x := cx + radius*u*float32(math.Cos(a))
				y := cy + 2.5*u + radius*u*float32(math.Sin(a))
				if i == 0 {
					arc.MoveTo(x, y)
				} else {
					arc.LineTo(x, y)
				}
			}
			p.StrokePath(&arc, 1.5*u, col)
		}
	case netNAS:
		p.Border(ui.Rect{X: cx - 6*u, Y: cy - 8*u, W: 12 * u, H: 16 * u}, col, 1.5*u, 2*u)
		for i := range 3 {
			y := cy - 5*u + float32(i)*4*u
			p.Line(cx-3.5*u, y, cx+u, y, 1.2*u, col)
			p.Fill(ui.Rect{X: cx + 2.5*u, Y: y - 0.6*u, W: 1.6 * u, H: 1.6 * u}, col, 0.8*u)
		}
	case netDesktop:
		p.Border(ui.Rect{X: cx - 8*u, Y: cy - 8*u, W: 16 * u, H: 11 * u}, col, 1.5*u, 1.5*u)
		p.Line(cx, cy+3*u, cx, cy+6.5*u, 1.5*u, col)
		p.Line(cx-4*u, cy+6.5*u, cx+4*u, cy+6.5*u, 1.5*u, col)
	case netLaptop:
		p.Border(ui.Rect{X: cx - 7*u, Y: cy - 8*u, W: 14 * u, H: 9 * u}, col, 1.5*u, 1.5*u)
		p.Line(cx-9*u, cy+5*u, cx+9*u, cy+5*u, 1.8*u, col)
	case netPhone:
		p.Border(ui.Rect{X: cx - 4.5*u, Y: cy - 9*u, W: 9 * u, H: 18 * u}, col, 1.5*u, 3*u)
		p.Fill(ui.Rect{X: cx - u, Y: cy + 4.5*u, W: 2 * u, H: 2 * u}, col, u)
	}
	// An offline device wears a slash across its mark, the way a disconnected
	// port is drawn on a schematic.
	if status == netOffline {
		p.Line(cx-9*u, cy+9*u, cx+9*u, cy-9*u, 1.4*u, tk.TextTertiary)
	}
}

// drawNetworkEdge paints a link as a dashed wire running from the source's
// bottom edge to the target's top edge, so the network reads top to bottom.
// The dashes travel towards the downstream device; a Wi-Fi hop uses a short
// dash and a cable a long one, and an offline link keeps its dashes still and
// muted.
func drawNetworkEdge(p *ui.Painter, view vui.EdgeView, tk *theme.Tokens) {
	from, to := view.FromNode, view.ToNode
	wireless := netWireless(to)
	offline := to != nil && netStatusOf(to) == netOffline
	col := tk.TextTertiary.Alpha(0.75)
	width := float32(1.6)
	if offline {
		col = tk.TextTertiary.Alpha(0.4)
	}
	if from != nil && from.Type == netWANType {
		// The uplink carries the whole house, so it reads heavier than a LAN
		// cable.
		width = 2.4
	}
	switch {
	case view.Selected || view.Hovered:
		col, width = tk.Accent, 2.2
	case view.Active:
		col, width = tk.Success, 2.2
	}
	zoom := float32(view.Zoom)
	// A wire may pass through ties, so its route is one or more cubics joined
	// end to end.
	buildPath := func() ui.Path {
		var q ui.Path
		for i, seg := range view.Path {
			if i == 0 {
				q.MoveTo(float32(seg.P0.X), float32(seg.P0.Y))
			}
			q.CubeTo(
				float32(seg.P1.X), float32(seg.P1.Y),
				float32(seg.P2.X), float32(seg.P2.Y),
				float32(seg.P3.X), float32(seg.P3.Y),
			)
		}
		return q
	}
	// A faint solid line stays under the dashes, so a moving gap never leaves
	// a wire looking detached from its two devices.
	base := buildPath()
	p.StrokePath(&base, width/zoom, col.Alpha(0.3))

	path := buildPath()
	// The phase runs backwards on purpose: a growing offset walks the dashes
	// towards the start of the curve, and the curve starts at the source. The
	// lengths and the pace are screen DIPs, so the dashes hold their look at
	// any zoom.
	dash, gap := float32(12), float32(8)
	if wireless {
		dash, gap = 5, 5
	}
	phase := float32(0)
	if !offline && !p.Preferences().ReduceMotion {
		// Wrap on the pattern's own period, not on the second: cutting the
		// clock at 1e9 ns leaves a remainder that is not a whole number of
		// periods, so the dashes snap at every second boundary.
		phase = -float32(math.Mod(float64(p.Now().UnixNano())*16/1e9, float64(dash+gap)))
		p.AnimationFrameRate(30)
	}
	path.Dash(phase/zoom, dash/zoom, gap/zoom)
	p.StrokePath(&path, width/zoom, col)
}

// netEdgeRoute bends every wire to the tier below it. The editor draws, hovers
// and hit-tests this route, so the interaction follows the wire the viewer
// sees instead of the port-to-port curve the editor would otherwise use.
func netEdgeRoute(view vui.EdgeView) graph.Path {
	start, end, ok := netAnchor(view.FromNode, view.ToNode)
	if !ok {
		return nil
	}
	// A cubic that leaves straight down and enters straight down keeps the
	// tiers apart without a shared bus between a parent and its children.
	mid := (end.Y - start.Y) / 2
	return graph.Path{{
		P0: start,
		P1: graph.Pt(start.X, start.Y+mid),
		P2: graph.Pt(end.X, end.Y-mid),
		P3: end,
	}}
}

// netAnchor returns where a link leaves its source and enters its target: the
// bottom centre of the upper device and the top centre of the lower one. The
// editor's own ports sit on the left and right edges, which would draw a
// top-down link as a sideways curve.
func netAnchor(from, to *graph.Node) (start, end graph.Point, ok bool) {
	if from == nil || to == nil ||
		from.Size.W <= 0 || from.Size.H <= 0 || to.Size.W <= 0 {
		return graph.Point{}, graph.Point{}, false
	}
	start = graph.Pt(from.Position.X+from.Size.W/2, from.Position.Y+from.Size.H)
	end = graph.Pt(to.Position.X+to.Size.W/2, to.Position.Y)
	return start, end, true
}
