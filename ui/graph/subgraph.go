package graph

import (
	"fmt"
	"sort"
)

// idMaps records how a source graph's IDs became the target graph's IDs.
type idMaps struct {
	Nodes       map[NodeID]NodeID
	Ports       map[PortID]PortID
	Edges       map[EdgeID]EdgeID
	Groups      map[GroupID]GroupID
	Annotations map[AnnotationID]AnnotationID
	Subgraphs   map[SubgraphID]SubgraphID
}

func newIDMaps() *idMaps {
	return &idMaps{
		Nodes:       map[NodeID]NodeID{},
		Ports:       map[PortID]PortID{},
		Edges:       map[EdgeID]EdgeID{},
		Groups:      map[GroupID]GroupID{},
		Annotations: map[AnnotationID]AnnotationID{},
		Subgraphs:   map[SubgraphID]SubgraphID{},
	}
}

// mergeGraphInto copies every entity of src into dst under fresh IDs and
// returns the mapping. Boundary bindings and subgraph references follow the
// copies. Edges whose endpoints are not in src are skipped; a graph definition
// should have none.
func mergeGraphInto(dst, src *Graph) (*idMaps, error) {
	if dst == nil || src == nil {
		return nil, ErrNoGraph
	}
	dst.ensure()
	ids := newIDMaps()
	inner := map[SubgraphID]*idMaps{}

	subIDs := make([]SubgraphID, 0, len(src.Subgraphs))
	for id := range src.Subgraphs {
		subIDs = append(subIDs, id)
	}
	sort.Slice(subIDs, func(i, j int) bool { return subIDs[i] < subIDs[j] })
	for _, oldID := range subIDs {
		s := src.Subgraphs[oldID]
		child := New()
		child.SchemaVersion = s.Graph.SchemaVersion
		child.Rules = s.Graph.Rules
		childIDs, err := mergeGraphInto(child, s.Graph)
		if err != nil {
			return nil, err
		}
		newID := SubgraphID(dst.allocate())
		dst.Subgraphs[newID] = &Subgraph{ID: newID, Name: s.Name, Graph: child}
		ids.Subgraphs[oldID] = newID
		inner[newID] = childIDs
	}

	groupIDs := make([]GroupID, 0, len(src.Groups))
	for id := range src.Groups {
		groupIDs = append(groupIDs, id)
	}
	sort.Slice(groupIDs, func(i, j int) bool { return groupIDs[i] < groupIDs[j] })
	for _, oldID := range groupIDs {
		gr := src.Groups[oldID]
		cp := *gr
		cp.ID = GroupID(dst.allocate())
		dst.Groups[cp.ID] = &cp
		ids.Groups[oldID] = cp.ID
	}

	nodeIDs := make([]NodeID, 0, len(src.Nodes))
	for id := range src.Nodes {
		nodeIDs = append(nodeIDs, id)
	}
	sort.Slice(nodeIDs, func(i, j int) bool { return nodeIDs[i] < nodeIDs[j] })
	for _, oldID := range nodeIDs {
		n := src.Nodes[oldID]
		cp := cloneNode(n)
		cp.ID = NodeID(dst.allocate())
		cp.Ports = nil
		cp.Boundary = nil
		if cp.Group != 0 {
			cp.Group = ids.Groups[cp.Group]
		}
		if cp.Subgraph != 0 {
			if mapped, ok := ids.Subgraphs[cp.Subgraph]; ok {
				cp.Subgraph = mapped
			} else if cp.MissingSubgraph == 0 {
				cp.MissingSubgraph = cp.Subgraph
				cp.Subgraph = 0
				cp.Placeholder = true
			}
		}
		if cp.MissingSubgraph != 0 {
			// A missing definition stays missing; there is no copy to
			// point at.
			cp.MissingSubgraph = 0
			cp.MissingSubgraph = n.MissingSubgraph
		}
		dst.Nodes[cp.ID] = cp
		dst.bumpNext(uint64(cp.ID))
		ids.Nodes[oldID] = cp.ID
	}

	portIDs := make([]PortID, 0, len(src.Ports))
	for id := range src.Ports {
		portIDs = append(portIDs, id)
	}
	sort.Slice(portIDs, func(i, j int) bool { return portIDs[i] < portIDs[j] })
	for _, oldID := range portIDs {
		p := src.Ports[oldID]
		cp := clonePort(p)
		cp.ID = PortID(dst.allocate())
		cp.Node = ids.Nodes[p.Node]
		if cp.Node == 0 {
			continue
		}
		dst.Ports[cp.ID] = cp
		dst.bumpNext(uint64(cp.ID))
		dst.Nodes[cp.Node].Ports = append(dst.Nodes[cp.Node].Ports, cp.ID)
		ids.Ports[oldID] = cp.ID
	}

	for _, oldID := range nodeIDs {
		n := src.Nodes[oldID]
		if len(n.Boundary) == 0 {
			continue
		}
		target := dst.Nodes[ids.Nodes[oldID]]
		if target == nil {
			continue
		}
		m := inner[target.Subgraph]
		for _, b := range n.Boundary {
			hostPort, ok := ids.Ports[b.HostPort]
			if !ok {
				continue
			}
			innerPort := b.InnerPort
			if m != nil {
				if mapped, ok := m.Ports[b.InnerPort]; ok {
					innerPort = mapped
				}
			}
			target.Boundary = append(target.Boundary, BoundaryBinding{HostPort: hostPort, InnerPort: innerPort})
		}
	}

	edgeIDs := make([]EdgeID, 0, len(src.Edges))
	for id := range src.Edges {
		edgeIDs = append(edgeIDs, id)
	}
	sort.Slice(edgeIDs, func(i, j int) bool { return edgeIDs[i] < edgeIDs[j] })
	for _, oldID := range edgeIDs {
		e := src.Edges[oldID]
		from, okFrom := ids.Ports[e.From]
		to, okTo := ids.Ports[e.To]
		if !okFrom || !okTo {
			continue
		}
		cp := &Edge{
			ID: EdgeID(dst.allocate()), From: from, To: to, Label: e.Label,
			Points: append([]Point(nil), e.Points...),
		}
		dst.Edges[cp.ID] = cp
		dst.bumpNext(uint64(cp.ID))
		ids.Edges[oldID] = cp.ID
	}

	annIDs := make([]AnnotationID, 0, len(src.Annotations))
	for id := range src.Annotations {
		annIDs = append(annIDs, id)
	}
	sort.Slice(annIDs, func(i, j int) bool { return annIDs[i] < annIDs[j] })
	for _, oldID := range annIDs {
		a := src.Annotations[oldID]
		cp := *a
		cp.ID = AnnotationID(dst.allocate())
		cp.Anchor = ids.Nodes[a.Anchor]
		dst.Annotations[cp.ID] = &cp
		dst.bumpNext(uint64(cp.ID))
		ids.Annotations[oldID] = cp.ID
	}
	dst.Variables = append(dst.Variables, cloneVariables(src.Variables)...)
	dst.touch()
	return ids, nil
}

// SubgraphFor returns the definition hosted by a node.
func (g *Graph) SubgraphFor(node NodeID) (*Subgraph, bool) {
	n := g.Nodes[node]
	if n == nil || n.Subgraph == 0 {
		return nil, false
	}
	s := g.Subgraphs[n.Subgraph]
	return s, s != nil
}

// BoundaryPorts returns a host's proxy ports in Boundary order. A binding
// whose proxy port is gone is skipped.
func (g *Graph) BoundaryPorts(host NodeID) []*Port {
	n := g.Nodes[host]
	if n == nil {
		return nil
	}
	out := make([]*Port, 0, len(n.Boundary))
	for _, b := range n.Boundary {
		if p := g.Ports[b.HostPort]; p != nil {
			out = append(out, p)
		}
	}
	return out
}

// BoundaryPortFor returns the host proxy bound to an inner port.
func (g *Graph) BoundaryPortFor(host NodeID, inner PortID) (*Port, bool) {
	n := g.Nodes[host]
	if n == nil {
		return nil, false
	}
	for _, b := range n.Boundary {
		if b.InnerPort == inner {
			if p := g.Ports[b.HostPort]; p != nil {
				return p, true
			}
		}
	}
	return nil, false
}

// AddBoundaryPort adds a proxy port to a subgraph host and binds it to a port
// inside the definition. The proxy keeps the inner port's direction, type and
// cardinality; key empty uses the inner key. Edges attach to the proxy and
// become crossings when the subgraph is expanded.
func (g *Graph) AddBoundaryPort(host NodeID, inner PortID, key, name string) (*Port, error) {
	if g == nil {
		return nil, ErrNoGraph
	}
	n := g.Nodes[host]
	if n == nil {
		return nil, ErrNoNode
	}
	if n.Subgraph == 0 || g.Subgraphs[n.Subgraph] == nil {
		return nil, ErrNoSubgraph
	}
	sub := g.Subgraphs[n.Subgraph]
	ip := sub.Graph.Ports[inner]
	if ip == nil {
		return nil, ErrNoPort
	}
	if sub.Graph.Nodes[ip.Node] == nil {
		return nil, ErrNoNode
	}
	for _, b := range n.Boundary {
		if b.InnerPort == inner {
			return nil, fmt.Errorf("graph: inner port %d is already promoted", inner)
		}
	}
	if key == "" {
		key = ip.Key
	}
	display := name
	if display == "" {
		display = ip.Name
	}
	p, err := g.AddPort(host, PortSpec{
		Key: key, Name: display, Direction: ip.Direction, DataType: ip.DataType,
		MaxConnections: ip.MaxConnections, Required: ip.Required, Default: cloneValue(ip.Default),
	})
	if err != nil {
		return nil, err
	}
	n.Boundary = append(n.Boundary, BoundaryBinding{HostPort: p.ID, InnerPort: inner})
	g.touch()
	return p, nil
}

// RemoveBoundaryPort removes a host proxy and its binding. Edges attached to
// the proxy go with it; the inner port and its edges are untouched.
func (g *Graph) RemoveBoundaryPort(host NodeID, hostPort PortID) error {
	if g == nil {
		return ErrNoGraph
	}
	n := g.Nodes[host]
	if n == nil {
		return ErrNoNode
	}
	idx := -1
	for i, b := range n.Boundary {
		if b.HostPort == hostPort {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("graph: port %d is not a boundary proxy", hostPort)
	}
	n.Boundary = append(n.Boundary[:idx], n.Boundary[idx+1:]...)
	g.RemovePort(hostPort)
	g.touch()
	return nil
}

// NewAddBoundaryPort returns a snapshot command that promotes an inner port,
// or an error when the host, definition or inner port is invalid.
func NewAddBoundaryPort(g *Graph, host NodeID, inner PortID, key, name string) (*SnapshotCommand, error) {
	if g == nil {
		return nil, ErrNoGraph
	}
	work := g.Clone()
	if _, err := work.AddBoundaryPort(host, inner, key, name); err != nil {
		return nil, err
	}
	return NewSnapshot("Promote port", g, work), nil
}

// NewRemoveBoundaryPort returns a snapshot command that removes a promoted
// port, or an error when the binding does not exist.
func NewRemoveBoundaryPort(g *Graph, host NodeID, hostPort PortID) (*SnapshotCommand, error) {
	if g == nil {
		return nil, ErrNoGraph
	}
	work := g.Clone()
	if err := work.RemoveBoundaryPort(host, hostPort); err != nil {
		return nil, err
	}
	return NewSnapshot("Demote port", g, work), nil
}

// NewCollapseCommand builds a command that replaces nodes with a subgraph
// node. The selected nodes, their internal edges, and any group wholly inside
// the selection move into the definition. An edge that crosses the boundary
// becomes a proxy port on the host node and stays connected to its outside
// endpoint.
func NewCollapseCommand(g *Graph, ids []NodeID, name string, reg *Registry) (*SnapshotCommand, error) {
	if g == nil {
		return nil, ErrNoGraph
	}
	before := g.Clone()
	work := g.Clone()
	selected := map[NodeID]bool{}
	for _, id := range ids {
		if work.Nodes[id] != nil {
			selected[id] = true
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("graph: collapse needs at least one node")
	}

	// Build the definition's source graph with the selection's internal edges.
	src := New()
	src.Rules = work.Rules
	for _, id := range sortedNodeIDs(selected) {
		src.Nodes[id] = cloneNode(work.Nodes[id])
		for _, pid := range work.Nodes[id].Ports {
			if p := work.Ports[pid]; p != nil {
				src.Ports[pid] = clonePort(p)
			}
		}
	}
	fullGroups := map[GroupID]bool{}
	for gid, gr := range work.Groups {
		members := work.Members(gid)
		if len(members) == 0 {
			continue
		}
		all := true
		for _, id := range members {
			if !selected[id] {
				all = false
				break
			}
		}
		if all {
			cp := *gr
			src.Groups[gid] = &cp
			fullGroups[gid] = true
		}
	}
	for _, id := range sortedNodeIDs(selected) {
		if !fullGroups[work.Nodes[id].Group] {
			src.Nodes[id].Group = 0
		}
	}
	for _, e := range work.Edges {
		a, b := work.Ports[e.From], work.Ports[e.To]
		if a == nil || b == nil || !selected[a.Node] || !selected[b.Node] {
			continue
		}
		src.Edges[e.ID] = cloneEdge(e)
	}

	bounds := Rect{}
	for id := range selected {
		bounds = bounds.Union(work.NodeBounds(work.Nodes[id], reg))
	}
	host := &Node{Type: SubgraphNodeType, TypeVersion: 1, Title: name, Position: Point{X: bounds.X, Y: bounds.Y}}
	if err := work.InsertNode(host); err != nil {
		return nil, err
	}

	sg := New()
	sg.SchemaVersion = CurrentSchemaVersion
	sg.Rules = work.Rules
	maps, err := mergeGraphInto(sg, src)
	if err != nil {
		return nil, err
	}

	// A crossing edge gets a proxy port on the host and keeps its outside
	// endpoint connected. The boundary remembers the inner port.
	keySeq := 0
	uniqueKey := func(prefix string) string {
		for {
			keySeq++
			key := fmt.Sprintf("%s%d", prefix, keySeq)
			exists := false
			for _, p := range work.PortsOf(host.ID) {
				if p.Key == key {
					exists = true
					break
				}
			}
			if !exists {
				return key
			}
		}
	}
	type crossingInfo struct {
		edge   *Edge
		inside PortID
	}
	var crossings []crossingInfo
	proxyByInner := map[PortID]PortID{}
	for _, e := range work.SortedEdges() {
		a, b := work.Ports[e.From], work.Ports[e.To]
		if a == nil || b == nil {
			continue
		}
		inA, inB := selected[a.Node], selected[b.Node]
		if inA == inB {
			continue
		}
		var inside *Port
		if inA {
			inside = a
		} else {
			inside = b
		}
		prefix := "in"
		if inside.Direction == Out {
			prefix = "out"
		}
		spec := PortSpec{
			Key:            uniqueKey(prefix),
			Name:           inside.Name,
			Direction:      inside.Direction,
			DataType:       inside.DataType,
			MaxConnections: inside.MaxConnections,
			Required:       inside.Required,
		}
		proxy, err := work.AddPort(host.ID, spec)
		if err != nil {
			return nil, err
		}
		host.Boundary = append(host.Boundary, BoundaryBinding{HostPort: proxy.ID, InnerPort: maps.Ports[inside.ID]})
		proxyByInner[inside.ID] = proxy.ID
		crossings = append(crossings, crossingInfo{edge: e, inside: inside.ID})
		// Take the original crossing away before its replacement is added:
		// the outside input may be single-connection, and both edges would
		// briefly land on it.
		work.RemoveEdge(e.ID)
	}
	for _, x := range crossings {
		a, b := work.Ports[x.edge.From], work.Ports[x.edge.To]
		if a == nil || b == nil {
			continue
		}
		proxy := proxyByInner[x.inside]
		if proxy == 0 {
			continue
		}
		var from, to PortID
		if selected[a.Node] {
			from, to = proxy, b.ID
		} else {
			from, to = a.ID, proxy
		}
		if _, check := work.AddEdge(reg, from, to); !check.Allowed {
			return nil, fmt.Errorf("graph: collapsing would break edge %d: %s", x.edge.ID, check.Message)
		}
	}
	work.RemoveNodes(sortedNodeIDs(selected))
	for gid := range fullGroups {
		delete(work.Groups, gid)
	}

	subID := SubgraphID(work.allocate())
	work.Subgraphs[subID] = &Subgraph{ID: subID, Name: name, Graph: sg}
	host.Subgraph = subID
	host.TypeVersion = 1
	work.touch()
	return NewSnapshot("Collapse", before, work), nil
}

// NewExpandCommand replaces a subgraph node with its definition's contents.
// External edges are rewired to the inner ports they stood for; a connection
// the target's rules now reject is returned as Dangling and left out.
func NewExpandCommand(g *Graph, node NodeID, reg *Registry) (*SnapshotCommand, []Dangling, error) {
	if g == nil {
		return nil, nil, ErrNoGraph
	}
	before := g.Clone()
	work := g.Clone()
	host := work.Nodes[node]
	if host == nil {
		return nil, nil, ErrNoNode
	}
	if host.Subgraph == 0 {
		return nil, nil, ErrNoSubgraph
	}
	sub := work.Subgraphs[host.Subgraph]
	if sub == nil {
		return nil, nil, ErrNoSubgraph
	}
	type crossing struct {
		outside PortID
		inner   PortID
		edge    *Edge
	}
	var crossings []crossing
	boundary := map[PortID]PortID{}
	for _, b := range host.Boundary {
		boundary[b.HostPort] = b.InnerPort
	}
	for _, e := range work.SortedEdges() {
		a, b := work.Ports[e.From], work.Ports[e.To]
		if a == nil || b == nil {
			continue
		}
		if a.Node == node {
			if inner, ok := boundary[e.From]; ok {
				crossings = append(crossings, crossing{outside: e.To, inner: inner, edge: e})
			}
		} else if b.Node == node {
			if inner, ok := boundary[e.To]; ok {
				crossings = append(crossings, crossing{outside: e.From, inner: inner, edge: e})
			}
		}
	}
	work.RemoveNodes([]NodeID{node})
	maps, err := mergeGraphInto(work, sub.Graph)
	if err != nil {
		return nil, nil, err
	}
	var dangling []Dangling
	for _, x := range crossings {
		outer := work.Ports[x.outside]
		innerID := maps.Ports[x.inner]
		inner := work.Ports[innerID]
		if outer == nil || inner == nil {
			continue
		}
		var from, to PortID
		if outer.Direction == Out {
			from, to = outer.ID, inner.ID
		} else {
			from, to = inner.ID, outer.ID
		}
		if _, check := work.AddEdge(reg, from, to); !check.Allowed {
			dangling = append(dangling, Dangling{
				Edge: x.edge.ID, FromPort: from, ToPort: to,
				From: portNode(work, from), To: portNode(work, to),
				FromTitle: portTitle(work, from), ToTitle: portTitle(work, to),
				Reason: string(check.Issue),
			})
		}
	}
	// Drop the definition when no remaining node hosts it.
	used := false
	for _, n := range work.Nodes {
		if n.Subgraph == host.Subgraph {
			used = true
			break
		}
	}
	if !used {
		delete(work.Subgraphs, host.Subgraph)
	}
	work.touch()
	return NewSnapshot("Expand", before, work), dangling, nil
}

func portNode(g *Graph, id PortID) NodeID {
	if p := g.Ports[id]; p != nil {
		return p.Node
	}
	return 0
}

func portTitle(g *Graph, id PortID) string {
	p := g.Ports[id]
	if p == nil {
		return ""
	}
	if n := g.Nodes[p.Node]; n != nil {
		return n.Title
	}
	return ""
}
