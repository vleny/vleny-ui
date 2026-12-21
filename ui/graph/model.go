package graph

import (
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"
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
	Size        Size       `json:"size,omitzero"`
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
	Name     string     `json:"name,omitempty"`
	Position Point      `json:"position"`
	Zoom     float64    `json:"zoom,omitempty"`
}

// Variable is a graph-scoped value. Scope is the caller's word for where it is
// visible; the model only preserves it.
type Variable struct {
	Name    string     `json:"name,omitempty"`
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

// store is the uniform map behind every entity kind. Keeping it generic means
// lookup, iteration, cloning and ID scanning are written once.
type store[K comparable, V any] struct {
	m map[K]*V
}

func (s *store[K, V]) get(id K) *V { return s.m[id] }

func (s *store[K, V]) set(id K, v *V) {
	if s.m == nil {
		s.m = map[K]*V{}
	}
	s.m[id] = v
}

func (s *store[K, V]) del(id K) { delete(s.m, id) }

func (s *store[K, V]) len() int { return len(s.m) }

func (s *store[K, V]) all() iter.Seq2[K, *V] {
	return func(yield func(K, *V) bool) {
		for id, v := range s.m {
			if !yield(id, v) {
				return
			}
		}
	}
}

func (s *store[K, V]) values() []*V {
	out := make([]*V, 0, len(s.m))
	for _, v := range s.m {
		out = append(out, v)
	}
	return out
}

// Graph owns every entity of one level of a node graph. Subgraph definitions
// hold graphs of their own. Entity maps are private: read through the lookup
// and iterator methods, change through the mutation methods, a Command or the
// History, so indexes, references and the revision stay consistent.
type Graph struct {
	// SchemaVersion is the document format this graph was loaded or saved as.
	SchemaVersion int `json:"schemaVersion"`

	rules Rules

	nodes       store[NodeID, Node]
	ports       store[PortID, Port]
	edges       store[EdgeID, Edge]
	groups      store[GroupID, Group]
	annotations store[AnnotationID, Annotation]
	bundles     store[BundleID, Bundle]
	bookmarks   store[BookmarkID, Bookmark]
	subgraphs   store[SubgraphID, Subgraph]
	variables   []Variable

	nextID   uint64
	revision uint64

	// Indexes derived from the entities. Every mutation that changes an
	// endpoint updates them; decoded and pasted graphs rebuild them once.
	portEdges   map[PortID][]EdgeID
	nodeEdges   map[NodeID][]EdgeID
	groupNodes  map[GroupID]map[NodeID]struct{}
	edgeBundles map[EdgeID][]BundleID
}

// New returns an empty graph with the current schema version.
func New() *Graph {
	g := &Graph{SchemaVersion: CurrentSchemaVersion}
	g.ensure()
	return g
}

// Rules returns the graph's structural policy.
func (g *Graph) Rules() Rules {
	if g == nil {
		return Rules{}
	}
	return g.rules
}

// SetRules replaces the structural policy and advances the revision, so a
// validation cache notices the change.
func (g *Graph) SetRules(r Rules) {
	if g == nil {
		return
	}
	g.rules = r
	g.touch()
}

// UpdateRules edits the policy in place and advances the revision.
func (g *Graph) UpdateRules(edit func(*Rules)) {
	if g == nil || edit == nil {
		return
	}
	r := g.rules
	edit(&r)
	g.SetRules(r)
}

func (g *Graph) ensure() {
	if g.SchemaVersion <= 0 {
		g.SchemaVersion = CurrentSchemaVersion
	}
	if g.portEdges == nil {
		g.portEdges = map[PortID][]EdgeID{}
	}
	if g.nodeEdges == nil {
		g.nodeEdges = map[NodeID][]EdgeID{}
	}
	if g.groupNodes == nil {
		g.groupNodes = map[GroupID]map[NodeID]struct{}{}
	}
	if g.edgeBundles == nil {
		g.edgeBundles = map[EdgeID][]BundleID{}
	}
}

// Revision changes on every mutation this package makes. An editor uses it to
// invalidate geometry, indexes and caches without diffing the graph.
func (g *Graph) Revision() uint64 {
	if g == nil {
		return 0
	}
	return g.revision
}

func (g *Graph) touch() { g.revision++ }

// NextID is the ID the graph will hand out next, for callers that need stable
// IDs across a save and a load.
func (g *Graph) NextID() uint64 {
	if g == nil {
		return 0
	}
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
	for id := range g.nodes.all() {
		bump(uint64(id))
	}
	for id := range g.ports.all() {
		bump(uint64(id))
	}
	for id := range g.edges.all() {
		bump(uint64(id))
	}
	for id := range g.groups.all() {
		bump(uint64(id))
	}
	for id := range g.annotations.all() {
		bump(uint64(id))
	}
	for id := range g.bookmarks.all() {
		bump(uint64(id))
	}
	for id := range g.bundles.all() {
		bump(uint64(id))
	}
	for id := range g.subgraphs.all() {
		bump(uint64(id))
	}
	return max
}

func (g *Graph) allocate() uint64 {
	g.ensure()
	if g.nextID == 0 {
		g.nextID = g.maxID()
	}
	if g.nextID == ^uint64(0) {
		panic("graph: entity IDs are exhausted")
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

// Node returns a node by ID, or nil.
func (g *Graph) Node(id NodeID) *Node {
	if g == nil {
		return nil
	}
	return g.nodes.get(id)
}

// Port returns a port by ID, or nil.
func (g *Graph) Port(id PortID) *Port {
	if g == nil {
		return nil
	}
	return g.ports.get(id)
}

// Edge returns an edge by ID, or nil.
func (g *Graph) Edge(id EdgeID) *Edge {
	if g == nil {
		return nil
	}
	return g.edges.get(id)
}

// Group returns a group by ID, or nil.
func (g *Graph) Group(id GroupID) *Group {
	if g == nil {
		return nil
	}
	return g.groups.get(id)
}

// Annotation returns an annotation by ID, or nil.
func (g *Graph) Annotation(id AnnotationID) *Annotation {
	if g == nil {
		return nil
	}
	return g.annotations.get(id)
}

// Bundle returns a bundle by ID, or nil.
func (g *Graph) Bundle(id BundleID) *Bundle {
	if g == nil {
		return nil
	}
	return g.bundles.get(id)
}

// Bookmark returns a bookmark by ID, or nil.
func (g *Graph) Bookmark(id BookmarkID) *Bookmark {
	if g == nil {
		return nil
	}
	return g.bookmarks.get(id)
}

// Subgraph returns a subgraph definition by ID, or nil.
func (g *Graph) Subgraph(id SubgraphID) *Subgraph {
	if g == nil {
		return nil
	}
	return g.subgraphs.get(id)
}

func emptySeq2[K comparable, V any]() iter.Seq2[K, *V] {
	return func(func(K, *V) bool) {}
}

// Nodes iterates every node. Use SortedNodes when order matters.
func (g *Graph) Nodes() iter.Seq2[NodeID, *Node] {
	if g == nil {
		return emptySeq2[NodeID, Node]()
	}
	return g.nodes.all()
}

// Ports iterates every port.
func (g *Graph) Ports() iter.Seq2[PortID, *Port] {
	if g == nil {
		return emptySeq2[PortID, Port]()
	}
	return g.ports.all()
}

// Edges iterates every edge.
func (g *Graph) Edges() iter.Seq2[EdgeID, *Edge] {
	if g == nil {
		return emptySeq2[EdgeID, Edge]()
	}
	return g.edges.all()
}

// Groups iterates every group.
func (g *Graph) Groups() iter.Seq2[GroupID, *Group] {
	if g == nil {
		return emptySeq2[GroupID, Group]()
	}
	return g.groups.all()
}

// Annotations iterates every annotation.
func (g *Graph) Annotations() iter.Seq2[AnnotationID, *Annotation] {
	if g == nil {
		return emptySeq2[AnnotationID, Annotation]()
	}
	return g.annotations.all()
}

// Bundles iterates every bundle.
func (g *Graph) Bundles() iter.Seq2[BundleID, *Bundle] {
	if g == nil {
		return emptySeq2[BundleID, Bundle]()
	}
	return g.bundles.all()
}

// Bookmarks iterates every bookmark.
func (g *Graph) Bookmarks() iter.Seq2[BookmarkID, *Bookmark] {
	if g == nil {
		return emptySeq2[BookmarkID, Bookmark]()
	}
	return g.bookmarks.all()
}

// Subgraphs iterates every subgraph definition.
func (g *Graph) Subgraphs() iter.Seq2[SubgraphID, *Subgraph] {
	if g == nil {
		return emptySeq2[SubgraphID, Subgraph]()
	}
	return g.subgraphs.all()
}

func (g *Graph) NodeCount() int {
	if g == nil {
		return 0
	}
	return g.nodes.len()
}
func (g *Graph) PortCount() int {
	if g == nil {
		return 0
	}
	return g.ports.len()
}
func (g *Graph) EdgeCount() int {
	if g == nil {
		return 0
	}
	return g.edges.len()
}
func (g *Graph) GroupCount() int {
	if g == nil {
		return 0
	}
	return g.groups.len()
}
func (g *Graph) AnnotationCount() int {
	if g == nil {
		return 0
	}
	return g.annotations.len()
}
func (g *Graph) BundleCount() int {
	if g == nil {
		return 0
	}
	return g.bundles.len()
}
func (g *Graph) BookmarkCount() int {
	if g == nil {
		return 0
	}
	return g.bookmarks.len()
}
func (g *Graph) SubgraphCount() int {
	if g == nil {
		return 0
	}
	return g.subgraphs.len()
}

// Variables returns a copy of the graph-scoped variables.
func (g *Graph) Variables() []Variable {
	if g == nil {
		return nil
	}
	return cloneVariables(g.variables)
}

// SetVariables replaces the graph-scoped variables.
func (g *Graph) SetVariables(vars []Variable) {
	if g == nil {
		return
	}
	g.variables = cloneVariables(vars)
	g.touch()
}

// AddVariable appends a graph-scoped variable and returns its index.
func (g *Graph) AddVariable(v Variable) int {
	if g == nil {
		return -1
	}
	v.Default = cloneValue(v.Default)
	g.variables = append(g.variables, v)
	g.touch()
	return len(g.variables) - 1
}

// RemoveVariable removes a variable by index. It reports whether the index
// existed.
func (g *Graph) RemoveVariable(index int) bool {
	if g == nil || index < 0 || index >= len(g.variables) {
		return false
	}
	g.variables = append(g.variables[:index], g.variables[index+1:]...)
	g.touch()
	return true
}

// SortedNodes returns nodes ordered by stacking order, then ID.
func (g *Graph) SortedNodes() []*Node {
	if g == nil {
		return nil
	}
	out := g.nodes.values()
	slices.SortFunc(out, func(a, b *Node) int {
		if a.Z != b.Z {
			return cmpInt(a.Z, b.Z)
		}
		return cmpID(a.ID, b.ID)
	})
	return out
}

// SortedEdges returns edges ordered by ID.
func (g *Graph) SortedEdges() []*Edge {
	if g == nil {
		return nil
	}
	out := g.edges.values()
	slices.SortFunc(out, func(a, b *Edge) int { return cmpID(a.ID, b.ID) })
	return out
}

// SortedGroups returns groups ordered by ID.
func (g *Graph) SortedGroups() []*Group {
	if g == nil {
		return nil
	}
	out := g.groups.values()
	slices.SortFunc(out, func(a, b *Group) int { return cmpID(a.ID, b.ID) })
	return out
}

// SortedAnnotations returns annotations ordered by ID.
func (g *Graph) SortedAnnotations() []*Annotation {
	if g == nil {
		return nil
	}
	out := g.annotations.values()
	slices.SortFunc(out, func(a, b *Annotation) int { return cmpID(a.ID, b.ID) })
	return out
}

// SortedBundles returns bundles ordered by ID.
func (g *Graph) SortedBundles() []*Bundle {
	if g == nil {
		return nil
	}
	out := g.bundles.values()
	slices.SortFunc(out, func(a, b *Bundle) int { return cmpID(a.ID, b.ID) })
	return out
}

// SortedSubgraphs returns subgraph definitions ordered by ID.
func (g *Graph) SortedSubgraphs() []*Subgraph {
	if g == nil {
		return nil
	}
	out := g.subgraphs.values()
	slices.SortFunc(out, func(a, b *Subgraph) int { return cmpID(a.ID, b.ID) })
	return out
}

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
		if g.nodes.get(n.ID) != nil {
			return fmt.Errorf("graph: node %d already exists", n.ID)
		}
		g.bumpNext(uint64(n.ID))
	}
	if n.TypeVersion <= 0 {
		n.TypeVersion = 1
	}
	g.nodes.set(n.ID, n)
	if n.Group != 0 && g.groups.get(n.Group) != nil {
		g.addGroupNode(n.Group, n.ID)
	}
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
	n := g.nodes.get(node)
	if n == nil {
		return nil, ErrNoNode
	}
	if spec.Key == "" {
		return nil, errors.New("graph: port needs a key")
	}
	for _, id := range n.Ports {
		if p := g.ports.get(id); p != nil && p.Key == spec.Key {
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
	g.ports.set(p.ID, p)
	g.touch()
	return p, nil
}

func (g *Graph) portCount(n *Node, dir Direction) int {
	if n == nil {
		return 0
	}
	count := 0
	for _, id := range n.Ports {
		if p := g.ports.get(id); p != nil && p.Direction == dir {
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
	if g.ports.get(p.ID) != nil {
		return fmt.Errorf("graph: port %d already exists", p.ID)
	}
	n := g.nodes.get(p.Node)
	if n == nil {
		return ErrNoNode
	}
	for _, id := range n.Ports {
		if id == p.ID {
			return fmt.Errorf("graph: node %d already lists port %d", n.ID, p.ID)
		}
	}
	n.Ports = append(n.Ports, p.ID)
	g.ports.set(p.ID, p)
	g.bumpNext(uint64(p.ID))
	g.touch()
	return nil
}

// RemovePort removes a port and every edge attached to it.
func (g *Graph) RemovePort(id PortID) {
	if g == nil {
		return
	}
	p := g.ports.get(id)
	if p == nil {
		return
	}
	g.removeEdgesOfPorts(map[PortID]bool{id: true})
	if n := g.nodes.get(p.Node); n != nil {
		n.Ports = removeID(n.Ports, id)
		g.reindexPorts(n)
	}
	delete(g.portEdges, id)
	g.ports.del(id)
	g.touch()
}

func (g *Graph) reindexPorts(n *Node) {
	in, out := 0, 0
	for _, id := range n.Ports {
		if p := g.ports.get(id); p != nil {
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
		if g.nodes.get(id) != nil {
			dropNodes[id] = true
		}
	}
	if len(dropNodes) == 0 {
		return
	}
	dropPorts := map[PortID]bool{}
	for id := range dropNodes {
		for _, pid := range g.nodes.get(id).Ports {
			dropPorts[pid] = true
		}
	}
	g.removeEdgesOfPorts(dropPorts)
	for pid := range dropPorts {
		g.ports.del(pid)
		delete(g.portEdges, pid)
	}
	for id := range dropNodes {
		n := g.nodes.get(id)
		g.unindexGroupNode(n)
		delete(g.nodeEdges, id)
		g.nodes.del(id)
	}
	g.touch()
}

func (g *Graph) removeEdgesOfPorts(ports map[PortID]bool) {
	if len(ports) == 0 {
		return
	}
	seen := map[EdgeID]bool{}
	for pid := range ports {
		// removeEdgeRaw mutates portEdges[pid], so iterate a snapshot.
		for _, id := range slices.Clone(g.portEdges[pid]) {
			if seen[id] {
				continue
			}
			seen[id] = true
			if e := g.edges.get(id); e != nil {
				g.removeEdgeRaw(e)
			}
		}
	}
	if len(seen) > 0 {
		g.pruneBundles()
	}
}

// PortsOf returns the node's ports in the order the node lists them.
func (g *Graph) PortsOf(id NodeID) []*Port {
	n := g.nodes.get(id)
	if n == nil {
		return nil
	}
	out := make([]*Port, 0, len(n.Ports))
	for _, pid := range n.Ports {
		if p := g.ports.get(pid); p != nil {
			out = append(out, p)
		}
	}
	return out
}

// PortByKey finds a port on a node by its stable key.
func (g *Graph) PortByKey(node NodeID, key string) (*Port, bool) {
	for _, id := range g.nodePortIDs(node) {
		if p := g.ports.get(id); p != nil && p.Key == key {
			return p, true
		}
	}
	return nil, false
}

func (g *Graph) nodePortIDs(id NodeID) []PortID {
	n := g.nodes.get(id)
	if n == nil {
		return nil
	}
	return n.Ports
}

// EdgeIDsOfPort returns the IDs of edges attached to a port.
func (g *Graph) EdgeIDsOfPort(id PortID) []EdgeID {
	if g == nil {
		return nil
	}
	return slices.Clone(g.portEdges[id])
}

// EdgesOfPort returns the edges attached to a port, ordered by ID.
func (g *Graph) EdgesOfPort(id PortID) []*Edge {
	ids := g.EdgeIDsOfPort(id)
	slices.Sort(ids)
	out := make([]*Edge, 0, len(ids))
	for _, eid := range ids {
		if e := g.edges.get(eid); e != nil {
			out = append(out, e)
		}
	}
	return out
}

// EdgesOfNode returns the edges attached to any port of a node, ordered by ID.
func (g *Graph) EdgesOfNode(id NodeID) []*Edge {
	ids := slices.Clone(g.nodeEdges[id])
	slices.Sort(ids)
	out := make([]*Edge, 0, len(ids))
	for _, eid := range ids {
		if e := g.edges.get(eid); e != nil {
			out = append(out, e)
		}
	}
	return out
}

// SetNodePosition moves one node.
func (g *Graph) SetNodePosition(id NodeID, p Point) {
	if n := g.nodes.get(id); n != nil {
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
		if n := g.nodes.get(id); n != nil {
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
	if n := g.nodes.get(id); n != nil {
		n.Size = size
		g.touch()
	}
}

// SetNodeTitle changes the title.
func (g *Graph) SetNodeTitle(id NodeID, title string) {
	if n := g.nodes.get(id); n != nil {
		n.Title = title
		g.touch()
	}
}

// SetNodeCollapsed folds or unfolds a node.
func (g *Graph) SetNodeCollapsed(id NodeID, collapsed bool) {
	if n := g.nodes.get(id); n != nil && n.Collapsed != collapsed {
		n.Collapsed = collapsed
		g.touch()
	}
}

// SetNodeDisabled disables or enables a node.
func (g *Graph) SetNodeDisabled(id NodeID, disabled bool) {
	if n := g.nodes.get(id); n != nil && n.Disabled != disabled {
		n.Disabled = disabled
		g.touch()
	}
}

// SetNodeBypassed bypasses or restores a node.
func (g *Graph) SetNodeBypassed(id NodeID, bypassed bool) {
	if n := g.nodes.get(id); n != nil && n.Bypassed != bypassed {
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
		if g.nodes.get(id) != nil {
			raise[id] = true
		}
	}
	if len(raise) == 0 {
		return false
	}
	top := 0
	haveOther := false
	for _, n := range g.Nodes() {
		if n != nil && !raise[n.ID] {
			if !haveOther || n.Z > top {
				top = n.Z
			}
			haveOther = true
		}
	}
	if !haveOther {
		return false
	}
	nodes := make([]*Node, 0, len(raise))
	for id := range raise {
		nodes = append(nodes, g.nodes.get(id))
	}
	slices.SortFunc(nodes, func(a, b *Node) int {
		if a.Z != b.Z {
			return cmpInt(a.Z, b.Z)
		}
		return cmpID(a.ID, b.ID)
	})
	next := top + 1
	changed := false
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
	n := g.nodes.get(id)
	if n == nil || n.Group == group {
		return
	}
	if group != 0 && g.groups.get(group) == nil {
		return
	}
	g.unindexGroupNode(n)
	n.Group = group
	if group != 0 {
		g.addGroupNode(group, id)
	}
	g.touch()
}

func (g *Graph) addGroupNode(group GroupID, id NodeID) {
	if g.groupNodes[group] == nil {
		g.groupNodes[group] = map[NodeID]struct{}{}
	}
	g.groupNodes[group][id] = struct{}{}
}

func (g *Graph) unindexGroupNode(n *Node) {
	if n == nil || n.Group == 0 {
		return
	}
	delete(g.groupNodes[n.Group], n.ID)
	if len(g.groupNodes[n.Group]) == 0 {
		delete(g.groupNodes, n.Group)
	}
}

// AddAnnotation inserts an annotation.
func (g *Graph) AddAnnotation(a *Annotation) *Annotation {
	if g == nil || a == nil {
		return nil
	}
	g.ensure()
	if a.ID == 0 {
		a.ID = AnnotationID(g.allocate())
	} else {
		g.bumpNext(uint64(a.ID))
	}
	g.annotations.set(a.ID, a)
	g.touch()
	return a
}

// RemoveAnnotation deletes an annotation.
func (g *Graph) RemoveAnnotation(id AnnotationID) {
	if g == nil {
		return
	}
	if g.annotations.get(id) != nil {
		g.annotations.del(id)
		g.touch()
	}
}

// AddBundle inserts a bundle and assigns an ID when it has none. Edges that do
// not exist are dropped and repeats are collapsed, so the same edge is listed
// once per tie; an edge may still pass through several ties.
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
		if g.edges.get(id) == nil || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	slices.Sort(out)
	cp.Edges = out
	g.unindexBundleEdges(cp.ID)
	g.bundles.set(cp.ID, &cp)
	g.indexBundleEdges(&cp)
	g.touch()
	return g.bundles.get(cp.ID)
}

// BundleEdges ties edges at a point in a new bundle. It returns nil when no
// edge exists.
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
	if g == nil || g.bundles.get(id) == nil {
		return
	}
	g.unindexBundleEdges(id)
	g.bundles.del(id)
	g.touch()
}

// BundleOfEdge returns the bundle with the lowest ID that holds an edge, or
// nil. An edge can pass through several ties.
func (g *Graph) BundleOfEdge(id EdgeID) *Bundle {
	if g == nil {
		return nil
	}
	for _, bid := range g.edgeBundles[id] {
		if b := g.bundles.get(bid); b != nil {
			return b
		}
	}
	return nil
}

// BundlesOfEdge returns every tie an edge passes through, ordered by ID.
func (g *Graph) BundlesOfEdge(id EdgeID) []*Bundle {
	if g == nil {
		return nil
	}
	ids := slices.Clone(g.edgeBundles[id])
	slices.Sort(ids)
	out := make([]*Bundle, 0, len(ids))
	for _, bid := range ids {
		if b := g.bundles.get(bid); b != nil {
			out = append(out, b)
		}
	}
	return out
}

func (g *Graph) indexBundleEdges(b *Bundle) {
	if b == nil {
		return
	}
	for _, id := range b.Edges {
		list := g.edgeBundles[id]
		if !slices.Contains(list, b.ID) {
			list = append(list, b.ID)
			slices.Sort(list)
			g.edgeBundles[id] = list
		}
	}
}

func (g *Graph) unindexBundleEdges(id BundleID) {
	b := g.bundles.get(id)
	if b == nil {
		return
	}
	for _, eid := range b.Edges {
		g.edgeBundles[eid] = removeID(g.edgeBundles[eid], id)
		if len(g.edgeBundles[eid]) == 0 {
			delete(g.edgeBundles, eid)
		}
	}
}

// pruneBundles drops edges that no longer exist and removes bundles left with
// none. Edge removals call it so a tie never points at a missing wire.
func (g *Graph) pruneBundles() {
	for id, b := range g.bundles.all() {
		if b == nil {
			g.bundles.del(id)
			continue
		}
		kept := make([]EdgeID, 0, len(b.Edges))
		changed := false
		for _, e := range b.Edges {
			if g.edges.get(e) != nil {
				kept = append(kept, e)
			} else {
				changed = true
			}
		}
		if changed {
			g.unindexBundleEdges(id)
			b.Edges = kept
			g.indexBundleEdges(b)
		}
		if len(b.Edges) == 0 {
			g.unindexBundleEdges(id)
			g.bundles.del(id)
		}
	}
}

// reindexBundles rebuilds the edge-to-bundle index after a command replaced the
// whole bundle set.
func (g *Graph) reindexBundles() {
	g.ensure()
	g.edgeBundles = map[EdgeID][]BundleID{}
	for _, b := range g.bundles.all() {
		g.indexBundleEdges(b)
	}
}

// AddBookmark inserts a bookmark.
func (g *Graph) AddBookmark(b *Bookmark) *Bookmark {
	if g == nil || b == nil {
		return nil
	}
	g.ensure()
	if b.ID == 0 {
		b.ID = BookmarkID(g.allocate())
	} else {
		g.bumpNext(uint64(b.ID))
	}
	g.bookmarks.set(b.ID, b)
	g.touch()
	return b
}

// RemoveBookmark deletes a bookmark.
func (g *Graph) RemoveBookmark(id BookmarkID) {
	if g == nil {
		return
	}
	if g.bookmarks.get(id) != nil {
		g.bookmarks.del(id)
		g.touch()
	}
}

// AddSubgraph adds a definition. The definition's graph is not copied; the
// caller owns it.
func (g *Graph) AddSubgraph(s *Subgraph) *Subgraph {
	if g == nil || s == nil {
		return nil
	}
	g.ensure()
	if s.ID == 0 {
		s.ID = SubgraphID(g.allocate())
	} else {
		g.bumpNext(uint64(s.ID))
	}
	g.subgraphs.set(s.ID, s)
	g.touch()
	return s
}

// RemoveSubgraph deletes a definition. Host nodes keep the ID in
// MissingSubgraph and become placeholders, so a save never drops the reference
// silently.
func (g *Graph) RemoveSubgraph(id SubgraphID) {
	if g == nil || g.subgraphs.get(id) == nil {
		return
	}
	g.subgraphs.del(id)
	for _, n := range g.nodes.all() {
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
	if g == nil {
		return nil
	}
	g.ensure()
	bounds := Rect{}
	added := make([]NodeID, 0, len(ids))
	for _, id := range ids {
		n := g.nodes.get(id)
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
	gr := &Group{ID: GroupID(g.allocate()), Title: title, Rect: bounds}
	g.groups.set(gr.ID, gr)
	for _, id := range added {
		g.SetNodeGroup(id, gr.ID)
	}
	g.touch()
	return gr
}

// Ungroup removes a group and clears its members' membership.
func (g *Graph) Ungroup(id GroupID) {
	if g == nil || g.groups.get(id) == nil {
		return
	}
	for nid := range g.groupNodes[id] {
		if n := g.nodes.get(nid); n != nil && n.Group == id {
			n.Group = 0
		}
	}
	delete(g.groupNodes, id)
	g.groups.del(id)
	g.touch()
}

// Members returns the nodes of a group, ordered by ID.
func (g *Graph) Members(id GroupID) []NodeID {
	if g == nil {
		return nil
	}
	members := g.groupNodes[id]
	out := make([]NodeID, 0, len(members))
	for id := range members {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

const (
	defaultNodeHeader    = 30.0
	defaultNodeRow       = 20.0
	defaultNodePadding   = 12.0
	defaultNodeMinWidth  = 160.0
	defaultNodeMaxWidth  = 300.0
	defaultNodeTitleSize = 14.0
	defaultNodeMetaSize  = 12.0
)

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
	inCount, outCount := 0, 0
	inLabel, outLabel := 0.0, 0.0
	for _, pid := range n.Ports {
		p := g.ports.get(pid)
		if p == nil {
			continue
		}
		if p.Direction == In {
			inCount++
			inLabel = math.Max(inLabel, approxTextWidth(PortLabel(p), defaultNodeMetaSize))
		} else {
			outCount++
			outLabel = math.Max(outLabel, approxTextWidth(PortLabel(p), defaultNodeMetaSize))
		}
	}
	if w <= 0 {
		want := 40 + approxTextWidth(n.Title, defaultNodeTitleSize)
		want = math.Max(want, 40+inLabel+outLabel+24)
		w = math.Max(defaultNodeMinWidth, math.Min(defaultNodeMaxWidth, want))
	}
	if n.Collapsed {
		h = defaultNodeHeader
	} else if h <= 0 {
		h = defaultNodeHeader + float64(max(inCount, outCount))*defaultNodeRow + defaultNodePadding
		if h < defaultNodeHeader+defaultNodeRow+defaultNodePadding {
			h = defaultNodeHeader + defaultNodeRow + defaultNodePadding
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
	for _, n := range g.Nodes() {
		r = r.Union(g.NodeBounds(n, reg))
	}
	for _, gr := range g.Groups() {
		r = r.Union(gr.Rect)
	}
	for _, a := range g.Annotations() {
		r = r.Union(a.Rect)
	}
	// A waypoint can sit outside every node; include it so Fit does not clip a
	// route the user deliberately bent outward.
	for _, e := range g.Edges() {
		for _, p := range e.Points {
			r = r.Expand(p)
		}
	}
	// A bundle is a point. Give it the size the editor draws with so Fit does
	// not clip the tie at the edge of the view.
	for _, b := range g.Bundles() {
		r = r.Union(Rect{X: b.At.X - 12, Y: b.At.Y - 12, W: 24, H: 24})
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
	out.rules = g.rules
	out.variables = cloneVariables(g.variables)
	out.nextID = g.nextID
	out.revision = g.revision
	for id, n := range g.nodes.all() {
		out.nodes.set(id, cloneNode(n))
	}
	for id, p := range g.ports.all() {
		out.ports.set(id, clonePort(p))
	}
	for id, e := range g.edges.all() {
		out.edges.set(id, cloneEdge(e))
	}
	for id, gr := range g.groups.all() {
		cp := *gr
		out.groups.set(id, &cp)
	}
	for id, a := range g.annotations.all() {
		cp := *a
		out.annotations.set(id, &cp)
	}
	for id, b := range g.bundles.all() {
		cp := *b
		cp.Edges = slices.Clone(b.Edges)
		out.bundles.set(id, &cp)
	}
	for id, b := range g.bookmarks.all() {
		cp := *b
		out.bookmarks.set(id, &cp)
	}
	for id, s := range g.subgraphs.all() {
		cp := &Subgraph{ID: s.ID, Name: s.Name, Graph: s.Graph.Clone()}
		out.subgraphs.set(id, cp)
	}
	out.reindex()
	return out
}

func cloneNode(n *Node) *Node {
	if n == nil {
		return nil
	}
	cp := *n
	cp.Ports = slices.Clone(n.Ports)
	cp.Boundary = slices.Clone(n.Boundary)
	cp.Data = cloneMap(n.Data)
	return &cp
}

// cloneEdge copies an edge, including its waypoint slice.
func cloneEdge(e *Edge) *Edge {
	if e == nil {
		return nil
	}
	cp := *e
	cp.Points = slices.Clone(e.Points)
	return &cp
}

func clonePort(p *Port) *Port {
	if p == nil {
		return nil
	}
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
		return slices.Clone(x)
	case []float64:
		return slices.Clone(x)
	case []int:
		return slices.Clone(x)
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
	g.rules = cp.rules
	g.nodes = cp.nodes
	g.ports = cp.ports
	g.edges = cp.edges
	g.groups = cp.groups
	g.annotations = cp.annotations
	g.bundles = cp.bundles
	g.bookmarks = cp.bookmarks
	g.variables = cp.variables
	g.subgraphs = cp.subgraphs
	g.nextID = cp.nextID
	g.revision = rev + 1
	g.reindex()
}

// reindex rebuilds every derived index from the entities. Call it after a bulk
// load that assigned maps directly.
func (g *Graph) reindex() {
	g.ensure()
	g.portEdges = map[PortID][]EdgeID{}
	g.nodeEdges = map[NodeID][]EdgeID{}
	g.groupNodes = map[GroupID]map[NodeID]struct{}{}
	for _, e := range g.edges.all() {
		g.indexEdge(e)
	}
	for _, n := range g.nodes.all() {
		if n.Group != 0 {
			g.addGroupNode(n.Group, n.ID)
		}
	}
	g.reindexBundles()
}

func (g *Graph) indexEdge(e *Edge) {
	if e == nil {
		return
	}
	g.portEdges[e.From] = append(g.portEdges[e.From], e.ID)
	g.portEdges[e.To] = append(g.portEdges[e.To], e.ID)
	from := g.ports.get(e.From)
	to := g.ports.get(e.To)
	if from != nil {
		g.nodeEdges[from.Node] = append(g.nodeEdges[from.Node], e.ID)
	}
	if to != nil && (from == nil || to.Node != from.Node) {
		g.nodeEdges[to.Node] = append(g.nodeEdges[to.Node], e.ID)
	}
	slices.Sort(g.portEdges[e.From])
	slices.Sort(g.portEdges[e.To])
}

func (g *Graph) unindexEdge(e *Edge) {
	if e == nil {
		return
	}
	g.portEdges[e.From] = removeID(g.portEdges[e.From], e.ID)
	if len(g.portEdges[e.From]) == 0 {
		delete(g.portEdges, e.From)
	}
	g.portEdges[e.To] = removeID(g.portEdges[e.To], e.ID)
	if len(g.portEdges[e.To]) == 0 {
		delete(g.portEdges, e.To)
	}
	from := g.ports.get(e.From)
	to := g.ports.get(e.To)
	if from != nil {
		g.nodeEdges[from.Node] = removeID(g.nodeEdges[from.Node], e.ID)
		if len(g.nodeEdges[from.Node]) == 0 {
			delete(g.nodeEdges, from.Node)
		}
	}
	if to != nil && (from == nil || to.Node != from.Node) {
		g.nodeEdges[to.Node] = removeID(g.nodeEdges[to.Node], e.ID)
		if len(g.nodeEdges[to.Node]) == 0 {
			delete(g.nodeEdges, to.Node)
		}
	}
}

// IsSubgraphNode reports whether n hosts a subgraph definition.
func IsSubgraphNode(g *Graph, n *Node) bool {
	return n != nil && n.Subgraph != 0 && g.Subgraph(n.Subgraph) != nil
}

// PortLabel returns a port's display name, falling back to its key.
func PortLabel(p *Port) string {
	if p == nil {
		return ""
	}
	if strings.TrimSpace(p.Name) != "" {
		return p.Name
	}
	return p.Key
}

func cmpID[K ~uint64](a, b K) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func removeID[K comparable](s []K, id K) []K {
	for i, v := range s {
		if v == id {
			return append(s[:i], s[i+1:]...)
		}
	}
	return s
}
