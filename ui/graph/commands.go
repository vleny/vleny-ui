package graph

import "sort"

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
	n := g.Nodes[id]
	if n == nil {
		return nil, nil
	}
	cp := cloneNode(n)
	cp.Ports = nil
	ports := make([]*Port, 0, len(n.Ports))
	for _, pid := range n.Ports {
		if p := g.Ports[pid]; p != nil {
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
	Name  string
	Nodes []*Node
	Ports []*Port
	Edges []*Edge
}

// NewRemoveNodes captures nodes, their ports, and every edge attached to them.
func NewRemoveNodes(g *Graph, ids []NodeID) *RemoveNodesCommand {
	c := &RemoveNodesCommand{Name: "Delete"}
	drop := map[NodeID]bool{}
	ports := map[PortID]bool{}
	for _, id := range ids {
		if g.Nodes[id] == nil || drop[id] {
			continue
		}
		drop[id] = true
		n, ps := captureNode(g, id)
		c.Nodes = append(c.Nodes, n)
		for _, p := range ps {
			c.Ports = append(c.Ports, p)
			ports[p.ID] = true
		}
	}
	for _, e := range g.SortedEdges() {
		if ports[e.From] || ports[e.To] {
			c.Edges = append(c.Edges, cloneEdge(e))
		}
	}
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
}

func (c *RemoveNodesCommand) Merge(Command) bool { return false }

// MoveNodesCommand moves nodes. A gesture key lets consecutive updates from one
// pointer drag merge into the first command, whose Before stays the drag's
// start.
type MoveNodesCommand struct {
	Name    string
	Gesture string
	Before  map[NodeID]Point
	After   map[NodeID]Point
}

func NewMoveNodes(before, after map[NodeID]Point, gesture string) *MoveNodesCommand {
	return &MoveNodesCommand{Name: "Move", Gesture: gesture, Before: clonePoints(before), After: clonePoints(after)}
}

func (c *MoveNodesCommand) Label() string { return labelOr(c.Name, "Move") }

func (c *MoveNodesCommand) Apply(g *Graph) error {
	g.MoveNodes(c.After)
	return nil
}

func (c *MoveNodesCommand) Revert(g *Graph) { g.MoveNodes(c.Before) }

func (c *MoveNodesCommand) Merge(next Command) bool {
	n, ok := next.(*MoveNodesCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture || !samePointKeys(c.After, n.After) {
		return false
	}
	if c.Name == "" {
		c.Name = n.Name
	}
	for id, p := range n.After {
		c.After[id] = p
	}
	return true
}

// SetNodeStatesCommand changes node properties. A gesture key merges repeated
// edits of the same nodes, such as a resize or a parameter slider.
type SetNodeStatesCommand struct {
	Name    string
	Gesture string
	Before  map[NodeID]NodeState
	After   map[NodeID]NodeState
}

func NewSetNodeStates(before, after map[NodeID]NodeState, gesture, name string) *SetNodeStatesCommand {
	return &SetNodeStatesCommand{Name: name, Gesture: gesture, Before: cloneStates(before), After: cloneStates(after)}
}

func (c *SetNodeStatesCommand) Label() string { return labelOr(c.Name, "Change") }

func (c *SetNodeStatesCommand) Apply(g *Graph) error {
	for id, s := range c.After {
		if n := g.Nodes[id]; n != nil {
			ApplyNodeState(n, s)
		}
	}
	g.touch()
	return nil
}

func (c *SetNodeStatesCommand) Revert(g *Graph) {
	for id, s := range c.Before {
		if n := g.Nodes[id]; n != nil {
			ApplyNodeState(n, s)
		}
	}
	g.touch()
}

func (c *SetNodeStatesCommand) Merge(next Command) bool {
	n, ok := next.(*SetNodeStatesCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture || !sameStateKeys(c.After, n.After) {
		return false
	}
	for id, s := range n.After {
		c.After[id] = s
	}
	return true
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
	return &SetGroupStatesCommand{Name: name, Gesture: gesture, Before: cloneGroupStates(before), After: cloneGroupStates(after)}
}

func (c *SetGroupStatesCommand) Label() string { return labelOr(c.Name, "Change group") }

func (c *SetGroupStatesCommand) Apply(g *Graph) error {
	for id, s := range c.After {
		if gr := g.Groups[id]; gr != nil {
			ApplyGroupState(gr, s)
		}
	}
	g.touch()
	return nil
}

func (c *SetGroupStatesCommand) Revert(g *Graph) {
	for id, s := range c.Before {
		if gr := g.Groups[id]; gr != nil {
			ApplyGroupState(gr, s)
		}
	}
	g.touch()
}

func (c *SetGroupStatesCommand) Merge(next Command) bool {
	n, ok := next.(*SetGroupStatesCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture || !sameGroupStateKeys(c.After, n.After) {
		return false
	}
	for id, s := range n.After {
		c.After[id] = s
	}
	return true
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
	if g == nil {
		return nil
	}
	n := g.Nodes[id]
	if n == nil {
		return nil
	}
	return &SetNodeDataCommand{
		Name: name, Gesture: gesture, ID: id,
		Before: cloneMap(n.Data), After: cloneMap(after),
	}
}

func (c *SetNodeDataCommand) Label() string { return labelOr(c.Name, "Change") }

func (c *SetNodeDataCommand) Apply(g *Graph) error {
	if n := g.Nodes[c.ID]; n != nil {
		n.Data = cloneMap(c.After)
	}
	g.touch()
	return nil
}

func (c *SetNodeDataCommand) Revert(g *Graph) {
	if n := g.Nodes[c.ID]; n != nil {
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
	Name  string
	Edges []*Edge
}

func NewRemoveEdges(g *Graph, ids []EdgeID) *RemoveEdgesCommand {
	c := &RemoveEdgesCommand{Name: "Disconnect"}
	seen := map[EdgeID]bool{}
	for _, id := range ids {
		e := g.Edges[id]
		if e == nil || seen[id] {
			continue
		}
		seen[id] = true
		c.Edges = append(c.Edges, cloneEdge(e))
	}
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
	if g == nil || g.Edges[id] == nil {
		return nil
	}
	return &SetEdgePointsCommand{
		Name: name, Gesture: gesture, Edge: id,
		Before: append([]Point(nil), g.Edges[id].Points...),
		After:  append([]Point(nil), after...),
	}
}

func (c *SetEdgePointsCommand) Label() string { return labelOr(c.Name, "Move point") }

func (c *SetEdgePointsCommand) Apply(g *Graph) error {
	if e := g.Edges[c.Edge]; e != nil {
		e.Points = append([]Point(nil), c.After...)
		g.touch()
	}
	return nil
}

func (c *SetEdgePointsCommand) Revert(g *Graph) {
	if e := g.Edges[c.Edge]; e != nil {
		e.Points = append([]Point(nil), c.Before...)
		g.touch()
	}
}

func (c *SetEdgePointsCommand) Merge(next Command) bool {
	n, ok := next.(*SetEdgePointsCommand)
	if !ok || n.Edge != c.Edge || n.Gesture == "" || n.Gesture != c.Gesture {
		return false
	}
	c.After = append([]Point(nil), n.After...)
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

// NewSetAnnotationStates captures before and applies after, one map per side.
func NewSetAnnotationStates(before, after map[AnnotationID]AnnotationState, gesture, name string) *SetAnnotationStatesCommand {
	return &SetAnnotationStatesCommand{
		Name: name, Gesture: gesture,
		Before: cloneAnnotationStates(before), After: cloneAnnotationStates(after),
	}
}

func (c *SetAnnotationStatesCommand) Label() string { return labelOr(c.Name, "Change note") }

func (c *SetAnnotationStatesCommand) Apply(g *Graph) error {
	for id, s := range c.After {
		if a := g.Annotations[id]; a != nil {
			ApplyAnnotationState(a, s)
		}
	}
	g.touch()
	return nil
}

func (c *SetAnnotationStatesCommand) Revert(g *Graph) {
	for id, s := range c.Before {
		if a := g.Annotations[id]; a != nil {
			ApplyAnnotationState(a, s)
		}
	}
	g.touch()
}

func (c *SetAnnotationStatesCommand) Merge(next Command) bool {
	n, ok := next.(*SetAnnotationStatesCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture || !sameAnnotationStateKeys(c.After, n.After) {
		return false
	}
	for id, s := range n.After {
		c.After[id] = s
	}
	return true
}

func cloneAnnotationStates(in map[AnnotationID]AnnotationState) map[AnnotationID]AnnotationState {
	out := make(map[AnnotationID]AnnotationState, len(in))
	for id, s := range in {
		out[id] = s
	}
	return out
}

func sameAnnotationStateKeys(a, b map[AnnotationID]AnnotationState) bool {
	if len(a) != len(b) {
		return false
	}
	for id := range a {
		if _, ok := b[id]; !ok {
			return false
		}
	}
	return true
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
		cp.Edges = append([]EdgeID(nil), b.Edges...)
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
		if g.Edges[id] == nil || seen[id] {
			continue
		}
		seen[id] = true
		b.Edges = append(b.Edges, id)
	}
	if len(b.Edges) == 0 {
		return nil
	}
	sort.Slice(b.Edges, func(i, j int) bool { return b.Edges[i] < b.Edges[j] })
	before := cloneBundles(g.Bundles)
	after := cloneBundles(g.Bundles)
	after[b.ID] = b
	return &BundlesCommand{Name: "Tie", Gesture: gesture, Before: before, After: after, Created: b.ID}
}

// NewUnbundle removes bundles, leaving their edges connected.
func NewUnbundle(g *Graph, ids []BundleID, gesture string) *BundlesCommand {
	if g == nil {
		return nil
	}
	after := cloneBundles(g.Bundles)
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
	return &BundlesCommand{Name: "Untie", Gesture: gesture, Before: cloneBundles(g.Bundles), After: after}
}

// NewMoveBundle moves a bundle's cinch point.
func NewMoveBundle(g *Graph, id BundleID, at Point, gesture string) *BundlesCommand {
	if g == nil || g.Bundles[id] == nil {
		return nil
	}
	after := cloneBundles(g.Bundles)
	after[id].At = at
	return &BundlesCommand{Name: "Move tie", Gesture: gesture, Before: cloneBundles(g.Bundles), After: after}
}

func (c *BundlesCommand) Label() string { return labelOr(c.Name, "Tie") }

func (c *BundlesCommand) Apply(g *Graph) error {
	g.ensure()
	g.Bundles = cloneBundles(c.After)
	// The command may run in the same composite as an edge removal, whose
	// snapshot predates the deletion; never keep a tie on a missing wire.
	g.pruneBundles()
	g.touch()
	return nil
}

func (c *BundlesCommand) Revert(g *Graph) {
	g.Bundles = cloneBundles(c.Before)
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
		n := g.Nodes[id]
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

// NewGroup adds an empty group at rect, for a host that draws the region
// itself. Members join later by changing their Group field.
func NewGroup(g *Graph, rect Rect, title string) *GroupNodesCommand {
	return &GroupNodesCommand{Name: "New group", Group: &Group{ID: GroupID(g.allocate()), Title: title, Rect: rect}}
}

func (c *GroupNodesCommand) Label() string { return labelOr(c.Name, "Group") }
func (c *GroupNodesCommand) Apply(g *Graph) error {
	if c.Group == nil {
		return ErrNoGroup
	}
	cp := *c.Group
	g.ensure()
	if _, exists := g.Groups[cp.ID]; exists {
		return ErrNoGroup
	}
	g.Groups[cp.ID] = &cp
	for _, id := range c.Members {
		if n := g.Nodes[id]; n != nil {
			n.Group = cp.ID
		}
	}
	g.touch()
	return nil
}
func (c *GroupNodesCommand) Revert(g *Graph) {
	if c.Group == nil {
		return
	}
	delete(g.Groups, c.Group.ID)
	for _, id := range c.Members {
		if n := g.Nodes[id]; n != nil {
			n.Group = c.Previous[id]
		}
	}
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
	gr := g.Groups[id]
	if gr == nil {
		return nil
	}
	cp := *gr
	c := &UngroupCommand{Name: "Ungroup", Group: &cp, Members: map[NodeID]GroupID{}, DeleteIt: true}
	for _, n := range g.Nodes {
		if n.Group == id {
			c.Members[n.ID] = id
		}
	}
	return c
}

func (c *UngroupCommand) Label() string { return labelOr(c.Name, "Ungroup") }
func (c *UngroupCommand) Apply(g *Graph) error {
	for id := range c.Members {
		if n := g.Nodes[id]; n != nil {
			n.Group = 0
		}
	}
	if c.DeleteIt {
		delete(g.Groups, c.Group.ID)
	}
	g.touch()
	return nil
}
func (c *UngroupCommand) Revert(g *Graph) {
	if c.Group == nil {
		return
	}
	cp := *c.Group
	g.Groups[cp.ID] = &cp
	for id, gr := range c.Members {
		if n := g.Nodes[id]; n != nil {
			n.Group = gr
		}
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
	return &SetNodeGroupsCommand{Name: name, Gesture: gesture, Before: cloneNodeGroups(before), After: cloneNodeGroups(after)}
}

func (c *SetNodeGroupsCommand) Label() string { return labelOr(c.Name, "Group members") }

func (c *SetNodeGroupsCommand) Apply(g *Graph) error {
	for _, gr := range c.After {
		if gr != 0 && g.Groups[gr] == nil {
			return ErrNoGroup
		}
	}
	for id, gr := range c.After {
		if n := g.Nodes[id]; n != nil {
			n.Group = gr
		}
	}
	g.touch()
	return nil
}

func (c *SetNodeGroupsCommand) Revert(g *Graph) {
	for id, gr := range c.Before {
		if n := g.Nodes[id]; n != nil {
			n.Group = gr
		}
	}
	g.touch()
}

func (c *SetNodeGroupsCommand) Merge(next Command) bool {
	n, ok := next.(*SetNodeGroupsCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture || !sameGroupKeys(c.After, n.After) {
		return false
	}
	for id, gr := range n.After {
		c.After[id] = gr
	}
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
	g.Annotations[cp.ID] = &cp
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
		if a := g.Annotations[id]; a != nil {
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
		g.Annotations[cp.ID] = &cp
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

func clonePoints(in map[NodeID]Point) map[NodeID]Point {
	out := make(map[NodeID]Point, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func cloneStates(in map[NodeID]NodeState) map[NodeID]NodeState {
	out := make(map[NodeID]NodeState, len(in))
	for k, v := range in {
		v.Data = cloneMap(v.Data)
		out[k] = v
	}
	return out
}

func samePointKeys(a, b map[NodeID]Point) bool {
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

func sameStateKeys(a, b map[NodeID]NodeState) bool {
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

func cloneGroupStates(in map[GroupID]GroupState) map[GroupID]GroupState {
	out := make(map[GroupID]GroupState, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func sameGroupStateKeys(a, b map[GroupID]GroupState) bool {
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

func cloneNodeGroups(in map[NodeID]GroupID) map[NodeID]GroupID {
	out := make(map[NodeID]GroupID, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func sameGroupKeys(a, b map[NodeID]GroupID) bool {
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
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func sortedPortIDs(m map[PortID]bool) []PortID {
	out := make([]PortID, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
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
		if g.Edges[c.Edge.ID] != nil {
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
	gr := g.Groups[id]
	if gr == nil {
		return nil
	}
	c := &MoveGroupCommand{Name: "Move group", Gesture: gesture, Group: id, Before: gr.Rect, After: after, Nodes: map[NodeID]Point{}}
	delta := Point{X: after.X - gr.Rect.X, Y: after.Y - gr.Rect.Y}
	for _, n := range g.Nodes {
		if n.Group == id {
			c.Nodes[n.ID] = n.Position.Add(delta)
		}
	}
	return c
}

// MoveGroupBy moves a group by a delta, for a pointer drag.
func MoveGroupBy(g *Graph, id GroupID, delta Point, gesture string) *MoveGroupCommand {
	gr := g.Groups[id]
	if gr == nil {
		return nil
	}
	return NewMoveGroup(g, id, gr.Rect.Translate(delta), gesture)
}

func (c *MoveGroupCommand) Label() string { return labelOr(c.Name, "Move group") }
func (c *MoveGroupCommand) Apply(g *Graph) error {
	if gr := g.Groups[c.Group]; gr != nil {
		gr.Rect = c.After
	}
	g.MoveNodes(c.Nodes)
	return nil
}
func (c *MoveGroupCommand) Revert(g *Graph) {
	if gr := g.Groups[c.Group]; gr != nil {
		gr.Rect = c.Before
	}
	d := Point{X: c.Before.X - c.After.X, Y: c.Before.Y - c.After.Y}
	for id, at := range c.Nodes {
		if n := g.Nodes[id]; n != nil {
			n.Position = at.Add(d)
		}
	}
	g.touch()
}
func (c *MoveGroupCommand) Merge(next Command) bool {
	n, ok := next.(*MoveGroupCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture || n.Group != c.Group || !samePointKeys(c.Nodes, n.Nodes) {
		return false
	}
	c.After = n.After
	c.Nodes = n.Nodes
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
	gr := g.Groups[id]
	if gr == nil {
		return nil
	}
	return &SetGroupCollapsedCommand{Name: "Collapse group", Group: id, Before: gr.Collapsed, After: collapsed}
}

func (c *SetGroupCollapsedCommand) Label() string { return labelOr(c.Name, "Collapse group") }
func (c *SetGroupCollapsedCommand) Apply(g *Graph) error {
	if gr := g.Groups[c.Group]; gr != nil {
		gr.Collapsed = c.After
		g.touch()
	}
	return nil
}
func (c *SetGroupCollapsedCommand) Revert(g *Graph) {
	if gr := g.Groups[c.Group]; gr != nil {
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
	c := &MoveAnnotationsCommand{Name: "Move note", Gesture: gesture, Before: map[AnnotationID]Rect{}, After: map[AnnotationID]Rect{}}
	for _, id := range ids {
		if a := g.Annotations[id]; a != nil {
			c.Before[id] = a.Rect
			c.After[id] = a.Rect.Translate(delta)
		}
	}
	return c
}

func (c *MoveAnnotationsCommand) Label() string { return labelOr(c.Name, "Move note") }
func (c *MoveAnnotationsCommand) Apply(g *Graph) error {
	for id, r := range c.After {
		if a := g.Annotations[id]; a != nil {
			a.Rect = r
		}
	}
	g.touch()
	return nil
}
func (c *MoveAnnotationsCommand) Revert(g *Graph) {
	for id, r := range c.Before {
		if a := g.Annotations[id]; a != nil {
			a.Rect = r
		}
	}
	g.touch()
}
func (c *MoveAnnotationsCommand) Merge(next Command) bool {
	n, ok := next.(*MoveAnnotationsCommand)
	if !ok || n.Gesture == "" || n.Gesture != c.Gesture || len(n.After) != len(c.After) {
		return false
	}
	for id := range c.After {
		if _, ok := n.After[id]; !ok {
			return false
		}
	}
	c.After = n.After
	return true
}
