package graph

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Rules are the graph's structural policy. The zero value allows cycles (a
// state machine or a feedback loop), rejects self loops, enforces data types
// when both ends name one, and allows registered implicit conversions.
type Rules struct {
	// Acyclic rejects a connection that would close a cycle and reports every
	// cycle to Validate.
	Acyclic bool `json:"acyclic,omitempty"`
	// AllowSelfLoops lets an edge leave and enter the same node.
	AllowSelfLoops bool `json:"allowSelfLoops,omitempty"`
	// SkipTypeCheck turns data-type compatibility off; direction, cardinality
	// and cycle rules still apply.
	SkipTypeCheck bool `json:"skipTypeCheck,omitempty"`
	// RejectConversions allows only identical data types, including explicit
	// conversions registered in the Registry.
	RejectConversions bool `json:"rejectConversions,omitempty"`
	// MaxFanIn and MaxFanOut cap connections per port beyond each port's own
	// MaxConnections. Zero means no graph-wide cap.
	MaxFanIn  int `json:"maxFanIn,omitempty"`
	MaxFanOut int `json:"maxFanOut,omitempty"`
}

// SubgraphNodeType is the reserved type of a node that hosts a subgraph. Its
// ports are the collapsed selection's boundary, so the type has no registry
// entry and no default ports.
const SubgraphNodeType NodeTypeID = "$subgraph"

// ConversionKind says how an output value reaches an input.
type ConversionKind uint8

const (
	NoConversion ConversionKind = iota
	ImplicitConversion
	ExplicitConversion
)

// Node is one vertex. Size is in world units; a zero width or height asks the
// layout for its default. Data holds the node's own parameters and is opaque
// to this package.
type Node struct {
	ID          NodeID     `json:"id"`
	Type        NodeTypeID `json:"type"`
	TypeVersion int        `json:"typeVersion,omitempty"`
	Title       string     `json:"title,omitempty"`
	Position    Point      `json:"position"`
	Size        Size       `json:"size,omitempty"`
	Z           int        `json:"z,omitempty"`
	Collapsed   bool       `json:"collapsed,omitempty"`
	Disabled    bool       `json:"disabled,omitempty"`
	Bypassed    bool       `json:"bypassed,omitempty"`
	// Placeholder marks a node whose type or version this build cannot
	// render. The node keeps its ports and data so it can be saved again.
	Placeholder bool    `json:"placeholder,omitempty"`
	Group       GroupID `json:"group,omitempty"`
	// Subgraph is the definition this node hosts, and Boundary maps the host's
	// proxy ports to ports inside that graph.
	Subgraph SubgraphID        `json:"subgraph,omitempty"`
	Boundary []BoundaryBinding `json:"boundary,omitempty"`
	// MissingSubgraph preserves a reference whose definition is gone. The
	// node is then a placeholder, never a silent deletion.
	MissingSubgraph SubgraphID     `json:"missingSubgraph,omitempty"`
	Ports           []PortID       `json:"ports,omitempty"`
	Data            map[string]any `json:"data,omitempty"`
}

// BoundaryBinding ties a host node's proxy port to the port it stands for
// inside the hosted subgraph.
type BoundaryBinding struct {
	HostPort  PortID `json:"hostPort"`
	InnerPort PortID `json:"innerPort"`
}

// Port is one connection point on a node. Key is stable within the node and
// survives serialization and copy/paste; Name is the caller's label.
type Port struct {
	ID             PortID     `json:"id"`
	Node           NodeID     `json:"node"`
	Key            string     `json:"key"`
	Name           string     `json:"name,omitempty"`
	Direction      Direction  `json:"direction"`
	DataType       DataTypeID `json:"dataType,omitempty"`
	MaxConnections int        `json:"maxConnections,omitempty"`
	Required       bool       `json:"required,omitempty"`
	Index          int        `json:"index,omitempty"`
	Default        any        `json:"default,omitempty"`
}

// MultiConnection is a port's MaxConnections for an unbounded fan-in or
// fan-out. A port's zero MaxConnections is normalized on creation: inputs take
// one connection, outputs take MultiConnection.
const MultiConnection = -1

// Edge is a directed connection from an output port to an input port. Points
// are optional world-space waypoints the wire visits, in order from From to
// To. They are presentation data: changing them does not reconnect anything.
type Edge struct {
	ID     EdgeID  `json:"id"`
	From   PortID  `json:"from"`
	To     PortID  `json:"to"`
	Label  string  `json:"label,omitempty"`
	Points []Point `json:"points,omitempty"`
}

// Group is a named region that can be moved and collapsed as a unit. Color is
// the caller's palette key; this package never interprets it.
type Group struct {
	ID        GroupID `json:"id"`
	Title     string  `json:"title,omitempty"`
	Rect      Rect    `json:"rect"`
	Color     string  `json:"color,omitempty"`
	Collapsed bool    `json:"collapsed,omitempty"`
}

// Annotation is free text on the canvas.
type Annotation struct {
	ID     AnnotationID `json:"id"`
	Text   string       `json:"text,omitempty"`
	Rect   Rect         `json:"rect"`
	Color  string       `json:"color,omitempty"`
	Anchor NodeID       `json:"anchor,omitempty"`
}

// Bundle cinches a run of edges at one point, like a cable tie: every member
// edge routes through At, so the wires converge there and read as one bundle.
// Membership is a view choice, not a connection rule; removing the bundle
// leaves its edges connected.
type Bundle struct {
	ID    BundleID `json:"id"`
	At    Point    `json:"at"`
	Title string   `json:"title,omitempty"`
	Color string   `json:"color,omitempty"`
	// Edges is unordered; the editor routes each of them through At. An edge
	// may pass through several bundles, which makes a harness between two
	// ties.
	Edges []EdgeID `json:"edges,omitempty"`
}

// Bookmark is a named viewport.
type Bookmark struct {
	ID       BookmarkID `json:"id"`
	Name     string     `json:"name"`
	Position Point      `json:"position"`
	Zoom     float64    `json:"zoom,omitempty"`
}

// Variable is a graph-scoped value. Scope is the caller's word for where it is
// visible; the model only preserves it.
type Variable struct {
	Name    string     `json:"name"`
	Type    DataTypeID `json:"type,omitempty"`
	Default any        `json:"default,omitempty"`
	Exposed bool       `json:"exposed,omitempty"`
	Scope   string     `json:"scope,omitempty"`
}

// Subgraph is a reusable graph definition hosted by one or more nodes.
type Subgraph struct {
	ID    SubgraphID `json:"id"`
	Name  string     `json:"name,omitempty"`
	Graph *Graph     `json:"graph"`
}

// Graph owns every entity of one level of a node graph. Subgraph definitions
// hold graphs of their own.
type Graph struct {
	SchemaVersion int                          `json:"schemaVersion"`
	Rules         Rules                        `json:"rules,omitempty"`
	Nodes         map[NodeID]*Node             `json:"-"`
	Ports         map[PortID]*Port             `json:"-"`
	Edges         map[EdgeID]*Edge             `json:"-"`
	Groups        map[GroupID]*Group           `json:"-"`
	Annotations   map[AnnotationID]*Annotation `json:"-"`
	Bundles       map[BundleID]*Bundle         `json:"-"`
	Bookmarks     map[BookmarkID]*Bookmark     `json:"-"`
	Variables     []Variable                   `json:"-"`
	Subgraphs     map[SubgraphID]*Subgraph     `json:"-"`

	nextID   uint64
	revision uint64
}

// New returns an empty graph with the current schema version.
func New() *Graph {
	return &Graph{
		SchemaVersion: CurrentSchemaVersion,
		Rules:         Rules{},
		Nodes:         map[NodeID]*Node{},
		Ports:         map[PortID]*Port{},
		Edges:         map[EdgeID]*Edge{},
		Groups:        map[GroupID]*Group{},
		Annotations:   map[AnnotationID]*Annotation{},
		Bundles:       map[BundleID]*Bundle{},
		Bookmarks:     map[BookmarkID]*Bookmark{},
		Subgraphs:     map[SubgraphID]*Subgraph{},
	}
}

func (g *Graph) ensure() {
	if g.Nodes == nil {
		g.Nodes = map[NodeID]*Node{}
	}
	if g.Ports == nil {
		g.Ports = map[PortID]*Port{}
	}
	if g.Edges == nil {
		g.Edges = map[EdgeID]*Edge{}
	}
	if g.Groups == nil {
		g.Groups = map[GroupID]*Group{}
	}
	if g.Annotations == nil {
		g.Annotations = map[AnnotationID]*Annotation{}
	}
	if g.Bookmarks == nil {
		g.Bookmarks = map[BookmarkID]*Bookmark{}
	}
	if g.Bundles == nil {
		g.Bundles = map[BundleID]*Bundle{}
	}
	if g.Subgraphs == nil {
		g.Subgraphs = map[SubgraphID]*Subgraph{}
	}
	if g.SchemaVersion <= 0 {
		g.SchemaVersion = CurrentSchemaVersion
	}
}

// Revision changes on every mutation this package makes. An editor uses it to
// invalidate geometry, indexes and caches without diffing the graph.
func (g *Graph) Revision() uint64 { return g.revision }

func (g *Graph) touch() { g.revision++ }

// NextID is the ID the graph will hand out next, for callers that need stable
// IDs across a save and a load.
func (g *Graph) NextID() uint64 {
	g.ensure()
	if g.nextID == 0 {
		g.nextID = g.maxID()
	}
	return g.nextID + 1
}

func (g *Graph) maxID() uint64 {
	var max uint64
	bump := func(v uint64) {
		if v > max {
			max = v
		}
	}
	for id := range g.Nodes {
		bump(uint64(id))
	}
	for id := range g.Ports {
		bump(uint64(id))
	}
	for id := range g.Edges {
		bump(uint64(id))
	}
	for id := range g.Groups {
		bump(uint64(id))
	}
	for id := range g.Annotations {
		bump(uint64(id))
	}
	for id := range g.Bookmarks {
		bump(uint64(id))
	}
	for id := range g.Bundles {
		bump(uint64(id))
	}
	for id := range g.Subgraphs {
		bump(uint64(id))
	}
	return max
}

func (g *Graph) allocate() uint64 {
	if g.nextID == 0 {
		g.nextID = g.maxID()
	}
	g.nextID++
	return g.nextID
}

func (g *Graph) bumpNext(id uint64) {
	if id > g.nextID {
		g.nextID = id
	}
}

// Errors that name a caller mistake rather than a graph state.
var (
	ErrNoGraph      = errors.New("graph: nil graph")
	ErrNoNode       = errors.New("graph: node not found")
	ErrNoPort       = errors.New("graph: port not found")
	ErrNoEdge       = errors.New("graph: edge not found")
	ErrNoGroup      = errors.New("graph: group not found")
	ErrNoSubgraph   = errors.New("graph: subgraph not found")
	ErrDuplicateKey = errors.New("graph: duplicate port key")
	ErrUnknownType  = errors.New("graph: unknown node type")
)

// InsertNode adds a node, assigning an ID when it has none. It does not create
// ports; AddPort does.
func (g *Graph) InsertNode(n *Node) error {
	if g == nil {
		return ErrNoGraph
	}
	if n == nil {
		return errors.New("graph: nil node")
	}
	g.ensure()
	if n.ID == 0 {
		n.ID = NodeID(g.allocate())
	} else {
		if _, exists := g.Nodes[n.ID]; exists {
			return fmt.Errorf("graph: node %d already exists", n.ID)
		}
		g.bumpNext(uint64(n.ID))
	}
	if n.TypeVersion <= 0 {
		n.TypeVersion = 1
	}
	g.Nodes[n.ID] = n
	g.touch()
	return nil
}

// NewNode instantiates a registered node type at position, with a title and
// ports from its definition.
func (g *Graph) NewNode(reg *Registry, typeID NodeTypeID, position Point) (*Node, error) {
	def, ok := reg.Node(typeID)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownType, typeID)
	}
	n := &Node{
		Type:        typeID,
		TypeVersion: max(1, def.Version),
		Title:       def.Name,
		Position:    position,
		Size:        def.Size,
		Data:        map[string]any{},
	}
	if err := g.InsertNode(n); err != nil {
		return nil, err
	}
	for i := range def.Inputs {
		spec := def.Inputs[i]
		spec.Direction = In
		if _, err := g.AddPort(n.ID, spec); err != nil {
			g.RemoveNodes([]NodeID{n.ID})
			return nil, err
		}
	}
	for i := range def.Outputs {
		spec := def.Outputs[i]
		spec.Direction = Out
		if _, err := g.AddPort(n.ID, spec); err != nil {
			g.RemoveNodes([]NodeID{n.ID})
			return nil, err
		}
	}
	return n, nil
}

// AddPort appends an input or output to a node. A duplicate Key on the same
// node, including the two directions, is rejected. MaxConnections 0 becomes 1
// for an input and MultiConnection for an output.
func (g *Graph) AddPort(node NodeID, spec PortSpec) (*Port, error) {
	if g == nil {
		return nil, ErrNoGraph
	}
	g.ensure()
	n, ok := g.Nodes[node]
	if !ok {
		return nil, ErrNoNode
	}
	if spec.Key == "" {
		return nil, errors.New("graph: port needs a key")
	}
	for _, id := range n.Ports {
		if p := g.Ports[id]; p != nil && p.Key == spec.Key {
			return nil, fmt.Errorf("%w: %q", ErrDuplicateKey, spec.Key)
		}
	}
	if spec.Direction != In && spec.Direction != Out {
		return nil, errors.New("graph: port direction must be In or Out")
	}
	limit := spec.MaxConnections
	if limit == 0 {
		if spec.Direction == In {
			limit = 1
		} else {
			limit = MultiConnection
		}
	}
	if limit < 0 {
		limit = MultiConnection
	}
	p := &Port{
		ID:             PortID(g.allocate()),
		Node:           node,
		Key:            spec.Key,
		Name:           spec.Name,
		Direction:      spec.Direction,
		DataType:       spec.DataType,
		MaxConnections: limit,
		Required:       spec.Required && spec.Direction == In,
		Index:          g.portCount(n, spec.Direction),
		Default:        spec.Default,
	}
	n.Ports = append(n.Ports, p.ID)
	g.Ports[p.ID] = p
	g.touch()
	return p, nil
}

func (g *Graph) portCount(n *Node, dir Direction) int {
	count := 0
	for _, id := range n.Ports {
		if p := g.Ports[id]; p != nil && p.Direction == dir {
			count++
		}
	}
	return count
}

// InsertPort restores a port with its identity, for decoding and commands.
func (g *Graph) InsertPort(p *Port) error {
	if g == nil {
		return ErrNoGraph
	}
	if p == nil || p.ID == 0 {
		return errors.New("graph: port needs an ID")
	}
	g.ensure()
	if _, exists := g.Ports[p.ID]; exists {
		return fmt.Errorf("graph: port %d already exists", p.ID)
	}
	n, ok := g.Nodes[p.Node]
	if !ok {
		return ErrNoNode
	}
	if _, exists := g.Ports[p.ID]; exists {
		return fmt.Errorf("graph: port %d already exists", p.ID)
	}
	for _, id := range n.Ports {
		if id == p.ID {
			return fmt.Errorf("graph: node %d already lists port %d", n.ID, p.ID)
		}
	}
	n.Ports = append(n.Ports, p.ID)
	g.Ports[p.ID] = p
	g.bumpNext(uint64(p.ID))
	g.touch()
	return nil
}

// RemovePort removes a port and every edge attached to it.
func (g *Graph) RemovePort(id PortID) {
	if g == nil {
		return
	}
	p := g.Ports[id]
	if p == nil {
		return
	}
	g.removeEdgesOfPorts(map[PortID]bool{id: true})
	if n := g.Nodes[p.Node]; n != nil {
		n.Ports = removePortID(n.Ports, id)
		g.reindexPorts(n)
	}
	delete(g.Ports, id)
	g.touch()
}

func removePortID(ids []PortID, id PortID) []PortID {
	out := ids[:0]
	for _, v := range ids {
		if v != id {
			out = append(out, v)
		}
	}
	return out
}

func (g *Graph) reindexPorts(n *Node) {
	in, out := 0, 0
	for _, id := range n.Ports {
		if p := g.Ports[id]; p != nil {
			if p.Direction == In {
				p.Index = in
				in++
			} else {
				p.Index = out
				out++
			}
		}
	}
}

// RemoveNodes removes nodes and, atomically, their ports and every edge that
// touches them. Groups keep their definition; a member that is gone leaves
// nothing behind.
func (g *Graph) RemoveNodes(ids []NodeID) {
	if g == nil || len(ids) == 0 {
		return
	}
	g.ensure()
	dropNodes := map[NodeID]bool{}
	for _, id := range ids {
		if g.Nodes[id] != nil {
			dropNodes[id] = true
		}
	}
	if len(dropNodes) == 0 {
		return
	}
	dropPorts := map[PortID]bool{}
	for id := range dropNodes {
		for _, pid := range g.Nodes[id].Ports {
			dropPorts[pid] = true
		}
	}
	g.removeEdgesOfPorts(dropPorts)
	for pid := range dropPorts {
		delete(g.Ports, pid)
	}
	for id := range dropNodes {
		delete(g.Nodes, id)
	}
	g.touch()
}

func (g *Graph) removeEdgesOfPorts(ports map[PortID]bool) {
	removed := false
	for id, e := range g.Edges {
		if ports[e.From] || ports[e.To] {
			delete(g.Edges, id)
			removed = true
		}
	}
	if removed {
		g.pruneBundles()
	}
}

// Port returns a port by ID.
func (g *Graph) Port(id PortID) (*Port, bool) {
	p, ok := g.Ports[id]
	return p, ok
}

// Node returns a node by ID.
func (g *Graph) Node(id NodeID) (*Node, bool) {
	n, ok := g.Nodes[id]
	return n, ok
}

// NodesOf returns the node's ports in the order the node lists them.
func (g *Graph) PortsOf(id NodeID) []*Port {
	n := g.Nodes[id]
	if n == nil {
		return nil
	}
	out := make([]*Port, 0, len(n.Ports))
	for _, pid := range n.Ports {
		if p := g.Ports[pid]; p != nil {
			out = append(out, p)
		}
	}
	return out
}

// PortByKey finds a port on a node by its stable key.
func (g *Graph) PortByKey(node NodeID, key string) (*Port, bool) {
	for _, p := range g.PortsOf(node) {
		if p.Key == key {
			return p, true
		}
	}
	return nil, false
}

// EdgesOfPort returns the edges attached to a port.
func (g *Graph) EdgesOfPort(id PortID) []*Edge {
	out := make([]*Edge, 0, 1)
	for _, e := range g.Edges {
		if e.From == id || e.To == id {
			out = append(out, e)
		}
	}
	return out
}

// SortedEdges returns the edges ordered by ID, for deterministic drawing.
func (g *Graph) SortedEdges() []*Edge {
	out := make([]*Edge, 0, len(g.Edges))
	for _, e := range g.Edges {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// SortedNodes returns nodes ordered by their stacking order, then ID.
func (g *Graph) SortedNodes() []*Node {
	out := make([]*Node, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Z != out[j].Z {
			return out[i].Z < out[j].Z
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// SortedGroups returns groups ordered by ID.
func (g *Graph) SortedGroups() []*Group {
	out := make([]*Group, 0, len(g.Groups))
	for _, v := range g.Groups {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// SortedAnnotations returns annotations ordered by ID.
func (g *Graph) SortedAnnotations() []*Annotation {
	out := make([]*Annotation, 0, len(g.Annotations))
	for _, v := range g.Annotations {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// SetNodePosition moves one node.
func (g *Graph) SetNodePosition(id NodeID, p Point) {
	if n := g.Nodes[id]; n != nil {
		n.Position = p
		g.touch()
	}
}

// MoveNodes moves several nodes in one revision.
func (g *Graph) MoveNodes(pos map[NodeID]Point) {
	if len(pos) == 0 {
		return
	}
	changed := false
	for id, p := range pos {
		if n := g.Nodes[id]; n != nil {
			n.Position = p
			changed = true
		}
	}
	if changed {
		g.touch()
	}
}

// SetNodeSize sets a node's explicit world size; zero dimensions ask the
// layout for its default.
func (g *Graph) SetNodeSize(id NodeID, size Size) {
	if n := g.Nodes[id]; n != nil {
		n.Size = size
		g.touch()
	}
}

// SetNodeTitle changes the title.
func (g *Graph) SetNodeTitle(id NodeID, title string) {
	if n := g.Nodes[id]; n != nil {
		n.Title = title
		g.touch()
	}
}

// SetNodeCollapsed folds or unfolds a node.
func (g *Graph) SetNodeCollapsed(id NodeID, collapsed bool) {
	if n := g.Nodes[id]; n != nil && n.Collapsed != collapsed {
		n.Collapsed = collapsed
		g.touch()
	}
}

// SetNodeDisabled disables or enables a node.
func (g *Graph) SetNodeDisabled(id NodeID, disabled bool) {
	if n := g.Nodes[id]; n != nil && n.Disabled != disabled {
		n.Disabled = disabled
		g.touch()
	}
}

// SetNodeBypassed bypasses or restores a node.
func (g *Graph) SetNodeBypassed(id NodeID, bypassed bool) {
	if n := g.Nodes[id]; n != nil && n.Bypassed != bypassed {
		n.Bypassed = bypassed
		g.touch()
	}
}

// RaiseNodes puts the given nodes above every other node, keeping their
// relative order. It returns whether any Z changed. This is presentation
// order, not an edit command; a caller that wants undo should capture node
// states around it.
func (g *Graph) RaiseNodes(ids []NodeID) bool {
	if g == nil || len(ids) == 0 {
		return false
	}
	raise := make(map[NodeID]bool, len(ids))
	for _, id := range ids {
		if g.Nodes[id] != nil {
			raise[id] = true
		}
	}
	if len(raise) == 0 {
		return false
	}
	top := 0
	haveOther := false
	for _, n := range g.Nodes {
		if n != nil && !raise[n.ID] {
			if !haveOther || n.Z > top {
				top = n.Z
			}
			haveOther = true
		}
	}
	nodes := make([]*Node, 0, len(raise))
	for id := range raise {
		nodes = append(nodes, g.Nodes[id])
	}
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].Z != nodes[j].Z {
			return nodes[i].Z < nodes[j].Z
		}
		return nodes[i].ID < nodes[j].ID
	})
	changed := false
	if !haveOther {
		return false
	}
	next := top + 1
	for _, n := range nodes {
		if n.Z < next {
			n.Z = next
			changed = true
		}
		if n.Z+1 > next {
			next = n.Z + 1
		}
	}
	if changed {
		g.touch()
	}
	return changed
}

// SetNodeGroup puts a node in a group, or takes it out with 0.
func (g *Graph) SetNodeGroup(id NodeID, group GroupID) {
	n := g.Nodes[id]
	if n == nil || n.Group == group {
		return
	}
	if group != 0 && g.Groups[group] == nil {
		return
	}
	n.Group = group
	g.touch()
}

// AddAnnotation inserts an annotation.
func (g *Graph) AddAnnotation(a *Annotation) *Annotation {
	g.ensure()
	if a == nil {
		return nil
	}
	if a.ID == 0 {
		a.ID = AnnotationID(g.allocate())
	} else {
		g.bumpNext(uint64(a.ID))
	}
	g.Annotations[a.ID] = a
	g.touch()
	return a
}

// RemoveAnnotation deletes an annotation.
func (g *Graph) RemoveAnnotation(id AnnotationID) {
	if g.Annotations[id] != nil {
		delete(g.Annotations, id)
		g.touch()
	}
}

// AddBundle inserts a bundle and assigns an ID when it has none. Edges that do
// not exist are dropped and repeats are collapsed, so the same edge is listed
// once per tie; an edge may still pass through several ties. A bundle that
// ends with no edges is still inserted; callers that want at least one edge
// check the result.
func (g *Graph) AddBundle(b *Bundle) *Bundle {
	if g == nil || b == nil {
		return nil
	}
	g.ensure()
	cp := *b
	if cp.ID == 0 {
		cp.ID = BundleID(g.allocate())
	} else {
		g.bumpNext(uint64(cp.ID))
	}
	seen := make(map[EdgeID]bool, len(b.Edges))
	out := make([]EdgeID, 0, len(b.Edges))
	for _, id := range b.Edges {
		if g.Edges[id] == nil || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	cp.Edges = out
	g.Bundles[cp.ID] = &cp
	g.touch()
	return g.Bundles[cp.ID]
}

// BundleEdges ties edges at a point in a new bundle, taking them from any
// bundle that held them. It returns nil when no edge exists.
func (g *Graph) BundleEdges(at Point, ids []EdgeID, title string) *Bundle {
	if g == nil {
		return nil
	}
	b := g.AddBundle(&Bundle{At: at, Title: title, Edges: ids})
	if b == nil || len(b.Edges) == 0 {
		if b != nil {
			g.RemoveBundle(b.ID)
		}
		return nil
	}
	return b
}

// RemoveBundle deletes the tie. Its edges stay connected and untied.
func (g *Graph) RemoveBundle(id BundleID) {
	if g == nil || g.Bundles[id] == nil {
		return
	}
	delete(g.Bundles, id)
	g.touch()
}

// BundleOfEdge returns the bundle with the lowest ID that holds an edge, or
// nil. An edge can pass through several ties.
func (g *Graph) BundleOfEdge(id EdgeID) *Bundle {
	if g == nil {
		return nil
	}
	var found *Bundle
	for _, b := range g.Bundles {
		if b == nil {
			continue
		}
		for _, e := range b.Edges {
			if e == id && (found == nil || b.ID < found.ID) {
				found = b
			}
		}
	}
	return found
}

// SortedBundles returns bundles ordered by ID, for deterministic drawing.
func (g *Graph) SortedBundles() []*Bundle {
	out := make([]*Bundle, 0, len(g.Bundles))
	for _, b := range g.Bundles {
		if b != nil {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// pruneBundles drops edges that no longer exist and removes bundles left with
// none. Edge removals call it so a tie never points at a missing wire.
func (g *Graph) pruneBundles() {
	for id, b := range g.Bundles {
		if b == nil {
			delete(g.Bundles, id)
			continue
		}
		kept := b.Edges[:0]
		changed := false
		for _, e := range b.Edges {
			if g.Edges[e] != nil {
				kept = append(kept, e)
			} else {
				changed = true
			}
		}
		if changed {
			b.Edges = kept
		}
		if len(b.Edges) == 0 {
			delete(g.Bundles, id)
		}
	}
}

// AddBookmark inserts a bookmark.
func (g *Graph) AddBookmark(b *Bookmark) *Bookmark {
	g.ensure()
	if b == nil {
		return nil
	}
	if b.ID == 0 {
		b.ID = BookmarkID(g.allocate())
	} else {
		g.bumpNext(uint64(b.ID))
	}
	g.Bookmarks[b.ID] = b
	g.touch()
	return b
}

// RemoveBookmark deletes a bookmark.
func (g *Graph) RemoveBookmark(id BookmarkID) {
	if g.Bookmarks[id] != nil {
		delete(g.Bookmarks, id)
		g.touch()
	}
}

// AddSubgraph definitions. The definition's graph is not copied; the caller
// owns it.
func (g *Graph) AddSubgraph(s *Subgraph) *Subgraph {
	g.ensure()
	if s == nil {
		return nil
	}
	if s.ID == 0 {
		s.ID = SubgraphID(g.allocate())
	} else {
		g.bumpNext(uint64(s.ID))
	}
	g.Subgraphs[s.ID] = s
	g.touch()
	return s
}

// RemoveSubgraph deletes a definition. Host nodes keep the ID in
// MissingSubgraph and become placeholders, so a save never drops the reference
// silently.
func (g *Graph) RemoveSubgraph(id SubgraphID) {
	if g.Subgraphs[id] == nil {
		return
	}
	delete(g.Subgraphs, id)
	for _, n := range g.Nodes {
		if n.Subgraph == id {
			n.Subgraph = 0
			n.MissingSubgraph = id
			n.Placeholder = true
		}
	}
	g.touch()
}

// GroupNodes creates a group around nodes and puts them in it. It returns the
// new group, or nil when no node exists.
func (g *Graph) GroupNodes(ids []NodeID, title string, reg *Registry) *Group {
	g.ensure()
	bounds := Rect{}
	added := make([]NodeID, 0, len(ids))
	for _, id := range ids {
		n := g.Nodes[id]
		if n == nil {
			continue
		}
		bounds = bounds.Union(g.NodeBounds(n, reg))
		added = append(added, id)
	}
	if len(added) == 0 {
		return nil
	}
	bounds = bounds.Inflate(24)
	gr := &Group{Title: title, Rect: bounds}
	gr.ID = GroupID(g.allocate())
	g.Groups[gr.ID] = gr
	for _, id := range added {
		g.Nodes[id].Group = gr.ID
	}
	g.touch()
	return gr
}

// Ungroup removes a group and clears its members' membership.
func (g *Graph) Ungroup(id GroupID) {
	if g.Groups[id] == nil {
		return
	}
	for _, n := range g.Nodes {
		if n.Group == id {
			n.Group = 0
		}
	}
	delete(g.Groups, id)
	g.touch()
}

// Members returns the nodes of a group.
func (g *Graph) Members(id GroupID) []NodeID {
	var out []NodeID
	for _, n := range g.Nodes {
		if n.Group == id {
			out = append(out, n.ID)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// NodeSize resolves a node's world size. Explicit dimensions win; otherwise
// the type's default applies, and a node that still has none is sized from its
// title and port labels by the same rule the editor draws with.
func (g *Graph) NodeSize(n *Node, reg *Registry) Size {
	if n == nil {
		return Size{}
	}
	def, _ := reg.Node(n.Type)
	w, h := n.Size.W, n.Size.H
	if w <= 0 && def != nil {
		w = def.Size.W
	}
	if h <= 0 && def != nil {
		h = def.Size.H
	}
	const header = 30.0
	const row = 20.0
	const pad = 12.0
	inCount, outCount := 0, 0
	inLabel, outLabel := 0.0, 0.0
	for _, pid := range n.Ports {
		p := g.Ports[pid]
		if p == nil {
			continue
		}
		if p.Direction == In {
			inCount++
			inLabel = math.Max(inLabel, approxTextWidth(PortLabel(p), 12))
		} else {
			outCount++
			outLabel = math.Max(outLabel, approxTextWidth(PortLabel(p), 12))
		}
	}
	if w <= 0 {
		want := 40 + approxTextWidth(n.Title, 14)
		want = math.Max(want, 40+inLabel+outLabel+24)
		w = math.Max(160, math.Min(300, want))
	}
	if n.Collapsed {
		h = header
	} else if h <= 0 {
		h = header + float64(max(inCount, outCount))*row + pad
		if h < header+row+pad {
			h = header + row + pad
		}
	}
	return Size{W: w, H: h}
}

// NodeBounds is a node's world rectangle.
func (g *Graph) NodeBounds(n *Node, reg *Registry) Rect {
	if n == nil {
		return Rect{}
	}
	size := g.NodeSize(n, reg)
	return Rect{X: n.Position.X, Y: n.Position.Y, W: size.W, H: size.H}
}

// approxTextWidth estimates a run of text at size DIPs. It is only used for a
// node's default size, before a painter can measure the real font.
func approxTextWidth(s string, size float64) float64 {
	w := 0.0
	for _, r := range s {
		if r < 0x2E80 {
			w += size * 0.55
		} else {
			w += size
		}
	}
	return w
}

// Bounds returns the rectangle around every node, group and annotation.
func (g *Graph) Bounds(reg *Registry) Rect {
	if g == nil {
		return Rect{}
	}
	var r Rect
	for _, n := range g.Nodes {
		r = r.Union(g.NodeBounds(n, reg))
	}
	for _, gr := range g.Groups {
		r = r.Union(gr.Rect)
	}
	for _, a := range g.Annotations {
		r = r.Union(a.Rect)
	}
	// A waypoint can sit outside every node; include it so Fit does not clip a
	// route the user deliberately bent outward.
	for _, e := range g.Edges {
		if e == nil {
			continue
		}
		for _, p := range e.Points {
			r = r.Expand(p)
		}
	}
	// A bundle is a point. Give it the size the editor draws with so Fit does
	// not clip the tie at the edge of the view.
	for _, b := range g.Bundles {
		if b != nil {
			r = r.Union(Rect{X: b.At.X - 12, Y: b.At.Y - 12, W: 24, H: 24})
		}
	}
	return r
}

// Clone returns a deep copy, including subgraph definitions and opaque node
// data. It is used by snapshot commands and the clipboard.
func (g *Graph) Clone() *Graph {
	if g == nil {
		return nil
	}
	out := New()
	out.SchemaVersion = g.SchemaVersion
	out.Rules = g.Rules
	out.Variables = cloneVariables(g.Variables)
	out.nextID = g.nextID
	out.revision = g.revision
	for _, n := range g.Nodes {
		out.Nodes[n.ID] = cloneNode(n)
	}
	for _, p := range g.Ports {
		out.Ports[p.ID] = clonePort(p)
	}
	for _, e := range g.Edges {
		out.Edges[e.ID] = cloneEdge(e)
	}
	for _, gr := range g.Groups {
		cp := *gr
		out.Groups[cp.ID] = &cp
	}
	for _, a := range g.Annotations {
		cp := *a
		out.Annotations[cp.ID] = &cp
	}
	for _, b := range g.Bundles {
		cp := *b
		cp.Edges = append([]EdgeID(nil), b.Edges...)
		out.Bundles[cp.ID] = &cp
	}
	for _, b := range g.Bookmarks {
		cp := *b
		out.Bookmarks[cp.ID] = &cp
	}
	for _, s := range g.Subgraphs {
		cp := &Subgraph{ID: s.ID, Name: s.Name, Graph: s.Graph.Clone()}
		out.Subgraphs[cp.ID] = cp
	}
	return out
}

func cloneNode(n *Node) *Node {
	cp := *n
	cp.Ports = append([]PortID(nil), n.Ports...)
	cp.Boundary = append([]BoundaryBinding(nil), n.Boundary...)
	cp.Data = cloneMap(n.Data)
	return &cp
}

// cloneEdge copies an edge, including its waypoint slice.
func cloneEdge(e *Edge) *Edge {
	if e == nil {
		return nil
	}
	cp := *e
	cp.Points = append([]Point(nil), e.Points...)
	return &cp
}

func clonePort(p *Port) *Port {
	cp := *p
	cp.Default = cloneValue(p.Default)
	return &cp
}

func cloneVariables(in []Variable) []Variable {
	if in == nil {
		return nil
	}
	out := make([]Variable, len(in))
	for i, v := range in {
		out[i] = v
		out[i].Default = cloneValue(v.Default)
	}
	return out
}

func cloneMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = cloneValue(v)
	}
	return out
}

// cloneValue deep-copies the JSON-shaped values node data may hold.
func cloneValue(v any) any {
	switch x := v.(type) {
	case map[string]any:
		return cloneMap(x)
	case []any:
		out := make([]any, len(x))
		for i := range x {
			out[i] = cloneValue(x[i])
		}
		return out
	case []string:
		return append([]string(nil), x...)
	case []float64:
		return append([]float64(nil), x...)
	case []int:
		return append([]int(nil), x...)
	default:
		return v
	}
}

// assign replaces g's contents with a deep copy of src, keeping g's identity
// and advancing its revision.
func (g *Graph) assign(src *Graph) {
	cp := src.Clone()
	rev := g.revision
	g.SchemaVersion = cp.SchemaVersion
	g.Rules = cp.Rules
	g.Nodes = cp.Nodes
	g.Ports = cp.Ports
	g.Edges = cp.Edges
	g.Groups = cp.Groups
	g.Annotations = cp.Annotations
	g.Bundles = cp.Bundles
	g.Bookmarks = cp.Bookmarks
	g.Variables = cp.Variables
	g.Subgraphs = cp.Subgraphs
	g.nextID = cp.nextID
	g.revision = rev + 1
}

// IsSubgraphNode reports whether n hosts a subgraph definition.
func IsSubgraphNode(g *Graph, n *Node) bool {
	return n != nil && n.Subgraph != 0 && g.Subgraphs[n.Subgraph] != nil
}

// PortLabel returns a port's display name, falling back to its key. The caller
// decides whether to draw it.
func PortLabel(p *Port) string {
	if p == nil {
		return ""
	}
	if strings.TrimSpace(p.Name) != "" {
		return p.Name
	}
	return p.Key
}
