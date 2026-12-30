package vlenyui

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeAnchorDwell is how long the pointer rests on a wire before the
// add-anchor button appears. It matches the long press a finger uses for the
// same choice through the context menu.
const nodeAnchorDwell = 450 * time.Millisecond

// NodeEditorEdgeStyle picks how an edge is routed between its ports.
type NodeEditorEdgeStyle uint8

const (
	// NodeEditorEdgeBezier draws a horizontal cubic, the default.
	NodeEditorEdgeBezier NodeEditorEdgeStyle = iota
	// NodeEditorEdgeStraight draws one straight segment, useful for dense
	// diagrams where curves overlap.
	NodeEditorEdgeStraight
	// NodeEditorEdgeStep draws right-angle runs: horizontal out of the port,
	// a vertical middle, horizontal into the target, the way circuit
	// schematics and flowcharts route their wires. Each leg between ports,
	// waypoints and tie lanes is its own step.
	NodeEditorEdgeStep
)

// NodeEditorLinkVisibility controls when wires are painted and hit-tested.
type NodeEditorLinkVisibility uint8

const (
	// NodeEditorLinkAlways paints every wire, the default and zero value.
	NodeEditorLinkAlways NodeEditorLinkVisibility = iota
	// NodeEditorLinkOnHover paints a wire only while it is selected, active,
	// hovered, or attached to the node or port under the pointer.
	NodeEditorLinkOnHover
	// NodeEditorLinkHidden paints only selected and active wires.
	NodeEditorLinkHidden
)

// NodeEditorBackgroundStyle picks the built-in canvas pattern.
type NodeEditorBackgroundStyle uint8

const (
	// NodeEditorBackgroundLines draws one line grid, the default and zero
	// value, so an editor built without a background keeps the line grid.
	NodeEditorBackgroundLines NodeEditorBackgroundStyle = iota
	// NodeEditorBackgroundNone draws only the canvas fill.
	NodeEditorBackgroundNone
	// NodeEditorBackgroundDots draws a dot at every grid intersection.
	NodeEditorBackgroundDots
	// NodeEditorBackgroundCross draws a short cross at every grid
	// intersection. A cross stays crisp where a small dot would blur.
	NodeEditorBackgroundCross
	// NodeEditorBackgroundGraphPaper draws a minor line grid with a heavier
	// line every MajorEvery cells.
	NodeEditorBackgroundGraphPaper
)

// NodeEditorBackgroundColors overrides the background's colors. A zero field
// keeps the theme's role, which follows the window's light or dark appearance.
// A field may be a style.LightDark pair for a host palette with two themes.
type NodeEditorBackgroundColors struct {
	// Fill paints the canvas behind the pattern. Zero uses the theme canvas.
	Fill style.Color
	// Minor paints lines, dots or crosses. Zero uses the theme hairline.
	Minor style.Color
	// Major paints the heavier graph-paper lines. Zero uses the theme border.
	Major style.Color
}

// NodeEditorBackground configures the built-in canvas background. Its zero
// value draws the default line grid.
type NodeEditorBackground struct {
	// Style picks the pattern. The zero value is NodeEditorBackgroundLines.
	Style NodeEditorBackgroundStyle
	// Size is the world spacing of the pattern and of SnapToGrid. Zero uses
	// nodeGridSize; a negative value also takes the default.
	Size float64
	// MajorEvery is how many minor cells make one major cell on the graph
	// paper style. Zero or negative uses nodeGridMajorEvery.
	MajorEvery int
	// Colors override the theme's role colors.
	Colors NodeEditorBackgroundColors
}

// NodeEditorBackgroundView describes the canvas handed to a custom background
// renderer. Area is in screen DIPs; Visible is in world units. The renderer
// paints in screen space; View maps world points to area-local screen
// coordinates, so add Area.X and Area.Y to place them on the painter. Theme is
// a read-only snapshot; do not modify it.
type NodeEditorBackgroundView struct {
	// Area is the canvas rectangle in screen DIPs.
	Area ui.Rect
	// Visible is the world rectangle the canvas shows.
	Visible graph.Rect
	// View maps world points to area-local screen coordinates.
	View graph.Viewport
	// Theme is a read-only snapshot for this paint.
	Theme *theme.Tokens
	// GridSize is the effective grid spacing in world units.
	GridSize float64
	// Size is the canvas size in screen DIPs.
	Size graph.Size
}

// NodeEditorBackgroundRenderer paints the whole canvas background, including
// its fill. It replaces the built-in style and runs once per repaint, so keep
// it cheap. It must only paint: it must not query elements or mutate the graph.
type NodeEditorBackgroundRenderer func(p *ui.Painter, view NodeEditorBackgroundView)

// NodeEditorMenuLabels name the rows of the editor's built-in context menu.
// Each row appears only when its label is set and the action applies to what
// was right-clicked, so a host can offer a subset; a host that wires
// Events.OnContextMenu replaces the menu instead. NodeEditorLabels.AddAnchor,
// RemoveAnchor and FitGroup feed it too.
type NodeEditorMenuLabels struct {
	// Copy puts the selection on the clipboard.
	Copy string
	// Cut copies the selection and removes it.
	Cut string
	// Delete removes the selection.
	Delete string
	// Collapse folds the selected nodes, or the group under the pointer.
	Collapse string
	// Expand unfolds the selected nodes, or the group under the pointer.
	Expand string
	// Disable disables the selected nodes.
	Disable string
	// Enable clears the disabled state of the selected nodes.
	Enable string
	// Bypass bypasses the selected nodes.
	Bypass string
	// Unbypass clears the bypassed state of the selected nodes.
	Unbypass string
	// Group puts the selected nodes in a new group.
	Group string
	// Ungroup removes the selected groups and keeps their members.
	Ungroup string
	// Raise moves the selected nodes above the others.
	Raise string
	// Align heads the submenu that aligns the selected nodes. Empty draws no
	// row; its rows are AlignLeft and the rest.
	Align string
	// AlignLeft, AlignCenter and AlignRight line up the selected nodes' left
	// edges, centres or right edges. Empty draws no row; at least two nodes
	// must be selected.
	AlignLeft   string
	AlignCenter string
	AlignRight  string
	// AlignTop, AlignMiddle and AlignBottom line up the selected nodes' top
	// edges, middles or bottom edges. Empty draws no row.
	AlignTop    string
	AlignMiddle string
	AlignBottom string
	// DistributeHorizontally and DistributeVertically space at least three
	// selected nodes evenly along the axis, keeping the outer two in place.
	// Empty draws no row; they may stand alone without Align.
	DistributeHorizontally string
	DistributeVertically   string
	// Bundle ties the selected edges, or adds them to the selected ties.
	Bundle string
	// Unbundle unties the selected ties, or removes the selected edges from
	// the ties they run through.
	Unbundle string
}

// NodeEditorLabels are the few strings the editor itself can draw. Every one
// is empty by default: product text belongs to the host, and an empty label is
// skipped rather than replaced with English.
type NodeEditorLabels struct {
	// Placeholder marks a node whose type this build does not know. Empty
	// draws a warning glyph only.
	Placeholder string
	// Subgraph names a subgraph created by CollapseSelection. Empty leaves
	// the title to the host.
	Subgraph string
	// AddTitle heads the add-node palette and names it for assistive
	// technology. Empty draws no heading.
	AddTitle string
	// AddPlaceholder shows in the add-node search field while it is empty.
	// Empty draws none.
	AddPlaceholder string
	// AddEmpty shows when the add-node search matches no node type. Empty
	// draws no line.
	AddEmpty string
	// AddAnchor names the built-in right-click menu row that adds a route
	// point to the wire under the pointer, and the tooltip of the button that
	// appears on a hovered wire. Empty draws no such row and no tip; a host
	// menu can still call NodeEditorState.AddEdgePoint from OnContextMenu.
	AddAnchor string
	// RemoveAnchor labels the built-in right-click menu row that removes the
	// route point under the pointer. Empty draws no such row; a host menu can
	// still call NodeEditorState.RemoveEdgePoint from OnContextMenu.
	RemoveAnchor string
	// FitGroup names the group header's tighten button for assistive
	// technology, its tooltip, and the group menu row that tightens the frame.
	// Empty hides them.
	FitGroup string
	// Menu names the built-in context menu's rows. All empty draws no menu
	// unless AddAnchor, RemoveAnchor or FitGroup supplies a row.
	Menu NodeEditorMenuLabels
}

// hasMenu reports whether any built-in context menu row can be drawn.
func (l NodeEditorLabels) hasMenu() bool {
	return l.Menu != (NodeEditorMenuLabels{}) || l.AddAnchor != "" ||
		l.RemoveAnchor != "" || l.FitGroup != ""
}

// NodeView is what a custom node body renderer receives. Rect and Body are in
// world units; the painter is already in world space, so a renderer draws with
// those coordinates directly and needs no transform of its own.
type NodeView struct {
	Node        *graph.Node
	Rect        graph.Rect
	Header      graph.Rect
	Body        graph.Rect
	Ports       []NodePortView
	Selected    bool
	Collapsed   bool
	Disabled    bool
	Placeholder bool
	Runtime     *graph.Runtime
	Labels      NodeEditorLabels
	Type        *graph.NodeType
	// PortValues are the runtime values published for this node's ports.
	PortValues map[graph.PortID]any
	// Extra is NodeEditorProps.Extra, handed through unchanged.
	Extra any
}

// NodePortView is one port dot in world space. Color is the resolved display
// color the default dot uses, so a decorator can match it. Hovered is true
// while the pointer is over this port.
type NodePortView struct {
	Port      *graph.Port
	Center    graph.Point
	Connected bool
	Value     any
	HasValue  bool
	Color     style.Color
	Hovered   bool
}

// NodeRenderer paints a node body. It runs during the scene paint, so it must
// only paint from the view it is given and must not query elements or mutate
// the graph. Returning early paints an empty body.
type NodeRenderer func(p *ui.Painter, view NodeView)

// NodeDecorator paints over a node's built-in chrome. It runs at full detail
// inside the world transform, after the frame, ports and body renderer but
// before the title text, so it can tint a header or draw badges, help icons
// and port rings. It must only paint: it must not query elements or mutate the
// graph. The node's own body remains NodeRenderer's job.
type NodeDecorator func(p *ui.Painter, view NodeView)

// EdgeView is what an EdgeRenderer, an EdgeRoute or an EdgeLabel receives.
// Path and the port centers are in world units, the space the painter is
// already transformed into. Color and Width are the values the default wire
// would use, so a renderer that only changes the shape still follows the data
// type, disabled endpoints, selection, hover and run state. Label is
// Edge.Label, or EdgeLabel's result when that hook is set.
type EdgeView struct {
	Edge             *graph.Edge
	Path             graph.Path
	From, To         *graph.Port
	FromNode, ToNode *graph.Node
	// Bundle is the tie the edge routes through, or nil.
	Bundle   *graph.Bundle
	Selected bool
	Hovered  bool
	Active   bool
	Disabled bool
	Color    style.Color
	// Width is the stroke width in DIPs. The painter is in world units, so
	// divide by Zoom for a screen-constant stroke.
	Width float32
	Zoom  float64
	Label string
	// Waypoints are the edge's world-space route points, in travel order.
	Waypoints []graph.Point
}

// EdgeRenderer replaces the default wire, arrow and label of an edge. It runs
// during the scene paint under the same rules as NodeRenderer: paint only from
// the view and do not query elements or mutate the graph. It runs at every
// zoom, so a renderer that wants a level of detail checks view.Zoom itself.
// Hit-testing, selection, hover and the marquee use the logical curve, or the
// route EdgeRoute returns.
type EdgeRenderer func(p *ui.Painter, view EdgeView)

// EdgeRoute reshapes the route of an edge before it is drawn or hit-tested. It
// receives the view the default wire would draw, with Path holding the route
// the editor computed, and returns the route to use instead; nil keeps the
// default. Hit-testing, hover, selection, labels and the wire's inline
// controls then all follow the returned route, so a renderer that bends a wire
// away from its ports keeps its interactions on the shape the pointer sees.
//
// The hook moves the wire, not the ports: a port dot, its hover ring and a
// link drag still start at the port's own center. An edge routed through a tie
// keeps the editor's route so its lanes stay aligned. A waypoint handle is
// drawn and hit-tested only where the returned route passes it, so a host that
// keeps rerouting on should build the route through view.Waypoints.
//
// The hook runs while the projection is laid out, not while painting. After
// replacing it, call NodeEditorState.RefreshGeometry to reroute. The view is
// the one from that layout, so selection, hover and zoom are incidental and do
// not reroute an edge. Keep it cheap and rely only on the graph and the routed
// geometry.
type EdgeRoute func(view EdgeView) graph.Path

// EdgeLabel resolves the text of an edge's default midpoint label. It receives
// the view before the default wire and label are drawn; returning "" skips the
// label. With the default renderer the hook is not called when edges draw at
// their level-of-detail line; a custom EdgeRenderer gets the resolved text at
// every zoom.
type EdgeLabel func(view EdgeView) string

// EdgeDash is the dash appearance of an edge's default wire. The zero value
// draws the usual solid wire. Pattern, Offset and Speed are in screen DIPs, so
// a dashed wire keeps its look at any zoom.
type EdgeDash struct {
	// Pattern alternates dash and gap lengths. An empty Pattern draws a solid
	// wire; lengths must be positive.
	Pattern []float32
	// Speed moves the pattern by this many DIPs per second. The sign picks the
	// direction; zero keeps the dashes still.
	Speed float32
	// Offset shifts the pattern's phase, in DIPs.
	Offset float32
}

// EdgeDashResolver resolves the dash of an edge's default wire; see
// NodeEditorProps.Dash.
type EdgeDashResolver func(view EdgeView) EdgeDash

// NodeWidget is one interactive control a node type places in its body. Rect
// is in the body's local world units: the body's top-left is (0,0), and the
// editor scales the widget with the viewport. Key is stable within the node
// and keys the control's focus and local state; it must not be empty. Build
// runs while the editor builds the frame and returns the control to place in
// Rect.
type NodeWidget struct {
	Key   string
	Rect  graph.Rect
	Build func(w NodeWidgetView) ui.Element
}

// NodeWidgets returns a node's inline controls in paint order. It runs for
// each node the editor draws; return nil when the node has none.
type NodeWidgets func(view NodeView) []NodeWidget

// NodeWidgetView is what a widget builder receives. View is the node around
// the widget; Rect is the widget's absolute rect in world units and Local is
// the Rect it declared. Zoom is the viewport scale applied to both. State is
// the editor that owns the node, for Commit; a builder may ignore it.
type NodeWidgetView struct {
	View     NodeView
	Rect     graph.Rect
	Local    graph.Rect
	Zoom     float64
	ReadOnly bool
	State    *NodeEditorState
	// Graph is the active graph that owns the node, so a builder can commit a
	// command without knowing whether the editor is inside a subgraph.
	Graph *graph.Graph
}

// EdgeMarker is one interactive control on a wire. At is the fraction along
// the route, from 0 at the source to 1 at the target; Size is the control's
// world size. Key must be unique within one edge. Build runs when the inline
// controls rebuild and returns the element to centre on the route.
type EdgeMarker struct {
	Key   string
	At    float64
	Size  graph.Size
	Build func(EdgeMarkerView) ui.Element
}

// EdgeMarkers returns a wire's inline controls in build order. It runs for
// each visible edge when the inline controls rebuild; return nil for none.
type EdgeMarkers func(view EdgeView) []EdgeMarker

// EdgeMarkerView is what a marker builder receives. View is the edge around
// the marker; Rect is the marker's absolute world rect, centred on At, and
// Zoom is the viewport scale applied to it. State is the editor that owns the
// edge, for Commit.
type EdgeMarkerView struct {
	View     EdgeView
	Rect     graph.Rect
	At       float64
	Zoom     float64
	ReadOnly bool
	State    *NodeEditorState
	// Graph is the active graph that owns the edge.
	Graph *graph.Graph
}

// NodeEditorChangeKind names what a command did, for hosts that mirror the
// graph in their own state or mark a document dirty.
type NodeEditorChangeKind uint8

const (
	NodeEditorChangeAdd NodeEditorChangeKind = iota + 1
	NodeEditorChangeRemove
	NodeEditorChangeMove
	NodeEditorChangeResize
	NodeEditorChangeConnect
	NodeEditorChangeDisconnect
	NodeEditorChangeGroup
	NodeEditorChangeCollapse
	NodeEditorChangePaste
	NodeEditorChangeUndo
	NodeEditorChangeRedo
	NodeEditorChangeProperty
	NodeEditorChangeClipboard
	NodeEditorChangeBundle
	NodeEditorChangeReroute
)

// NodeEditorChange is one committed change. Nodes and Edges are the typed ID
// lists kept for the common cases; Entities names every touched entity,
// including groups, annotations and bundles, as one comparable ref.
type NodeEditorChange struct {
	// Kind is the action that committed the change.
	Kind NodeEditorChangeKind
	// Label is the command's name, suitable for a status line.
	Label string
	// Nodes and Edges are the typed IDs the editor touched.
	Nodes []graph.NodeID
	Edges []graph.EdgeID
	// Entities names every touched entity, including groups and notes.
	Entities []graph.EntityRef
}

// NodeEditorPointerPhase is the stage of a node-level pointer gesture.
type NodeEditorPointerPhase uint8

const (
	NodeEditorPointerDown NodeEditorPointerPhase = iota + 1
	NodeEditorPointerMove
	NodeEditorPointerUp
)

// NodeEditorPointer is a pointer event over a node or port, for a host that
// wants its own hit target such as an inline control. Returning true from
// NodeEditorEvents.OnNodePointer takes the press away from the editor's own
// drag and linking gestures; the same callback then receives the moves and the
// release. Returning false lets the editor handle it as usual.
type NodeEditorPointer struct {
	Node   graph.NodeID
	Port   graph.PortID
	Phase  NodeEditorPointerPhase
	Button int
	Clicks int
	Mods   ui.Modifiers
	World  graph.Point
	Local  graph.Point
}

// NodeEditorLinkOptions configure the optional link gestures. Waypoint editing
// is on by default because it only bends a wire and never changes what connects
// to what; DisableReroute turns it off. The other fields opt into actions that
// change connections: with their zero value a link released on empty canvas
// does nothing, only an edge's target end can be reconnected, and dragging a
// connected input starts a new link instead of taking the existing one.
type NodeEditorLinkOptions struct {
	// CreateOnEmpty asks the editor to send NodeEditorCreate with the source
	// port when a link is released on empty canvas. It needs OnCreateNodeMenu;
	// without the callback the event has nowhere to go.
	CreateOnEmpty bool
	// PaletteOnEmpty opens the built-in add palette at the release point. A
	// host OnCreateNodeMenu callback wins when CreateOnEmpty is also set.
	PaletteOnEmpty bool
	// FilterPalette limits a link-origin palette to node types with a port the
	// link could connect to. It only affects PaletteOnEmpty.
	FilterPalette bool
	// AutoConnect connects the node chosen from a link-origin palette to the
	// link's source when a compatible port exists. It only affects
	// PaletteOnEmpty. A reconnect replaces the edge the drag started on.
	AutoConnect bool
	// DragFromInput lets a press on a connected input take over its edge and
	// retarget the source output. An input with several edges still starts a
	// new link.
	DragFromInput bool
	// DetachOnEmpty removes a reconnected edge when the drag ends on empty
	// canvas. It does not apply when the drop opened a palette or sent a create
	// event, since that action may connect the link.
	DetachOnEmpty bool
	// DisableReroute turns off the waypoint gestures: a double click on a wire
	// adds a waypoint, dragging a waypoint moves it, and a double click on a
	// waypoint removes it. With the gestures on, resting the pointer on a wire
	// shows an add-anchor button, and a right click offers the same action when
	// the host leaves the menu to the editor. Waypoints already in the graph are
	// always drawn and routed; this flag only controls editing.
	DisableReroute bool
}

// NodeEditorCreate asks the host to show its node palette. With CreateOnEmpty
// it is sent when a link is released on empty canvas; it is also sent on a
// right click on empty canvas when OnContextMenu is nil. The source fields are
// zero for a plain right click.
type NodeEditorCreate struct {
	World      graph.Point
	Screen     graph.Point
	SourceNode graph.NodeID
	SourcePort graph.PortID
	Direction  graph.Direction
	// Edge is the existing link a reconnect took over, or zero for a new link.
	// A host that creates a node can remove it before connecting the new one.
	Edge graph.EdgeID
}

// NodeEditorMenu identifies what a context menu was opened on. Target.Kind is
// EntityNone for empty canvas.
type NodeEditorMenu struct {
	Target graph.EntityRef
	World  graph.Point
	Screen graph.Point
}

// NodeEditorHover reports the entity under the pointer. It fires when the
// target changes, including a move onto empty canvas (Target.Kind is zero).
// World and Screen are the position of the change; a host can anchor a tooltip
// to Target and hide it when the target clears.
type NodeEditorHover struct {
	Target graph.EntityRef
	World  graph.Point
	Screen graph.Point
}

// NodeEditorEvents are the editor's hooks. Every one may be nil. Callbacks run
// on the thread that builds the frame; a callback that edits the graph should
// do so through the graph's commands, not by assigning fields.
type NodeEditorEvents struct {
	// OnSelectionChange reports the selection after it changed.
	OnSelectionChange func(graph.Selection)
	// OnChange reports one committed command and the entities it touched.
	OnChange func(NodeEditorChange)
	// OnNodeDoubleClick reports a double click on a node or its port.
	OnNodeDoubleClick func(graph.NodeID)
	// OnAnnotationDoubleClick reports a double click on a note, so the host
	// can open its text editor.
	OnAnnotationDoubleClick func(graph.AnnotationID)
	// OnGroupTitleDoubleClick reports a double click on a group's title bar.
	// When set, that click no longer toggles the group's collapsed state; a
	// double click elsewhere on the frame still does.
	OnGroupTitleDoubleClick func(graph.GroupID)
	// OnCreateNodeMenu asks the host for its node palette.
	OnCreateNodeMenu func(NodeEditorCreate)
	// OnContextMenu asks the host for a context menu at the hit target.
	OnContextMenu func(NodeEditorMenu)
	// OnDiagnostics reports the graph's static diagnostics after a change.
	OnDiagnostics func([]graph.Diagnostic)
	// OnViewportChange reports pan, zoom or fit.
	OnViewportChange func(graph.Viewport)
	// OnHover reports the entity under the pointer, or a zero target.
	OnHover func(NodeEditorHover)
	// OnNodePointer lets the host take a node or port gesture. Returning true
	// suppresses the editor's own drag and link handling for that gesture.
	OnNodePointer func(NodeEditorPointer) bool
	// OnConnectRejected reports a link the graph rules rejected.
	OnConnectRejected func(from, to graph.PortID, check graph.ConnectCheck)
	// OnDanglingLinks reports connections paste or expand could not restore.
	OnDanglingLinks func([]graph.Dangling)
	// OnSave runs for Cmd/Ctrl+S; the host owns the save.
	OnSave func()
}

// NodeEditorBehavior toggles the editor's optional gestures and limits.
// Its zero value is a plain editable canvas with alignment guides, resize
// handles and group frames that grow to keep their members inside.
type NodeEditorBehavior struct {
	// ReadOnly keeps selection, pan and zoom but refuses every edit.
	ReadOnly bool
	// SnapToGrid rounds a dragged or resized node to the grid.
	SnapToGrid bool
	// DisableSnapAlign turns off the alignment guides a drag snaps to.
	DisableSnapAlign bool
	// DisableResizable turns off the resize handles on nodes and groups. By
	// default a hovered or selected node and a selected group show corner and
	// top/bottom edge handles, and a drag on one changes the size through the
	// history. The left and right edges stay ports, so width changes come from
	// the corners.
	DisableResizable bool
	// DisableAutoFitGroups turns off growing a group frame when a node drag,
	// resize or membership change would leave a member outside it. By default
	// the frame grows at commit time and never shrinks; FitGroup is the
	// explicit way to tighten one.
	DisableAutoFitGroups bool
	// DisableResizableAnnotations turns off the corner and edge handles on a
	// lone selected note. It is separate from DisableResizable so notes can
	// stay fixed while nodes resize.
	DisableResizableAnnotations bool
	// InlineTextEditing opens a text field over a note or group title on a
	// double click instead of sending OnAnnotationDoubleClick or
	// OnGroupTitleDoubleClick. Off by default.
	InlineTextEditing bool
	// RaiseOnSelect moves a pressed node above the others by changing its Z.
	// It is a presentation-order change, not a history step; off by default.
	RaiseOnSelect bool
	// Minimap shows a small overview in the canvas's bottom-right corner.
	// A click or drag recentres the view; it never edits the graph, so it
	// works while ReadOnly.
	Minimap bool
	// EdgeStyle routes edges as curves, straight segments or right-angle steps.
	EdgeStyle NodeEditorEdgeStyle
	// Links configures link gestures. Waypoint editing is on by default; the
	// other optional actions each opt in.
	Links NodeEditorLinkOptions
	// LinkVisibility controls when wires are painted and hit-tested. The zero
	// value paints every wire.
	LinkVisibility NodeEditorLinkVisibility
	// DoubleClickEntersSubgraph makes a double click on a subgraph node open
	// its definition. Without it the click only reaches OnNodeDoubleClick.
	DoubleClickEntersSubgraph bool
	// AddSearch makes a double click on empty canvas open a search palette of
	// the registered node types at the pointer. Choosing one adds a node there
	// through the history; Escape or a press outside closes it. Off by
	// default, which leaves the double click as a selection clear.
	AddSearch bool
	// ZoomOnWheel makes a notched wheel zoom the view around the pointer
	// instead of panning it. A precise scroll, as a touchpad's two-finger
	// move, still pans; Shift and a horizontal wheel pan too, and Ctrl, Cmd
	// or Alt always zooms. Off by default, which leaves the wheel panning.
	ZoomOnWheel bool
	// AutoPan scrolls the canvas while a drag holds the pointer near one of
	// its edges, so a node, wire, marquee or resize can go past the visible
	// area without letting go. The step grows with the depth into the margin.
	// Off by default.
	AutoPan bool
	// CutWires makes Shift+Alt+drag draw a cutting line: every wire it crosses
	// is removed on release, in one history step. Only wires are cut; nodes,
	// groups and notes are untouched. Off by default.
	CutWires bool
	// PushItems makes Ctrl/Cmd+Shift+drag on empty canvas push every node
	// whose leading edge sits at or past the press along the drag axis,
	// opening room in the layout. The drag locks to the larger axis once it
	// passes the threshold, and Escape cancels. Groups, notes and ties stay
	// put; frames around pushed nodes grow to keep their members. Off by
	// default.
	PushItems bool

	// MinNodeSize floors a resized node in world units. Zero uses the
	// editor's default, which also keeps the header and port rows visible.
	MinNodeSize graph.Size
	// MinZoom and MaxZoom bound the viewport scale; zero takes the editor's
	// defaults.
	MinZoom, MaxZoom float64
	// WidgetMinZoom hides inline controls below this scale; zero takes the
	// editor's default.
	WidgetMinZoom float64
}

// NodeEditorStyle is the editor's appearance and its rendering hooks.
type NodeEditorStyle struct {
	// Background configures the built-in canvas pattern. Its zero value
	// draws the default line grid.
	Background NodeEditorBackground
	// BackgroundRenderer replaces the built-in background and grid. It owns
	// the canvas fill and pattern, so nil draws Background. It runs once per
	// repaint; keep it cheap.
	BackgroundRenderer NodeEditorBackgroundRenderer
	// HideTypeNames keeps the node type name out of a default node body.
	HideTypeNames bool

	// Renderers replace the default body for a node type. DefaultRenderer is
	// used when a type has no entry; nil draws the standard body.
	Renderers       map[graph.NodeTypeID]NodeRenderer
	DefaultRenderer NodeRenderer
	// Decorators paint over a node type's built-in chrome; DefaultDecorator is
	// used when a type has no entry. Either may be nil.
	Decorators       map[graph.NodeTypeID]NodeDecorator
	DefaultDecorator NodeDecorator
	// Widgets place interactive controls in a node body. DefaultWidgets is
	// used when a type has no entry; nil draws none. The editor builds only
	// visible, uncollapsed nodes, scales the controls with the viewport, and
	// hides them below WidgetMinZoom.
	Widgets        map[graph.NodeTypeID]NodeWidgets
	DefaultWidgets NodeWidgets
	// EdgeMarkers places interactive controls on wires. It is built with the
	// same visible-edge, zoom and rebuild rules as node widgets; nil adds none.
	EdgeMarkers EdgeMarkers

	// EdgeRoute reshapes the route of every untied edge before the editor
	// draws, hit-tests or labels it. Use it with an EdgeRenderer whose wire
	// does not follow the default port-to-port curve. Nil, or a nil return,
	// keeps the editor's route; tied wires always keep it, so their lanes stay
	// aligned. Routes are computed with the layout, so a host that swaps the
	// callback calls NodeEditorState.RefreshGeometry.
	EdgeRoute EdgeRoute
	// EdgeRenderer replaces the default wire, arrow and label of every edge.
	// Hit-testing, selection and hover stay on the route EdgeRoute returns,
	// which defaults to the logical curve. Nil draws the default edge.
	EdgeRenderer EdgeRenderer
	// EdgeLabel resolves the text of the default midpoint label. Nil draws
	// Edge.Label. An empty result draws no label.
	EdgeLabel EdgeLabel
	// Dash resolves the dash of an edge's default wire. It only describes how
	// the wire looks; which edges dash, and why, is the host's call. Nil, or an
	// empty Pattern, draws the solid wire. A nonzero Speed moves the pattern,
	// and the editor asks for animation frames while a visible edge has one;
	// when the window asks for reduced motion the pattern stays still. The hook
	// runs for every visible edge in every painted frame, so keep it cheap.
	// EdgeRenderer replaces the whole wire and takes precedence over Dash.
	Dash EdgeDashResolver

	// TypeColors override the port colors keyed by data type.
	TypeColors map[graph.DataTypeID]style.Color
	// GroupColors maps a group's Color key to the tint of its frame and title
	// bar. A group whose key is missing keeps the editor's default chrome.
	// The editor never interprets the key itself.
	GroupColors map[string]style.Color
}

// NodeEditorProps configure the editor. Graph, Registry and State are the only
// fields a working editor needs; a nil Registry draws every node as a
// placeholder, and a nil State keeps one locally for the element.
type NodeEditorProps struct {
	// Graph is the root graph the editor shows. Nil draws an empty canvas.
	Graph *graph.Graph
	// Registry supplies node types, data types and conversions. Nil draws
	// nodes as placeholders and skips type checks.
	Registry *graph.Registry
	// State holds the view, selection, history and clipboard. Nil creates one
	// local to this element, so a rebuild starts a fresh view; a host that
	// rebuilds the editor or drives its view should pass its own state.
	State *NodeEditorState
	// Runtime holds run-state that must not be saved with the graph. The
	// editor reads it; the only write is ToggleSelectionBreakpoints, which
	// changes the breakpoint overlay on the host's behalf.
	Runtime *graph.Runtime
	// Extra is handed unchanged to every NodeRenderer through NodeView.Extra.
	// The editor never reads it; use it to pass engine state or services to a
	// renderer that should not close over them.
	Extra any

	// AccessibleName is the canvas name screen readers announce.
	AccessibleName string
	// Labels are the few strings the editor itself can draw.
	Labels NodeEditorLabels

	Behavior NodeEditorBehavior
	Style    NodeEditorStyle
	Events   NodeEditorEvents
}

// nodeEditorProjection is the editor's presentation cache: projected node
// geometry, wire routes, spatial indexes, hidden-group state and diagnostics.
// It is rebuilt from the graph revision; a drag updates only the moved nodes.
type nodeEditorProjection struct {
	graph     *graph.Graph
	rev       uint64
	geomGen   uint64
	regSeen   *graph.Registry
	geom      map[graph.NodeID]*nodeGeom
	nodeGrid  graph.Grid[graph.NodeID]
	edgeGrid  graph.Grid[graph.EdgeID]
	paths     map[graph.EdgeID]graph.Path
	connected map[graph.PortID]bool
	hidden    map[graph.GroupID]bool
	// bundleDir holds each tie's flow direction and bundleLanes where every
	// member crosses each tie, ordered along the edge. A wire may pass through
	// several ties, so its route is a chain of lanes rather than one anchor.
	bundleDir   map[graph.BundleID]graph.Point
	bundleLanes map[graph.EdgeID][]nodeLane
	// nodeEdgeIDs mirrors the graph's node-to-edge index for the drag fast
	// path, so moving a node re-routes only its own wires without allocating.
	nodeEdgeIDs map[graph.NodeID][]graph.EdgeID
	// edgeSeen stamps the edges one geometry pass already re-routed, so an
	// edge shared by two moved nodes is not routed twice.
	edgeSeen  map[graph.EdgeID]uint32
	edgeStamp uint32

	diag      []graph.Diagnostic
	nodeSev   map[graph.NodeID]graph.Severity
	portSev   map[graph.PortID]graph.Severity
	diagRev   uint64
	diagValid bool

	// Ordered snapshots rebuilt with the geometry, so a paint does not sort
	// the whole graph again.
	nodes       []*graph.Node
	groups      []*graph.Group
	annotations []*graph.Annotation
	bundles     []*graph.Bundle

	// Per-frame query buffers. Sharing them between the canvas and the inline
	// controls avoids allocating for every pan or zoom.
	nodeIDs      []graph.NodeID
	edgeIDs      []graph.EdgeID
	visibleNodes []*graph.Node
}

// NodeEditorState is the view and editing state of one editor. Its zero value
// works: the host may declare it in a struct and pass its address. It is not
// safe for concurrent use.
type NodeEditorState struct {
	// View is the world-to-screen transform.
	View graph.Viewport
	// Selection is the current selection in the active graph.
	Selection graph.Selection
	// History is the undo stack of the graph the editor is showing. The
	// editor keeps one stack per graph as it enters and leaves subgraphs.
	// Drive it through Undo, Redo or Commit: calling History methods directly
	// changes the graph without refreshing the projection or firing callbacks.
	History graph.History
	// Clipboard is the last copy, kept when the system clipboard holds
	// something that is not a graph.
	Clipboard *graph.Clipboard

	ctx     *ui.Context
	props   NodeEditorProps
	tk      *theme.Tokens
	focused bool
	size    graph.Size

	// rev wakes the bindings that lay the canvas out: the inline controls
	// rebuild and the canvas repaints whenever the editor's state changes.
	// cursorSig is the pointer shape the canvas asks for.
	rev       *ui.Signal[uint64]
	cursorSig *ui.Signal[style.CursorShape]

	refreshing bool

	root      *graph.Graph
	active    *graph.Graph
	frames    []nodeEditorFrame
	histories map[*graph.Graph]graph.History
	wantFit   bool

	proj nodeEditorProjection

	// texts collects one entity's screen-space text runs while its shapes
	// paint, so a frame reuses the slice instead of allocating per node.
	texts []nodeTextOp

	diagsSentRev uint64

	selSent   uint64
	viewSent  graph.Viewport
	viewDirty bool

	input   nodeEditorInteraction
	overlay nodeEditorOverlay
	area    ui.Element

	textWidths map[nodeEditorTextKey]float32
	dashBuf    []float32
	routeBuf   [][2]float32
}

// nodeEditorInteraction is the pointer and touch state machine. Keeping it
// apart from the document, the projection and the overlays makes the gesture
// code read as one object instead of scattered fields.
type nodeEditorInteraction struct {
	mode        nodeEditorMode
	hover       nodeEditorHit
	press       nodeEditorHit
	selBefore   graph.Selection
	pressAt     graph.Point
	pressScr    graph.Point
	lastWorld   graph.Point
	lastLocal   graph.Point
	pointerSeen bool
	drag        nodeEditorDrag
	resize      nodeEditorResize
	gresize     nodeEditorGroupResize
	aresize     nodeEditorAnnotationResize
	gregion     nodeEditorGroupRegion
	link        nodeEditorLink
	cut         nodeEditorCutting
	push        nodeEditorPush
	marquee     graph.Rect
	guides      []nodeEditorGuide
	// autoPan is the scheduled edge scroll of a drag; lastMods is the last
	// press or move's modifiers, which a scroll step replays to a resize.
	autoPan    nodeEditorAutoPan
	lastMods   ui.Modifiers
	space      bool
	double     bool
	gestureSeq uint64
	doubleHit  nodeEditorHit

	// anchorEdge is the wire whose add-anchor button the pointer is resting
	// on. anchorArmed is when that rest began on the painter's clock; the
	// button shows once nodeAnchorDwell passes at anchorAt, and anchorShown
	// records that so hit testing agrees with the last paint. anchorTipArmed
	// is when the pointer reached the button itself, so its tooltip waits the
	// theme's TooltipDelay before showing.
	anchorEdge     graph.EdgeID
	anchorArmed    time.Time
	anchorAt       graph.Point
	anchorShown    bool
	anchorTipArmed time.Time

	// touch is the last primary press a finger's, and coarse the window's
	// primary pointer a touch screen's. Both widen hit targets and let an
	// empty-canvas drag pan instead of marquee. pinch and longPress carry the
	// two touch-only gestures; their zero values are idle. fingers are the
	// touches down now, which drive the pinch.
	touch     bool
	coarse    bool
	pinch     nodeEditorPinch
	longPress nodeEditorLongPress
	fingers   map[uint64]graph.Point
}

// nodeEditorOverlay owns the editor's transient floating UI: the add-node
// palette, the inline text field and the minimap drag. These are editor
// chrome, not document state; the host can dismiss them without touching the
// graph.
type nodeEditorOverlay struct {
	addOpen   *ui.Signal[bool]
	addQuery  *ui.Signal[string]
	addCursor *ui.Signal[int]
	addWorld  graph.Point
	addAnchor graph.Point
	// addSource is the port a link-origin palette should connect to. addEdge is
	// the old edge a reconnect would replace, or zero. Both are cleared when the
	// palette closes.
	addSource graph.PortID
	addEdge   graph.EdgeID

	editOpen  *ui.Signal[bool]
	editValue *ui.Signal[string]
	editKind  nodeEditorEditKind
	editNote  graph.AnnotationID
	editGroup graph.GroupID
	editRect  graph.Rect

	// menuOpen is the built-in context menu's open state, positioned by menuX
	// and menuY in canvas-local screen units. menuItems are the rows for the
	// target the last right-click hit; each row carries the action it runs, so
	// the menu needs no other state.
	menuOpen  *ui.Signal[bool]
	menuX     *ui.Signal[float32]
	menuY     *ui.Signal[float32]
	menuItems []MenuItemProps

	miniDrag bool
}

type nodeEditorFrame struct {
	host graph.NodeID
	sub  graph.SubgraphID
	g    *graph.Graph
}

// nodeEditorEditKind names what the inline text field is editing.
type nodeEditorEditKind uint8

const (
	editNone nodeEditorEditKind = iota
	editAnnotation
	editGroupTitle
)

// NewNodeEditorState returns a state ready for a first frame.
func NewNodeEditorState() *NodeEditorState {
	s := &NodeEditorState{View: graph.Viewport{Zoom: 1}}
	s.ensure()
	// The first flush reports a change only; the initial view is the base a
	// later direct write is measured against.
	s.viewSent = s.View
	return s
}

// NodeEditor draws and edits a graph. The graph model lives in ui/graph and is
// presentation-free; this element projects it, decides hit targets, and turns
// pointer and keyboard input into commands on the graph's history.
func NodeEditor(p NodeEditorProps) ui.Element {
	root := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip)).Role(ui.RoleGroup)
	if p.AccessibleName != "" {
		root.Label(p.AccessibleName)
	}
	st := p.State
	if st == nil {
		st = NewNodeEditorState()
	}
	st.ensure()
	var area ui.Element
	root.Children(func() {
		// The canvas and the node widgets are siblings: a press on a widget
		// never enters the canvas's input handler, so a real control keeps its
		// own click, drag and keyboard handling.
		area = ui.Box().
			Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip), style.Cursor(st.cursorSig)).
			Focusable()
		st.bind(&p, area)
		area.OnFocus(func(on bool) {
			st.focused = on && area.FocusVisible()
			// A held Space pans; focus can leave while it is down, as when
			// the pointer presses an inline control, and its key-up then
			// goes elsewhere. Reset it so the next drag is not a pan.
			if !on && st.input.space {
				st.input.space = false
				st.updateCursor()
			}
			// The focus ring is drawn by the canvas itself, so a repaint is
			// enough. Invalidating here would rebuild the inline widgets in
			// the middle of the press that moved the focus, which drops the
			// click that press would have made.
			area.Repaint()
		})
		area.OnHover(func(in bool) {
			if !in && st.input.mode == modeIdle {
				st.clearHover()
			}
		})
		// A finger dragging the canvas pans or edits the graph rather than
		// scrolling what is around it.
		area.DragAxis().
			OnPointer(st.pointerEvent).
			OnPointerMove(st.pointerHover).
			OnKey(st.keyDown).
			OnKeyUp(st.keyUp).
			OnScroll(st.scroll).
			OnPinch(st.zoom).
			OnTouch(st.touchEvent).
			ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputCommand {
					st.command(ev.Text)
				}
			}).
			Draw(func(pl *ui.Painter, r ui.Rect) { st.draw(pl, r) })
		ui.Effect(func() {
			st.rev.Get()
			area.Repaint()
		})
		// The header action is a real child of the canvas, so a press on it
		// never starts a group drag and hovering it keeps the header hovered.
		area.Children(func() {
			ui.DynamicOn(func() nodeEditorGroupActionKey {
				st.rev.Get()
				return st.groupActionKey()
			}, func(k nodeEditorGroupActionKey) {
				st.buildGroupAction(k)
			})
		})
	})
	// The inline controls follow the projected geometry, so they are rebuilt
	// only when that geometry, the viewport or the canvas size changes. Hover
	// and selection repaint the canvas without remaking the controls, which
	// would drop the focus and local state of one the caller is using.
	root.Children(func() {
		ui.DynamicOn(func() nodeWidgetLayoutKey {
			st.rev.Get()
			return st.widgetLayoutKey()
		}, func(nodeWidgetLayoutKey) {
			st.buildWidgets()
		})
	})
	root.Children(func() { st.buildMinimap() })
	root.Children(func() {
		ui.Show(st.overlay.addOpen, func() { st.buildAddPalette() })
	})
	root.Children(func() {
		ui.Show(st.overlay.editOpen, func() { st.buildTextEditor() })
	})
	// The built-in context menu needs a trigger element even though the canvas
	// opens it from a right-click it already handled. A zero-size, hidden
	// button carries the menu; MyGo still owns its focus, keys and dismissal.
	root.Children(func() { st.buildContextMenu() })
	// The host callbacks are notices of what the build found, and a host
	// usually answers one by writing a signal. A view body may only read, so
	// they run as a watch's apply, untracked and free to write: once here, and
	// again after a revision an event handler made.
	ui.Watch(func() uint64 { return st.rev.Get() }, func(uint64, uint64) { st.flush() })
	return root
}

// Invalidate asks the editor to repaint and rebuild its inline controls after
// the host changed the view or the graph through its setters. A View that
// differs from the last reported one is sent through OnViewportChange. Graph
// setters and commands advance the revision, so geometry follows them; after
// writing a Node field directly, call RefreshGeometry instead. Call it from a
// handler, not from a goroutine.
func (s *NodeEditorState) Invalidate() {
	if s != nil {
		s.invalidate()
	}
}

// RefreshGeometry forces the projection to rebuild from the graph on the next
// frame. Use it after writing node or edge fields directly, bypassing the
// setters and commands that bump the graph revision.
func (s *NodeEditorState) RefreshGeometry() {
	if s != nil {
		s.fullGeometry()
		s.invalidate()
	}
}

func (s *NodeEditorState) ensure() {
	if s.rev == nil {
		s.rev = ui.NewSignal[uint64](0)
	}
	if s.cursorSig == nil {
		s.cursorSig = ui.NewSignal[style.CursorShape](style.CursorDefault)
	}
	if s.overlay.addOpen == nil {
		s.overlay.addOpen = ui.NewSignal(false)
	}
	if s.overlay.addQuery == nil {
		s.overlay.addQuery = ui.NewSignal("")
	}
	if s.overlay.addCursor == nil {
		s.overlay.addCursor = ui.NewSignal(0)
	}
	if s.overlay.editOpen == nil {
		s.overlay.editOpen = ui.NewSignal(false)
	}
	if s.overlay.editValue == nil {
		s.overlay.editValue = ui.NewSignal("")
	}
	if s.overlay.menuOpen == nil {
		s.overlay.menuOpen = ui.NewSignal(false)
	}
	if s.overlay.menuX == nil {
		s.overlay.menuX = ui.NewSignal[float32](0)
	}
	if s.overlay.menuY == nil {
		s.overlay.menuY = ui.NewSignal[float32](0)
	}
	if s.proj.nodeGrid.Cell() == 0 {
		s.proj.nodeGrid = *graph.NewGrid[graph.NodeID](float64(nodeGridSize))
	}
	if s.proj.edgeGrid.Cell() == 0 {
		s.proj.edgeGrid = *graph.NewGrid[graph.EdgeID](float64(nodeGridSize) * 2)
	}
	if s.proj.geom == nil {
		s.proj.geom = map[graph.NodeID]*nodeGeom{}
	}
	if s.proj.paths == nil {
		s.proj.paths = map[graph.EdgeID]graph.Path{}
	}
	if s.proj.connected == nil {
		s.proj.connected = map[graph.PortID]bool{}
	}
	if s.proj.hidden == nil {
		s.proj.hidden = map[graph.GroupID]bool{}
	}
	if s.proj.bundleDir == nil {
		s.proj.bundleDir = map[graph.BundleID]graph.Point{}
	}
	if s.proj.bundleLanes == nil {
		s.proj.bundleLanes = map[graph.EdgeID][]nodeLane{}
	}
	if s.textWidths == nil {
		s.textWidths = map[nodeEditorTextKey]float32{}
	}
	if s.View.Zoom == 0 {
		s.View.Zoom = 1
	}
}

func (s *NodeEditorState) bind(p *NodeEditorProps, area ui.Element) {
	c := ui.Current()
	s.ctx = c
	s.props = *p
	s.tk = theme.Snapshot()
	// The pointer type is read once, at build; a hybrid device that switches
	// between mouse and touch reaches the editor as a new view.
	s.input.coarse = ui.Untrack(c.Preferences).Pointer == ui.PointerCoarse
	s.area = area
	if s.size.W <= 0 || s.size.H <= 0 {
		// draw records the viewport size after the first paint; the layout
		// from the previous frame lets the first build place widgets too.
		if b := area.LayoutBounds(); b.W > 0 && b.H > 0 {
			s.size = graph.Size{W: float64(b.W), H: float64(b.H)}
		}
	}
	if s.root != p.Graph {
		if s.root != nil {
			s.frames = nil
			s.histories = nil
			s.History = graph.History{Limit: s.History.Limit}
			s.Selection.Clear()
		}
		s.root = p.Graph
		s.active = p.Graph
		s.fullGeometry()
		s.proj.diagRev = 0
	} else if s.active == nil {
		s.active = s.ActiveGraph(p.Graph)
	}
	s.sync()
}

// ActiveGraph returns the graph the editor is showing. With no subgraph open it
// is the root bound to the state; after EnterSubgraph it is the open
// definition's graph. fallback is used only when no root is bound yet, so a
// caller may pass nil or omit it.
func (s *NodeEditorState) ActiveGraph(fallback ...*graph.Graph) *graph.Graph {
	var root *graph.Graph
	if len(fallback) > 0 {
		root = fallback[0]
	}
	if s == nil {
		return root
	}
	if len(s.frames) > 0 {
		if g := s.frames[len(s.frames)-1].g; g != nil {
			return g
		}
	}
	if s.root != nil {
		return s.root
	}
	return root
}

// switchHistory saves the undo stack of from and restores the stack of to, so
// a command recorded in one graph is never replayed against another.
func (s *NodeEditorState) switchHistory(from, to *graph.Graph) {
	if from == to {
		return
	}
	if s.histories == nil {
		s.histories = map[*graph.Graph]graph.History{}
	}
	if from != nil {
		s.histories[from] = s.History
	}
	limit := s.History.Limit
	if h, ok := s.histories[to]; ok {
		s.History = h
	} else {
		s.History = graph.History{Limit: limit}
	}
}

// EnterSubgraph opens the definition hosted by node in the active graph. It
// reports false for a node that hosts none.
func (s *NodeEditorState) EnterSubgraph(root *graph.Graph, node graph.NodeID) bool {
	s.ensure()
	active := s.ActiveGraph(root)
	if active == nil {
		return false
	}
	n := active.Node(node)
	if n == nil || n.Subgraph == 0 {
		return false
	}
	sub := active.Subgraph(n.Subgraph)
	if sub == nil || sub.Graph == nil {
		return false
	}
	if s.root == nil {
		s.root = root
	}
	s.frames = append(s.frames, nodeEditorFrame{host: node, sub: n.Subgraph, g: sub.Graph})
	s.switchHistory(s.active, sub.Graph)
	s.active = sub.Graph
	s.Selection.Clear()
	s.wantFit = true
	s.fullGeometry()
	s.invalidate()
	return true
}

// ExitSubgraph closes the innermost open definition. It reports whether one
// was open.
func (s *NodeEditorState) ExitSubgraph() bool {
	if s == nil || len(s.frames) == 0 {
		return false
	}
	s.frames = s.frames[:len(s.frames)-1]
	s.switchHistory(s.active, s.ActiveGraph(s.root))
	s.active = s.ActiveGraph(s.root)
	s.Selection.Clear()
	s.wantFit = true
	s.fullGeometry()
	s.invalidate()
	return true
}

// Path returns the host nodes whose definitions are open, outermost first.
func (s *NodeEditorState) Path() []graph.NodeID {
	if s == nil || len(s.frames) == 0 {
		return nil
	}
	out := make([]graph.NodeID, len(s.frames))
	for i, f := range s.frames {
		out[i] = f.host
	}
	return out
}

// Root is the graph handed to the editor, before any subgraph was opened.
func (s *NodeEditorState) Root() *graph.Graph {
	if s == nil {
		return nil
	}
	return s.root
}

// Fit frames the whole active graph in the editor's current size. Before the
// first frame the size is unknown and a 800×600 view is assumed.
func (s *NodeEditorState) Fit(g *graph.Graph, reg *graph.Registry) {
	if s == nil {
		return
	}
	s.ensure()
	if g == nil {
		g = s.ActiveGraph(s.root)
	}
	if g == nil {
		return
	}
	size := s.size
	if size.W <= 0 || size.H <= 0 {
		size = graph.Sz(800, 600)
	}
	s.View = graph.Fit(s.fitBounds(g, reg), size, float64(nodeFitPadding), s.minZoom(), s.maxZoom())
	s.notifyView()
}

// fitBounds is the graph's extent plus the routes the editor actually draws.
// An EdgeRoute may bow a wire past every node, and a whole-graph fit should
// frame that wire instead of clipping it. A wire hidden by LinkVisibility is
// not drawn, so it does not widen the fit.
func (s *NodeEditorState) fitBounds(g *graph.Graph, reg *graph.Registry) graph.Rect {
	bounds := g.Bounds(reg)
	if s.proj.graph != g {
		return bounds
	}
	for id, p := range s.proj.paths {
		if e := g.Edge(id); e != nil && !s.edgeShown(e) {
			continue
		}
		bounds = bounds.Union(p.Bounds())
	}
	return bounds
}

// FitSelection frames the selected entities, or the whole graph when nothing
// is selected.
func (s *NodeEditorState) FitSelection(reg *graph.Registry) {
	s.ensure()
	g := s.active
	if g == nil {
		g = s.ActiveGraph(s.root)
	}
	if g == nil {
		return
	}
	bounds := s.SelectionBounds(g, reg)
	if bounds.Empty() {
		s.Fit(g, reg)
		return
	}
	size := s.size
	if size.W <= 0 || size.H <= 0 {
		size = graph.Sz(800, 600)
	}
	s.View = graph.Fit(bounds, size, float64(nodeFitPadding), s.minZoom(), s.maxZoom())
	s.notifyView()
}

// SelectionBounds is the world rectangle around the selected entities.
func (s *NodeEditorState) SelectionBounds(g *graph.Graph, reg *graph.Registry) graph.Rect {
	var r graph.Rect
	if s == nil || g == nil {
		return r
	}
	for _, id := range s.Selection.NodeIDs() {
		if n := g.Node(id); n != nil {
			r = r.Union(g.NodeBounds(n, reg))
		}
	}
	for _, id := range s.Selection.GroupIDs() {
		if gr := g.Group(id); gr != nil {
			r = r.Union(groupFrame(gr))
		}
	}
	for _, id := range s.Selection.AnnotationIDs() {
		if a := g.Annotation(id); a != nil {
			r = r.Union(a.Rect)
		}
	}
	for _, id := range s.Selection.EdgeIDs() {
		if p, ok := s.proj.paths[id]; ok {
			r = r.Union(p.Bounds())
		}
	}
	for _, id := range s.Selection.BundleIDs() {
		if b := g.Bundle(id); b != nil {
			r = r.Union(graph.Rect{X: b.At.X - 12, Y: b.At.Y - 12, W: 24, H: 24})
		}
	}
	return r
}

// CenterOn puts a world point at the editor's centre.
func (s *NodeEditorState) CenterOn(p graph.Point) {
	if s == nil {
		return
	}
	s.ensure()
	size := s.size
	if size.W <= 0 || size.H <= 0 {
		size = graph.Sz(800, 600)
	}
	s.View = s.View.CenterOn(p, size)
	s.notifyView()
}

// ZoomTo sets the zoom around the editor's centre.
func (s *NodeEditorState) ZoomTo(zoom float64) {
	if s == nil {
		return
	}
	s.ensure()
	size := s.size
	if size.W <= 0 || size.H <= 0 {
		size = graph.Sz(800, 600)
	}
	anchor := graph.Point{X: size.W / 2, Y: size.H / 2}
	s.View = s.View.ZoomAt(anchor, zoom/s.View.Normalized().Zoom, s.minZoom(), s.maxZoom())
	s.notifyView()
}

// Reveal centres the view on an entity. A missing target does nothing.
func (s *NodeEditorState) Reveal(g *graph.Graph, reg *graph.Registry, target graph.EntityRef) {
	if s == nil {
		return
	}
	s.ensure()
	if g == nil {
		g = s.ActiveGraph(s.root)
	}
	if g == nil {
		return
	}
	var r graph.Rect
	switch target.Kind {
	case graph.EntityNode:
		if n := g.Node(target.Node()); n != nil {
			r = g.NodeBounds(n, reg)
		}
	case graph.EntityPort:
		if p := g.Port(target.Port()); p != nil {
			if n := g.Node(p.Node); n != nil {
				r = g.NodeBounds(n, reg)
			}
		}
	case graph.EntityEdge:
		if e := g.Edge(target.Edge()); e != nil {
			if p, ok := s.proj.paths[e.ID]; ok {
				r = p.Bounds()
			}
		}
	case graph.EntityGroup:
		if gr := g.Group(target.Group()); gr != nil {
			r = groupFrame(gr)
		}
	case graph.EntityAnnotation:
		if a := g.Annotation(target.Annotation()); a != nil {
			r = a.Rect
		}
	case graph.EntitySubgraph:
		sub := target.Subgraph()
		for _, n := range g.Nodes() {
			if n.Subgraph == sub {
				r = g.NodeBounds(n, reg)
				break
			}
		}
	case graph.EntityBookmark:
		if b := g.Bookmark(target.Bookmark()); b != nil {
			r = graph.Rect{X: b.Position.X, Y: b.Position.Y, W: 1, H: 1}
		}
	case graph.EntityBundle:
		if b := g.Bundle(target.Bundle()); b != nil {
			r = graph.Rect{X: b.At.X - 12, Y: b.At.Y - 12, W: 24, H: 24}
		}
	}
	if r.Empty() {
		return
	}
	s.CenterOn(r.Center())
}

// SelectAll selects every node, edge, group and annotation in the active
// graph.
func (s *NodeEditorState) SelectAll(g *graph.Graph) {
	if s == nil || g == nil {
		return
	}
	s.Selection.Clear()
	for id := range g.Nodes() {
		s.Selection.AddNode(id)
	}
	for id := range g.Edges() {
		s.Selection.AddEdge(id)
	}
	for id := range g.Groups() {
		s.Selection.AddGroup(id)
	}
	for id := range g.Annotations() {
		s.Selection.AddAnnotation(id)
	}
	for id := range g.Bundles() {
		s.Selection.AddBundle(id)
	}
	s.selectionChanged()
}

// ClearSelection empties the selection.
func (s *NodeEditorState) ClearSelection() {
	if s == nil {
		return
	}
	s.Selection.Clear()
	s.selectionChanged()
}

// CanUndo and CanRedo report the history for a menu item.
func (s *NodeEditorState) CanUndo() bool { return s != nil && s.History.CanUndo() }
func (s *NodeEditorState) CanRedo() bool { return s != nil && s.History.CanRedo() }

// UndoLabel and RedoLabel name the next history step.
func (s *NodeEditorState) UndoLabel() string {
	if s == nil {
		return ""
	}
	return s.History.UndoLabel()
}

func (s *NodeEditorState) RedoLabel() string {
	if s == nil {
		return ""
	}
	return s.History.RedoLabel()
}

// Undo and Redo drive the same history the editor uses.
func (s *NodeEditorState) Undo() bool {
	if s == nil {
		return false
	}
	if s.props.Behavior.ReadOnly {
		return false
	}
	s.ensure()
	if s.active == nil || !s.History.Undo(s.active) {
		return false
	}
	s.afterHistory(NodeEditorChangeUndo, "Undo")
	return true
}

func (s *NodeEditorState) Redo() bool {
	if s == nil {
		return false
	}
	if s.props.Behavior.ReadOnly {
		return false
	}
	s.ensure()
	if s.active == nil || !s.History.Redo(s.active) {
		return false
	}
	s.afterHistory(NodeEditorChangeRedo, "Redo")
	return true
}

// Commit applies a host edit through the editor's history and reports it as
// kind. Use it for edits made outside the canvas, such as a node widget's
// control, so they undo with the rest of the document. Unlike the editor's
// structural edits, Commit keeps the selection. nodes names the nodes whose
// size, title or ports may have changed; pass the edited node for a data
// change, or no nodes when the command is structural. ReadOnly refuses it.
func (s *NodeEditorState) Commit(cmd graph.Command, kind NodeEditorChangeKind, nodes ...graph.NodeID) bool {
	if s == nil || cmd == nil || s.props.Behavior.ReadOnly {
		return false
	}
	g := s.activeGraph()
	if g == nil {
		return false
	}
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	if len(nodes) == 0 {
		s.fullGeometry()
	} else {
		s.updateGeometryFor(nodes)
	}
	s.proj.diagRev = 0
	s.invalidate()
	s.pendingChange(kind, cmd.Label(), nodes, nil)
	return true
}

func (s *NodeEditorState) activeGraph() *graph.Graph {
	if s.active != nil {
		return s.active
	}
	return s.ActiveGraph(s.root)
}

func (s *NodeEditorState) minZoom() float64 {
	if s.props.Behavior.MinZoom > 0 {
		return s.props.Behavior.MinZoom
	}
	return float64(nodeZoomMin)
}

func (s *NodeEditorState) maxZoom() float64 {
	if s.props.Behavior.MaxZoom > 0 {
		return s.props.Behavior.MaxZoom
	}
	return float64(nodeZoomMax)
}

func (s *NodeEditorState) gridSize() float64 {
	if size := s.props.Style.Background.Size; size > 0 {
		return size
	}
	return float64(nodeGridSize)
}

// backgroundStyle resolves the built-in pattern.
func (s *NodeEditorState) backgroundStyle() NodeEditorBackgroundStyle {
	return s.props.Style.Background.Style
}

// backgroundMajorEvery resolves the graph-paper cell count.
func (s *NodeEditorState) backgroundMajorEvery() int {
	if n := s.props.Style.Background.MajorEvery; n > 0 {
		return n
	}
	return int(nodeGridMajorEvery)
}

// invalidate brings the projected state up to date and wakes everything that
// follows it: the canvas repaints and the inline controls rebuild.
func (s *NodeEditorState) invalidate() {
	if s == nil {
		return
	}
	s.refresh()
	if s.rev != nil {
		s.rev.Set(s.rev.Peek() + 1)
	}
}

// refresh folds a requested fit and the graph's new geometry and diagnostics
// in before the state is shown. It is reentrant-safe: a fit notifying the view
// does not refresh again.
func (s *NodeEditorState) refresh() {
	if s == nil || s.refreshing {
		return
	}
	s.refreshing = true
	defer func() { s.refreshing = false }()
	// Rebuild the projection first: the fit frames the routed wires, and a
	// subgraph switch invalidates the projection before asking for a fit.
	s.sync()
	if s.wantFit && s.size.W > 0 {
		s.wantFit = false
		s.fitActive()
	}
	s.flush()
}

func (s *NodeEditorState) fitActive() {
	if s.active != nil {
		s.Fit(s.active, s.props.Registry)
	}
}

// fullGeometry forces a rebuild on the next sync.
func (s *NodeEditorState) fullGeometry() {
	s.proj.graph = nil
	s.proj.rev = 0
	s.proj.diagValid = false
}

// sync refreshes the projected geometry and diagnostics for the active graph.
func (s *NodeEditorState) sync() {
	s.ensure()
	active := s.activeGraph()
	s.active = active
	if active == nil {
		s.proj.geomGen++
		s.proj.geom = map[graph.NodeID]*nodeGeom{}
		s.proj.nodeGrid.Clear()
		s.proj.edgeGrid.Clear()
		s.proj.paths = map[graph.EdgeID]graph.Path{}
		s.proj.bundleDir = map[graph.BundleID]graph.Point{}
		s.proj.bundleLanes = map[graph.EdgeID][]nodeLane{}
		s.proj.diag = nil
		s.proj.nodeSev = nil
		s.proj.portSev = nil
		s.proj.diagValid = false
		s.proj.rev = 0
		s.proj.graph = nil
		return
	}
	if s.proj.regSeen != s.props.Registry {
		s.proj.diagValid = false
	}
	if s.proj.graph != active || s.proj.rev != active.Revision() || s.proj.regSeen != s.props.Registry || s.proj.nodes == nil {
		s.rebuildGeometry()
		s.proj.graph = active
		s.proj.rev = active.Revision()
		s.proj.regSeen = s.props.Registry
	}
	if s.input.mode == modeIdle && (!s.proj.diagValid || s.proj.diagRev != active.Revision()) {
		s.refreshDiagnostics()
	}
}

func (s *NodeEditorState) refreshDiagnostics() {
	g := s.active
	if g == nil {
		s.proj.diag = nil
		return
	}
	// A nil registry still validates structure and graph rules; it only has
	// no type compatibility to check.
	s.proj.diag = g.Validate(s.props.Registry)
	s.proj.diagRev = g.Revision()
	s.proj.diagValid = true
	s.proj.nodeSev = map[graph.NodeID]graph.Severity{}
	s.proj.portSev = map[graph.PortID]graph.Severity{}
	for _, d := range s.proj.diag {
		switch d.Target.Kind {
		case graph.EntityNode:
			bumpSeverity(s.proj.nodeSev, d.Target.Node(), d.Severity)
		case graph.EntityPort:
			bumpSeverity(s.proj.portSev, d.Target.Port(), d.Severity)
		}
	}
}

func bumpSeverity[K comparable](m map[K]graph.Severity, id K, sev graph.Severity) {
	if sev > m[id] {
		m[id] = sev
	}
}

func (s *NodeEditorState) selectionChanged() {
	s.invalidate()
}

func (s *NodeEditorState) notifyView() {
	s.viewDirty = true
	s.invalidate()
}

func (s *NodeEditorState) afterHistory(kind NodeEditorChangeKind, label string) {
	s.Selection.Clear()
	s.fullGeometry()
	s.proj.diagRev = 0
	s.invalidate()
	s.pendingChange(kind, label, nil, nil)
}

// flush sends selection, diagnostics and viewport notices once per frame.
func (s *NodeEditorState) flush() {
	if cb := s.props.Events.OnSelectionChange; cb != nil {
		if rev := s.Selection.Revision(); rev != s.selSent {
			s.selSent = rev
			cb(s.Selection.Clone())
		}
	}
	if cb := s.props.Events.OnDiagnostics; cb != nil && s.proj.diagRev != s.diagsSentRev {
		s.diagsSentRev = s.proj.diagRev
		cb(append([]graph.Diagnostic(nil), s.proj.diag...))
	}
	if cb := s.props.Events.OnViewportChange; cb != nil {
		// A host that writes View directly reports it through Invalidate, so
		// compare the view rather than trusting only notifyView's flag.
		if s.viewDirty || s.View != s.viewSent {
			s.viewDirty = false
			s.viewSent = s.View
			cb(s.View)
		}
	}
}

func groupRefs(ids []graph.GroupID) []graph.EntityRef {
	out := make([]graph.EntityRef, 0, len(ids))
	for _, id := range ids {
		if id != 0 {
			out = append(out, graph.GroupRef(id))
		}
	}
	return out
}

func annotationRefs(ids []graph.AnnotationID) []graph.EntityRef {
	out := make([]graph.EntityRef, 0, len(ids))
	for _, id := range ids {
		if id != 0 {
			out = append(out, graph.AnnotationRef(id))
		}
	}
	return out
}

func bundleRefs(ids []graph.BundleID) []graph.EntityRef {
	out := make([]graph.EntityRef, 0, len(ids))
	for _, id := range ids {
		if id != 0 {
			out = append(out, graph.BundleRef(id))
		}
	}
	return out
}

func (s *NodeEditorState) pendingChange(kind NodeEditorChangeKind, label string, nodes []graph.NodeID, edges []graph.EdgeID, refs ...graph.EntityRef) {
	cb := s.props.Events.OnChange
	if cb == nil {
		return
	}
	entities := make([]graph.EntityRef, 0, len(refs)+len(nodes)+len(edges))
	entities = append(entities, refs...)
	for _, id := range nodes {
		entities = append(entities, graph.NodeRef(id))
	}
	for _, id := range edges {
		entities = append(entities, graph.EdgeRef(id))
	}
	cb(NodeEditorChange{Kind: kind, Label: label, Nodes: nodes, Edges: edges, Entities: entities})
}

func absf(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func signf(v float64) float64 {
	if v < 0 {
		return -1
	}
	if v > 0 {
		return 1
	}
	return 0
}

func clampf(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}
