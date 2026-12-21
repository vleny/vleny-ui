package graph

import (
	"container/heap"
	"fmt"
	"slices"
)

// ConnectIssue explains why a connection was allowed or rejected. The zero
// value is an allowed connection.
type ConnectIssue string

const (
	ConnectOK             ConnectIssue = ""
	ConnectMissingPort    ConnectIssue = "missing-port"
	ConnectWrongDirection ConnectIssue = "wrong-direction"
	ConnectSelfLoop       ConnectIssue = "self-loop"
	ConnectDuplicate      ConnectIssue = "duplicate-edge"
	ConnectPortFull       ConnectIssue = "port-full"
	ConnectTypeMismatch   ConnectIssue = "type-mismatch"
	ConnectCycle          ConnectIssue = "cycle"
)

// ConnectCheck is the result of testing one output-to-input connection.
type ConnectCheck struct {
	Allowed    bool
	Issue      ConnectIssue
	Conversion ConversionKind
	Message    string
}

func rejected(issue ConnectIssue, format string, args ...any) ConnectCheck {
	return ConnectCheck{Allowed: false, Issue: issue, Message: fmt.Sprintf(format, args...)}
}

// CheckConnect tests an edge from an output port to an input port against the
// graph rules, port cardinality and the registry's type conversions. It
// changes nothing.
func (g *Graph) CheckConnect(reg *Registry, from, to PortID) ConnectCheck {
	return g.checkConnect(reg, from, to, 0)
}

// CheckConnectExcluding tests a connection as if the edge ignore were already
// gone. A reconnect that replaces an edge uses it so the old wire does not
// count against a port's capacity or look like a duplicate.
func (g *Graph) CheckConnectExcluding(reg *Registry, from, to PortID, ignore EdgeID) ConnectCheck {
	return g.checkConnect(reg, from, to, ignore)
}

func (g *Graph) checkConnect(reg *Registry, from, to PortID, ignore EdgeID) ConnectCheck {
	if g == nil {
		return rejected(ConnectMissingPort, "graph is nil")
	}
	out := g.Port(from)
	in := g.Port(to)
	switch {
	case out == nil || in == nil:
		return rejected(ConnectMissingPort, "port does not exist")
	case out.Direction != Out:
		return rejected(ConnectWrongDirection, "edge must start at an output port")
	case in.Direction != In:
		return rejected(ConnectWrongDirection, "edge must end at an input port")
	case out.Node == in.Node && !g.rules.AllowSelfLoops:
		return rejected(ConnectSelfLoop, "a node cannot connect to itself")
	}
	if g.hasEdgeBetween(from, to, ignore) {
		return rejected(ConnectDuplicate, "the connection already exists")
	}
	if check := g.capacity(from, to, ignore); !check.Allowed {
		return check
	}
	check := ConnectCheck{Allowed: true}
	if !g.rules.SkipTypeCheck {
		kind, ok := conversionBetween(reg, out.DataType, in.DataType)
		if !ok {
			return rejected(ConnectTypeMismatch, "cannot connect %q to %q", out.DataType, in.DataType)
		}
		if kind == ExplicitConversion && g.rules.RejectConversions {
			return rejected(ConnectTypeMismatch, "conversion from %q to %q is not allowed", out.DataType, in.DataType)
		}
		check.Conversion = kind
	}
	if g.rules.Acyclic && g.wouldCreateCycle(out.Node, in.Node) {
		return rejected(ConnectCycle, "the connection would create a cycle")
	}
	return check
}

func (g *Graph) hasEdgeBetween(from, to PortID, ignore EdgeID) bool {
	for _, id := range g.portEdges[from] {
		if id == ignore {
			continue
		}
		if e := g.Edge(id); e != nil && e.From == from && e.To == to {
			return true
		}
	}
	return false
}

func (g *Graph) capacity(from, to PortID, ignore EdgeID) ConnectCheck {
	out := g.Port(from)
	in := g.Port(to)
	fanOut, fanIn := 0, 0
	for _, id := range g.portEdges[from] {
		if id != ignore {
			fanOut++
		}
	}
	for _, id := range g.portEdges[to] {
		if id != ignore {
			fanIn++
		}
	}
	outLimit := out.MaxConnections
	if outLimit == 0 {
		outLimit = MultiConnection
	}
	inLimit := in.MaxConnections
	if inLimit == 0 {
		inLimit = 1
	}
	if outLimit >= 0 && fanOut >= outLimit {
		return rejected(ConnectPortFull, "output port is full")
	}
	if inLimit >= 0 && fanIn >= inLimit {
		return rejected(ConnectPortFull, "input port is full")
	}
	if g.rules.MaxFanOut > 0 && fanOut >= g.rules.MaxFanOut {
		return rejected(ConnectPortFull, "output fan-out limit reached")
	}
	if g.rules.MaxFanIn > 0 && fanIn >= g.rules.MaxFanIn {
		return rejected(ConnectPortFull, "input fan-in limit reached")
	}
	return ConnectCheck{Allowed: true}
}

// Converts reports how a value of type from reaches type to and whether the
// registry accepts the pair. It is the type-only part of CheckConnect, for a
// picker that filters candidate node types before any port exists.
func (r *Registry) Converts(from, to DataTypeID) (ConversionKind, bool) {
	return conversionBetween(r, from, to)
}

// conversionBetween says how a value of type from reaches type to. An empty
// type or AnyType matches without a conversion.
func conversionBetween(reg *Registry, from, to DataTypeID) (ConversionKind, bool) {
	switch {
	case from == "" || to == "" || from == AnyType || to == AnyType:
		return NoConversion, true
	case from == to:
		return NoConversion, true
	case reg == nil:
		// A nil registry has no type system, so it accepts every pair.
		return NoConversion, true
	}
	if c, ok := reg.Conversion(from, to); ok {
		if c.Explicit {
			return ExplicitConversion, true
		}
		return ImplicitConversion, true
	}
	return NoConversion, false
}

// AddEdge connects an output port to an input port after CheckConnect. It
// returns the edge or the check that rejected it.
func (g *Graph) AddEdge(reg *Registry, from, to PortID) (*Edge, ConnectCheck) {
	check := g.CheckConnect(reg, from, to)
	if !check.Allowed {
		return nil, check
	}
	g.ensure()
	e := &Edge{ID: EdgeID(g.allocate()), From: from, To: to}
	g.edges.set(e.ID, e)
	g.indexEdge(e)
	g.touch()
	return e, check
}

// InsertEdge restores an edge with its identity, for decoding and commands. It
// does not check the rules; the caller has already captured a valid edge.
func (g *Graph) InsertEdge(e *Edge) error {
	if g == nil {
		return ErrNoGraph
	}
	if e == nil || e.ID == 0 {
		return fmt.Errorf("graph: edge needs an ID")
	}
	g.ensure()
	if g.Port(e.From) == nil || g.Port(e.To) == nil {
		return fmt.Errorf("graph: edge %d has a dangling port", e.ID)
	}
	if g.edges.get(e.ID) != nil {
		return fmt.Errorf("graph: edge %d already exists", e.ID)
	}
	cp := cloneEdge(e)
	g.edges.set(cp.ID, cp)
	g.indexEdge(cp)
	g.bumpNext(uint64(e.ID))
	g.touch()
	return nil
}

// RemoveEdge deletes an edge.
func (g *Graph) RemoveEdge(id EdgeID) {
	if g == nil {
		return
	}
	if e := g.edges.get(id); e != nil {
		g.removeEdgeRaw(e)
		g.pruneBundles()
		g.touch()
	}
}

func (g *Graph) removeEdgeRaw(e *Edge) {
	if e == nil {
		return
	}
	g.unindexEdge(e)
	g.edges.del(e.ID)
}

// TopoSort returns the nodes in dependency order: every edge's source comes
// before its target. It is deterministic, ordered by ID within each ready set.
// ok is false when the graph has a cycle, and the returned order then holds the
// nodes that could be sorted.
func (g *Graph) TopoSort() (order []NodeID, ok bool) {
	if g == nil {
		return nil, true
	}
	indeg := make(map[NodeID]int, g.NodeCount())
	out := make(map[NodeID][]NodeID, g.NodeCount())
	for id := range g.Nodes() {
		indeg[id] = 0
	}
	for _, e := range g.Edges() {
		from, to := g.Port(e.From), g.Port(e.To)
		if from == nil || to == nil {
			continue
		}
		if g.Node(from.Node) == nil || g.Node(to.Node) == nil {
			continue
		}
		// Keep a self-loop: its node cannot be ready before itself, so it
		// stays out of the order and reports the cycle.
		out[from.Node] = append(out[from.Node], to.Node)
		indeg[to.Node]++
	}
	ready := make(nodeIDHeap, 0, len(indeg))
	for id, d := range indeg {
		if d == 0 {
			ready = append(ready, id)
		}
	}
	heap.Init(&ready)
	order = make([]NodeID, 0, len(indeg))
	for ready.Len() > 0 {
		id := heap.Pop(&ready).(NodeID)
		order = append(order, id)
		for _, next := range out[id] {
			indeg[next]--
			if indeg[next] == 0 {
				heap.Push(&ready, next)
			}
		}
	}
	return order, len(order) == len(indeg)
}

// nodeIDHeap keeps the topological ready set ordered by ID without re-sorting
// the whole remainder after every pop.
type nodeIDHeap []NodeID

func (h nodeIDHeap) Len() int           { return len(h) }
func (h nodeIDHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h nodeIDHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *nodeIDHeap) Push(x any)        { *h = append(*h, x.(NodeID)) }
func (h *nodeIDHeap) Pop() any {
	old := *h
	n := len(old)
	v := old[n-1]
	*h = old[:n-1]
	return v
}

// HasCycle reports whether any directed cycle exists.
func (g *Graph) HasCycle() bool {
	_, ok := g.TopoSort()
	return !ok
}

// WouldCreateCycle reports whether an edge from one node to another would close
// a cycle.
func (g *Graph) WouldCreateCycle(from, to NodeID) bool {
	return g.wouldCreateCycle(from, to)
}

func (g *Graph) wouldCreateCycle(from, to NodeID) bool {
	if from == to {
		return true
	}
	if g == nil || g.Node(from) == nil || g.Node(to) == nil {
		return false
	}
	// Walk forward from the proposed target; reaching the source closes a
	// loop.
	seen := map[NodeID]bool{}
	stack := []NodeID{to}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if id == from {
			return true
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		for _, eid := range g.nodeEdges[id] {
			e := g.Edge(eid)
			if e == nil {
				continue
			}
			p := g.Port(e.From)
			if p == nil || p.Node != id {
				continue
			}
			if q := g.Port(e.To); q != nil && !seen[q.Node] {
				stack = append(stack, q.Node)
			}
		}
	}
	return false
}

// Upstream returns the nodes that reach id through edges, breadth first.
func (g *Graph) Upstream(id NodeID) []NodeID {
	return g.walk(id, false)
}

// Downstream returns the nodes id reaches through edges, breadth first.
func (g *Graph) Downstream(id NodeID) []NodeID {
	return g.walk(id, true)
}

func (g *Graph) walk(start NodeID, forward bool) []NodeID {
	if g.Node(start) == nil {
		return nil
	}
	seen := map[NodeID]bool{start: true}
	queue := []NodeID{start}
	var out []NodeID
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, eid := range g.nodeEdges[id] {
			e := g.Edge(eid)
			if e == nil {
				continue
			}
			a, b := g.Port(e.From), g.Port(e.To)
			if a == nil || b == nil {
				continue
			}
			var next NodeID
			if forward && a.Node == id {
				next = b.Node
			} else if !forward && b.Node == id {
				next = a.Node
			} else {
				continue
			}
			if !seen[next] {
				seen[next] = true
				out = append(out, next)
				queue = append(queue, next)
			}
		}
	}
	slices.Sort(out)
	return out
}
