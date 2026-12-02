package graph

import (
	"fmt"
	"sort"
)

// Severity ranks a diagnostic. Errors block execution or publishing; warnings
// are risks; info records a decision such as a type conversion.
type Severity uint8

const (
	Info Severity = iota
	Warning
	Error
)

func (s Severity) String() string {
	switch s {
	case Error:
		return "error"
	case Warning:
		return "warning"
	default:
		return "info"
	}
}

// Diagnostic is one finding, tied to the entity a view can reveal.
type Diagnostic struct {
	Severity Severity
	Target   EntityRef
	// Code is stable for programmatic handling and localization.
	Code    string
	Message string
}

// Validate runs the static checks the model can make without executing the
// graph. It is deterministic and does not change the graph. Messages are
// developer-facing English; Code is the stable key a host localizes.
func (g *Graph) Validate(reg *Registry) []Diagnostic {
	if g == nil {
		return nil
	}
	var out []Diagnostic
	add := func(s Severity, target EntityRef, code, format string, args ...any) {
		out = append(out, Diagnostic{
			Severity: s,
			Target:   target,
			Code:     code,
			Message:  fmt.Sprintf(format, args...),
		})
	}
	nodeIDs := make([]NodeID, 0, len(g.Nodes))
	for id := range g.Nodes {
		nodeIDs = append(nodeIDs, id)
	}
	sort.Slice(nodeIDs, func(i, j int) bool { return nodeIDs[i] < nodeIDs[j] })

	seenPort := map[PortID]bool{}
	for _, id := range nodeIDs {
		n := g.Nodes[id]
		ref := NodeRef(id)
		if n.Type == SubgraphNodeType {
			if n.Subgraph != 0 && g.Subgraphs[n.Subgraph] == nil {
				add(Error, ref, "missing-subgraph", "subgraph %d is missing", n.Subgraph)
			} else if n.MissingSubgraph != 0 {
				add(Error, ref, "missing-subgraph", "subgraph %d is missing", n.MissingSubgraph)
			}
		} else if _, ok := reg.Node(n.Type); !ok {
			add(Error, ref, "unknown-node-type", "node type %q is not registered", n.Type)
		}
		if n.Placeholder {
			add(Error, ref, "placeholder-node", "node is a placeholder; its type or version could not be resolved")
		}
		if n.Group != 0 && g.Groups[n.Group] == nil {
			add(Warning, ref, "group-missing", "node refers to missing group %d", n.Group)
		}
		for _, pid := range n.Ports {
			p := g.Ports[pid]
			if p == nil {
				add(Error, ref, "missing-port", "node lists missing port %d", pid)
				continue
			}
			seenPort[pid] = true
			if p.Node != id {
				add(Error, PortRef(pid), "port-node-mismatch", "port %d belongs to node %d", pid, p.Node)
			}
			if p.Direction != In && p.Direction != Out {
				add(Error, PortRef(pid), "port-direction", "port %d has no valid direction", pid)
			}
			if p.Direction == In && p.Required {
				connected := false
				for _, e := range g.Edges {
					if e.To == pid {
						connected = true
						break
					}
				}
				if !connected {
					add(Warning, PortRef(pid), "required-input", "required input %q is not connected", PortLabel(p))
				}
			}
		}
	}
	for id := range g.Ports {
		if !seenPort[id] {
			add(Error, PortRef(id), "orphan-port", "port %d is not listed by its node", id)
		}
	}
	edgeIDs := make([]EdgeID, 0, len(g.Edges))
	for id := range g.Edges {
		edgeIDs = append(edgeIDs, id)
	}
	sort.Slice(edgeIDs, func(i, j int) bool { return edgeIDs[i] < edgeIDs[j] })
	seenEdge := map[[2]PortID]bool{}
	for _, id := range edgeIDs {
		e := g.Edges[id]
		ref := EdgeRef(id)
		from, to := g.Ports[e.From], g.Ports[e.To]
		if from == nil || to == nil {
			add(Error, ref, "dangling-edge", "edge %d has a missing endpoint", id)
			continue
		}
		if g.Nodes[from.Node] == nil || g.Nodes[to.Node] == nil {
			add(Error, ref, "dangling-edge", "edge %d has a missing node", id)
			continue
		}
		if from.Direction != Out || to.Direction != In {
			add(Error, ref, "wrong-direction", "edge %d must run from an output to an input", id)
			continue
		}
		if from.Node == to.Node && !g.Rules.AllowSelfLoops {
			add(Error, ref, "self-loop", "edge %d loops on node %d", id, from.Node)
		}
		key := [2]PortID{e.From, e.To}
		if seenEdge[key] {
			add(Warning, ref, "duplicate-edge", "edge %d duplicates another connection", id)
		}
		seenEdge[key] = true
		if check := g.connectCheckWithoutCycle(reg, from, to); !check.Allowed {
			add(Error, ref, check.Issue.code(), "%s", check.Message)
		} else if check.Conversion != NoConversion && !g.Rules.SkipTypeCheck {
			add(Info, ref, "conversion", "edge %d converts %q to %q", id, from.DataType, to.DataType)
		}
	}
	if g.Rules.Acyclic {
		order, ok := g.TopoSort()
		if !ok {
			inOrder := map[NodeID]bool{}
			for _, id := range order {
				inOrder[id] = true
			}
			for _, id := range nodeIDs {
				if !inOrder[id] {
					add(Error, NodeRef(id), "cycle", "node %d is part of, or depends on, a cycle", id)
				}
			}
		}
	}
	for id, a := range g.Annotations {
		if a.Anchor != 0 && g.Nodes[a.Anchor] == nil {
			add(Warning, AnnotationRef(id), "missing-anchor", "annotation refers to missing node %d", a.Anchor)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Severity != b.Severity {
			return a.Severity > b.Severity
		}
		if a.Target.Kind != b.Target.Kind {
			return a.Target.Kind < b.Target.Kind
		}
		if x, y := refNum(a.Target), refNum(b.Target); x != y {
			return x < y
		}
		return a.Code < b.Code
	})
	return out
}

func refNum(r EntityRef) uint64 {
	switch r.Kind {
	case EntityNode:
		return uint64(r.Node)
	case EntityPort:
		return uint64(r.Port)
	case EntityEdge:
		return uint64(r.Edge)
	case EntityGroup:
		return uint64(r.Group)
	case EntityAnnotation:
		return uint64(r.Annotation)
	case EntityBookmark:
		return uint64(r.Bookmark)
	case EntitySubgraph:
		return uint64(r.Subgraph)
	}
	return 0
}

func (c ConnectIssue) code() string {
	if c == ConnectOK {
		return "ok"
	}
	return string(c)
}

// connectCheckWithoutCycle is CheckConnect minus the cycle test, for a loaded
// edge that already exists: the cycle pass reports it once for the node.
func (g *Graph) connectCheckWithoutCycle(reg *Registry, from, to *Port) ConnectCheck {
	switch {
	case from.Direction != Out:
		return rejected(ConnectWrongDirection, "edge must start at an output port")
	case to.Direction != In:
		return rejected(ConnectWrongDirection, "edge must end at an input port")
	case from.Node == to.Node && !g.Rules.AllowSelfLoops:
		return rejected(ConnectSelfLoop, "a node cannot connect to itself")
	}
	if !g.Rules.SkipTypeCheck {
		kind, ok := conversionBetween(reg, from.DataType, to.DataType)
		if !ok {
			return rejected(ConnectTypeMismatch, "cannot connect %q to %q", from.DataType, to.DataType)
		}
		if kind == ExplicitConversion && g.Rules.RejectConversions {
			return rejected(ConnectTypeMismatch, "conversion from %q to %q is not allowed", from.DataType, to.DataType)
		}
	}
	return ConnectCheck{Allowed: true}
}

// ErrorCount, WarningCount and InfoCount summarize a diagnostic list.
func ErrorCount(ds []Diagnostic) int {
	n := 0
	for _, d := range ds {
		if d.Severity == Error {
			n++
		}
	}
	return n
}

func WarningCount(ds []Diagnostic) int {
	n := 0
	for _, d := range ds {
		if d.Severity == Warning {
			n++
		}
	}
	return n
}

func InfoCount(ds []Diagnostic) int {
	n := 0
	for _, d := range ds {
		if d.Severity == Info {
			n++
		}
	}
	return n
}
