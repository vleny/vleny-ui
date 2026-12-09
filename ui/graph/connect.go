package graph

import (
	"fmt"
	"sort"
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
	out := g.Ports[from]
	in := g.Ports[to]
	switch {
	case out == nil || in == nil:
		return rejected(ConnectMissingPort, "port does not exist")
	case out.Direction != Out:
		return rejected(ConnectWrongDirection, "edge must start at an output port")
	case in.Direction != In:
		return rejected(ConnectWrongDirection, "edge must end at an input port")
	case out.Node == in.Node && !g.Rules.AllowSelfLoops:
		return rejected(ConnectSelfLoop, "a node cannot connect to itself")
	}
	for _, e := range g.Edges {
		if e.ID == ignore {
			continue
		}
		if e.From == from && e.To == to {
			return rejected(ConnectDuplicate, "the connection already exists")
		}
	}
	if check := g.capacity(from, to, ignore); !check.Allowed {
		return check
	}
	check := ConnectCheck{Allowed: true}
	if !g.Rules.SkipTypeCheck {
		kind, ok := conversionBetween(reg, out.DataType, in.DataType)
		if !ok {
			return rejected(ConnectTypeMismatch, "cannot connect %q to %q", out.DataType, in.DataType)
		}
		if kind == ExplicitConversion && g.Rules.RejectConversions {
			return rejected(ConnectTypeMismatch, "conversion from %q to %q is not allowed", out.DataType, in.DataType)
		}
		check.Conversion = kind
	}
	if g.Rules.Acyclic && g.wouldCreateCycle(out.Node, in.Node) {
		return rejected(ConnectCycle, "the connection would create a cycle")
	}
	return check
}

func (g *Graph) capacity(from, to PortID, ignore EdgeID) ConnectCheck {
	out := g.Ports[from]
	in := g.Ports[to]
	fanOut, fanIn := 0, 0
	for _, e := range g.Edges {
		if e.ID == ignore {
			continue
		}
		if e.From == from {
			fanOut++
		}
		if e.To == to {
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
	if g.Rules.MaxFanOut > 0 && fanOut >= g.Rules.MaxFanOut {
		return rejected(ConnectPortFull, "output fan-out limit reached")
	}
	if g.Rules.MaxFanIn > 0 && fanIn >= g.Rules.MaxFanIn {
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
	g.Edges[e.ID] = e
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
	if g.Ports[e.From] == nil || g.Ports[e.To] == nil {
		return fmt.Errorf("graph: edge %d has a dangling port", e.ID)
	}
	g.ensure()
	if _, exists := g.Edges[e.ID]; exists {
		return fmt.Errorf("graph: edge %d already exists", e.ID)
	}
	cp := cloneEdge(e)
	g.Edges[cp.ID] = cp
	g.bumpNext(uint64(e.ID))
	g.touch()
	return nil
}

// RemoveEdge deletes an edge.
func (g *Graph) RemoveEdge(id EdgeID) {
	if g == nil {
		return
	}
	if g.Edges[id] != nil {
		delete(g.Edges, id)
		g.pruneBundles()
		g.touch()
	}
}

// TopoSort returns the nodes in dependency order: every edge's source comes
// before its target. It is deterministic, ordered by ID within each ready set.
// ok is false when the graph has a cycle, and the returned order then holds the
// nodes that could be sorted.
func (g *Graph) TopoSort() (order []NodeID, ok bool) {
	if g == nil {
		return nil, true
	}
	indeg := make(map[NodeID]int, len(g.Nodes))
	out := make(map[NodeID][]NodeID, len(g.Nodes))
	for id := range g.Nodes {
		indeg[id] = 0
	}
	for _, e := range g.Edges {
		from, to := g.Ports[e.From], g.Ports[e.To]
		if from == nil || to == nil || from.Node == to.Node {
			continue
		}
		if _, a := g.Nodes[from.Node]; !a {
			continue
		}
		if _, b := g.Nodes[to.Node]; !b {
			continue
		}
		out[from.Node] = append(out[from.Node], to.Node)
		indeg[to.Node]++
	}
	ready := make([]NodeID, 0, len(g.Nodes))
	for id, d := range indeg {
		if d == 0 {
			ready = append(ready, id)
		}
	}
	sort.Slice(ready, func(i, j int) bool { return ready[i] < ready[j] })
	order = make([]NodeID, 0, len(g.Nodes))
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		order = append(order, id)
		for _, next := range out[id] {
			indeg[next]--
			if indeg[next] == 0 {
				ready = append(ready, next)
			}
		}
		sort.Slice(ready, func(i, j int) bool { return ready[i] < ready[j] })
	}
	return order, len(order) == len(g.Nodes)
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
	if g == nil || g.Nodes[from] == nil || g.Nodes[to] == nil {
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
		for _, e := range g.Edges {
			p := g.Ports[e.From]
			q := g.Ports[e.To]
			if p == nil || q == nil || p.Node != id {
				continue
			}
			if !seen[q.Node] {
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
	if g.Nodes[start] == nil {
		return nil
	}
	seen := map[NodeID]bool{start: true}
	queue := []NodeID{start}
	var out []NodeID
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, e := range g.Edges {
			a, b := g.Ports[e.From], g.Ports[e.To]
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
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
