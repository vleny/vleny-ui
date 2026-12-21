package vlenyui

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// DockNodeType says what a DockNode holds: a split of two children, or a
// tabset of tabs.
type DockNodeType string

const (
	// DockSplitNode divides the room between First and Second along the
	// node's axis, with a divider the user drags.
	DockSplitNode DockNodeType = "split"
	// DockTabsetNode stacks tabs over the body of the chosen one.
	DockTabsetNode DockNodeType = "tabset"
)

// DockSplitUnit says what a split's Ratio measures. The zero value reads it
// as a percentage.
type DockSplitUnit string

const (
	// DockSplitPercent reads Ratio as the first pane's percentage of the
	// room, so both panes grow and shrink with it in proportion.
	DockSplitPercent DockSplitUnit = "percent"
	// DockSplitFirst reads Ratio as the first pane's width or height in DIPs;
	// the second pane takes the rest.
	DockSplitFirst DockSplitUnit = "first"
	// DockSplitSecond reads Ratio as the second pane's width or height in
	// DIPs; the first pane takes the rest.
	DockSplitSecond DockSplitUnit = "second"
)

// DockLimits bounds a split's panes in DIPs, whichever unit the split uses.
// Zero leaves a bound open. A minimum wins over a maximum, as it does in
// the split beneath.
type DockLimits struct {
	FirstMin  float32 `json:"firstMin,omitempty"`
	FirstMax  float32 `json:"firstMax,omitempty"`
	SecondMin float32 `json:"secondMin,omitempty"`
	SecondMax float32 `json:"secondMax,omitempty"`
}

// DockTab is one tab of a docking layout. The kit draws the tab and asks
// DockProps.Content for its body, so a tab carries identity rather than
// business state.
type DockTab struct {
	// ID identifies the tab across frames and persists it. IDs are unique
	// across the whole layout; two tabs sharing a non-empty ID are a
	// programming error. A tab without an ID keeps its content state by
	// position, so it loses it when the tab moves.
	ID string `json:"id,omitempty"`
	// Title is the tab's label, shown in the strip and read by assistive
	// technology. The kit supplies no title of its own.
	Title string `json:"title"`
	// Icon is an embedded Lucide icon name, empty for none. The layout
	// persists, so a name the set does not have, such as one an older or newer
	// build saved, draws no icon instead of panicking: layout is data, while a
	// literal name in code is a programming error.
	Icon string `json:"icon,omitempty"`
	// Pinned keeps the tab at the leading edge of its strip, drawn as an
	// icon, and hides its close button.
	Pinned bool `json:"pinned,omitempty"`
	// Group names a DockGroup; the strip marks the tab with the group's
	// color. An empty name leaves the tab ungrouped.
	Group string `json:"group,omitempty"`
	// NoClose hides this tab's close button even when the dock has an
	// OnClose and a close label. A pinned tab hides it too.
	NoClose bool `json:"noClose,omitempty"`
	// NoPopout hides this tab's popout entry even when the dock has an
	// OnPopout and a popout label.
	NoPopout bool `json:"noPopout,omitempty"`
	// KeepAlive keeps the tab's body built while another tab of its tabset
	// is chosen, hidden in place, so its scroll, focus and other widget state
	// survive the switch. The default builds only the chosen tab, and a tab
	// that loses the choice loses its body with it.
	KeepAlive bool `json:"keepAlive,omitempty"`
	// Disabled dims the tab and keeps the pointer and the keyboard from
	// choosing it, dragging it, closing it or opening its menu. A disabled
	// tab chosen by the caller still shows its body.
	Disabled bool `json:"disabled,omitempty"`
	// MinWidth and MinHeight are the smallest box this view asks for when it
	// is chosen in a border or a floating panel, in DIPs. Zero leaves the
	// kit's default. The divider and the float grip stop at the larger of
	// this and the kit's own floor.
	MinWidth  float32 `json:"minWidth,omitempty"`
	MinHeight float32 `json:"minHeight,omitempty"`
}

// DockNode is one node of the dock tree. The zero value is a tabset without
// tabs: its header and the slot Empty draws. A split's Ratio is the first
// child's share of the room in percent; zero or less takes 50.
type DockNode struct {
	Type DockNodeType `json:"type,omitempty"`
	// ID identifies the tabset across frames and lets Maximized name it. A
	// split has no ID of its own.
	ID       string  `json:"id,omitempty"`
	Vertical bool    `json:"vertical,omitempty"`
	Ratio    float32 `json:"ratio,omitempty"`
	// SplitUnit says what Ratio measures: a percentage of the room, or the
	// DIPs of one pane. The zero value is DockSplitPercent.
	SplitUnit DockSplitUnit `json:"splitUnit,omitempty"`
	// Limits bounds the split's panes in DIPs. The zero value leaves them
	// unbounded.
	Limits DockLimits `json:"limits,omitzero"`
	// Protected keeps the tabset and its tabs in place: no drop may split it,
	// its tabs cannot be dragged out, and it draws no close or popout
	// controls. The whole dock's Locked does the same for every tabset.
	Protected bool `json:"protected,omitempty"`

	// First and Second are a split's children: First at the leading edge,
	// or the top, and Second after the divider.
	First  *DockNode `json:"first,omitempty"`
	Second *DockNode `json:"second,omitempty"`

	// Tabs and Selected are a tabset's tabs and the index of the chosen
	// one.
	Tabs     []DockTab `json:"tabs,omitempty"`
	Selected int       `json:"selected,omitempty"`
}

// NewDockTabset returns a tabset node over tabs.
func NewDockTabset(tabs ...DockTab) *DockNode {
	return &DockNode{Type: DockTabsetNode, Tabs: tabs}
}

// NewDockSplit returns a split node. Ratio is the First child's share in
// percent; zero or less takes 50.
func NewDockSplit(vertical bool, ratio float32, first, second *DockNode) *DockNode {
	return &DockNode{
		Type: DockSplitNode, Vertical: vertical, Ratio: ratio,
		First: first, Second: second,
	}
}

// DockRailPlace says where a side border's rail of tool buttons sits: at the
// dock's edge by default, or inside the sidebar above or below its panel.
// Top and bottom borders ignore it, since their rail already runs along the
// dock's edge; an overlay border keeps its rail on the edge too.
type DockRailPlace string

const (
	// DockRailOuter keeps the rail on the dock's edge, the zero value.
	DockRailOuter DockRailPlace = ""
	// DockRailTop puts the rail above the panel inside the sidebar.
	DockRailTop DockRailPlace = "top"
	// DockRailBottom puts the rail below the panel inside the sidebar.
	DockRailBottom DockRailPlace = "bottom"
)

// DockEdge is a side of the layout a border docks to, or the side of a
// tabset a dragged tab splits off.
type DockEdge string

const (
	DockLeft   DockEdge = "left"
	DockRight  DockEdge = "right"
	DockTop    DockEdge = "top"
	DockBottom DockEdge = "bottom"
)

const (
	// DockBorderSize is an open edge border's default width or height in
	// DIPs, used when DockBorder.Size is zero.
	DockBorderSize float32 = 240
	// DockSplitFixedSize is a fixed pane's default size in DIPs, used when a
	// split with DockSplitFirst or DockSplitSecond leaves Ratio zero.
	DockSplitFixedSize float32 = 240
	// dockBorderMin keeps a border's panel usable when its divider drags.
	dockBorderMin float32 = 48
)

// DockBorder is the tool area along one edge of the layout. The rail of tab
// buttons stays in view; the open groups' bodies take Size and shrink the
// layout, or overlay it when Overlay is set. AutoHide puts the border back
// to its rail when the pointer leaves it. A border without tabs draws
// nothing until the caller gives it tabs again; one border per edge is
// allowed, a second one is a programming error.
//
// The border holds its tool groups in Groups. A border from an older
// document, with Tabs, Selected and Open and no Groups, draws those as its
// one group; the two forms do not mix, and Groups wins when both are set.
type DockBorder struct {
	// Edge is the side the border docks to; an empty edge reads as
	// DockLeft.
	Edge DockEdge `json:"edge,omitempty"`
	// Size is the open panels' width or height in DIPs; zero takes
	// DockBorderSize.
	Size float32 `json:"size,omitempty"`
	// Groups are the tool groups of the border, in the order their panels
	// stack: the first at the leading edge of the border, or the top.
	Groups []DockBorderGroup `json:"groups,omitempty"`
	// Tabs, Selected and Open are the border's one tool group, for a layout
	// written before Groups. Groups replaces them.
	Tabs     []DockTab `json:"tabs,omitempty"`
	Selected int       `json:"selected,omitempty"`
	Open     bool      `json:"open,omitempty"`
	// AutoHide and Overlay apply to every group: the pointer leaving closes
	// them, and they overlay the layout instead of shrinking it.
	AutoHide bool `json:"autoHide,omitempty"`
	Overlay  bool `json:"overlay,omitempty"`
	// RememberSizes gives each chosen view back the depth it last took, kept
	// in ViewSizes by tab ID, instead of one depth for the whole border. It
	// acts while one group shows; a border that stacks several groups shares
	// one depth, so there is no per-view size to restore. A view without a
	// remembered depth keeps the border's current one.
	RememberSizes bool `json:"rememberSizes,omitempty"`
	// ViewSizes holds the depths RememberSizes keeps, by tab ID. A tab
	// without an ID is not remembered, since it has no identity to come back
	// to.
	ViewSizes map[string]float32 `json:"viewSizes,omitempty"`
	// HideRail keeps the border's rail of tab buttons out of sight, for an
	// app whose own activity bar opens the tool windows. The panels still
	// show when Open, and DockOpenBorder, DockShow and DockMaximize still
	// reach them; nothing on the edge itself opens a closed group.
	HideRail bool `json:"hideRail,omitempty"`
	// Rail says where a left or right border's rail sits: at the dock's edge
	// by default, or above or below the panel inside the sidebar. It acts
	// while a panel shows; a closed border keeps its rail on the edge.
	Rail DockRailPlace `json:"rail,omitempty"`
}

// DockBorderGroup is one tool group of an edge border: its tabs, the chosen
// one, whether its panel shows, and the share of the edge it takes when
// another group of the border is open too.
type DockBorderGroup struct {
	// ID names the group across frames and in the focus of a rail tab. A
	// group without one is named by its place.
	ID       string    `json:"id,omitempty"`
	Tabs     []DockTab `json:"tabs,omitempty"`
	Selected int       `json:"selected,omitempty"`
	Open     bool      `json:"open,omitempty"`
	// Ratio is the group's share of the room the open groups take, in
	// percent; zero or less shares it evenly with them.
	Ratio float32 `json:"ratio,omitempty"`
}

// DockFloat is a floating tabset inside the dock's box. X and Y are its
// top-left corner from the dock's top-left, in DIPs; W and H its size. The
// kit keeps the corner inside the dock and draws the part of a panel that
// fits, without changing W and H. A panel without an ID gets one, so it
// keeps its identity when the slice is reordered.
type DockFloat struct {
	ID       string    `json:"id,omitempty"`
	X        float32   `json:"x,omitempty"`
	Y        float32   `json:"y,omitempty"`
	W        float32   `json:"w,omitempty"`
	H        float32   `json:"h,omitempty"`
	Tabs     []DockTab `json:"tabs,omitempty"`
	Selected int       `json:"selected,omitempty"`
	// AlwaysOnTop keeps the panel above the other floating panels, whichever
	// one the pointer last pressed.
	AlwaysOnTop bool `json:"alwaysOnTop,omitempty"`
}

// DockGroup is a tab group's look. The kit draws a dot of Color ahead of a
// grouped tab's title.
type DockGroup struct {
	Color style.Color
}

// DockEdgeAlign says which borders take the full span when borders on two
// axes meet at a corner: the side borders or the bars. The zero value reads
// as DockEdgeAlignSide.
type DockEdgeAlign string

const (
	// DockEdgeAlignSide makes the left and right borders span the full
	// height, with the top and bottom borders running between them. It suits
	// wide windows, where a side bar loses little to the bars and the bars
	// lose their ends.
	DockEdgeAlignSide DockEdgeAlign = "side"
	// DockEdgeAlignBar makes the top and bottom borders span the full width,
	// with the left and right borders running between them. It suits a long
	// log or a wide bottom panel that needs every pixel of the window.
	DockEdgeAlignBar DockEdgeAlign = "bar"
	// DockEdgeAlignAuto follows the dock's box: the sides span the full
	// height while it is at least as wide as it is tall, and the bars span
	// the full width otherwise. It is the wide-screen-first rule in one
	// value.
	DockEdgeAlignAuto DockEdgeAlign = "auto"
)

// DockLayout is a whole docking layout: the tree of splits and tabsets, the
// edge borders, the floating tabsets, and the tabset shown alone while it is
// maximized. The caller owns it and may serialize it with encoding/json.
type DockLayout struct {
	// Version is the schema version the layout was saved at. Zero reads as
	// the version before numbering; DockEncode writes DockSchemaVersion and
	// DockDecode brings an older document up to it.
	Version int       `json:"version,omitempty"`
	Root    *DockNode `json:"root,omitempty"`
	// EdgeAlign says which borders run the full span at a corner. The zero
	// value is DockEdgeAlignSide.
	EdgeAlign DockEdgeAlign `json:"edgeAlign,omitempty"`
	Borders   []DockBorder  `json:"borders,omitempty"`
	Floating  []DockFloat   `json:"floating,omitempty"`
	Maximized string        `json:"maximized,omitempty"`
}

// DockLabels are the words the kit draws itself in a dock. Every one is the
// caller's: an empty label hides the control that would otherwise be
// unnamed.
type DockLabels struct {
	// CloseTab names a tab's close button. A chosen tab also closes on
	// Delete. It draws no close buttons when nil, and is used only with
	// DockProps.OnClose.
	CloseTab func(tab DockTab) string
	// PopoutTab names a tab's popout entry, opening a window of its own.
	// It draws none when nil, and is used only with DockProps.OnPopout.
	PopoutTab func(tab DockTab) string
	// FloatTab names the entry that moves a tab into a floating panel.
	FloatTab func(tab DockTab) string
	// PinTab names the entry that keeps a tab at the leading edge of its
	// strip, and UnpinTab the one that lets it move again. Both empty hide
	// their row.
	PinTab   string
	UnpinTab string
	// Maximize and Restore name the button that shows one tabset alone and
	// the one that puts the layout back. Both empty hide it.
	Maximize string
	Restore  string
	// Overflow names the button that lists tabs that do not fit.
	Overflow string
	// MoveTo names the submenu that docks a tab against an edge; the four
	// edges name its rows. An empty MoveTo or edge hides that row.
	MoveTo     string
	MoveLeft   string
	MoveRight  string
	MoveTop    string
	MoveBottom string
}

// DockPlacement says where a tab lives: in the split tree, in an edge
// border, or in a floating panel.
type DockPlacement string

const (
	DockInTree   DockPlacement = "tree"
	DockInBorder DockPlacement = "border"
	DockFloating DockPlacement = "float"
)

// DockDropTarget names what a dragged tab would join or split. Node, Border
// and Float are set for the host under the pointer; Edge is the side of a
// body the tab would split off, empty for a join or a strip insertion; Split
// reports that the drop would split the tabset; NewFloat reports that it
// would make a new floating panel.
type DockDropTarget struct {
	Node     *DockNode
	Border   *DockBorder
	Float    *DockFloat
	Edge     DockEdge
	Split    bool
	NewFloat bool
}

// DockProps is what a program supplies around the layout: the tab bodies,
// the labels, the actions the kit cannot take itself, and the events it may
// observe.
type DockProps struct {
	// Content draws a tab's body. A nil Content draws empty bodies.
	Content func(tab DockTab)
	// Empty draws a tabset with no tabs, as one whose last tab was closed,
	// and the room of a layout with no tree. It may add a tab to the tabset;
	// one added to the empty layout's tabset starts the tree there. The kit
	// redraws when tabs were added. nil draws nothing.
	Empty func(tabset *DockNode)
	// TabTrailing draws after a tab's title and before its close button, as
	// the tab is built: an unsaved mark, a problem count. It draws into the
	// tab, as Content draws into a body. nil draws nothing.
	TabTrailing func(tab DockTab)
	// HeaderActions draws at the trailing end of a tabset's strip, before
	// the overflow and maximize buttons, for the group's own commands. It
	// draws into that row. target names the tabset or floating panel the
	// strip belongs to; a border shows its groups as rail buttons and has
	// no such row. nil draws nothing.
	HeaderActions func(target DockDropTarget)
	// OnClose runs when a tab's close button is chosen. The kit calls it
	// and leaves the model alone: removing the tab, asking to save, and
	// refusing when the tab is dirty are the program's decisions. No close
	// buttons are drawn without it and DockLabels.CloseTab.
	OnClose func(tab DockTab)
	// OnPopout runs when a tab is popped out to a window of the app's own.
	// No popout entries are drawn without it and DockLabels.PopoutTab.
	OnPopout func(tab DockTab)
	// OnTearOff runs when tabs dragged out of this dock are let go where no
	// dock of the app takes them, with the screen point they were let go at.
	// A whole tabset dragged by its strip reports all its tabs together. The
	// kit leaves them in the layout: open a window of the app's own and
	// remove them with DockRemoveTab. It needs CrossWindow, since only then
	// does the system's drag leave the window. A drag given up with Escape
	// does not report, and neither does one another dock took. nil leaves
	// the tabs where they were.
	OnTearOff func(tabs []DockTab, at ui.Point)
	// Labels are the kit's own words.
	Labels DockLabels
	// Groups is the look of each tab group, by the name DockTab.Group
	// carries.
	Groups map[string]DockGroup
	// WrapTabs wraps the strip to more rows instead of scrolling sideways.
	WrapTabs bool
	// Compact draws the dock's own chrome at a tighter density: a shorter tab
	// row, narrower rails and smaller controls inside them. It changes the
	// dock alone; the caller's content keeps the app's density.
	Compact bool
	// OnChange runs at the end of a frame that changed the layout: a move, a
	// chosen tab, a maximized tabset, a border opened or closed, a floating
	// panel moved. It is where a program marks a layout to save. nil takes
	// no notice.
	OnChange func(layout *DockLayout)
	// Locked keeps the layout from changing by pointer or keyboard: no tab
	// or tabset drags, no close or popout, no split, float, pin or edge
	// move, and no maximize. Panels still open from a border rail.
	Locked bool
	// DropAllowed decides a drop the kit would otherwise take. Returning
	// false cancels it, and the preview does not show. Every tab of a
	// multi-tab drag must be allowed. nil allows all.
	DropAllowed func(tab DockTab, target DockDropTarget) bool
	// CrossWindow lets a tab dragged out of this dock leave its window
	// through the system's drag, so a dock of this app in another window
	// takes it as a tab of its own. The other window sets it too, since
	// only then does it take tabs in. A tab crosses by its ID, so a tab
	// without one stays in its window. The system's drag owns the pointer,
	// so a drag let go where no dock takes it leaves the layout as it was
	// instead of making a floating panel.
	CrossWindow bool
	// OnMount runs after the frame that mounted a tab's body: the layout
	// gained the tab, a chosen tab without KeepAlive was chosen again, or
	// the tab moved to another host. OnUnmount runs after the frame that
	// unmounted a body: the layout lost the tab, the tab lost the choice
	// without KeepAlive, or the tab left its host. A tab with an ID that
	// moves to another host keeps its mounted body, and the pair still
	// reports the move.
	OnMount   func(tab DockTab)
	OnUnmount func(tab DockTab)
	// OnFocus and OnBlur run when a host's chosen tab changes, after the
	// frame that changed it. A host first drawn does not report, since it
	// had no choice before.
	OnFocus func(tab DockTab)
	OnBlur  func(tab DockTab)
	// OnActiveChange runs as the pointer presses another host, as a tab of
	// the active host becomes chosen, and after a frame that made another
	// host active without one: the first frame, or a host closing. It
	// names where a command acts when the command names no tab, as Close
	// or Split in an editor. A host that can no longer be active, as a
	// closed border, hands the place back to the one before it.
	OnActiveChange func(active DockActive)
	// OnDragStart runs after the frame a tab starts dragging. OnDragEnd runs
	// after the frame it stops, with dropped reporting whether a move took
	// it; a drag given up with Escape reports false. A tear-off reports
	// false too, even when OnTearOff moves the tabs, since the kit itself
	// did not move them.
	OnDragStart func(tab DockTab)
	OnDragEnd   func(tab DockTab, dropped bool)
	// OnResize runs after a frame that changed the size of a tab's body, in
	// DIPs. A body hidden by KeepAlive keeps its last size and reports no
	// resize.
	OnResize func(tab DockTab, width, height float32)
	// OnDockStateChange runs after a frame that moved a tab between the
	// tree, an edge border and a floating panel.
	OnDockStateChange func(tab DockTab, placement DockPlacement)
}

// Dock draws layout: the tree's splits and tabsets, the edge borders, and
// the floating tabsets above them. The dock fills the box its parent gives
// it, so give it a height of its own, as a Grow child of a sized column.
//
// MyGo owns the splitters (drag, arrows, focus and the accessible role) and
// the value drag that moves tabs. The kit owns the tab strips, the drop
// targets, the borders and the floating panels. The caller owns the layout
// tree and supplies every tab's title and body: the kit keeps no page list
// and no business state.
//
// A drop moves tabs by rewriting the caller's tree: a tab dropped on a
// body's center joins its tabset, one dropped on an edge splits the tabset
// off, one dropped on a tab strip takes that place in the strip, and one
// dropped outside the dock becomes a floating panel. With CrossWindow the
// system owns the drag, so a drag let go where no dock takes it is reported
// to OnTearOff instead. A drop inside the dock where nothing takes it is
// cancelled. Closing a tab, popping it out, and tearing it out are reported
// instead, since all may depend on unsaved state; DockRemoveTab applies a
// close the program accepts.
//
// The dock redraws after the changes it makes itself, and after a handler
// it calls changes the layout, as an OnClose that calls DockRemoveTab. A
// program that changes the model outside such a handler, as one loading a
// saved layout or editing the tree in place, must rebuild the view that
// calls Dock; drawing the dock inside ui.Dynamic over a signal is the usual
// way. Writing to the layout alone does not redraw the dock.
//
// Only the chosen tab's body is built, and the bodies of tabs marked
// KeepAlive stay built, hidden in place. A tab with an ID keeps its mounted
// body, with its widget state, when it moves to another tabset, edge panel
// or floating panel, and when its host is maximized and restored. A tab
// without an ID keeps its body by its place and loses it when it moves.
// Closing a tab, or leaving one without KeepAlive, drops its body; state
// that must outlive the body, across windows or saved layouts, belongs in
// the caller's own structures.
//
// A nil layout, two tabs sharing a non-empty ID, two borders on one edge, or a
// tree deeper than the kit walks are programming errors and panic.
func Dock(layout *DockLayout, p DockProps) ui.Element {
	c := ui.Current()
	if layout == nil {
		panic("vlenyui: Dock needs a non-nil layout")
	}
	dockCheckDepth(layout.Root)
	// Repair and check the model before the build, which a Dynamic runs: a
	// programming error must panic here, not be caught as a failed build.
	dockNormalize(layout)
	// The dock fills the box its parent gives it, and rebuilds as the layout
	// or the theme changes. The build is one view body, so it runs once per
	// change rather than once per frame.
	dock := ui.Column().Style(
		style.Width(style.Fill), style.Height(style.Fill),
		style.Overflow(style.Clip), style.Background(theme.Canvas),
	)
	state := &dockRenderState{
		c:           c,
		m:           dockMetricsFor(p.Compact),
		layout:      layout,
		props:       p,
		dock:        dock,
		rev:         ui.NewSignal(uint64(0)),
		landed:      ui.NewSignal(uint64(0)).OwnedWrite(),
		dockSize:    dock.Size(),
		track:       newDockTrack(),
		splits:      map[*DockNode]*ui.Signal[float32]{},
		menus:       map[string]*ui.Signal[bool]{},
		bodies:      map[string]*dockOverState{},
		strips:      map[string]*dockStripOverState{},
		borderOvers: map[string]*dockOverState{},
		floatStates: map[string]*dockFloatSignals{},
		dragDropped: map[string]bool{},
		panels:      map[string]ui.Element{},
		mountedTabs: map[string]DockTab{},
		bodyGen:     map[string]uint64{},
		specs:       map[string]dockBodySpec{},
		slots:       map[string]ui.Element{},
		liveBodies:  ui.NewSignalFunc([]dockLiveBody(nil), slices.Equal).OwnedWrite(),
	}
	// The events of a build are reported once it has landed, outside the
	// Dynamic that made it: a callback that changes the caller's state, as
	// one closing the window when its last tab left, must not run while the
	// build still holds its nodes.
	ui.Watch(state.landed.Get, func(gen, _ uint64) {
		if gen == 0 || state.gen != gen || state.fired == gen {
			return
		}
		state.fired = gen
		state.finish()
	})
	dock.Children(func() {
		// Bodies live in a persistent layer outside the Dynamic's lifetime
		// boundary, so a build can move a live body to its new host with
		// ReparentTo instead of calling Content again.
		state.parking = ui.Column().Style(
			style.Position(style.Absolute), style.Left(0), style.Top(0),
			style.Width(0), style.Height(0), style.Overflow(style.Clip),
		)
		state.parking.Children(func() {
			ui.For(state.liveBodies.Get, func(b dockLiveBody) dockLiveBody { return b }, state.makeBody)
		})
		ui.Dynamic(state.build)
	})
	// The operations of dock_ops.go find the state that draws a layout
	// through this, so a command redraws what it changed.
	dockRemember(layout, state)
	ui.OnCleanup(func() {
		dockLive.CompareAndDelete(layout, state)
	})
	return dock
}

// build draws one version of the layout: the borders, the split tree, the
// maximized tabset and the floating panels, then settles what changed since
// the build before and reports it.
func (s *dockRenderState) build() {
	s.gen++
	// Reading the revision here subscribes this Dynamic to the handler side
	// changes that ask for a new build.
	s.rev.Get()
	s.tk = theme.Of()
	dockCheckDepth(s.layout.Root)
	dockNormalize(s.layout)
	// A border that remembers its views takes the chosen one's depth before
	// the strips and panels read the model.
	dockRestoreBorderSizes(s.layout)
	// An auto edge layout follows the dock's box, so read it here where the
	// build's Dynamic owns the read, before the chrome's Children closure,
	// where a read would count as a view body's.
	if s.layout.EdgeAlign == DockEdgeAlignAuto {
		s.dockBox = s.dockSize.Get()
	}
	// What this build made and chose, compared with what the build before
	// left, for the lifecycle and drag events.
	s.built = map[string]DockTab{}
	s.selectedNow = map[string]dockSelection{}
	s.events = dockEvents{}
	s.want = map[string]dockBodyWant{}
	s.wantSeen = map[string]bool{}
	s.wantOrder = s.wantOrder[:0]
	s.specs = map[string]dockBodySpec{}
	s.tabEls = map[string][]ui.Element{}
	s.noteFocusBeforeBuild()
	// The chrome is made under the dock element rather than under the
	// Dynamic's group: the Dynamic's group is a lifetime boundary of its
	// own that is replaced on every run, and a body could not move from one
	// run's tree to the next. Under the dock both trees share a boundary,
	// so the bodies kept in the persistent layer can be reparented.
	var chrome ui.Element
	s.dock.Children(func() {
		chrome = ui.Column().Style(
			style.Grow(1), style.Width(style.Fill), style.Height(style.Fill),
			style.Overflow(style.Clip),
		)
		chrome.Children(func() {
			s.frame()
			// Floating panels sit above the split tree, as their own
			// children of the dock, so they stay inside its box instead of
			// the window's.
			s.floats()
		})
	})
	// The active host is resolved last: every host this build could name
	// exists by now, and closing one falls back to the one before it.
	s.noteActive()
	s.settle()
	s.attachBodies()
	if s.chrome.Valid() {
		s.chrome.Remove()
	}
	s.chrome = chrome
	s.restoreFocus()
	s.syncLiveBodies()
	// The model is the caller's and may have moved a panel, and floats
	// clamps a panel into the dock; the panel styles read these signals, so
	// take the settled boxes into them from a Watch's apply, where writes
	// are allowed.
	ui.Watch(s.rev.Get, func(_, _ uint64) { s.syncFloatBounds() })
	// The frame's bodies and the layout they left behind become the events
	// after it. landed tells the Watch Dock made that this build is done
	// with the nodes, so the callbacks it runs may change the caller's
	// state as a handler does, closing the window among them.
	ui.Watch(s.rev.Get, func(_, _ uint64) { s.landed.OwnedWrite().Set(s.gen) })
}

// finish reports the events of the build just made and the change the
// caller marks.
func (s *dockRenderState) finish() {
	s.fire()
	if s.endingDrag != nil {
		dropped := false
		for _, id := range s.endingDrag.ids {
			if s.dragDropped[id] {
				dropped = true
				break
			}
		}
		if s.props.OnDragEnd != nil {
			for _, t := range s.endingDrag.tabs {
				s.props.OnDragEnd(t, dropped)
			}
		}
		s.endingDrag = nil
		clear(s.dragDropped)
	} else if len(s.dragDropped) > 0 {
		// A move from a menu or the keyboard leaves a mark but no drag; it
		// must not report as a later drag's drop.
		clear(s.dragDropped)
	}
	if s.changed && s.props.OnChange != nil {
		s.props.OnChange(s.layout)
	}
	s.changed = false
}

// bump asks for a build of the new layout. Handlers call it after changing
// the model; it is never called while the pointer drags a tab or a panel,
// which would rebuild what the drag is following.
func (s *dockRenderState) bump() {
	s.rev.Update(func(v uint64) uint64 { return v + 1 })
}

// splitSize returns the signal a split's size lives in across builds,
// seeded with the ratio the model carries and written back to it as the
// user drags the divider.
func (s *dockRenderState) splitSize(n *DockNode) *ui.Signal[float32] {
	sig := s.splits[n]
	if sig == nil {
		sig = ui.NewSignal(n.Ratio).OwnedWrite()
		s.splits[n] = sig
	} else if sig.Peek() != n.Ratio {
		sig.OwnedWrite().Set(n.Ratio)
	}
	ui.Watch(sig.Get, func(v, _ float32) {
		if v == n.Ratio {
			return
		}
		n.Ratio = v
		if s.props.OnChange != nil {
			s.props.OnChange(s.layout)
		}
	})
	return sig
}

// menuOpen returns the open signal of host's overflow menu.
func (s *dockRenderState) menuOpen(host dockHost) *ui.Signal[bool] {
	key := "menu:" + dockHostKey(host)
	sig := s.menus[key]
	if sig == nil {
		sig = ui.NewSignal(false)
		s.menus[key] = sig
	}
	return sig
}

// bodyOver returns the drag-over state of host's body.
func (s *dockRenderState) bodyOver(host dockHost) *dockOverState {
	key := dockHostKey(host)
	ov := s.bodies[key]
	if ov == nil {
		ov = &dockOverState{
			over: ui.NewSignal(false),
			zone: ui.NewSignal(dockZoneCenter),
		}
		s.bodies[key] = ov
	}
	return ov
}

// stripOver returns the drag-over state of host's tab strip.
func (s *dockRenderState) stripOver(host dockHost) *dockStripOverState {
	key := dockHostKey(host)
	ov := s.strips[key]
	if ov == nil {
		ov = &dockStripOverState{
			over: ui.NewSignal(false),
			at:   ui.NewSignal(s.m.tabStripInset),
		}
		s.strips[key] = ov
	}
	return ov
}

// borderOver returns the drag-over state of host's border rail or panel.
func (s *dockRenderState) borderOver(host dockHost) *dockOverState {
	key := dockHostKey(host)
	ov := s.borderOvers[key]
	if ov == nil {
		ov = &dockOverState{
			over: ui.NewSignal(false),
			zone: ui.NewSignal(dockZoneCenter),
		}
		s.borderOvers[key] = ov
	}
	return ov
}

// emptyOverState returns the drag-over state of the room of an empty
// layout.
func (s *dockRenderState) emptyOverState() *dockOverState {
	if s.emptyOver == nil {
		s.emptyOver = &dockOverState{
			over: ui.NewSignal(false),
			zone: ui.NewSignal(dockZoneCenter),
		}
	}
	return s.emptyOver
}

// floatSignals returns the live position, size and stacking of a floating
// panel, seeded from the model.
func (s *dockRenderState) floatSignals(f *DockFloat, tier, order int) *dockFloatSignals {
	fs := s.floatStates[f.ID]
	if fs != nil {
		return fs
	}
	base := dockFloatZBase + tier*dockFloatZTop
	fs = &dockFloatSignals{
		x: ui.NewSignal(f.X).OwnedWrite(),
		y: ui.NewSignal(f.Y).OwnedWrite(),
		w: ui.NewSignal(f.W).OwnedWrite(),
		h: ui.NewSignal(f.H).OwnedWrite(),
		z: ui.NewSignal(base + order).OwnedWrite(),
	}
	s.floatStates[f.ID] = fs
	return fs
}

// dockMaxDepth bounds a layout tree. A model deeper than this is a bug in the
// caller's nodes, almost always one that points at itself. The recursive
// walkers below would otherwise overflow the stack, and a stack overflow is a
// fatal error no recover can catch, so the depth is checked before they run.
const dockMaxDepth = 512

// dockDepth reports how deep the tree goes and whether it passes dockMaxDepth.
// It walks with its own stack, so it can guard the recursive helpers. A cycle
// keeps adding a level, so it trips the limit rather than looping forever.
func dockDepth(n *DockNode) (int, bool) {
	type frame struct {
		node  *DockNode
		depth int
	}
	deepest := 0
	stack := []frame{{n, 1}}
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if f.node == nil {
			continue
		}
		if f.depth > dockMaxDepth {
			return f.depth, true
		}
		deepest = max(deepest, f.depth)
		if dockIsSplit(f.node) {
			stack = append(stack,
				frame{f.node.First, f.depth + 1},
				frame{f.node.Second, f.depth + 1})
		}
	}
	return deepest, false
}

// dockCheckDepth panics before a recursive walk of a model too deep to be a
// window layout.
func dockCheckDepth(n *DockNode) {
	if _, tooDeep := dockDepth(n); tooDeep {
		panic(fmt.Sprintf("vlenyui: dock layout is deeper than %d levels (a cycle?)", dockMaxDepth))
	}
}

// dockNormalize repairs what the renderer needs and the caller may leave
// zero: node types, ratios, chosen indexes, border sizes and floating
// boxes. It also reports duplicate tab IDs, which would give two tabs one
// identity.
func dockNormalize(l *DockLayout) {
	l.Root = dockNormalizeNode(l.Root)
	// An unknown edge alignment draws as the sides, which is also the zero
	// value a document leaves out.
	switch l.EdgeAlign {
	case DockEdgeAlignSide, DockEdgeAlignBar, DockEdgeAlignAuto:
	default:
		l.EdgeAlign = ""
	}
	// A floating panel without tabs draws nothing and cannot be reached, so
	// a move that emptied it leaves no entry behind. A border without tabs
	// stays: the caller may fill it again.
	floats := l.Floating[:0]
	for _, f := range l.Floating {
		if len(f.Tabs) > 0 {
			floats = append(floats, f)
		}
	}
	l.Floating = floats
	edges := map[DockEdge]bool{}
	for i := range l.Borders {
		b := &l.Borders[i]
		if b.Edge != DockRight && b.Edge != DockTop && b.Edge != DockBottom {
			b.Edge = DockLeft
		}
		// One border per edge: a second one would never draw or take a drop.
		if edges[b.Edge] {
			panic("vlenyui: duplicate dock border edge " + string(b.Edge))
		}
		edges[b.Edge] = true
		if b.Size <= 0 {
			b.Size = DockBorderSize
		}
		// A remembered depth below the divider's floor cannot be drawn, and
		// one without an ID names no view to come back to.
		for id, size := range b.ViewSizes {
			if id == "" || size <= 0 {
				delete(b.ViewSizes, id)
				continue
			}
			b.ViewSizes[id] = max(size, dockBorderMin)
		}
		// An unknown rail place keeps the rail on the edge, the zero value.
		if b.Rail != DockRailTop && b.Rail != DockRailBottom {
			b.Rail = DockRailOuter
		}
		b.Selected = dockClampIndex(b.Selected, len(b.Tabs))
		for j := range b.Groups {
			g := &b.Groups[j]
			g.Selected = dockClampIndex(g.Selected, len(g.Tabs))
			if g.Ratio < 0 || g.Ratio > 100 {
				g.Ratio = 0
			}
		}
	}
	for i := range l.Floating {
		f := &l.Floating[i]
		// An ID keeps a panel's identity, its key and its focus request when
		// the slice is reordered.
		if f.ID == "" {
			f.ID = dockNextID(l, "dock-float-")
		}
		if f.W <= 0 {
			f.W = dockFloatWidth
		}
		if f.H <= 0 {
			f.H = dockFloatHeight
		}
		if f.X < 0 {
			f.X = 0
		}
		if f.Y < 0 {
			f.Y = 0
		}
		f.Selected = dockClampIndex(f.Selected, len(f.Tabs))
	}
	// A maximized ID names a tree tabset, a border group or a floating panel;
	// one that names nothing, or a host whose last tab is gone, would draw an
	// empty work area, so it clears.
	if l.Maximized != "" {
		if h, ok := dockMaxHost(l, l.Maximized); !ok || len(h.tabs()) == 0 {
			l.Maximized = ""
		}
	}
	dockCheckIDs(l)
}

func dockNormalizeNode(n *DockNode) *DockNode {
	if n == nil {
		return nil
	}
	if n.Type == "" {
		if n.First != nil || n.Second != nil {
			n.Type = DockSplitNode
		} else {
			n.Type = DockTabsetNode
		}
	}
	if n.Type == DockSplitNode {
		n.First = dockNormalizeNode(n.First)
		n.Second = dockNormalizeNode(n.Second)
		switch {
		case n.First == nil:
			return n.Second
		case n.Second == nil:
			return n.First
		}
		switch n.SplitUnit {
		case DockSplitFirst, DockSplitSecond:
			if n.Ratio <= 0 {
				n.Ratio = DockSplitFixedSize
			}
		case DockSplitPercent, "":
			// The zero unit is the percentage one, and stays out of the
			// document so a layout that never chose a unit encodes as it did.
			if n.Ratio <= 0 || n.Ratio > 100 {
				n.Ratio = 50
			}
		default:
			n.SplitUnit = ""
			if n.Ratio <= 0 || n.Ratio > 100 {
				n.Ratio = 50
			}
		}
		n.Limits = dockNormalizeLimits(n.Limits)
		return n
	}
	n.Type = DockTabsetNode
	n.First, n.Second = nil, nil
	n.Selected = dockClampIndex(n.Selected, len(n.Tabs))
	return n
}

// dockNormalizeLimits drops the negative bounds a caller may leave.
func dockNormalizeLimits(l DockLimits) DockLimits {
	l.FirstMin, l.FirstMax = max(l.FirstMin, 0), max(l.FirstMax, 0)
	l.SecondMin, l.SecondMax = max(l.SecondMin, 0), max(l.SecondMax, 0)
	return l
}

func dockClampIndex(i, n int) int {
	if n <= 0 {
		return 0
	}
	return max(0, min(i, n-1))
}

// dockCheckIDs reports the duplicate ID that would leave two tabs or two
// tabsets with one identity.
func dockCheckIDs(l *DockLayout) {
	seen := map[string]bool{}
	check := func(id string) {
		if id == "" {
			return
		}
		if seen[id] {
			panic("vlenyui: duplicate dock ID " + id)
		}
		seen[id] = true
	}
	var walk func(*DockNode)
	walk = func(n *DockNode) {
		if n == nil {
			return
		}
		if n.Type == DockSplitNode {
			walk(n.First)
			walk(n.Second)
			return
		}
		check(n.ID)
		for _, t := range n.Tabs {
			check(t.ID)
		}
	}
	walk(l.Root)
	for i := range l.Borders {
		b := &l.Borders[i]
		for _, t := range b.Tabs {
			check(t.ID)
		}
		for j := range b.Groups {
			g := &b.Groups[j]
			check(g.ID)
			for _, t := range g.Tabs {
				check(t.ID)
			}
		}
	}
	for i := range l.Floating {
		check(l.Floating[i].ID)
		for _, t := range l.Floating[i].Tabs {
			check(t.ID)
		}
	}
}

// DockRemoveTab takes the tab with id out of the layout, wherever it lives:
// the tree, a border or a floating panel. A tabset left without tabs leaves
// the tree, and a floating panel left without tabs leaves the layout. It
// reports whether the tab was found.
//
// It is what a program calls from OnClose once it accepts the close. The
// next frame draws the shorter layout; the current one carries on with the
// tab list it read before the call.
func DockRemoveTab(l *DockLayout, id string) bool {
	if l == nil || id == "" {
		return false
	}
	dockCheckDepth(l.Root)
	removed := false
	var walk func(np **DockNode)
	walk = func(np **DockNode) {
		n := *np
		if n == nil || removed {
			return
		}
		if n.Type == DockSplitNode {
			walk(&n.First)
			walk(&n.Second)
			switch {
			case n.First == nil:
				*np = n.Second
			case n.Second == nil:
				*np = n.First
			}
			return
		}
		if dockRemoveTabFrom(dockHostOfNode(n), id) {
			removed = true
			if len(n.Tabs) == 0 {
				*np = nil
			}
		}
	}
	walk(&l.Root)
	for i := range l.Borders {
		b := &l.Borders[i]
		if len(b.Groups) == 0 {
			if !removed && dockRemoveTabFrom(dockHostOfBorder(b), id) {
				removed = true
			}
			continue
		}
		for j := range b.Groups {
			if !removed && dockRemoveTabFrom(dockHostOfBorderGroup(b, j), id) {
				removed = true
			}
		}
	}
	floats := l.Floating[:0]
	for i := range l.Floating {
		f := &l.Floating[i]
		if !removed && dockRemoveTabFrom(dockHostOfFloat(f, l), id) {
			removed = true
		}
		if len(f.Tabs) > 0 {
			floats = append(floats, *f)
		}
	}
	l.Floating = floats
	if !removed {
		return false
	}
	if l.Root == nil {
		l.Maximized = ""
	} else if l.Maximized != "" && dockTabset(l.Root, l.Maximized) == nil {
		l.Maximized = ""
	}
	dockBump(l)
	return true
}

// dockRemoveTabFrom takes the tab with id out of host and reports whether it
// was there.
func dockRemoveTabFrom(host dockHost, id string) bool {
	for i, t := range host.tabs() {
		if t.ID == id {
			dockDetach(host, []int{i})
			return true
		}
	}
	return false
}

// dockTabIndex returns the place of the tab with id in tabs, or -1.
func dockTabIndex(tabs []DockTab, id string) int {
	for i, t := range tabs {
		if t.ID == id {
			return i
		}
	}
	return -1
}

// dockTabset returns the tabset node with id, or nil.
func dockTabset(n *DockNode, id string) *DockNode {
	if n == nil || id == "" {
		return nil
	}
	if n.Type == DockSplitNode {
		if t := dockTabset(n.First, id); t != nil {
			return t
		}
		return dockTabset(n.Second, id)
	}
	if n.ID == id {
		return n
	}
	return nil
}

// dockMaxHost finds what DockLayout.Maximized names: a tree tabset, a border
// tool group or a floating panel, all by ID.
func dockMaxHost(l *DockLayout, id string) (dockHost, bool) {
	if l == nil || id == "" {
		return dockHost{}, false
	}
	if n := dockTabset(l.Root, id); n != nil {
		return dockHostOfNode(n), true
	}
	for i := range l.Borders {
		b := &l.Borders[i]
		for j := range b.Groups {
			if b.Groups[j].ID == id {
				return dockHostOfBorderGroup(b, j), true
			}
		}
	}
	for i := range l.Floating {
		if l.Floating[i].ID == id {
			return dockHostOfFloat(&l.Floating[i], l), true
		}
	}
	return dockHost{}, false
}

// dockTabsets counts the tabsets of a tree.
func dockTabsets(n *DockNode) int {
	if n == nil {
		return 0
	}
	if n.Type == DockSplitNode {
		return dockTabsets(n.First) + dockTabsets(n.Second)
	}
	return 1
}

// dockNextID returns a fresh ID with prefix, unused by any tabset or tab.
func dockNextID(l *DockLayout, prefix string) string {
	seen := map[string]bool{}
	var walk func(*DockNode)
	walk = func(n *DockNode) {
		if n == nil {
			return
		}
		if n.Type == DockSplitNode {
			walk(n.First)
			walk(n.Second)
			return
		}
		seen[n.ID] = true
		for _, t := range n.Tabs {
			seen[t.ID] = true
		}
	}
	walk(l.Root)
	for i := range l.Borders {
		for _, t := range l.Borders[i].Tabs {
			seen[t.ID] = true
		}
		for j := range l.Borders[i].Groups {
			g := &l.Borders[i].Groups[j]
			seen[g.ID] = true
			for _, t := range g.Tabs {
				seen[t.ID] = true
			}
		}
	}
	for i := range l.Floating {
		seen[l.Floating[i].ID] = true
		for _, t := range l.Floating[i].Tabs {
			seen[t.ID] = true
		}
	}
	for i := 1; ; i++ {
		id := fmt.Sprintf("%s%d", prefix, i)
		if !seen[id] {
			return id
		}
	}
}

// dockHost names the tabset a tab lives in: a tree node, an edge border or
// a floating panel. The pointers are the caller's model. A floating panel's
// pointer is only a name: raising a panel reorders Floating, so a host the
// build captured before then resolves through layout and the panel's ID.
type dockHost struct {
	kind   dockHostKind
	node   *DockNode
	border *DockBorder
	// group is the border group holding the tabs, nil for a border from
	// before groups, whose own Tabs hold them.
	group      *DockBorderGroup
	groupIndex int
	float      *DockFloat
	layout     *DockLayout
}

type dockHostKind uint8

const (
	dockHostNode dockHostKind = iota
	dockHostBorder
	dockHostFloat
)

func dockHostOfNode(n *DockNode) dockHost { return dockHost{kind: dockHostNode, node: n} }

// dockHostOfBorder returns the border's first tool group, the one a drop on
// its rail joins.
func dockHostOfBorder(b *DockBorder) dockHost {
	if len(b.Groups) > 0 {
		return dockHostOfBorderGroup(b, 0)
	}
	return dockHost{kind: dockHostBorder, border: b}
}

// dockHostOfBorderGroup returns one tool group of a border as a host.
func dockHostOfBorderGroup(b *DockBorder, i int) dockHost {
	if i < 0 || i >= len(b.Groups) {
		return dockHost{kind: dockHostBorder, border: b}
	}
	return dockHost{kind: dockHostBorder, border: b, group: &b.Groups[i], groupIndex: i}
}
func dockHostOfFloat(f *DockFloat, l *DockLayout) dockHost {
	return dockHost{kind: dockHostFloat, float: f, layout: l}
}

// id names the host as DockLayout.Maximized does: a tabset ID, a border
// group ID or a floating panel ID. A border from before Groups has none.
func (h dockHost) id() string {
	h = h.live()
	switch h.kind {
	case dockHostBorder:
		if h.group != nil {
			return h.group.ID
		}
		return ""
	case dockHostFloat:
		return h.float.ID
	default:
		return h.node.ID
	}
}

// ensureID gives the host an ID a maximize can name, converting a border
// from before Groups into one group so it has somewhere to keep it. It
// returns the empty string for a border without tabs, which has no view to
// show alone.
func (h dockHost) ensureID(l *DockLayout) string {
	if id := h.id(); id != "" {
		return id
	}
	h = h.live()
	switch h.kind {
	case dockHostBorder:
		if h.group == nil {
			if len(h.border.Tabs) == 0 {
				return ""
			}
			h.border.Groups = []DockBorderGroup{{
				Tabs:     h.border.Tabs,
				Selected: h.border.Selected,
				Open:     h.border.Open,
			}}
			h.border.Tabs, h.border.Selected, h.border.Open = nil, 0, false
			h.group = &h.border.Groups[0]
		}
		h.group.ID = dockNextID(l, "dock-group-")
		return h.group.ID
	case dockHostFloat:
		h.float.ID = dockNextID(l, "dock-float-")
		return h.float.ID
	default:
		h.node.ID = dockNextID(l, "dock-tabset-")
		return h.node.ID
	}
}

// live re-finds a floating host's panel in the model. A press raises a panel
// by reordering Floating, which moves every panel's address; a host captured
// by the build before then still names the same panel by ID, so its reads
// and writes must follow the panel to its new address. Tree and border hosts
// are never reordered and need no lookup.
func (h dockHost) live() dockHost {
	if h.kind != dockHostFloat || h.layout == nil || h.float == nil {
		return h
	}
	id := h.float.ID
	if id == "" {
		return h
	}
	for i := range h.layout.Floating {
		if h.layout.Floating[i].ID == id {
			h.float = &h.layout.Floating[i]
			break
		}
	}
	return h
}

func (h dockHost) tabs() []DockTab {
	h = h.live()
	switch h.kind {
	case dockHostBorder:
		if h.group != nil {
			return h.group.Tabs
		}
		return h.border.Tabs
	case dockHostFloat:
		return h.float.Tabs
	default:
		return h.node.Tabs
	}
}

func (h dockHost) setTabs(tabs []DockTab) {
	h = h.live()
	switch h.kind {
	case dockHostBorder:
		if h.group != nil {
			h.group.Tabs = tabs
			h.group.Selected = dockClampIndex(h.group.Selected, len(tabs))
			return
		}
		h.border.Tabs = tabs
		h.border.Selected = dockClampIndex(h.border.Selected, len(tabs))
	case dockHostFloat:
		h.float.Tabs = tabs
		h.float.Selected = dockClampIndex(h.float.Selected, len(tabs))
	default:
		h.node.Tabs = tabs
		h.node.Selected = dockClampIndex(h.node.Selected, len(tabs))
	}
}

func (h dockHost) selectedPtr() *int {
	h = h.live()
	switch h.kind {
	case dockHostBorder:
		if h.group != nil {
			return &h.group.Selected
		}
		return &h.border.Selected
	case dockHostFloat:
		return &h.float.Selected
	default:
		return &h.node.Selected
	}
}

// dockFloatZBase puts floating panels above the split tree, and
// dockFloatZTop separates the tier kept always on top from the ordinary one.
const (
	dockFloatZBase = 10
	dockFloatZTop  = 1 << 20
)

// openPtr returns where the host keeps whether its panel shows. A tree
// tabset and a floating panel have no such place; nil reports none.
func (h dockHost) openPtr() *bool {
	h = h.live()
	if h.kind != dockHostBorder {
		return nil
	}
	if h.group != nil {
		return &h.group.Open
	}
	return &h.border.Open
}

// dockRenderState is one build's view of a dock: the model, the caller's
// props and the theme, and the signals the build binds and the state it
// keeps between builds.
type dockRenderState struct {
	c      *ui.Context
	tk     *theme.Tokens
	m      dockMetrics
	layout *DockLayout
	props  DockProps
	dock   ui.Element
	rev    *ui.Signal[uint64]
	// landed carries the generation of the build that last made it, so the
	// Watch made beside the Dynamic reports its events once the build is
	// done rather than during it.
	landed   *ui.Signal[uint64]
	dockSize ui.Reader[ui.Size]
	dockBox  ui.Size
	changed  bool

	// What this build built and chose, and what the build before left, for
	// the lifecycle events fired after the build.
	track       *dockTrack
	built       map[string]DockTab
	selectedNow map[string]dockSelection
	events      dockEvents

	// Requests the next build satisfies: the tab to take the focus and the
	// one to scroll into view, by host key. The key names a floating panel
	// by ID, since raising one reorders Floating and moves its address.
	focus  map[string]int
	scroll map[string]int

	// Split sizes, kept across builds so a drag survives them.
	splits map[*DockNode]*ui.Signal[float32]

	// Open overflow menus and the drag-over decorations, kept across builds
	// so a pointer or a drag that changes them does not remake the dock.
	menus       map[string]*ui.Signal[bool]
	bodies      map[string]*dockOverState
	strips      map[string]*dockStripOverState
	borderOvers map[string]*dockOverState
	emptyOver   *dockOverState

	// Auto-hide borders' hover state, shared by the rail and an overlay
	// panel, and the generation of the last leave.
	borderHovered map[string]bool
	borderLeaves  map[string]uint64

	// Border depths as their dividers drag them, and stacked groups' shares,
	// bound by the splits they size, by edge and group key.
	borderSizes map[string]*ui.Signal[float32]
	groupShares map[string]*ui.Signal[float32]

	// Floating panels' position, size and stacking, bound by their styles so
	// a move or a resize repaints them without a rebuild.
	floatStates map[string]*dockFloatSignals

	// Drag bookkeeping: the drag running, the one whose end awaits the drop,
	// and the identities the drop took.
	dragSession *dockDragSession
	endingDrag  *dockDragSession
	dragDropped map[string]bool

	// The host a press or a chosen tab made active, by key, and the hosts it
	// was before, newest last. The build resolves the first of them that
	// still takes the active place, so closing a tool window falls back to
	// the group the pointer was in before it.
	active    string
	history   []string
	activeSel dockSelection
	activeOut *DockActive

	// Tab bodies kept across builds, by dockBodyKeyFor: each one is made in
	// the persistent parking layer under its own row owner, and moved to
	// its host's body slot with ReparentTo while the tab stays mounted.
	panels      map[string]ui.Element
	mountedTabs map[string]DockTab
	bodyGen     map[string]uint64
	specs       map[string]dockBodySpec
	slots       map[string]ui.Element
	liveBodies  *ui.Signal[[]dockLiveBody]
	parking     ui.Element
	chrome      ui.Element
	want        map[string]dockBodyWant
	wantSeen    map[string]bool
	wantOrder   []string

	// Focused chrome controls from the build before, so a rebuild can put
	// the focus back on the control that took it; tabEls maps a host's
	// model index to its tab in this build.
	focusEls   []dockFocusEl
	prevFocus  []dockFocusEl
	focusSaved dockFocusEl
	hasSaved   bool
	focusTaken bool
	tabEls     map[string][]ui.Element

	gen   uint64
	fired uint64
}

// dockFocusEl is one focusable chrome element of a build. hostKey and
// model name the tab it is, for a tab or its close button, so a closed
// tab hands the focus to its neighbour.
type dockFocusEl struct {
	key     string
	el      ui.Element
	hostKey string
	model   int
}

// dockOverState is a drop host's decoration: whether a dragged tab is over
// it, and the zone of its body it would take.
type dockOverState struct {
	over *ui.Signal[bool]
	zone *ui.Signal[dockZone]
}

// dockStripOverState is a tab strip's insertion decoration: whether a
// dragged tab is over it, and the x of the place it would take.
type dockStripOverState struct {
	over *ui.Signal[bool]
	at   *ui.Signal[float32]
}

// dockFloatSignals are a floating panel's bounds and stacking as its
// styles bind them.
type dockFloatSignals struct {
	x, y, w, h *ui.Signal[float32]
	z          *ui.Signal[int]
}

// frame draws the borders, the split tree and, when a tabset is maximized,
// only that tabset.
func (s *dockRenderState) frame() {
	build := func() {
		ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip)).Children(func() {
			s.tree()
			for i := range s.layout.Borders {
				b := &s.layout.Borders[i]
				if b.Overlay {
					s.borderPanel(b)
				}
			}
		})
	}
	// Each edge wraps what the edges before it drew. The last wrappers lie
	// outermost and so take the full span: the sides by default, or the bars
	// when the layout asks for them.
	if s.edgeAlign() == DockEdgeAlignBar {
		build = s.edge(DockLeft, s.borderAt(DockLeft), build)
		build = s.edge(DockRight, s.borderAt(DockRight), build)
		build = s.edge(DockTop, s.borderAt(DockTop), build)
		build = s.edge(DockBottom, s.borderAt(DockBottom), build)
	} else {
		build = s.edge(DockTop, s.borderAt(DockTop), build)
		build = s.edge(DockBottom, s.borderAt(DockBottom), build)
		build = s.edge(DockLeft, s.borderAt(DockLeft), build)
		build = s.edge(DockRight, s.borderAt(DockRight), build)
	}
	build()
}

// edgeAlign resolves the layout's alignment against the dock's current box,
// which build reads so an auto layout turns with the window instead of
// waiting for another change.
func (s *dockRenderState) edgeAlign() DockEdgeAlign {
	switch s.layout.EdgeAlign {
	case DockEdgeAlignBar:
		return DockEdgeAlignBar
	case DockEdgeAlignAuto:
		if size := s.dockBox; size.Width >= size.Height {
			return DockEdgeAlignSide
		}
		return DockEdgeAlignBar
	default:
		return DockEdgeAlignSide
	}
}

// borderAt returns the border on edge, or nil.
func (s *dockRenderState) borderAt(edge DockEdge) *DockBorder {
	for i := range s.layout.Borders {
		if s.layout.Borders[i].Edge == edge {
			return &s.layout.Borders[i]
		}
	}
	return nil
}

// tree draws the split tree, or the maximized tabset alone.
func (s *dockRenderState) tree() {
	if s.layout.Maximized != "" {
		if h, ok := dockMaxHost(s.layout, s.layout.Maximized); ok {
			if h.kind == dockHostNode {
				s.tabset(h.node)
				return
			}
			s.maximizedHost(h)
			return
		}
	}
	if s.layout.Root == nil {
		s.emptyRoot()
		return
	}
	s.node(s.layout.Root)
}

// node draws a split or a tabset.
func (s *dockRenderState) node(n *DockNode) {
	if n == nil {
		return
	}
	if n.Type == DockSplitNode {
		s.split(n)
		return
	}
	s.tabset(n)
}

func (s *dockRenderState) split(n *DockNode) {
	if s.props.Locked {
		s.splitLocked(n)
		return
	}
	first := func() { s.node(n.First) }
	second := func() { s.node(n.Second) }
	fixed := n.SplitUnit == DockSplitFirst || n.SplitUnit == DockSplitSecond
	size := s.splitSize(n)
	var sp *ui.SplitElement
	switch {
	case n.Vertical && !fixed:
		sp = ui.SplitVerticalPercent(size, first, second)
	case n.Vertical:
		sp = ui.SplitVertical(size, first, second)
	case !fixed:
		sp = ui.SplitPercent(size, first, second)
	default:
		sp = ui.Split(size, first, second)
	}
	if n.SplitUnit == DockSplitSecond {
		sp = sp.Second()
	}
	if l := n.Limits; l != (DockLimits{}) {
		sp = sp.Limits(ui.SplitLimits{
			FirstMin: l.FirstMin, FirstMax: l.FirstMax,
			SecondMin: l.SecondMin, SecondMax: l.SecondMax,
		})
	}
	reset := float32(50)
	if fixed {
		reset = DockSplitFixedSize
	}
	sp.Reset(reset)
	sp.Style(style.Width(style.Fill), style.Height(style.Fill))
}

// splitLocked lays a split's panes out at their stored sizes without the
// divider, since a locked layout must not be resized. The ratio stays
// proportional and the panes scale with the room.
func (s *dockRenderState) splitLocked(n *DockNode) {
	if n.Vertical {
		col := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch))
		col.Children(func() {
			s.lockedPane(n, true, true)
			s.lockedPane(n, false, true)
		})
		return
	}
	row := ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch))
	row.Children(func() {
		s.lockedPane(n, true, false)
		s.lockedPane(n, false, false)
	})
}

func (s *dockRenderState) lockedPane(n *DockNode, first, vertical bool) {
	e := ui.Column()
	percent := n.SplitUnit != DockSplitFirst && n.SplitUnit != DockSplitSecond
	fixed := first && n.SplitUnit == DockSplitFirst ||
		!first && n.SplitUnit == DockSplitSecond
	switch {
	case fixed && vertical:
		e.Style(style.Height(style.Px(n.Ratio)), style.Width(style.Fill))
	case fixed:
		e.Style(style.Width(style.Px(n.Ratio)), style.Height(style.Fill))
	case first && percent && vertical:
		e.Style(style.Height(style.Percent(n.Ratio)), style.Width(style.Fill))
	case first && percent:
		e.Style(style.Width(style.Percent(n.Ratio)), style.Height(style.Fill))
	case vertical:
		e.Style(style.Grow(1), style.Width(style.Fill))
	default:
		e.Style(style.Grow(1), style.Height(style.Fill))
	}
	if lim := n.Limits; lim != (DockLimits{}) {
		minV, maxV := lim.SecondMin, lim.SecondMax
		if first {
			minV, maxV = lim.FirstMin, lim.FirstMax
		}
		if vertical {
			if minV > 0 {
				e.Style(style.MinHeight(minV))
			}
			if maxV > 0 {
				e.Style(style.MaxHeight(maxV))
			}
		} else {
			if minV > 0 {
				e.Style(style.MinWidth(minV))
			}
			if maxV > 0 {
				e.Style(style.MaxWidth(maxV))
			}
		}
	}
	e.Children(func() {
		if first {
			s.node(n.First)
			return
		}
		s.node(n.Second)
	})
}

// dockBodyKey keys a tab body by its tab, so a tab keeps its content state
// when its place in the strip changes.
func dockBodyKey(t DockTab, i int) any {
	if t.ID != "" {
		return t.ID
	}
	return i
}

// dockNodeKey keys a tabset's column by its ID, or by the node when it has
// none, so the column survives a reload of the same IDs.
func dockNodeKey(n *DockNode) any {
	if n.ID != "" {
		return n.ID
	}
	return n
}
