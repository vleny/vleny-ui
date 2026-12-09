package graph

import (
	"encoding/json"
	"fmt"
	"sort"
)

// Clipboard is a detached copy of some graph entities. It holds its own deep
// copies, so it survives the source graph being edited or closed. IDs are the
// source graph's; Paste remaps them.
type Clipboard struct {
	Nodes       []*Node
	Ports       []*Port
	Edges       []*Edge
	Bundles     []*Bundle
	Groups      []*Group
	Annotations []*Annotation
	Subgraphs   map[SubgraphID]*Subgraph
	Roots       []NodeID
	// Dangling records edges that crossed the copied selection. Paste cannot
	// reconnect them across graphs, so it reports them for a hint.
	Dangling []Dangling
}

// Dangling is one connection the clipboard could not carry.
type Dangling struct {
	Edge      EdgeID `json:"edge,omitempty"`
	From      NodeID `json:"from,omitempty"`
	FromPort  PortID `json:"fromPort,omitempty"`
	To        NodeID `json:"to,omitempty"`
	ToPort    PortID `json:"toPort,omitempty"`
	FromTitle string `json:"fromTitle,omitempty"`
	ToTitle   string `json:"toTitle,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// CopySelection captures nodes, internal edges, selected groups, selected
// annotations, and the subgraph definitions the copied nodes host.
func CopySelection(g *Graph, sel *Selection) *Clipboard {
	cb := &Clipboard{Subgraphs: map[SubgraphID]*Subgraph{}}
	if g == nil || sel == nil {
		return cb
	}
	nodeSet := map[NodeID]bool{}
	for _, id := range sel.NodeIDs() {
		n := g.Nodes[id]
		if n == nil {
			continue
		}
		nodeSet[id] = true
		cb.Nodes = append(cb.Nodes, cloneNode(n))
		cb.Roots = append(cb.Roots, id)
		for _, pid := range n.Ports {
			if p := g.Ports[pid]; p != nil {
				cb.Ports = append(cb.Ports, clonePort(p))
			}
		}
	}
	portSet := map[PortID]bool{}
	for _, p := range cb.Ports {
		portSet[p.ID] = true
	}
	for _, e := range g.SortedEdges() {
		inFrom, inTo := portSet[e.From], portSet[e.To]
		switch {
		case inFrom && inTo:
			cb.Edges = append(cb.Edges, cloneEdge(e))
		case inFrom || inTo:
			cb.Dangling = append(cb.Dangling, danglingOf(g, e))
		}
	}
	// A tie comes along only when every wire it cinches did; a half-copied tie
	// would silently lose members.
	edgeSet := map[EdgeID]bool{}
	for _, e := range cb.Edges {
		edgeSet[e.ID] = true
	}
	for _, b := range g.SortedBundles() {
		whole := len(b.Edges) > 0
		for _, id := range b.Edges {
			if !edgeSet[id] {
				whole = false
				break
			}
		}
		if whole {
			cp := *b
			cp.Edges = append([]EdgeID(nil), b.Edges...)
			cb.Bundles = append(cb.Bundles, &cp)
		}
	}
	groupSet := map[GroupID]bool{}
	for _, id := range sel.GroupIDs() {
		if gr := g.Groups[id]; gr != nil {
			cp := *gr
			cb.Groups = append(cb.Groups, &cp)
			groupSet[id] = true
		}
	}
	for _, n := range cb.Nodes {
		if n.Group != 0 && !groupSet[n.Group] {
			n.Group = 0
		}
	}
	for _, id := range sel.AnnotationIDs() {
		if a := g.Annotations[id]; a != nil {
			cp := *a
			cb.Annotations = append(cb.Annotations, &cp)
		}
	}
	// Copy each hosted definition once, with everything inside it.
	seen := map[SubgraphID]bool{}
	var capture func(id SubgraphID)
	capture = func(id SubgraphID) {
		if id == 0 || seen[id] || g.Subgraphs[id] == nil {
			return
		}
		seen[id] = true
		s := g.Subgraphs[id]
		cp := &Subgraph{ID: s.ID, Name: s.Name, Graph: s.Graph.Clone()}
		cb.Subgraphs[id] = cp
		for _, child := range s.Graph.Subgraphs {
			capture(child.ID)
		}
	}
	for _, n := range cb.Nodes {
		capture(n.Subgraph)
	}
	return cb
}

func danglingOf(g *Graph, e *Edge) Dangling {
	d := Dangling{Edge: e.ID, FromPort: e.From, ToPort: e.To}
	if p := g.Ports[e.From]; p != nil {
		d.From = p.Node
		d.FromTitle = portTitle(g, e.From)
	}
	if p := g.Ports[e.To]; p != nil {
		d.To = p.Node
		d.ToTitle = portTitle(g, e.To)
	}
	return d
}

// Empty reports whether the clipboard holds anything to paste.
func (c *Clipboard) Empty() bool {
	return c == nil || (len(c.Nodes) == 0 && len(c.Annotations) == 0 && len(c.Groups) == 0)
}

// Bounds is the union of copied node, group and annotation rectangles.
func (c *Clipboard) Bounds(reg *Registry) Rect {
	if c == nil {
		return Rect{}
	}
	tmp := New()
	for _, n := range c.Nodes {
		cp := cloneNode(n)
		cp.Ports = nil
		tmp.Nodes[cp.ID] = cp
	}
	for _, p := range c.Ports {
		cp := clonePort(p)
		tmp.Ports[cp.ID] = cp
		if n := tmp.Nodes[cp.Node]; n != nil {
			n.Ports = append(n.Ports, cp.ID)
		}
	}
	r := tmp.Bounds(reg)
	for _, gr := range c.Groups {
		r = r.Union(gr.Rect)
	}
	for _, a := range c.Annotations {
		r = r.Union(a.Rect)
	}
	return r
}

// PasteResult maps source IDs to the target graph's IDs and lists crossings
// the paste could not reconnect.
type PasteResult struct {
	Nodes       map[NodeID]NodeID
	Ports       map[PortID]PortID
	Edges       map[EdgeID]EdgeID
	Bundles     map[BundleID]BundleID
	Groups      map[GroupID]GroupID
	Annotations map[AnnotationID]AnnotationID
	Subgraphs   map[SubgraphID]SubgraphID
	Dangling    []Dangling
}

// Paste inserts the clipboard into g, offset in world units, with fresh IDs.
// Edges internal to the copy are remapped; the clipboard's Dangling list is
// carried to the result.
func (g *Graph) Paste(cb *Clipboard, offset Point, reg *Registry) (*PasteResult, error) {
	if g == nil {
		return nil, ErrNoGraph
	}
	if cb == nil || cb.Empty() {
		return &PasteResult{}, nil
	}
	g.ensure()
	res := &PasteResult{
		Nodes:       map[NodeID]NodeID{},
		Ports:       map[PortID]PortID{},
		Edges:       map[EdgeID]EdgeID{},
		Bundles:     map[BundleID]BundleID{},
		Groups:      map[GroupID]GroupID{},
		Annotations: map[AnnotationID]AnnotationID{},
		Subgraphs:   map[SubgraphID]SubgraphID{},
		Dangling:    append([]Dangling(nil), cb.Dangling...),
	}
	inner := map[SubgraphID]*idMaps{}
	subIDs := make([]SubgraphID, 0, len(cb.Subgraphs))
	for id := range cb.Subgraphs {
		subIDs = append(subIDs, id)
	}
	sort.Slice(subIDs, func(i, j int) bool { return subIDs[i] < subIDs[j] })
	for _, oldID := range subIDs {
		s := cb.Subgraphs[oldID]
		child := New()
		child.SchemaVersion = s.Graph.SchemaVersion
		child.Rules = s.Graph.Rules
		maps, err := mergeGraphInto(child, s.Graph)
		if err != nil {
			return nil, err
		}
		newID := SubgraphID(g.allocate())
		g.Subgraphs[newID] = &Subgraph{ID: newID, Name: s.Name, Graph: child}
		res.Subgraphs[oldID] = newID
		inner[newID] = maps
	}

	for _, gr := range cb.Groups {
		cp := *gr
		cp.ID = GroupID(g.allocate())
		cp.Rect = cp.Rect.Translate(offset)
		g.Groups[cp.ID] = &cp
		res.Groups[gr.ID] = cp.ID
	}
	// Allocate every node ID first, so boundary host ports and edges can be
	// remapped in one pass.
	for _, n := range cb.Nodes {
		cp := cloneNode(n)
		cp.ID = NodeID(g.allocate())
		cp.Ports = nil
		cp.Boundary = nil
		cp.Position = cp.Position.Add(offset)
		if cp.Group != 0 {
			cp.Group = res.Groups[cp.Group]
		}
		if cp.Subgraph != 0 {
			if mapped, ok := res.Subgraphs[cp.Subgraph]; ok {
				cp.Subgraph = mapped
			} else {
				cp.MissingSubgraph = cp.Subgraph
				cp.Subgraph = 0
				cp.Placeholder = true
			}
		}
		g.Nodes[cp.ID] = cp
		res.Nodes[n.ID] = cp.ID
	}
	for _, p := range cb.Ports {
		cp := clonePort(p)
		cp.ID = PortID(g.allocate())
		cp.Node = res.Nodes[p.Node]
		if cp.Node == 0 {
			continue
		}
		g.Ports[cp.ID] = cp
		g.Nodes[cp.Node].Ports = append(g.Nodes[cp.Node].Ports, cp.ID)
		res.Ports[p.ID] = cp.ID
	}
	for _, n := range cb.Nodes {
		if len(n.Boundary) == 0 {
			continue
		}
		target := g.Nodes[res.Nodes[n.ID]]
		m := inner[target.Subgraph]
		for _, b := range n.Boundary {
			host, ok := res.Ports[b.HostPort]
			if !ok {
				continue
			}
			in := b.InnerPort
			if m != nil {
				if mapped, ok := m.Ports[b.InnerPort]; ok {
					in = mapped
				}
			}
			target.Boundary = append(target.Boundary, BoundaryBinding{HostPort: host, InnerPort: in})
		}
	}
	for _, a := range cb.Annotations {
		cp := *a
		cp.ID = AnnotationID(g.allocate())
		cp.Rect = cp.Rect.Translate(offset)
		if cp.Anchor != 0 {
			cp.Anchor = res.Nodes[cp.Anchor]
		}
		g.Annotations[cp.ID] = &cp
		res.Annotations[a.ID] = cp.ID
	}
	for _, e := range cb.Edges {
		from, okFrom := res.Ports[e.From]
		to, okTo := res.Ports[e.To]
		if !okFrom || !okTo {
			continue
		}
		points := make([]Point, len(e.Points))
		for i, p := range e.Points {
			points[i] = p.Add(offset)
		}
		cp := &Edge{
			ID: EdgeID(g.allocate()), From: from, To: to, Label: e.Label,
			Points: points,
		}
		g.Edges[cp.ID] = cp
		res.Edges[e.ID] = cp.ID
	}
	for _, b := range cb.Bundles {
		members := make([]EdgeID, 0, len(b.Edges))
		for _, id := range b.Edges {
			if mapped, ok := res.Edges[id]; ok {
				members = append(members, mapped)
			}
		}
		if len(members) != len(b.Edges) {
			continue
		}
		cp := &Bundle{ID: BundleID(g.allocate()), At: b.At.Add(offset), Title: b.Title, Color: b.Color, Edges: members}
		g.Bundles[cp.ID] = cp
		res.Bundles[b.ID] = cp.ID
	}
	g.touch()
	return res, nil
}

// ClipboardFormat marks a serialized clipboard document, so reading unrelated
// JSON never pastes the wrong thing.
const ClipboardFormat = "vleny.nodegraph.clipboard"

// ClipboardVersion is the current clipboard document version.
const ClipboardVersion = 1

type clipboardDoc struct {
	Format   string     `json:"format"`
	Version  int        `json:"version"`
	Graph    *wireGraph `json:"graph"`
	Roots    []NodeID   `json:"roots,omitempty"`
	Dangling []Dangling `json:"dangling,omitempty"`
}

// EncodeClipboard writes a clipboard as JSON for the system clipboard or a
// file. It is independent of the target graph.
func EncodeClipboard(cb *Clipboard) ([]byte, error) {
	if cb == nil {
		return nil, fmt.Errorf("graph: nil clipboard")
	}
	tmp := New()
	for _, n := range cb.Nodes {
		cp := cloneNode(n)
		tmp.Nodes[cp.ID] = cp
	}
	for _, p := range cb.Ports {
		cp := clonePort(p)
		tmp.Ports[cp.ID] = cp
	}
	for _, e := range cb.Edges {
		cp := cloneEdge(e)
		tmp.Edges[cp.ID] = cp
	}
	for _, b := range cb.Bundles {
		cp := *b
		cp.Edges = append([]EdgeID(nil), b.Edges...)
		tmp.Bundles[cp.ID] = &cp
	}
	for _, gr := range cb.Groups {
		cp := *gr
		tmp.Groups[cp.ID] = &cp
	}
	for _, a := range cb.Annotations {
		cp := *a
		tmp.Annotations[cp.ID] = &cp
	}
	for id, s := range cb.Subgraphs {
		tmp.Subgraphs[id] = &Subgraph{ID: s.ID, Name: s.Name, Graph: s.Graph.Clone()}
	}
	wire, err := graphToWire(tmp)
	if err != nil {
		return nil, err
	}
	doc := clipboardDoc{Format: ClipboardFormat, Version: ClipboardVersion, Graph: wire, Roots: cb.Roots, Dangling: cb.Dangling}
	return json.Marshal(doc)
}

// DecodeClipboard reads a clipboard document. Data that is not one returns an
// error, which a caller treats as "no graph on the clipboard".
func DecodeClipboard(data []byte) (*Clipboard, error) {
	var doc clipboardDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Format != ClipboardFormat {
		return nil, fmt.Errorf("graph: not a clipboard document")
	}
	if doc.Version > ClipboardVersion {
		return nil, fmt.Errorf("graph: clipboard version %d is newer than this build's %d", doc.Version, ClipboardVersion)
	}
	if doc.Graph == nil {
		return nil, fmt.Errorf("graph: clipboard has no graph")
	}
	parsed, err := wireToGraph(doc.Graph)
	if err != nil {
		return nil, err
	}
	cb := &Clipboard{Roots: doc.Roots, Dangling: doc.Dangling, Subgraphs: map[SubgraphID]*Subgraph{}}
	for _, n := range parsed.SortedNodes() {
		cb.Nodes = append(cb.Nodes, n)
	}
	for _, p := range parsed.Ports {
		cb.Ports = append(cb.Ports, p)
	}
	for _, e := range parsed.SortedEdges() {
		cb.Edges = append(cb.Edges, e)
	}
	for _, b := range parsed.SortedBundles() {
		cb.Bundles = append(cb.Bundles, b)
	}
	for _, gr := range parsed.SortedGroups() {
		cb.Groups = append(cb.Groups, gr)
	}
	for _, a := range parsed.SortedAnnotations() {
		cb.Annotations = append(cb.Annotations, a)
	}
	for id, s := range parsed.Subgraphs {
		cb.Subgraphs[id] = s
	}
	return cb, nil
}
