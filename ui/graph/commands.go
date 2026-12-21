package graph

import (
	"maps"
	"slices"
)

// Command is one reversible change to a graph. Apply performs it, Revert undoes
// it, and Merge folds a following command of the same gesture into this one so
// a drag or a continuous adjustment is one history step. A command that cannot
// merge returns false.
type Command interface {
	Label() string
	Apply(*Graph) error
	Revert(*Graph)
	Merge(next Command) bool
}

// NodeState is the mutable part of a node apart from its ports. Property
// commands carry a before and after state, so undo restores every field.
type NodeState struct {
	Title     string
	Position  Point
	Size      Size
	Z         int
	Collapsed bool
	Disabled  bool
	Bypassed  bool
	Group     GroupID
	Data      map[string]any
}

// StateOf reads a node's state.
func StateOf(n *Node) NodeState {
	if n == nil {
		return NodeState{}
	}
	return NodeState{
		Title: n.Title, Position: n.Position, Size: n.Size, Z: n.Z,
		Collapsed: n.Collapsed, Disabled: n.Disabled, Bypassed: n.Bypassed,
		Group: n.Group, Data: cloneMap(n.Data),
	}
}

// ApplyNodeState writes a state to a node.
func ApplyNodeState(n *Node, s NodeState) {
	if n == nil {
		return
	}
	n.Title, n.Position, n.Size, n.Z = s.Title, s.Position, s.Size, s.Z
	n.Collapsed, n.Disabled, n.Bypassed = s.Collapsed, s.Disabled, s.Bypassed
	n.Group = s.Group
	n.Data = cloneMap(s.Data)
}

func captureNode(g *Graph, id NodeID) (*Node, []*Port) {
	n := g.Node(id)
	if n == nil {
		return nil, nil
	}
	cp := cloneNode(n)
	cp.Ports = nil
	ports := make([]*Port, 0, len(n.Ports))
	for _, pid := range n.Ports {
		if p := g.Port(pid); p != nil {
			ports = append(ports, clonePort(p))
		}
	}
	return cp, ports
}

func restoreNode(g *Graph, n *Node, ports []*Port) error {
	cp := cloneNode(n)
	cp.Ports = nil
	if err := g.InsertNode(cp); err != nil {
		return err
	}
	for _, p := range ports {
		if err := g.InsertPort(clonePort(p)); err != nil {
			return err
		}
	}
	return nil
}

// AddNodeCommand adds a captured node with its ports and data.
type AddNodeCommand struct {
	Name  string
	Node  *Node
	Ports []*Port
}

// NewAddNode captures a node that already exists in g; applying the command
// re-adds it after an undo.
func NewAddNode(g *Graph, id NodeID) *AddNodeCommand {
	n, ports := captureNode(g, id)
	return &AddNodeCommand{Name: "Add node", Node: n, Ports: ports}
}

func (c *AddNodeCommand) Label() string { return labelOr(c.Name, "Add node") }

func (c *AddNodeCommand) Apply(g *Graph) error {
	if c.Node == nil {
		return ErrNoNode
	}
	return restoreNode(g, c.Node, c.Ports)
}

func (c *AddNodeCommand) Revert(g *Graph) {
	if c.Node != nil {
		g.RemoveNodes([]NodeID{c.Node.ID})
	}
}

func (c *AddNodeCommand) Merge(Command) bool { return false }

// RemoveNodesCommand removes nodes with their ports and every attached edge,
// and puts the exact entities back on undo.
type RemoveNodesCommand struct {
	Name    string
	Nodes   []*Node
	Ports   []*Port
	Edges   []*Edge
	Bundles []*Bundle
}

// NewRemoveNodes captures nodes, their ports, and every edge attached to them.
func NewRemoveNodes(g *Graph, ids []NodeID) *RemoveNodesCommand {
	c := &RemoveNodesCommand{Name: "Delete"}
	seenNode := map[NodeID]bool{}
	seenPort := map[PortID]bool{}
	seenEdge := map[EdgeID]bool{}
	for _, id := range ids {
		n := g.Node(id)
		if n == nil || seenNode[id] {
			continue
		}
		seenNode[id] = true
		cp, ps := captureNode(g, id)
		c.Nodes = append(c.Nodes, cp)
		for _, p := range ps {
			c.Ports = append(c.Ports, p)
			seenPort[p.ID] = true
		}
		for _, eid := range g.nodeEdges[id] {
			if seenEdge[eid] {
				continue
			}
			if e := g.Edge(eid); e != nil {
				seenEdge[eid] = true
				c.Edges = append(c.Edges, cloneEdge(e))
			}
		}
	}
	slices.SortFunc(c.Edges, func(a, b *Edge) int { return cmpID(a.ID, b.ID) })
	edgeIDs := make([]EdgeID, 0, len(c.Edges))
	for _, e := range c.Edges {
		edgeIDs = append(edgeIDs, e.ID)
	}
	c.Bundles = captureEdgeBundles(g, edgeIDs)
	return c
}

func (c *RemoveNodesCommand) Label() string { return labelOr(c.Name, "Delete") }

func (c *RemoveNodesCommand) Apply(g *Graph) error {
	ids := make([]NodeID, 0, len(c.Nodes))
	for _, n := range c.Nodes {
		ids = append(ids, n.ID)
	}
	g.RemoveNodes(ids)
	return nil
}

func (c *RemoveNodesCommand) Revert(g *Graph) {
	for _, n := range c.Nodes {
		var ports []*Port
		for _, p := range c.Ports {
			if p.Node == n.ID {
				ports = append(ports, p)
			}
		}
		_ = restoreNode(g, n, ports)
	}
	for _, e := range c.Edges {
		_ = g.InsertEdge(e)
	}
	restoreEdgeBundles(g, c.Bundles)
}

func (c *RemoveNodesCommand) Merge(Command) bool { return false }

// MoveNodesCommand moves nodes. A gesture key lets consecutive updates from one
// pointer drag merge into the first command, whose Before stays the drag's
// start. Membership and frame side effects are optional: a drag decides them
// only at release, and keeping them on this command makes the whole gesture
// one undo step.
type MoveNodesCommand struct {
	Name    string
	Gesture string
	Before  map[NodeID]Point
	After   map[NodeID]Point

	// GroupsBefore and GroupsAfter change node membership with the move.
	GroupsBefore map[NodeID]GroupID
	GroupsAfter  map[NodeID]GroupID
	// FramesBefore and FramesAfter change group frames that accompany the
	// move, such as growing a frame around the nodes at the end of a drag.
	FramesBefore map[GroupID]GroupState
	FramesAfter  map[GroupID]GroupState
}

func NewMoveNodes(before, after map[NodeID]Point, gesture string) *MoveNodesCommand {
	return &MoveNodesCommand{Name: "Move", Gesture: gesture, Before: maps.Clone(before), After: maps.Clone(after)}
}

func (c *MoveNodesCommand) Label() string { return labelOr(c.Name, "Move") }

func (c *MoveNodesCommand) Apply(g *Graph) error {
	applyNodeGroups(g, c.GroupsAfter)
	g.MoveNodes(c.After)
	applyGroupStates(g, c.FramesAfter)
	return nil
}

func (c *MoveNodesCommand) Revert(g *Graph) {
	applyGroupStates(g, c.FramesBefore)
	g.MoveNodes(c.Before)
	applyNodeGroups(g, c.GroupsBefore)
}

func (c *MoveNodesCommand) Merge(next Command) bool {
	n, ok := next.(*MoveNodesCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture || !sameKeys(c.After, n.After) {
		return false
	}
	if c.Name == "" {
		c.Name = n.Name
	}
	maps.Copy(c.After, n.After)
	// A release frame may be the first to carry membership or frames; the
	// before side then still describes the gesture's start.
	c.GroupsBefore, c.GroupsAfter = mergeNodeGroups(c.GroupsBefore, c.GroupsAfter, n)
	c.FramesBefore, c.FramesAfter = mergeGroupFrames(c.FramesBefore, c.FramesAfter, n)
	return true
}

// mergeNodeGroups folds a move's membership side effects into the gesture.
func mergeNodeGroups(before, after map[NodeID]GroupID, next *MoveNodesCommand) (map[NodeID]GroupID, map[NodeID]GroupID) {
	if len(next.GroupsAfter) == 0 {
		return before, after
	}
	if before == nil {
		before = maps.Clone(next.GroupsBefore)
	}
	if after == nil {
		after = make(map[NodeID]GroupID, len(next.GroupsAfter))
	}
	maps.Copy(after, next.GroupsAfter)
	return before, after
}

// mergeGroupFrames folds a move's group frame side effects into the gesture.
func mergeGroupFrames(before, after map[GroupID]GroupState, next *MoveNodesCommand) (map[GroupID]GroupState, map[GroupID]GroupState) {
	if len(next.FramesAfter) == 0 {
		return before, after
	}
	if before == nil {
		before = cloneStateMap(next.FramesBefore, copyGroupState)
	}
	if after == nil {
		after = make(map[GroupID]GroupState, len(next.FramesAfter))
	}
	maps.Copy(after, next.FramesAfter)
	return before, after
}

// applyNodeGroups writes membership changes through SetNodeGroup.
func applyNodeGroups(g *Graph, groups map[NodeID]GroupID) {
	applyStates(g, groups, func(g *Graph, id NodeID, gr GroupID) {
		g.SetNodeGroup(id, gr)
	})
}

// applyGroupStates writes group states through ApplyGroupState.
func applyGroupStates(g *Graph, states map[GroupID]GroupState) {
	applyStates(g, states, func(g *Graph, id GroupID, s GroupState) {
		if gr := g.Group(id); gr != nil {
			ApplyGroupState(gr, s)
		}
	})
}

// applyStates writes one side of a state command and advances the revision.
func applyStates[K comparable, S any](g *Graph, m map[K]S, write func(*Graph, K, S)) {
	if len(m) == 0 {
		return
	}
	for id, s := range m {
		write(g, id, s)
	}
	g.touch()
}

// mergeStates folds next into the previous before/after command when both name
// the same gesture and the same entity set.
func mergeStates[K comparable, S any](
	name *string, gesture string, after map[K]S,
	nextName, nextGesture string, nextAfter map[K]S, cloneS func(S) S,
) bool {
	if nextGesture == "" || nextGesture != gesture || !sameKeys(after, nextAfter) {
		return false
	}
	if *name == "" {
		*name = nextName
	}
	for id, s := range nextAfter {
		after[id] = cloneS(s)
	}
	return true
}

func cloneStateMap[K comparable, S any](in map[K]S, cloneS func(S) S) map[K]S {
	out := make(map[K]S, len(in))
	for id, s := range in {
		out[id] = cloneS(s)
	}
	return out
}

// SetNodeStatesCommand changes node properties. A gesture key merges repeated
// edits of the same nodes, such as a resize or a parameter slider. FramesBefore
// and FramesAfter optionally change group frames with the states, so a resize
// that grows its group is one history step.
type SetNodeStatesCommand struct {
	Name    string
	Gesture string
	Before  map[NodeID]NodeState
	After   map[NodeID]NodeState

	FramesBefore map[GroupID]GroupState
	FramesAfter  map[GroupID]GroupState
}

func NewSetNodeStates(before, after map[NodeID]NodeState, gesture, name string) *SetNodeStatesCommand {
	return &SetNodeStatesCommand{
		Name: name, Gesture: gesture,
		Before: cloneStateMap(before, cloneNodeState),
		After:  cloneStateMap(after, cloneNodeState),
	}
}

func (c *SetNodeStatesCommand) Label() string { return labelOr(c.Name, "Change") }

func (c *SetNodeStatesCommand) Apply(g *Graph) error {
	applyGroupStates(g, c.FramesAfter)
	applyStates(g, c.After, func(g *Graph, id NodeID, s NodeState) {
		if n := g.Node(id); n != nil {
			if n.Group != s.Group {
				g.SetNodeGroup(id, s.Group)
			}
			ApplyNodeState(n, s)
		}
	})
	return nil
}

func (c *SetNodeStatesCommand) Revert(g *Graph) {
	applyGroupStates(g, c.FramesBefore)
	applyStates(g, c.Before, func(g *Graph, id NodeID, s NodeState) {
		if n := g.Node(id); n != nil {
			if n.Group != s.Group {
				g.SetNodeGroup(id, s.Group)
			}
			ApplyNodeState(n, s)
		}
	})
}

func (c *SetNodeStatesCommand) Merge(next Command) bool {
	n, ok := next.(*SetNodeStatesCommand)
	if !ok || !mergeStates(&c.Name, c.Gesture, c.After, n.Name, n.Gesture, n.After, cloneNodeState) {
		return false
	}
	// A release frame may be the first to carry frames; the before side then
	// still describes the gesture's start.
	if len(n.FramesAfter) > 0 {
		if c.FramesBefore == nil {
			c.FramesBefore = cloneStateMap(n.FramesBefore, copyGroupState)
		}
		if c.FramesAfter == nil {
			c.FramesAfter = make(map[GroupID]GroupState, len(n.FramesAfter))
		}
		maps.Copy(c.FramesAfter, n.FramesAfter)
	}
	return true
}

func cloneNodeState(s NodeState) NodeState {
	s.Data = cloneMap(s.Data)
	return s
}

// GroupState is the mutable part of a group apart from its members. A command
// carries both sides, so undo restores the frame, title and palette key
// together.
type GroupState struct {
	Title     string
	Rect      Rect
	Color     string
	Collapsed bool
}

// StateOfGroup reads a group's state.
func StateOfGroup(gr *Group) GroupState {
	if gr == nil {
		return GroupState{}
	}
	return GroupState{Title: gr.Title, Rect: gr.Rect, Color: gr.Color, Collapsed: gr.Collapsed}
}

// ApplyGroupState writes a state to a group.
func ApplyGroupState(gr *Group, s GroupState) {
	if gr == nil {
		return
	}
	gr.Title, gr.Rect, gr.Color, gr.Collapsed = s.Title, s.Rect, s.Color, s.Collapsed
}

var copyGroupState = func(s GroupState) GroupState { return s }

// SetGroupStatesCommand changes group frames, labels or palette keys. A
// gesture key merges repeated edits of the same groups, so a resize drag is
// one history step.
type SetGroupStatesCommand struct {
	Name    string
	Gesture string
	Before  map[GroupID]GroupState
	After   map[GroupID]GroupState
}

func NewSetGroupStates(before, after map[GroupID]GroupState, gesture, name string) *SetGroupStatesCommand {
	return &SetGroupStatesCommand{
		Name: name, Gesture: gesture,
		Before: cloneStateMap(before, copyGroupState),
		After:  cloneStateMap(after, copyGroupState),
	}
}

func (c *SetGroupStatesCommand) Label() string { return labelOr(c.Name, "Change group") }

func (c *SetGroupStatesCommand) Apply(g *Graph) error {
	applyGroupStates(g, c.After)
	return nil
}

func (c *SetGroupStatesCommand) Revert(g *Graph) {
	applyGroupStates(g, c.Before)
}

func (c *SetGroupStatesCommand) Merge(next Command) bool {
	n, ok := next.(*SetGroupStatesCommand)
	return ok && mergeStates(&c.Name, c.Gesture, c.After, n.Name, n.Gesture, n.After, copyGroupState)
}

// SetNodeDataCommand replaces one node's Data. A gesture key merges repeated
// edits of the same node, such as a parameter drag, into one history step.
type SetNodeDataCommand struct {
	Name    string
	Gesture string
	ID      NodeID
	Before  map[string]any
	After   map[string]any
}

// NewSetNodeData captures the node's current Data and returns a command that
// replaces it with after. It returns nil when the node is missing.
func NewSetNodeData(g *Graph, id NodeID, after map[string]any, gesture, name string) *SetNodeDataCommand {
	n := g.Node(id)
	if g == nil || n == nil {
		return nil
	}
	return &SetNodeDataCommand{
		Name: name, Gesture: gesture, ID: id,
		Before: cloneMap(n.Data), After: cloneMap(after),
	}
}

func (c *SetNodeDataCommand) Label() string { return labelOr(c.Name, "Change") }

func (c *SetNodeDataCommand) Apply(g *Graph) error {
	if n := g.Node(c.ID); n != nil {
		n.Data = cloneMap(c.After)
	}
	g.touch()
	return nil
}

func (c *SetNodeDataCommand) Revert(g *Graph) {
	if n := g.Node(c.ID); n != nil {
		n.Data = cloneMap(c.Before)
	}
	g.touch()
}

func (c *SetNodeDataCommand) Merge(next Command) bool {
	n, ok := next.(*SetNodeDataCommand)
	if !ok || n.ID != c.ID || n.Gesture == "" || n.Gesture != c.Gesture {
		return false
	}
	if c.Name == "" {
		c.Name = n.Name
	}
	c.After = cloneMap(n.After)
	return true
}

// captureEdgeBundles records the ties that hold any of edgeIDs, so an edge
// removal can put its membership back on undo.
func captureEdgeBundles(g *Graph, edgeIDs []EdgeID) []*Bundle {
	seen := map[BundleID]bool{}
	var out []*Bundle
	for _, id := range edgeIDs {
		for _, b := range g.BundlesOfEdge(id) {
			if b == nil || seen[b.ID] {
				continue
			}
			seen[b.ID] = true
			cp := *b
			cp.Edges = slices.Clone(b.Edges)
			out = append(out, &cp)
		}
	}
	return out
}

// restoreEdgeBundles puts captured ties back and rebuilds the edge-to-bundle
// index.
func restoreEdgeBundles(g *Graph, bundles []*Bundle) {
	if len(bundles) == 0 {
		return
	}
	for _, b := range bundles {
		cp := *b
		cp.Edges = slices.Clone(b.Edges)
		g.bundles.set(cp.ID, &cp)
	}
	g.reindexBundles()
	g.touch()
}

// AddEdgeCommand adds one connection.
type AddEdgeCommand struct {
	Name string
	Edge *Edge
}

func NewAddEdge(e *Edge) *AddEdgeCommand {
	if e == nil {
		return &AddEdgeCommand{Name: "Connect"}
	}
	return &AddEdgeCommand{Name: "Connect", Edge: cloneEdge(e)}
}

func (c *AddEdgeCommand) Label() string { return labelOr(c.Name, "Connect") }
func (c *AddEdgeCommand) Apply(g *Graph) error {
	if c.Edge == nil {
		return ErrNoEdge
	}
	return g.InsertEdge(c.Edge)
}
func (c *AddEdgeCommand) Revert(g *Graph) {
	if c.Edge != nil {
		g.RemoveEdge(c.Edge.ID)
	}
}
func (c *AddEdgeCommand) Merge(Command) bool { return false }

// RemoveEdgesCommand removes edges and restores them on undo.
type RemoveEdgesCommand struct {
	Name    string
	Edges   []*Edge
	Bundles []*Bundle
}

func NewRemoveEdges(g *Graph, ids []EdgeID) *RemoveEdgesCommand {
	c := &RemoveEdgesCommand{Name: "Disconnect"}
	seen := map[EdgeID]bool{}
	kept := make([]EdgeID, 0, len(ids))
	for _, id := range ids {
		e := g.Edge(id)
		if e == nil || seen[id] {
			continue
		}
		seen[id] = true
		c.Edges = append(c.Edges, cloneEdge(e))
		kept = append(kept, id)
	}
	c.Bundles = captureEdgeBundles(g, kept)
	return c
}

func (c *RemoveEdgesCommand) Label() string { return labelOr(c.Name, "Disconnect") }
func (c *RemoveEdgesCommand) Apply(g *Graph) error {
	for _, e := range c.Edges {
		g.RemoveEdge(e.ID)
	}
	return nil
}
func (c *RemoveEdgesCommand) Revert(g *Graph) {
	for _, e := range c.Edges {
		_ = g.InsertEdge(e)
	}
	restoreEdgeBundles(g, c.Bundles)
}
func (c *RemoveEdgesCommand) Merge(Command) bool { return false }

// SetEdgePointsCommand replaces an edge's waypoints. A gesture key lets a
// pointer drag merge its updates into one history step.
type SetEdgePointsCommand struct {
	Name    string
	Gesture string
	Edge    EdgeID
	Before  []Point
	After   []Point
}

// NewSetEdgePoints captures an edge's waypoints and returns a command that
// replaces them with after. It returns nil when the edge is missing.
func NewSetEdgePoints(g *Graph, id EdgeID, after []Point, gesture, name string) *SetEdgePointsCommand {
	e := g.Edge(id)
	if e == nil {
		return nil
	}
	return &SetEdgePointsCommand{
		Name: name, Gesture: gesture, Edge: id,
		Before: slices.Clone(e.Points), After: slices.Clone(after),
	}
}

func (c *SetEdgePointsCommand) Label() string { return labelOr(c.Name, "Move point") }

func (c *SetEdgePointsCommand) Apply(g *Graph) error {
	if e := g.Edge(c.Edge); e != nil {
		e.Points = slices.Clone(c.After)
		g.touch()
	}
	return nil
}

func (c *SetEdgePointsCommand) Revert(g *Graph) {
	if e := g.Edge(c.Edge); e != nil {
		e.Points = slices.Clone(c.Before)
		g.touch()
	}
}

func (c *SetEdgePointsCommand) Merge(next Command) bool {
	n, ok := next.(*SetEdgePointsCommand)
	if !ok || n.Edge != c.Edge || n.Gesture == "" || n.Gesture != c.Gesture {
		return false
	}
	if c.Name == "" {
		c.Name = n.Name
	}
	c.After = slices.Clone(n.After)
	return true
}

// AnnotationState is the mutable part of a note. A command carries both sides,
// so undo restores text, frame and palette key together.
type AnnotationState struct {
	Text   string
	Rect   Rect
	Color  string
	Anchor NodeID
}

// StateOfAnnotation reads a note's state.
func StateOfAnnotation(a *Annotation) AnnotationState {
	if a == nil {
		return AnnotationState{}
	}
	return AnnotationState{Text: a.Text, Rect: a.Rect, Color: a.Color, Anchor: a.Anchor}
}

// ApplyAnnotationState writes a state to a note.
func ApplyAnnotationState(a *Annotation, s AnnotationState) {
	if a == nil {
		return
	}
	a.Text, a.Rect, a.Color, a.Anchor = s.Text, s.Rect, s.Color, s.Anchor
}

// SetAnnotationStatesCommand changes note text, frames or palette keys. A
// gesture key merges repeated edits of the same notes, so a resize drag is one
// history step.
type SetAnnotationStatesCommand struct {
	Name    string
	Gesture string
	Before  map[AnnotationID]AnnotationState
	After   map[AnnotationID]AnnotationState
}

var copyAnnotationState = func(s AnnotationState) AnnotationState { return s }

// NewSetAnnotationStates captures before and applies after, one map per side.
func NewSetAnnotationStates(before, after map[AnnotationID]AnnotationState, gesture, name string) *SetAnnotationStatesCommand {
	return &SetAnnotationStatesCommand{
		Name: name, Gesture: gesture,
		Before: cloneStateMap(before, copyAnnotationState),
		After:  cloneStateMap(after, copyAnnotationState),
	}
}

func (c *SetAnnotationStatesCommand) Label() string { return labelOr(c.Name, "Change note") }

func (c *SetAnnotationStatesCommand) Apply(g *Graph) error {
	applyStates(g, c.After, func(g *Graph, id AnnotationID, s AnnotationState) {
		if a := g.Annotation(id); a != nil {
			ApplyAnnotationState(a, s)
		}
	})
	return nil
}

func (c *SetAnnotationStatesCommand) Revert(g *Graph) {
	applyStates(g, c.Before, func(g *Graph, id AnnotationID, s AnnotationState) {
		if a := g.Annotation(id); a != nil {
			ApplyAnnotationState(a, s)
		}
	})
}

func (c *SetAnnotationStatesCommand) Merge(next Command) bool {
	n, ok := next.(*SetAnnotationStatesCommand)
	return ok && mergeStates(&c.Name, c.Gesture, c.After, n.Name, n.Gesture, n.After, copyAnnotationState)
}

// BundlesCommand replaces the graph's bundle set. A bundle carries no geometry
// of its own, so one whole-set snapshot keeps tie, retie, drag and untie on a
// single undo path. A non-empty gesture lets a pointer drag merge its updates.
type BundlesCommand struct {
	Name    string
	Gesture string
	Before  map[BundleID]*Bundle
	After   map[BundleID]*Bundle
	// Created is the tie a bundling command adds, or zero for a command that
	// only moves or removes ties. A selection can name it without guessing.
	Created BundleID
}

func cloneBundles(in map[BundleID]*Bundle) map[BundleID]*Bundle {
	out := make(map[BundleID]*Bundle, len(in))
	for id, b := range in {
		if b == nil {
			continue
		}
		cp := *b
		cp.Edges = slices.Clone(b.Edges)
		out[id] = &cp
	}
	return out
}

// NewBundleEdges ties edges in one new bundle at at. An edge already in
// another tie stays there, so a harness can be cinched at more than one point.
// It returns nil when no edge exists.
func NewBundleEdges(g *Graph, ids []EdgeID, at Point, title, gesture string) *BundlesCommand {
	if g == nil {
		return nil
	}
	seen := make(map[EdgeID]bool, len(ids))
	b := &Bundle{ID: BundleID(g.allocate()), At: at, Title: title}
	for _, id := range ids {
		if g.Edge(id) == nil || seen[id] {
			continue
		}
		seen[id] = true
		b.Edges = append(b.Edges, id)
	}
	if len(b.Edges) == 0 {
		return nil
	}
	slices.Sort(b.Edges)
	before := cloneBundles(currentBundles(g))
	after := cloneBundles(currentBundles(g))
	after[b.ID] = b
	return &BundlesCommand{Name: "Tie", Gesture: gesture, Before: before, After: after, Created: b.ID}
}

// NewUnbundle removes bundles, leaving their edges connected.
func NewUnbundle(g *Graph, ids []BundleID, gesture string) *BundlesCommand {
	if g == nil {
		return nil
	}
	before := cloneBundles(currentBundles(g))
	after := cloneBundles(before)
	changed := false
	for _, id := range ids {
		if after[id] != nil {
			delete(after, id)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return &BundlesCommand{Name: "Untie", Gesture: gesture, Before: before, After: after}
}

// MoveBundleCommand moves one tie's cinch point. Unlike tie or untie it does
// not snapshot the whole bundle set, so a drag stays cheap.
type MoveBundleCommand struct {
	Name    string
	Gesture string
	ID      BundleID
	Before  Point
	After   Point
}

// NewMoveBundle moves a bundle's cinch point.
func NewMoveBundle(g *Graph, id BundleID, at Point, gesture string) *MoveBundleCommand {
	b := g.Bundle(id)
	if b == nil {
		return nil
	}
	return &MoveBundleCommand{Name: "Move tie", Gesture: gesture, ID: id, Before: b.At, After: at}
}

func (c *MoveBundleCommand) Label() string { return labelOr(c.Name, "Move tie") }

func (c *MoveBundleCommand) Apply(g *Graph) error {
	if b := g.Bundle(c.ID); b != nil {
		b.At = c.After
		g.touch()
	}
	return nil
}

func (c *MoveBundleCommand) Revert(g *Graph) {
	if b := g.Bundle(c.ID); b != nil {
		b.At = c.Before
		g.touch()
	}
}

func (c *MoveBundleCommand) Merge(next Command) bool {
	n, ok := next.(*MoveBundleCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture || n.ID != c.ID {
		return false
	}
	if c.Name == "" {
		c.Name = n.Name
	}
	c.After = n.After
	return true
}

func currentBundles(g *Graph) map[BundleID]*Bundle {
	out := make(map[BundleID]*Bundle, g.BundleCount())
	for id, b := range g.Bundles() {
		out[id] = b
	}
	return out
}

func (c *BundlesCommand) Label() string { return labelOr(c.Name, "Tie") }

func (c *BundlesCommand) Apply(g *Graph) error {
	g.ensure()
	g.bundles = store[BundleID, Bundle]{m: cloneBundles(c.After)}
	// The command may run in the same composite as an edge removal, whose
	// snapshot predates the deletion; never keep a tie on a missing wire.
	g.pruneBundles()
	g.reindexBundles()
	g.touch()
	return nil
}

func (c *BundlesCommand) Revert(g *Graph) {
	g.bundles = store[BundleID, Bundle]{m: cloneBundles(c.Before)}
	g.reindexBundles()
	g.touch()
}

func (c *BundlesCommand) Merge(next Command) bool {
	n, ok := next.(*BundlesCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture {
		return false
	}
	if c.Name == "" {
		c.Name = n.Name
	}
	c.After = cloneBundles(n.After)
	return true
}

// GroupNodesCommand creates a group and assigns members.
type GroupNodesCommand struct {
	Name     string
	Group    *Group
	Members  []NodeID
	Previous map[NodeID]GroupID
}

func NewGroupNodes(g *Graph, ids []NodeID, title string, reg *Registry) (*GroupNodesCommand, bool) {
	bounds := Rect{}
	members := make([]NodeID, 0, len(ids))
	prev := map[NodeID]GroupID{}
	for _, id := range ids {
		n := g.Node(id)
		if n == nil {
			continue
		}
		bounds = bounds.Union(g.NodeBounds(n, reg))
		members = append(members, id)
		prev[id] = n.Group
	}
	if len(members) == 0 {
		return nil, false
	}
	bounds = bounds.Inflate(24)
	gr := &Group{ID: GroupID(g.allocate()), Title: title, Rect: bounds}
	return &GroupNodesCommand{Name: "Group", Group: gr, Members: members, Previous: prev}, true
}

// NewEmptyGroupCommand adds an empty group at rect, for a host that draws the
// region itself. Members join later through SetNodeGroups or a drag.
func NewEmptyGroupCommand(g *Graph, rect Rect, title string) *GroupNodesCommand {
	return &GroupNodesCommand{Name: "New group", Group: &Group{ID: GroupID(g.allocate()), Title: title, Rect: rect}}
}

func (c *GroupNodesCommand) Label() string { return labelOr(c.Name, "Group") }
func (c *GroupNodesCommand) Apply(g *Graph) error {
	if c.Group == nil {
		return ErrNoGroup
	}
	cp := *c.Group
	g.ensure()
	if g.Group(cp.ID) != nil {
		return ErrNoGroup
	}
	g.groups.set(cp.ID, &cp)
	for _, id := range c.Members {
		g.SetNodeGroup(id, cp.ID)
	}
	g.touch()
	return nil
}
func (c *GroupNodesCommand) Revert(g *Graph) {
	if c.Group == nil {
		return
	}
	for _, id := range c.Members {
		g.SetNodeGroup(id, c.Previous[id])
	}
	delete(g.groupNodes, c.Group.ID)
	g.groups.del(c.Group.ID)
	g.touch()
}
func (c *GroupNodesCommand) Merge(Command) bool { return false }

// UngroupCommand removes a group and optionally its members' membership.
type UngroupCommand struct {
	Name     string
	Group    *Group
	Members  map[NodeID]GroupID
	DeleteIt bool
}

func NewUngroup(g *Graph, id GroupID) *UngroupCommand {
	gr := g.Group(id)
	if gr == nil {
		return nil
	}
	cp := *gr
	c := &UngroupCommand{Name: "Ungroup", Group: &cp, Members: map[NodeID]GroupID{}, DeleteIt: true}
	for _, nid := range g.Members(id) {
		c.Members[nid] = id
	}
	return c
}

func (c *UngroupCommand) Label() string { return labelOr(c.Name, "Ungroup") }
func (c *UngroupCommand) Apply(g *Graph) error {
	for id := range c.Members {
		g.SetNodeGroup(id, 0)
	}
	if c.DeleteIt && c.Group != nil {
		delete(g.groupNodes, c.Group.ID)
		g.groups.del(c.Group.ID)
	}
	g.touch()
	return nil
}
func (c *UngroupCommand) Revert(g *Graph) {
	if c.Group == nil {
		return
	}
	cp := *c.Group
	g.groups.set(cp.ID, &cp)
	for id, gr := range c.Members {
		g.SetNodeGroup(id, gr)
	}
	g.touch()
}
func (c *UngroupCommand) Merge(Command) bool { return false }

// SetNodeGroupsCommand changes only membership, leaving node geometry, ports
// and edges alone. A group of 0 takes the node out of any group.
type SetNodeGroupsCommand struct {
	Name    string
	Gesture string
	Before  map[NodeID]GroupID
	After   map[NodeID]GroupID
}

func NewSetNodeGroups(before, after map[NodeID]GroupID, gesture, name string) *SetNodeGroupsCommand {
	return &SetNodeGroupsCommand{Name: name, Gesture: gesture, Before: maps.Clone(before), After: maps.Clone(after)}
}

func (c *SetNodeGroupsCommand) Label() string { return labelOr(c.Name, "Group members") }

func (c *SetNodeGroupsCommand) Apply(g *Graph) error {
	for _, gr := range c.After {
		if gr != 0 && g.Group(gr) == nil {
			return ErrNoGroup
		}
	}
	applyStates(g, c.After, func(g *Graph, id NodeID, gr GroupID) {
		g.SetNodeGroup(id, gr)
	})
	return nil
}

func (c *SetNodeGroupsCommand) Revert(g *Graph) {
	applyStates(g, c.Before, func(g *Graph, id NodeID, gr GroupID) {
		g.SetNodeGroup(id, gr)
	})
}

func (c *SetNodeGroupsCommand) Merge(next Command) bool {
	n, ok := next.(*SetNodeGroupsCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture || !sameKeys(c.After, n.After) {
		return false
	}
	if c.Name == "" {
		c.Name = n.Name
	}
	maps.Copy(c.After, n.After)
	return true
}

// AddAnnotationCommand adds an annotation.
type AddAnnotationCommand struct {
	Name       string
	Annotation *Annotation
}

func NewAddAnnotation(g *Graph, a *Annotation) *AddAnnotationCommand {
	if a == nil {
		return nil
	}
	cp := *a
	if cp.ID == 0 {
		cp.ID = AnnotationID(g.allocate())
	}
	return &AddAnnotationCommand{Name: "Add note", Annotation: &cp}
}
func (c *AddAnnotationCommand) Label() string { return labelOr(c.Name, "Add note") }
func (c *AddAnnotationCommand) Apply(g *Graph) error {
	if c.Annotation == nil {
		return ErrNoGraph
	}
	cp := *c.Annotation
	g.ensure()
	g.annotations.set(cp.ID, &cp)
	g.bumpNext(uint64(cp.ID))
	g.touch()
	return nil
}
func (c *AddAnnotationCommand) Revert(g *Graph) {
	if c.Annotation != nil {
		g.RemoveAnnotation(c.Annotation.ID)
	}
}
func (c *AddAnnotationCommand) Merge(Command) bool { return false }

// RemoveAnnotationsCommand removes annotations and restores them on undo.
type RemoveAnnotationsCommand struct {
	Name  string
	Items []*Annotation
}

func NewRemoveAnnotations(g *Graph, ids []AnnotationID) *RemoveAnnotationsCommand {
	c := &RemoveAnnotationsCommand{Name: "Delete notes"}
	for _, id := range ids {
		if a := g.Annotation(id); a != nil {
			cp := *a
			c.Items = append(c.Items, &cp)
		}
	}
	return c
}
func (c *RemoveAnnotationsCommand) Label() string { return labelOr(c.Name, "Delete notes") }
func (c *RemoveAnnotationsCommand) Apply(g *Graph) error {
	for _, a := range c.Items {
		g.RemoveAnnotation(a.ID)
	}
	return nil
}
func (c *RemoveAnnotationsCommand) Revert(g *Graph) {
	for _, a := range c.Items {
		cp := *a
		g.ensure()
		g.annotations.set(cp.ID, &cp)
		g.bumpNext(uint64(cp.ID))
		g.touch()
	}
}
func (c *RemoveAnnotationsCommand) Merge(Command) bool { return false }

// CompositeCommand applies commands in order and reverts them in reverse. It
// is used when one user action needs two model changes, such as reconnecting
// an edge by removing and adding it.
type CompositeCommand struct {
	Name     string
	Commands []Command
}

func (c *CompositeCommand) Label() string { return labelOr(c.Name, "Change") }
func (c *CompositeCommand) Apply(g *Graph) error {
	for i, cmd := range c.Commands {
		if err := cmd.Apply(g); err != nil {
			for j := i - 1; j >= 0; j-- {
				c.Commands[j].Revert(g)
			}
			return err
		}
	}
	return nil
}
func (c *CompositeCommand) Revert(g *Graph) {
	for i := len(c.Commands) - 1; i >= 0; i-- {
		c.Commands[i].Revert(g)
	}
}
func (c *CompositeCommand) Merge(Command) bool { return false }

// SnapshotCommand is the correctness fallback: it captures the whole graph
// before and after a complex change. Collapse and expand use it, where the
// set of moved entities is not worth a hand-written inverse.
type SnapshotCommand struct {
	Name   string
	Before *Graph
	After  *Graph
}

func NewSnapshot(name string, before, after *Graph) *SnapshotCommand {
	return &SnapshotCommand{Name: name, Before: before.Clone(), After: after.Clone()}
}
func (c *SnapshotCommand) Label() string { return labelOr(c.Name, "Change") }
func (c *SnapshotCommand) Apply(g *Graph) error {
	if c.After == nil {
		return ErrNoGraph
	}
	g.assign(c.After)
	return nil
}
func (c *SnapshotCommand) Revert(g *Graph) {
	if c.Before != nil {
		g.assign(c.Before)
	}
}
func (c *SnapshotCommand) Merge(Command) bool { return false }

func labelOr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// sameKeys reports whether two maps have exactly the same key set.
func sameKeys[K comparable, V any](a, b map[K]V) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if _, ok := b[k]; !ok {
			return false
		}
	}
	return true
}

// sortedNodeIDs and sortedPortIDs are helpers for deterministic commands and
// tests.
func sortedNodeIDs(m map[NodeID]bool) []NodeID {
	out := make([]NodeID, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

func sortedPortIDs(m map[PortID]bool) []PortID {
	out := make([]PortID, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// ConnectCommand validates and adds one edge. It is used when the endpoints
// are known but no edge object exists yet, as on a link drop.
type ConnectCommand struct {
	Name string
	Reg  *Registry
	From PortID
	To   PortID
	Edge *Edge
}

// NewConnect makes a command that connects from to to, enforcing the graph's
// rules on apply.
func NewConnect(from, to PortID, reg *Registry) *ConnectCommand {
	return &ConnectCommand{Name: "Connect", Reg: reg, From: from, To: to}
}

func (c *ConnectCommand) Label() string { return labelOr(c.Name, "Connect") }

func (c *ConnectCommand) Apply(g *Graph) error {
	if c.Edge != nil {
		if g.Edge(c.Edge.ID) != nil {
			return nil
		}
		return g.InsertEdge(c.Edge)
	}
	e, check := g.AddEdge(c.Reg, c.From, c.To)
	if !check.Allowed {
		return &ConnectError{Check: check}
	}
	c.Edge = e
	return nil
}

func (c *ConnectCommand) Revert(g *Graph) {
	if c.Edge != nil {
		g.RemoveEdge(c.Edge.ID)
	}
}

func (c *ConnectCommand) Merge(Command) bool { return false }

// ConnectError reports a rejected connection from a command.
type ConnectError struct{ Check ConnectCheck }

func (e *ConnectError) Error() string {
	if e == nil || e.Check.Message == "" {
		return "graph: connection rejected"
	}
	return "graph: " + e.Check.Message
}

// MoveGroupCommand moves a group's frame and its member nodes together. One
// gesture key merges a drag into a single step.
type MoveGroupCommand struct {
	Name    string
	Gesture string
	Group   GroupID
	Before  Rect
	After   Rect
	Nodes   map[NodeID]Point
}

// NewMoveGroup captures a group's frame and the positions of its members.
func NewMoveGroup(g *Graph, id GroupID, after Rect, gesture string) *MoveGroupCommand {
	gr := g.Group(id)
	if gr == nil {
		return nil
	}
	c := &MoveGroupCommand{Name: "Move group", Gesture: gesture, Group: id, Before: gr.Rect, After: after, Nodes: map[NodeID]Point{}}
	delta := Point{X: after.X - gr.Rect.X, Y: after.Y - gr.Rect.Y}
	for _, nid := range g.Members(id) {
		if n := g.Node(nid); n != nil {
			c.Nodes[nid] = n.Position.Add(delta)
		}
	}
	return c
}

// MoveGroupBy moves a group by a delta, for a pointer drag.
func MoveGroupBy(g *Graph, id GroupID, delta Point, gesture string) *MoveGroupCommand {
	gr := g.Group(id)
	if gr == nil {
		return nil
	}
	return NewMoveGroup(g, id, gr.Rect.Translate(delta), gesture)
}

func (c *MoveGroupCommand) Label() string { return labelOr(c.Name, "Move group") }
func (c *MoveGroupCommand) Apply(g *Graph) error {
	if gr := g.Group(c.Group); gr != nil {
		gr.Rect = c.After
		g.touch()
	}
	g.MoveNodes(c.Nodes)
	return nil
}
func (c *MoveGroupCommand) Revert(g *Graph) {
	if gr := g.Group(c.Group); gr != nil {
		gr.Rect = c.Before
	}
	d := Point{X: c.Before.X - c.After.X, Y: c.Before.Y - c.After.Y}
	for id, at := range c.Nodes {
		if n := g.Node(id); n != nil {
			n.Position = at.Add(d)
		}
	}
	g.touch()
}
func (c *MoveGroupCommand) Merge(next Command) bool {
	n, ok := next.(*MoveGroupCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture || n.Group != c.Group || !sameKeys(c.Nodes, n.Nodes) {
		return false
	}
	c.After = n.After
	c.Nodes = maps.Clone(n.Nodes)
	return true
}

// SetGroupCollapsedCommand folds or unfolds a group.
type SetGroupCollapsedCommand struct {
	Name   string
	Group  GroupID
	Before bool
	After  bool
}

func NewSetGroupCollapsed(g *Graph, id GroupID, collapsed bool) *SetGroupCollapsedCommand {
	gr := g.Group(id)
	if gr == nil {
		return nil
	}
	return &SetGroupCollapsedCommand{Name: "Collapse group", Group: id, Before: gr.Collapsed, After: collapsed}
}

func (c *SetGroupCollapsedCommand) Label() string { return labelOr(c.Name, "Collapse group") }
func (c *SetGroupCollapsedCommand) Apply(g *Graph) error {
	if gr := g.Group(c.Group); gr != nil {
		gr.Collapsed = c.After
		g.touch()
	}
	return nil
}
func (c *SetGroupCollapsedCommand) Revert(g *Graph) {
	if gr := g.Group(c.Group); gr != nil {
		gr.Collapsed = c.Before
		g.touch()
	}
}
func (c *SetGroupCollapsedCommand) Merge(Command) bool { return false }

// MoveAnnotationsCommand moves free text. One gesture key merges a drag.
type MoveAnnotationsCommand struct {
	Name    string
	Gesture string
	Before  map[AnnotationID]Rect
	After   map[AnnotationID]Rect
}

func NewMoveAnnotations(g *Graph, ids []AnnotationID, delta Point, gesture string) *MoveAnnotationsCommand {
	before := map[AnnotationID]Rect{}
	for _, id := range ids {
		if a := g.Annotation(id); a != nil {
			before[id] = a.Rect
		}
	}
	return NewMoveAnnotationsFrom(before, delta, gesture)
}

// NewMoveAnnotationsFrom moves notes by delta from the frames captured at a
// gesture's start. Every pointer frame derives from that base, so a drag tracks
// the pointer instead of adding each frame's delta to the last one.
func NewMoveAnnotationsFrom(before map[AnnotationID]Rect, delta Point, gesture string) *MoveAnnotationsCommand {
	after := make(map[AnnotationID]Rect, len(before))
	for id, r := range before {
		after[id] = r.Translate(delta)
	}
	return &MoveAnnotationsCommand{Name: "Move note", Gesture: gesture, Before: maps.Clone(before), After: after}
}

func (c *MoveAnnotationsCommand) Label() string { return labelOr(c.Name, "Move note") }

func (c *MoveAnnotationsCommand) Apply(g *Graph) error {
	applyStates(g, c.After, func(g *Graph, id AnnotationID, r Rect) {
		if a := g.Annotation(id); a != nil {
			a.Rect = r
		}
	})
	return nil
}

func (c *MoveAnnotationsCommand) Revert(g *Graph) {
	applyStates(g, c.Before, func(g *Graph, id AnnotationID, r Rect) {
		if a := g.Annotation(id); a != nil {
			a.Rect = r
		}
	})
}

func (c *MoveAnnotationsCommand) Merge(next Command) bool {
	n, ok := next.(*MoveAnnotationsCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture || !sameKeys(c.After, n.After) {
		return false
	}
	if c.Name == "" {
		c.Name = n.Name
	}
	maps.Copy(c.After, n.After)
	return true
}

// MoveSelectionCommand translates every entity of one pointer gesture: nodes,
// group frames with their members, annotations and cable ties. Membership and
// frame growth decided at release fold into the same command, so one drag is
// one undo step.
type MoveSelectionCommand struct {
	Name    string
	Gesture string

	NodesBefore map[NodeID]Point
	NodesAfter  map[NodeID]Point
	// Groups carry the whole state so undo restores a title, colour or folded
	// flag that changed between the gesture's start and its end.
	GroupsBefore  map[GroupID]GroupState
	GroupsAfter   map[GroupID]GroupState
	NotesBefore   map[AnnotationID]Rect
	NotesAfter    map[AnnotationID]Rect
	BundlesBefore map[BundleID]Point
	BundlesAfter  map[BundleID]Point

	// MembershipBefore and MembershipAfter change node membership with the
	// move. The editor decides them at release, when the drop target is known.
	MembershipBefore map[NodeID]GroupID
	MembershipAfter  map[NodeID]GroupID
}

// NewMoveSelection translates entities by delta from the state captured at a
// gesture's start. Every pointer frame derives from that base, so the drag
// tracks the pointer instead of adding each frame's delta to the last one.
func NewMoveSelection(nodes map[NodeID]Point, groups map[GroupID]GroupState, notes map[AnnotationID]Rect, bundles map[BundleID]Point, delta Point, gesture string) *MoveSelectionCommand {
	c := &MoveSelectionCommand{
		Name:          "Move",
		Gesture:       gesture,
		NodesBefore:   maps.Clone(nodes),
		NodesAfter:    make(map[NodeID]Point, len(nodes)),
		GroupsBefore:  cloneStateMap(groups, copyGroupState),
		GroupsAfter:   make(map[GroupID]GroupState, len(groups)),
		NotesBefore:   maps.Clone(notes),
		NotesAfter:    make(map[AnnotationID]Rect, len(notes)),
		BundlesBefore: maps.Clone(bundles),
		BundlesAfter:  make(map[BundleID]Point, len(bundles)),
	}
	for id, at := range nodes {
		c.NodesAfter[id] = at.Add(delta)
	}
	for id, state := range groups {
		state.Rect = state.Rect.Translate(delta)
		c.GroupsAfter[id] = state
	}
	for id, rect := range notes {
		c.NotesAfter[id] = rect.Translate(delta)
	}
	for id, at := range bundles {
		c.BundlesAfter[id] = at.Add(delta)
	}
	return c
}

func (c *MoveSelectionCommand) Label() string { return labelOr(c.Name, "Move") }

func (c *MoveSelectionCommand) Apply(g *Graph) error {
	applyNodeGroups(g, c.MembershipAfter)
	g.MoveNodes(c.NodesAfter)
	applyGroupStates(g, c.GroupsAfter)
	applyAnnotationRects(g, c.NotesAfter)
	applyBundlePoints(g, c.BundlesAfter)
	return nil
}

func (c *MoveSelectionCommand) Revert(g *Graph) {
	applyBundlePoints(g, c.BundlesBefore)
	applyAnnotationRects(g, c.NotesBefore)
	applyGroupStates(g, c.GroupsBefore)
	g.MoveNodes(c.NodesBefore)
	applyNodeGroups(g, c.MembershipBefore)
}

func (c *MoveSelectionCommand) Merge(next Command) bool {
	n, ok := next.(*MoveSelectionCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture {
		return false
	}
	if c.Name == "" {
		c.Name = n.Name
	}
	if len(c.NodesAfter) == 0 {
		c.NodesAfter = make(map[NodeID]Point, len(n.NodesAfter))
	}
	maps.Copy(c.NodesAfter, n.NodesAfter)
	if len(c.NotesAfter) == 0 {
		c.NotesAfter = make(map[AnnotationID]Rect, len(n.NotesAfter))
	}
	maps.Copy(c.NotesAfter, n.NotesAfter)
	if len(c.BundlesAfter) == 0 {
		c.BundlesAfter = make(map[BundleID]Point, len(n.BundlesAfter))
	}
	maps.Copy(c.BundlesAfter, n.BundlesAfter)
	if len(n.GroupsAfter) > 0 {
		if c.GroupsBefore == nil {
			c.GroupsBefore = make(map[GroupID]GroupState, len(n.GroupsBefore))
		}
		if c.GroupsAfter == nil {
			c.GroupsAfter = make(map[GroupID]GroupState, len(n.GroupsAfter))
		}
		// A release frame may name groups the gesture did not move, such as a
		// frame that grew around a dropped node. Its before state is the state
		// the gesture started from, because that group never moved.
		for id, state := range n.GroupsAfter {
			if _, ok := c.GroupsBefore[id]; !ok {
				if before, ok := n.GroupsBefore[id]; ok {
					c.GroupsBefore[id] = before
				} else {
					c.GroupsBefore[id] = state
				}
			}
			c.GroupsAfter[id] = state
		}
	}
	if len(n.MembershipAfter) > 0 {
		if c.MembershipBefore == nil {
			c.MembershipBefore = maps.Clone(n.MembershipBefore)
		}
		if c.MembershipAfter == nil {
			c.MembershipAfter = make(map[NodeID]GroupID, len(n.MembershipAfter))
		}
		maps.Copy(c.MembershipAfter, n.MembershipAfter)
	}
	return true
}

// applyAnnotationRects writes note frames through one state pass.
func applyAnnotationRects(g *Graph, rects map[AnnotationID]Rect) {
	applyStates(g, rects, func(g *Graph, id AnnotationID, r Rect) {
		if a := g.Annotation(id); a != nil {
			a.Rect = r
		}
	})
}

// applyBundlePoints writes cinch points through one state pass.
func applyBundlePoints(g *Graph, points map[BundleID]Point) {
	applyStates(g, points, func(g *Graph, id BundleID, at Point) {
		if b := g.Bundle(id); b != nil {
			b.At = at
		}
	})
}
