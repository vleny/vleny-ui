package graph

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

// CurrentSchemaVersion is the graph file format this build writes. Decode
// upgrades older files through the migration pipeline and refuses newer ones.
const CurrentSchemaVersion = 1

// Migration upgrades a graph document from one schema version. Apply edits the
// decoded JSON object before the typed structures are built, so a field a later
// version removed can still be read and mapped.
type Migration struct {
	From  int
	To    int
	Apply func(map[string]any) error
}

// DecodeOptions configure DecodeWith. A nil Migrations slice uses
// DefaultMigrations; an explicit slice replaces it. Registry, when set, fills
// unknown types as placeholders and runs node type migrations.
type DecodeOptions struct {
	Registry   *Registry
	Migrations []Migration
}

// DefaultMigrations upgrade the original unversioned document to version 1.
func DefaultMigrations() []Migration {
	return []Migration{{
		From: 0,
		To:   1,
		Apply: func(doc map[string]any) error {
			doc["schemaVersion"] = 1
			return nil
		},
	}}
}

// Encode writes the graph as compact JSON. Output is deterministic: entity
// slices are ordered by ID and map keys are sorted by encoding/json.
func Encode(g *Graph) ([]byte, error) {
	return encode(g, "", "")
}

// EncodeIndent writes indented JSON, for a file a person edits.
func EncodeIndent(g *Graph, indent string) ([]byte, error) {
	if indent == "" {
		indent = "  "
	}
	return encode(g, indent, "")
}

func encode(g *Graph, indent, _ string) ([]byte, error) {
	if g == nil {
		return nil, ErrNoGraph
	}
	w, err := graphToWire(g)
	if err != nil {
		return nil, err
	}
	if indent == "" {
		return json.Marshal(w)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", indent)
	if err := enc.Encode(w); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// Decode reads a graph document with the default migrations.
func Decode(data []byte) (*Graph, error) {
	return DecodeWith(data, DecodeOptions{})
}

// DecodeWith reads a graph document, migrates it, then validates its
// references. Unknown node types and unresolvable versions become
// placeholders, never silent deletions.
func DecodeWith(data []byte, opts DecodeOptions) (*Graph, error) {
	if opts.Migrations == nil {
		opts.Migrations = DefaultMigrations()
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("graph: decode JSON: %w", err)
	}
	version := 0
	if raw, ok := doc["schemaVersion"]; ok {
		switch v := raw.(type) {
		case float64:
			version = int(v)
		case int:
			version = v
		}
	}
	if version > CurrentSchemaVersion {
		return nil, fmt.Errorf("graph: schema version %d is newer than this build's %d", version, CurrentSchemaVersion)
	}
	migrations := opts.Migrations
	sort.Slice(migrations, func(i, j int) bool { return migrations[i].From < migrations[j].From })
	for version < CurrentSchemaVersion {
		best := -1
		for i := range migrations {
			m := migrations[i]
			if m.From != version || m.To <= version || m.To > CurrentSchemaVersion {
				continue
			}
			if best < 0 || m.To < migrations[best].To {
				best = i
			}
		}
		if best < 0 {
			return nil, fmt.Errorf("graph: no migration from schema version %d", version)
		}
		if err := migrations[best].Apply(doc); err != nil {
			return nil, fmt.Errorf("graph: migrate %d to %d: %w", migrations[best].From, migrations[best].To, err)
		}
		version = migrations[best].To
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	var wire wireGraph
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nil, fmt.Errorf("graph: decode fields: %w", err)
	}
	g, err := wireToGraph(&wire)
	if err != nil {
		return nil, err
	}
	if opts.Registry != nil {
		applyTypeMigrations(g, opts.Registry)
	}
	if err := checkStructure(g); err != nil {
		return nil, err
	}
	return g, nil
}

// wireGraph is the file shape. Slices keep the format readable and make the
// output order explicit.
type wireGraph struct {
	SchemaVersion int            `json:"schemaVersion"`
	Rules         Rules          `json:"rules,omitempty"`
	NextID        uint64         `json:"nextId,omitempty"`
	Nodes         []wireNode     `json:"nodes,omitempty"`
	Ports         []wirePort     `json:"ports,omitempty"`
	Edges         []wireEdge     `json:"edges,omitempty"`
	Groups        []*Group       `json:"groups,omitempty"`
	Annotations   []*Annotation  `json:"annotations,omitempty"`
	Bundles       []*Bundle      `json:"bundles,omitempty"`
	Bookmarks     []*Bookmark    `json:"bookmarks,omitempty"`
	Variables     []Variable     `json:"variables,omitempty"`
	Subgraphs     []wireSubgraph `json:"subgraphs,omitempty"`
}

type wireNode struct {
	ID              NodeID            `json:"id"`
	Type            NodeTypeID        `json:"type"`
	TypeVersion     int               `json:"typeVersion,omitempty"`
	Title           string            `json:"title,omitempty"`
	Position        Point             `json:"position"`
	Size            Size              `json:"size,omitzero"`
	Z               int               `json:"z,omitempty"`
	Collapsed       bool              `json:"collapsed,omitempty"`
	Disabled        bool              `json:"disabled,omitempty"`
	Bypassed        bool              `json:"bypassed,omitempty"`
	Placeholder     bool              `json:"placeholder,omitempty"`
	Group           GroupID           `json:"group,omitempty"`
	Subgraph        SubgraphID        `json:"subgraph,omitempty"`
	MissingSubgraph SubgraphID        `json:"missingSubgraph,omitempty"`
	Boundary        []BoundaryBinding `json:"boundary,omitempty"`
	Ports           []PortID          `json:"ports,omitempty"`
	Data            map[string]any    `json:"data,omitempty"`
}

type wirePort struct {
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

type wireEdge struct {
	ID     EdgeID  `json:"id"`
	From   PortID  `json:"from"`
	To     PortID  `json:"to"`
	Label  string  `json:"label,omitempty"`
	Points []Point `json:"points,omitempty"`
}

type wireSubgraph struct {
	ID    SubgraphID `json:"id"`
	Name  string     `json:"name,omitempty"`
	Graph *wireGraph `json:"graph"`
}

func graphToWire(g *Graph) (*wireGraph, error) {
	w := &wireGraph{
		SchemaVersion: g.SchemaVersion,
		Rules:         g.Rules,
		Variables:     g.Variables,
	}
	if w.SchemaVersion <= 0 {
		w.SchemaVersion = CurrentSchemaVersion
	}
	if g.nextID > 0 {
		w.NextID = g.nextID
	}
	nodeIDs := make([]NodeID, 0, len(g.Nodes))
	for id := range g.Nodes {
		nodeIDs = append(nodeIDs, id)
	}
	sort.Slice(nodeIDs, func(i, j int) bool { return nodeIDs[i] < nodeIDs[j] })
	for _, id := range nodeIDs {
		n := g.Nodes[id]
		wn := wireNode{
			ID:              n.ID,
			Type:            n.Type,
			TypeVersion:     n.TypeVersion,
			Title:           n.Title,
			Position:        n.Position,
			Size:            n.Size,
			Z:               n.Z,
			Collapsed:       n.Collapsed,
			Disabled:        n.Disabled,
			Bypassed:        n.Bypassed,
			Placeholder:     n.Placeholder,
			Group:           n.Group,
			Subgraph:        n.Subgraph,
			MissingSubgraph: n.MissingSubgraph,
			Ports:           append([]PortID(nil), n.Ports...),
			Data:            n.Data,
		}
		wn.Boundary = append([]BoundaryBinding(nil), n.Boundary...)
		sort.Slice(wn.Boundary, func(i, j int) bool { return wn.Boundary[i].HostPort < wn.Boundary[j].HostPort })
		w.Nodes = append(w.Nodes, wn)
	}
	portIDs := make([]PortID, 0, len(g.Ports))
	for id := range g.Ports {
		portIDs = append(portIDs, id)
	}
	sort.Slice(portIDs, func(i, j int) bool { return portIDs[i] < portIDs[j] })
	for _, id := range portIDs {
		p := g.Ports[id]
		w.Ports = append(w.Ports, wirePort{
			ID: id, Node: p.Node, Key: p.Key, Name: p.Name, Direction: p.Direction,
			DataType: p.DataType, MaxConnections: p.MaxConnections, Required: p.Required,
			Index: p.Index, Default: p.Default,
		})
	}
	edgeIDs := make([]EdgeID, 0, len(g.Edges))
	for id := range g.Edges {
		edgeIDs = append(edgeIDs, id)
	}
	sort.Slice(edgeIDs, func(i, j int) bool { return edgeIDs[i] < edgeIDs[j] })
	for _, id := range edgeIDs {
		e := g.Edges[id]
		w.Edges = append(w.Edges, wireEdge{
			ID: id, From: e.From, To: e.To, Label: e.Label,
			Points: append([]Point(nil), e.Points...),
		})
	}
	for _, gr := range g.SortedGroups() {
		w.Groups = append(w.Groups, gr)
	}
	for _, a := range g.SortedAnnotations() {
		w.Annotations = append(w.Annotations, a)
	}
	for _, b := range g.SortedBundles() {
		cp := *b
		cp.Edges = append([]EdgeID(nil), b.Edges...)
		sort.Slice(cp.Edges, func(i, j int) bool { return cp.Edges[i] < cp.Edges[j] })
		w.Bundles = append(w.Bundles, &cp)
	}
	bookmarkIDs := make([]BookmarkID, 0, len(g.Bookmarks))
	for id := range g.Bookmarks {
		bookmarkIDs = append(bookmarkIDs, id)
	}
	sort.Slice(bookmarkIDs, func(i, j int) bool { return bookmarkIDs[i] < bookmarkIDs[j] })
	for _, id := range bookmarkIDs {
		w.Bookmarks = append(w.Bookmarks, g.Bookmarks[id])
	}
	subIDs := make([]SubgraphID, 0, len(g.Subgraphs))
	for id := range g.Subgraphs {
		subIDs = append(subIDs, id)
	}
	sort.Slice(subIDs, func(i, j int) bool { return subIDs[i] < subIDs[j] })
	for _, id := range subIDs {
		s := g.Subgraphs[id]
		child, err := graphToWire(s.Graph)
		if err != nil {
			return nil, fmt.Errorf("graph: encode subgraph %d: %w", id, err)
		}
		w.Subgraphs = append(w.Subgraphs, wireSubgraph{ID: id, Name: s.Name, Graph: child})
	}
	return w, nil
}

func wireToGraph(w *wireGraph) (*Graph, error) {
	g := New()
	g.SchemaVersion = CurrentSchemaVersion
	g.Rules = w.Rules
	g.Variables = append([]Variable(nil), w.Variables...)
	for i := range w.Nodes {
		wn := &w.Nodes[i]
		if wn.ID == 0 {
			return nil, fmt.Errorf("graph: decode: node has zero ID")
		}
		if _, exists := g.Nodes[wn.ID]; exists {
			return nil, fmt.Errorf("graph: decode: duplicate node ID %d", wn.ID)
		}
		n := &Node{
			ID: wn.ID, Type: wn.Type, TypeVersion: wn.TypeVersion, Title: wn.Title,
			Position: wn.Position, Size: wn.Size, Z: wn.Z, Collapsed: wn.Collapsed,
			Disabled: wn.Disabled, Bypassed: wn.Bypassed, Placeholder: wn.Placeholder,
			Group: wn.Group, Subgraph: wn.Subgraph, MissingSubgraph: wn.MissingSubgraph,
			Ports: append([]PortID(nil), wn.Ports...), Data: wn.Data,
		}
		n.Boundary = append([]BoundaryBinding(nil), wn.Boundary...)
		g.Nodes[n.ID] = n
		g.bumpNext(uint64(n.ID))
	}
	listed := map[PortID]bool{}
	for i := range w.Ports {
		wp := &w.Ports[i]
		if wp.ID == 0 {
			return nil, fmt.Errorf("graph: decode: port has zero ID")
		}
		if _, exists := g.Ports[wp.ID]; exists {
			return nil, fmt.Errorf("graph: decode: duplicate port ID %d", wp.ID)
		}
		n := g.Nodes[wp.Node]
		if n == nil {
			return nil, fmt.Errorf("graph: decode: port %d refers to missing node %d", wp.ID, wp.Node)
		}
		p := &Port{
			ID: wp.ID, Node: wp.Node, Key: wp.Key, Name: wp.Name, Direction: wp.Direction,
			DataType: wp.DataType, MaxConnections: wp.MaxConnections, Required: wp.Required,
			Index: wp.Index, Default: wp.Default,
		}
		g.Ports[p.ID] = p
		g.bumpNext(uint64(p.ID))
		for _, id := range n.Ports {
			if id == p.ID {
				listed[id] = true
			}
		}
	}
	for _, n := range g.Nodes {
		for _, pid := range n.Ports {
			p := g.Ports[pid]
			if p == nil {
				return nil, fmt.Errorf("graph: decode: node %d lists missing port %d", n.ID, pid)
			}
			if p.Node != n.ID {
				return nil, fmt.Errorf("graph: decode: node %d lists port %d of node %d", n.ID, pid, p.Node)
			}
		}
	}
	for _, p := range g.Ports {
		if !listed[p.ID] {
			return nil, fmt.Errorf("graph: decode: port %d is not listed by node %d", p.ID, p.Node)
		}
	}
	for i := range w.Edges {
		we := &w.Edges[i]
		if we.ID == 0 {
			return nil, fmt.Errorf("graph: decode: edge has zero ID")
		}
		if _, exists := g.Edges[we.ID]; exists {
			return nil, fmt.Errorf("graph: decode: duplicate edge ID %d", we.ID)
		}
		if g.Ports[we.From] == nil || g.Ports[we.To] == nil {
			return nil, fmt.Errorf("graph: decode: edge %d has a dangling port", we.ID)
		}
		e := &Edge{
			ID: we.ID, From: we.From, To: we.To, Label: we.Label,
			Points: append([]Point(nil), we.Points...),
		}
		g.Edges[e.ID] = e
		g.bumpNext(uint64(e.ID))
	}
	for _, gr := range w.Groups {
		if gr == nil || gr.ID == 0 {
			return nil, fmt.Errorf("graph: decode: group has zero ID")
		}
		if _, exists := g.Groups[gr.ID]; exists {
			return nil, fmt.Errorf("graph: decode: duplicate group ID %d", gr.ID)
		}
		cp := *gr
		g.Groups[cp.ID] = &cp
		g.bumpNext(uint64(cp.ID))
	}
	for _, a := range w.Annotations {
		if a == nil || a.ID == 0 {
			return nil, fmt.Errorf("graph: decode: annotation has zero ID")
		}
		if _, exists := g.Annotations[a.ID]; exists {
			return nil, fmt.Errorf("graph: decode: duplicate annotation ID %d", a.ID)
		}
		cp := *a
		g.Annotations[cp.ID] = &cp
		g.bumpNext(uint64(cp.ID))
	}
	for _, wb := range w.Bundles {
		if wb == nil || wb.ID == 0 {
			return nil, fmt.Errorf("graph: decode: bundle has zero ID")
		}
		if _, exists := g.Bundles[wb.ID]; exists {
			return nil, fmt.Errorf("graph: decode: duplicate bundle ID %d", wb.ID)
		}
		cp := *wb
		// A tie is decoration. Drop references to edges the document no longer
		// has, and list an edge once per tie; it may pass through other ties.
		seen := make(map[EdgeID]bool, len(wb.Edges))
		kept := make([]EdgeID, 0, len(wb.Edges))
		for _, e := range wb.Edges {
			if g.Edges[e] == nil || seen[e] {
				continue
			}
			seen[e] = true
			kept = append(kept, e)
		}
		if len(kept) == 0 {
			continue
		}
		sort.Slice(kept, func(i, j int) bool { return kept[i] < kept[j] })
		cp.Edges = kept
		g.Bundles[cp.ID] = &cp
		g.bumpNext(uint64(cp.ID))
	}
	for _, b := range w.Bookmarks {
		if b == nil || b.ID == 0 {
			return nil, fmt.Errorf("graph: decode: bookmark has zero ID")
		}
		cp := *b
		g.Bookmarks[cp.ID] = &cp
		g.bumpNext(uint64(cp.ID))
	}
	for i := range w.Subgraphs {
		ws := &w.Subgraphs[i]
		if ws.ID == 0 {
			return nil, fmt.Errorf("graph: decode: subgraph has zero ID")
		}
		child, err := wireToGraph(ws.Graph)
		if err != nil {
			return nil, fmt.Errorf("graph: decode subgraph %d: %w", ws.ID, err)
		}
		g.Subgraphs[ws.ID] = &Subgraph{ID: ws.ID, Name: ws.Name, Graph: child}
		g.bumpNext(uint64(ws.ID))
	}
	// Repair references that cannot be drawn as they are. These are model
	// references, not user data: clearing them leaves the entities intact.
	for _, n := range g.Nodes {
		if n.Group != 0 && g.Groups[n.Group] == nil {
			n.Group = 0
		}
		if n.Subgraph != 0 && g.Subgraphs[n.Subgraph] == nil {
			n.MissingSubgraph = n.Subgraph
			n.Subgraph = 0
			n.Placeholder = true
		}
	}
	if w.NextID > g.nextID {
		g.nextID = w.NextID
	}
	return g, nil
}

// applyTypeMigrations upgrades node instances in g and every subgraph.
func applyTypeMigrations(g *Graph, reg *Registry) {
	if g == nil || reg == nil {
		return
	}
	ids := make([]NodeID, 0, len(g.Nodes))
	for id := range g.Nodes {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		n := g.Nodes[id]
		if n == nil || n.Type == SubgraphNodeType {
			continue
		}
		if _, ok := reg.Node(n.Type); !ok {
			n.Placeholder = true
			continue
		}
		if !reg.migrateNode(g, n) {
			n.Placeholder = true
		}
	}
	for _, s := range g.Subgraphs {
		applyTypeMigrations(s.Graph, reg)
	}
}

// checkStructure rejects a document whose references cannot be drawn. It does
// not apply the graph's policy rules; Validate reports those so a user can see
// and fix them.
func checkStructure(g *Graph) error {
	for _, n := range g.Nodes {
		for _, pid := range n.Ports {
			p := g.Ports[pid]
			if p == nil {
				return fmt.Errorf("graph: node %d lists missing port %d", n.ID, pid)
			}
			if p.Node != n.ID {
				return fmt.Errorf("graph: node %d lists port %d of node %d", n.ID, pid, p.Node)
			}
		}
	}
	for _, p := range g.Ports {
		if g.Nodes[p.Node] == nil {
			return fmt.Errorf("graph: port %d refers to missing node %d", p.ID, p.Node)
		}
	}
	for _, e := range g.Edges {
		a, b := g.Ports[e.From], g.Ports[e.To]
		if a == nil || b == nil {
			return fmt.Errorf("graph: edge %d has a dangling port", e.ID)
		}
		if g.Nodes[a.Node] == nil || g.Nodes[b.Node] == nil {
			return fmt.Errorf("graph: edge %d has a dangling node", e.ID)
		}
	}
	for _, n := range g.Nodes {
		if n.Subgraph != 0 && g.Subgraphs[n.Subgraph] == nil {
			return fmt.Errorf("graph: node %d refers to missing subgraph %d", n.ID, n.Subgraph)
		}
	}
	for _, b := range g.Bundles {
		if b == nil || b.ID == 0 {
			return fmt.Errorf("graph: bundle has zero ID")
		}
		for _, e := range b.Edges {
			if g.Edges[e] == nil {
				return fmt.Errorf("graph: bundle %d refers to missing edge %d", b.ID, e)
			}
		}
	}
	for _, s := range g.Subgraphs {
		if s.Graph == nil {
			return fmt.Errorf("graph: subgraph %d has no graph", s.ID)
		}
		if err := checkStructure(s.Graph); err != nil {
			return err
		}
	}
	return nil
}
