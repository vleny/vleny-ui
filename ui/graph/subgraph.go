package graph

import (
	"fmt"
	"slices"
)

// idMaps records how a source graph's IDs became the target graph's IDs.
type idMaps struct {
	Nodes       map[NodeID]NodeID
	Ports       map[PortID]PortID
	Edges       map[EdgeID]EdgeID
	Groups      map[GroupID]GroupID
	Annotations map[AnnotationID]AnnotationID
	Bundles     map[BundleID]BundleID
	Bookmarks   map[BookmarkID]BookmarkID
	Subgraphs   map[SubgraphID]SubgraphID
}

func newIDMaps() *idMaps {
	return &idMaps{
		Nodes:       map[NodeID]NodeID{},
		Ports:       map[PortID]PortID{},
		Edges:       map[EdgeID]EdgeID{},
		Groups:      map[GroupID]GroupID{},
		Annotations: map[AnnotationID]AnnotationID{},
		Bundles:     map[BundleID]BundleID{},
		Bookmarks:   map[BookmarkID]BookmarkID{},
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

	for _, s := range src.SortedSubgraphs() {
		if s == nil || s.Graph == nil {
			continue
		}
		child := New()
		child.SchemaVersion = s.Graph.SchemaVersion
		child.SetRules(s.Graph.Rules())
		childIDs, err := mergeGraphInto(child, s.Graph)
		if err != nil {
			return nil, err
		}
		newID := SubgraphID(dst.allocate())
		dst.subgraphs.set(newID, &Subgraph{ID: newID, Name: s.Name, Graph: child})
		ids.Subgraphs[s.ID] = newID
		inner[newID] = childIDs
	}

	groupIDs := make([]GroupID, 0, src.GroupCount())
	for id := range src.Groups() {
		groupIDs = append(groupIDs, id)
	}
	slices.Sort(groupIDs)
	for _, oldID := range groupIDs {
		gr := src.Group(oldID)
		if gr == nil {
			continue
		}
		cp := *gr
		cp.ID = GroupID(dst.allocate())
		dst.groups.set(cp.ID, &cp)
		ids.Groups[oldID] = cp.ID
	}

	nodeIDs := make([]NodeID, 0, src.NodeCount())
	for id := range src.Nodes() {
		nodeIDs = append(nodeIDs, id)
	}
	slices.Sort(nodeIDs)
	for _, oldID := range nodeIDs {
		n := src.Node(oldID)
		if n == nil {
			continue
		}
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
			// A missing definition stays missing; there is no copy to point at.
			cp.MissingSubgraph = n.MissingSubgraph
		}
		dst.nodes.set(cp.ID, cp)
		dst.bumpNext(uint64(cp.ID))
		ids.Nodes[oldID] = cp.ID
	}

	portIDs := make([]PortID, 0, src.PortCount())
	for id := range src.Ports() {
		portIDs = append(portIDs, id)
	}
	slices.Sort(portIDs)
	for _, oldID := range portIDs {
		p := src.Port(oldID)
		if p == nil {
			continue
		}
		cp := clonePort(p)
		cp.ID = PortID(dst.allocate())
		cp.Node = ids.Nodes[p.Node]
		if cp.Node == 0 {
			continue
		}
		dst.ports.set(cp.ID, cp)
		dst.bumpNext(uint64(cp.ID))
		dst.Node(cp.Node).Ports = append(dst.Node(cp.Node).Ports, cp.ID)
		ids.Ports[oldID] = cp.ID
	}

	for _, oldID := range nodeIDs {
		n := src.Node(oldID)
		if n == nil || len(n.Boundary) == 0 {
			continue
		}
		target := dst.Node(ids.Nodes[oldID])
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

	edgeIDs := make([]EdgeID, 0, src.EdgeCount())
	for id := range src.Edges() {
		edgeIDs = append(edgeIDs, id)
	}
	slices.Sort(edgeIDs)
	for _, oldID := range edgeIDs {
		e := src.Edge(oldID)
		if e == nil {
			continue
		}
		from, okFrom := ids.Ports[e.From]
		to, okTo := ids.Ports[e.To]
		if !okFrom || !okTo {
			continue
		}
		cp := &Edge{
			ID: EdgeID(dst.allocate()), From: from, To: to, Label: e.Label,
			Points: slices.Clone(e.Points),
		}
		dst.edges.set(cp.ID, cp)
		dst.bumpNext(uint64(cp.ID))
		ids.Edges[oldID] = cp.ID
	}

	annIDs := make([]AnnotationID, 0, src.AnnotationCount())
	for id := range src.Annotations() {
		annIDs = append(annIDs, id)
	}
	slices.Sort(annIDs)
	for _, oldID := range annIDs {
		a := src.Annotation(oldID)
		if a == nil {
			continue
		}
		cp := *a
		cp.ID = AnnotationID(dst.allocate())
		cp.Anchor = ids.Nodes[a.Anchor]
		dst.annotations.set(cp.ID, &cp)
		dst.bumpNext(uint64(cp.ID))
		ids.Annotations[oldID] = cp.ID
	}
	for _, b := range src.SortedBundles() {
		if b == nil {
			continue
		}
		members := make([]EdgeID, 0, len(b.Edges))
		for _, id := range b.Edges {
			if mapped, ok := ids.Edges[id]; ok {
				members = append(members, mapped)
			}
		}
		cp := &Bundle{
			ID: BundleID(dst.allocate()), At: b.At, Title: b.Title, Color: b.Color,
			Edges: members,
		}
		dst.bundles.set(cp.ID, cp)
		dst.bumpNext(uint64(cp.ID))
		ids.Bundles[b.ID] = cp.ID
	}
	bmIDs := make([]BookmarkID, 0, src.BookmarkCount())
	for id := range src.Bookmarks() {
		bmIDs = append(bmIDs, id)
	}
	slices.Sort(bmIDs)
	for _, oldID := range bmIDs {
		b := src.Bookmark(oldID)
		if b == nil {
			continue
		}
		cp := *b
		cp.ID = BookmarkID(dst.allocate())
		dst.bookmarks.set(cp.ID, &cp)
		dst.bumpNext(uint64(cp.ID))
		ids.Bookmarks[oldID] = cp.ID
	}
	dst.variables = append(dst.variables, cloneVariables(src.variables)...)
	dst.reindex()
	dst.touch()
	return ids, nil
}

// SubgraphFor returns the definition hosted by a node.
func (g *Graph) SubgraphFor(node NodeID) (*Subgraph, bool) {
	n := g.Node(node)
	if n == nil || n.Subgraph == 0 {
		return nil, false
	}
	s := g.Subgraph(n.Subgraph)
	return s, s != nil
}

// BoundaryPorts returns a host's proxy ports in Boundary order. A binding
// whose proxy port is gone is skipped.
func (g *Graph) BoundaryPorts(host NodeID) []*Port {
	n := g.Node(host)
	if n == nil {
		return nil
	}
	out := make([]*Port, 0, len(n.Boundary))
	for _, b := range n.Boundary {
		if p := g.Port(b.HostPort); p != nil {
			out = append(out, p)
		}
	}
	return out
}

// BoundaryPortFor returns the host proxy bound to an inner port.
func (g *Graph) BoundaryPortFor(host NodeID, inner PortID) (*Port, bool) {
	n := g.Node(host)
	if n == nil {
		return nil, false
	}
	for _, b := range n.Boundary {
		if b.InnerPort == inner {
			if p := g.Port(b.HostPort); p != nil {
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
	n := g.Node(host)
	if n == nil {
		return nil, ErrNoNode
	}
	if n.Subgraph == 0 || g.Subgraph(n.Subgraph) == nil {
		return nil, ErrNoSubgraph
	}
	sub := g.Subgraph(n.Subgraph)
	ip := sub.Graph.Port(inner)
	if ip == nil {
		return nil, ErrNoPort
	}
	if sub.Graph.Node(ip.Node) == nil {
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
	n := g.Node(host)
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
		if work.Node(id) != nil {
			selected[id] = true
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("graph: collapse needs at least one node")
	}

	// Build the definition's source graph with the selection's internal edges.
	src := New()
	src.SetRules(work.Rules())
	for _, id := range sortedNodeIDs(selected) {
		n := cloneNode(work.Node(id))
		src.nodes.set(id, n)
		for _, pid := range n.Ports {
			if p := work.Port(pid); p != nil {
				src.ports.set(pid, clonePort(p))
			}
		}
	}
	fullGroups := map[GroupID]bool{}
	for _, gr := range work.Groups() {
		members := work.Members(gr.ID)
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
			src.groups.set(gr.ID, &cp)
			fullGroups[gr.ID] = true
		}
	}
	for _, id := range sortedNodeIDs(selected) {
		if !fullGroups[work.Node(id).Group] {
			src.Node(id).Group = 0
		}
	}
	for _, e := range work.Edges() {
		a, b := work.Port(e.From), work.Port(e.To)
		if a == nil || b == nil || !selected[a.Node] || !selected[b.Node] {
			continue
		}
		src.edges.set(e.ID, cloneEdge(e))
	}
	// A tie whose every wire is internal moves with the selection; a tie
	// that crosses the boundary keeps its remaining members in the host.
	for _, b := range work.SortedBundles() {
		if b == nil || len(b.Edges) == 0 {
			continue
		}
		internal := true
		for _, id := range b.Edges {
			if src.edges.get(id) == nil {
				internal = false
				break
			}
		}
		if !internal {
			continue
		}
		cp := *b
		cp.Edges = slices.Clone(b.Edges)
		src.bundles.set(cp.ID, &cp)
	}
	src.reindex()

	bounds := Rect{}
	for id := range selected {
		bounds = bounds.Union(work.NodeBounds(work.Node(id), reg))
	}
	host := &Node{Type: SubgraphNodeType, TypeVersion: 1, Title: name, Position: Point{X: bounds.X, Y: bounds.Y}}
	if err := work.InsertNode(host); err != nil {
		return nil, err
	}

	// A selected node may host a subgraph. Copy those definitions into the
	// source graph so mergeGraphInto can remap the reference instead of
	// turning the node into a placeholder.
	for _, id := range sortedNodeIDs(selected) {
		n := work.Node(id)
		if n == nil || n.Subgraph == 0 {
			continue
		}
		if def := work.Subgraph(n.Subgraph); def != nil && def.Graph != nil {
			src.subgraphs.set(def.ID, &Subgraph{ID: def.ID, Name: def.Name, Graph: def.Graph.Clone()})
		}
	}

	sg := New()
	sg.SchemaVersion = CurrentSchemaVersion
	sg.SetRules(work.Rules())
	maps, err := mergeGraphInto(sg, src)
	if err != nil {
		return nil, err
	}

	// Snapshot the host's ties before crossing edges are removed and rewired;
	// their old wire IDs are mapped to the replacement edges below.
	type bundleSnap struct {
		bundle Bundle
		edges  []EdgeID
	}
	var bundleSnaps []bundleSnap
	for _, b := range work.SortedBundles() {
		if b == nil {
			continue
		}
		cp := *b
		bundleSnaps = append(bundleSnaps, bundleSnap{bundle: cp, edges: slices.Clone(b.Edges)})
	}
	rewired := map[EdgeID]EdgeID{}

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
		a, b := work.Port(e.From), work.Port(e.To)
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
		if proxyByInner[inside.ID] == 0 {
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
		}
		crossings = append(crossings, crossingInfo{edge: e, inside: inside.ID})
		// Take the original crossing away before its replacement is added:
		// the outside input may be single-connection, and both edges would
		// briefly land on it.
		work.RemoveEdge(e.ID)
	}
	for _, x := range crossings {
		a, b := work.Port(x.edge.From), work.Port(x.edge.To)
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
		added, check := work.AddEdge(reg, from, to)
		if !check.Allowed {
			return nil, fmt.Errorf("graph: collapsing would break edge %d: %s", x.edge.ID, check.Message)
		}
		if added != nil {
			rewired[x.edge.ID] = added.ID
		}
	}
	if len(bundleSnaps) > 0 {
		for _, b := range work.SortedBundles() {
			if b != nil {
				work.bundles.del(b.ID)
			}
		}
		for _, snap := range bundleSnaps {
			cp := snap.bundle
			edges := make([]EdgeID, 0, len(snap.edges))
			seen := make(map[EdgeID]bool, len(snap.edges))
			for _, id := range snap.edges {
				if mapped, ok := rewired[id]; ok {
					id = mapped
				} else if src.edges.get(id) != nil {
					// An internal wire moved into the definition.
					continue
				} else if work.edges.get(id) == nil {
					continue
				}
				if seen[id] {
					continue
				}
				seen[id] = true
				edges = append(edges, id)
			}
			slices.Sort(edges)
			cp.Edges = edges
			work.bundles.set(cp.ID, &cp)
		}
		work.reindexBundles()
	}
	work.RemoveNodes(sortedNodeIDs(selected))
	for gid := range fullGroups {
		delete(work.groupNodes, gid)
		work.groups.del(gid)
	}

	subID := SubgraphID(work.allocate())
	work.subgraphs.set(subID, &Subgraph{ID: subID, Name: name, Graph: sg})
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
	host := work.Node(node)
	if host == nil {
		return nil, nil, ErrNoNode
	}
	if host.Subgraph == 0 {
		return nil, nil, ErrNoSubgraph
	}
	sub := work.Subgraph(host.Subgraph)
	if sub == nil {
		return nil, nil, ErrNoSubgraph
	}
	type crossing struct {
		outside PortID
		inner   PortID
		edge    *Edge
	}
	var crossings []crossing
	var dangling []Dangling
	boundary := map[PortID]PortID{}
	for _, b := range host.Boundary {
		boundary[b.HostPort] = b.InnerPort
	}
	for _, e := range work.SortedEdges() {
		a, b := work.Port(e.From), work.Port(e.To)
		if a == nil || b == nil {
			continue
		}
		aHost, bHost := a.Node == node, b.Node == node
		if !aHost && !bHost {
			continue
		}
		switch {
		case aHost && bHost:
			d := danglingOf(work, e)
			d.Reason = string(ConnectSelfLoop)
			dangling = append(dangling, d)
		case aHost:
			if inner, ok := boundary[e.From]; ok {
				crossings = append(crossings, crossing{outside: e.To, inner: inner, edge: e})
			} else {
				d := danglingOf(work, e)
				d.Reason = string(ConnectMissingPort)
				dangling = append(dangling, d)
			}
		default:
			if inner, ok := boundary[e.To]; ok {
				crossings = append(crossings, crossing{outside: e.From, inner: inner, edge: e})
			} else {
				d := danglingOf(work, e)
				d.Reason = string(ConnectMissingPort)
				dangling = append(dangling, d)
			}
		}
	}
	work.RemoveNodes([]NodeID{node})
	maps, err := mergeGraphInto(work, sub.Graph)
	if err != nil {
		return nil, nil, err
	}
	for _, x := range crossings {
		outer := work.Port(x.outside)
		innerID := maps.Ports[x.inner]
		inner := work.Port(innerID)
		if outer == nil || inner == nil {
			d := danglingOf(before, x.edge)
			d.Reason = string(ConnectMissingPort)
			dangling = append(dangling, d)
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
	for _, n := range work.Nodes() {
		if n.Subgraph == host.Subgraph {
			used = true
			break
		}
	}
	if !used {
		work.subgraphs.del(host.Subgraph)
	}
	work.touch()
	return NewSnapshot("Expand", before, work), dangling, nil
}

func portNode(g *Graph, id PortID) NodeID {
	if p := g.Port(id); p != nil {
		return p.Node
	}
	return 0
}

func portTitle(g *Graph, id PortID) string {
	p := g.Port(id)
	if p == nil {
		return ""
	}
	if n := g.Node(p.Node); n != nil {
		return n.Title
	}
	return ""
}
