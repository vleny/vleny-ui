package graph

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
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

// migrateGraphDoc upgrades one graph document and every nested subgraph
// definition. Nested graphs carry their own schemaVersion, so they must run the
// same migration chain as the top level.
func migrateGraphDoc(doc map[string]any, migrations []Migration) error {
	if doc == nil {
		return fmt.Errorf("graph: decode: document is null")
	}
	version := docVersion(doc)
	if version > CurrentSchemaVersion {
		return fmt.Errorf("graph: schema version %d is newer than this build's %d", version, CurrentSchemaVersion)
	}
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
			return fmt.Errorf("graph: no migration from schema version %d", version)
		}
		if err := migrations[best].Apply(doc); err != nil {
			return fmt.Errorf("graph: migrate %d to %d: %w", migrations[best].From, migrations[best].To, err)
		}
		version = migrations[best].To
	}
	subs, ok := doc["subgraphs"].([]any)
	if !ok {
		return nil
	}
	for _, raw := range subs {
		sub, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		graph, ok := sub["graph"].(map[string]any)
		if !ok {
			continue
		}
		if err := migrateGraphDoc(graph, migrations); err != nil {
			return err
		}
	}
	return nil
}

func docVersion(doc map[string]any) int {
	raw, ok := doc["schemaVersion"]
	if !ok {
		return 0
	}
	switch v := raw.(type) {
	case json.Number:
		if n, err := strconv.Atoi(string(v)); err == nil {
			return n
		}
	case float64:
		return int(v)
	case int:
		return v
	}
	return 0
}

// graphDoc is the file shape. Entity slices keep the format readable and make
// the output order explicit; the model's own JSON tags describe each entity, so
// there is no second set of wire structs to keep in step.
type graphDoc struct {
	SchemaVersion int           `json:"schemaVersion"`
	Rules         Rules         `json:"rules,omitempty"`
	NextID        uint64        `json:"nextId,omitempty"`
	Nodes         []*Node       `json:"nodes,omitempty"`
	Ports         []*Port       `json:"ports,omitempty"`
	Edges         []*Edge       `json:"edges,omitempty"`
	Groups        []*Group      `json:"groups,omitempty"`
	Annotations   []*Annotation `json:"annotations,omitempty"`
	Bundles       []*Bundle     `json:"bundles,omitempty"`
	Bookmarks     []*Bookmark   `json:"bookmarks,omitempty"`
	Variables     []Variable    `json:"variables,omitempty"`
	Subgraphs     []*Subgraph   `json:"subgraphs,omitempty"`
}

// MarshalJSON writes the deterministic document form: entities ordered by ID
// and map keys sorted by encoding/json.
func (g *Graph) MarshalJSON() ([]byte, error) {
	doc, err := graphToDoc(g)
	if err != nil {
		return nil, err
	}
	return json.Marshal(doc)
}

// UnmarshalJSON reads the document form into an empty or reused graph.
func (g *Graph) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return fmt.Errorf("graph: decode: document is null")
	}
	var doc graphDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return err
	}
	parsed, err := docToGraph(&doc)
	if err != nil {
		return err
	}
	rev := g.revision
	*g = *parsed
	g.revision = rev + 1
	return nil
}

// Encode writes the graph as compact JSON. Output is deterministic: entity
// slices are ordered by ID and map keys are sorted by encoding/json.
func Encode(g *Graph) ([]byte, error) {
	if g == nil {
		return nil, ErrNoGraph
	}
	return json.Marshal(g)
}

// EncodeIndent writes indented JSON, for a file a person edits.
func EncodeIndent(g *Graph, indent string) ([]byte, error) {
	if g == nil {
		return nil, ErrNoGraph
	}
	if indent == "" {
		indent = "  "
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", indent)
	if err := enc.Encode(g); err != nil {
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
	var head versionHead
	if err := json.Unmarshal(data, &head); err != nil {
		return nil, fmt.Errorf("graph: decode JSON: %w", err)
	}
	if head.SchemaVersion == 0 && len(head.Subgraphs) == 0 {
		// A null or empty document; the map path reports the precise error.
	}
	if !head.needsMigration() {
		var file graphDoc
		if err := json.Unmarshal(data, &file); err != nil {
			return nil, fmt.Errorf("graph: decode fields: %w", err)
		}
		return finishDecode(&file, opts)
	}
	var doc map[string]any
	dec := json.NewDecoder(bytes.NewReader(data))
	// Keep large integer IDs exact instead of routing them through float64.
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("graph: decode JSON: %w", err)
	}
	if doc == nil {
		return nil, fmt.Errorf("graph: decode: document is null")
	}
	migrations := slices.Clone(opts.Migrations)
	slices.SortFunc(migrations, func(a, b Migration) int { return cmpInt(a.From, b.From) })
	if err := migrateGraphDoc(doc, migrations); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	var file graphDoc
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("graph: decode fields: %w", err)
	}
	return finishDecode(&file, opts)
}

func finishDecode(file *graphDoc, opts DecodeOptions) (*Graph, error) {
	g, err := docToGraph(file)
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

// versionHead reads only the schema versions, including nested subgraphs, so a
// current document can skip the map-based migration path.
type versionHead struct {
	SchemaVersion int `json:"schemaVersion"`
	Subgraphs     []struct {
		Graph versionHead `json:"graph"`
	} `json:"subgraphs"`
}

func (h versionHead) needsMigration() bool {
	if h.SchemaVersion != CurrentSchemaVersion {
		return true
	}
	for _, s := range h.Subgraphs {
		if s.Graph.needsMigration() {
			return true
		}
	}
	return false
}

func graphToDoc(g *Graph) (*graphDoc, error) {
	if g == nil {
		return nil, ErrNoGraph
	}
	doc := &graphDoc{
		SchemaVersion: g.SchemaVersion,
		Rules:         g.rules,
		Variables:     cloneVariables(g.variables),
	}
	if doc.SchemaVersion <= 0 {
		doc.SchemaVersion = CurrentSchemaVersion
	}
	if g.nextID > 0 {
		doc.NextID = g.nextID
	}
	for _, n := range g.SortedNodes() {
		if len(n.Boundary) > 1 {
			cp := *n
			cp.Boundary = slices.Clone(n.Boundary)
			slices.SortFunc(cp.Boundary, func(a, b BoundaryBinding) int { return cmpID(a.HostPort, b.HostPort) })
			doc.Nodes = append(doc.Nodes, &cp)
			continue
		}
		doc.Nodes = append(doc.Nodes, n)
	}
	portIDs := make([]PortID, 0, g.PortCount())
	for id := range g.Ports() {
		portIDs = append(portIDs, id)
	}
	slices.Sort(portIDs)
	for _, id := range portIDs {
		doc.Ports = append(doc.Ports, g.Port(id))
	}
	doc.Edges = append(doc.Edges, g.SortedEdges()...)
	doc.Groups = append(doc.Groups, g.SortedGroups()...)
	doc.Annotations = append(doc.Annotations, g.SortedAnnotations()...)
	for _, b := range g.SortedBundles() {
		cp := *b
		cp.Edges = slices.Clone(b.Edges)
		slices.Sort(cp.Edges)
		doc.Bundles = append(doc.Bundles, &cp)
	}
	bookmarkIDs := make([]BookmarkID, 0, g.BookmarkCount())
	for id := range g.Bookmarks() {
		bookmarkIDs = append(bookmarkIDs, id)
	}
	slices.Sort(bookmarkIDs)
	for _, id := range bookmarkIDs {
		doc.Bookmarks = append(doc.Bookmarks, g.Bookmark(id))
	}
	doc.Subgraphs = append(doc.Subgraphs, g.SortedSubgraphs()...)
	return doc, nil
}

func docToGraph(doc *graphDoc) (*Graph, error) {
	if doc == nil {
		return nil, ErrNoGraph
	}
	const maxID = ^uint64(0)
	if doc.NextID == maxID {
		return nil, fmt.Errorf("graph: decode: nextId is out of range")
	}
	g := New()
	g.SchemaVersion = CurrentSchemaVersion
	g.rules = doc.Rules
	g.variables = cloneVariables(doc.Variables)

	for _, n := range doc.Nodes {
		if n == nil || n.ID == 0 {
			return nil, fmt.Errorf("graph: decode: node has zero ID")
		}
		if uint64(n.ID) == maxID {
			return nil, fmt.Errorf("graph: decode: node ID is out of range")
		}
		if g.Node(n.ID) != nil {
			return nil, fmt.Errorf("graph: decode: duplicate node ID %d", n.ID)
		}
		g.nodes.set(n.ID, n)
		g.bumpNext(uint64(n.ID))
	}
	listed := make(map[PortID]bool, len(doc.Ports))
	for _, p := range doc.Ports {
		if p == nil || p.ID == 0 {
			return nil, fmt.Errorf("graph: decode: port has zero ID")
		}
		if uint64(p.ID) == maxID {
			return nil, fmt.Errorf("graph: decode: port ID is out of range")
		}
		if g.Port(p.ID) != nil {
			return nil, fmt.Errorf("graph: decode: duplicate port ID %d", p.ID)
		}
		n := g.Node(p.Node)
		if n == nil {
			return nil, fmt.Errorf("graph: decode: port %d refers to missing node %d", p.ID, p.Node)
		}
		g.ports.set(p.ID, p)
		g.bumpNext(uint64(p.ID))
		for _, id := range n.Ports {
			if id == p.ID {
				listed[id] = true
			}
		}
	}
	for _, n := range g.Nodes() {
		for _, pid := range n.Ports {
			p := g.Port(pid)
			if p == nil {
				return nil, fmt.Errorf("graph: decode: node %d lists missing port %d", n.ID, pid)
			}
			if p.Node != n.ID {
				return nil, fmt.Errorf("graph: decode: node %d lists port %d of node %d", n.ID, pid, p.Node)
			}
		}
	}
	for _, p := range g.Ports() {
		if !listed[p.ID] {
			return nil, fmt.Errorf("graph: decode: port %d is not listed by node %d", p.ID, p.Node)
		}
	}
	for _, e := range doc.Edges {
		if e == nil || e.ID == 0 {
			return nil, fmt.Errorf("graph: decode: edge has zero ID")
		}
		if uint64(e.ID) == maxID {
			return nil, fmt.Errorf("graph: decode: edge ID is out of range")
		}
		if g.Edge(e.ID) != nil {
			return nil, fmt.Errorf("graph: decode: duplicate edge ID %d", e.ID)
		}
		if g.Port(e.From) == nil || g.Port(e.To) == nil {
			return nil, fmt.Errorf("graph: decode: edge %d has a dangling port", e.ID)
		}
		g.edges.set(e.ID, e)
		g.bumpNext(uint64(e.ID))
	}
	for _, gr := range doc.Groups {
		if gr == nil || gr.ID == 0 {
			return nil, fmt.Errorf("graph: decode: group has zero ID")
		}
		if uint64(gr.ID) == maxID {
			return nil, fmt.Errorf("graph: decode: group ID is out of range")
		}
		if g.Group(gr.ID) != nil {
			return nil, fmt.Errorf("graph: decode: duplicate group ID %d", gr.ID)
		}
		g.groups.set(gr.ID, gr)
		g.bumpNext(uint64(gr.ID))
	}
	for _, a := range doc.Annotations {
		if a == nil || a.ID == 0 {
			return nil, fmt.Errorf("graph: decode: annotation has zero ID")
		}
		if uint64(a.ID) == maxID {
			return nil, fmt.Errorf("graph: decode: annotation ID is out of range")
		}
		if g.Annotation(a.ID) != nil {
			return nil, fmt.Errorf("graph: decode: duplicate annotation ID %d", a.ID)
		}
		g.annotations.set(a.ID, a)
		g.bumpNext(uint64(a.ID))
	}
	for _, b := range doc.Bundles {
		if b == nil || b.ID == 0 {
			return nil, fmt.Errorf("graph: decode: bundle has zero ID")
		}
		if uint64(b.ID) == maxID {
			return nil, fmt.Errorf("graph: decode: bundle ID is out of range")
		}
		if g.Bundle(b.ID) != nil {
			return nil, fmt.Errorf("graph: decode: duplicate bundle ID %d", b.ID)
		}
		// A tie is decoration. Drop references to edges the document no longer
		// has, and list an edge once per tie; it may pass through other ties.
		seen := make(map[EdgeID]bool, len(b.Edges))
		kept := make([]EdgeID, 0, len(b.Edges))
		for _, e := range b.Edges {
			if g.Edge(e) == nil || seen[e] {
				continue
			}
			seen[e] = true
			kept = append(kept, e)
		}
		slices.Sort(kept)
		b.Edges = kept
		g.bundles.set(b.ID, b)
		g.bumpNext(uint64(b.ID))
	}
	for _, b := range doc.Bookmarks {
		if b == nil || b.ID == 0 {
			return nil, fmt.Errorf("graph: decode: bookmark has zero ID")
		}
		if uint64(b.ID) == maxID {
			return nil, fmt.Errorf("graph: decode: bookmark ID is out of range")
		}
		if g.Bookmark(b.ID) != nil {
			return nil, fmt.Errorf("graph: decode: duplicate bookmark ID %d", b.ID)
		}
		g.bookmarks.set(b.ID, b)
		g.bumpNext(uint64(b.ID))
	}
	for _, s := range doc.Subgraphs {
		if s == nil || s.ID == 0 {
			return nil, fmt.Errorf("graph: decode: subgraph has zero ID")
		}
		if uint64(s.ID) == maxID {
			return nil, fmt.Errorf("graph: decode: subgraph ID is out of range")
		}
		if s.Graph == nil {
			return nil, fmt.Errorf("graph: decode: subgraph %d has no graph", s.ID)
		}
		if g.Subgraph(s.ID) != nil {
			return nil, fmt.Errorf("graph: decode: duplicate subgraph ID %d", s.ID)
		}
		g.subgraphs.set(s.ID, &Subgraph{ID: s.ID, Name: s.Name, Graph: s.Graph})
		g.bumpNext(uint64(s.ID))
	}
	// Repair references that cannot be drawn as they are. These are model
	// references, not user data: clearing them leaves the entities intact.
	for _, n := range g.Nodes() {
		if n.Group != 0 && g.Group(n.Group) == nil {
			n.Group = 0
		}
		if n.Subgraph != 0 && g.Subgraph(n.Subgraph) == nil {
			n.MissingSubgraph = n.Subgraph
			n.Subgraph = 0
			n.Placeholder = true
		}
	}
	if doc.NextID > g.nextID {
		g.nextID = doc.NextID
	}
	g.reindex()
	return g, nil
}

// applyTypeMigrations upgrades node instances in g and every subgraph.
func applyTypeMigrations(g *Graph, reg *Registry) {
	if g == nil || reg == nil {
		return
	}
	ids := make([]NodeID, 0, g.NodeCount())
	for id := range g.Nodes() {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		n := g.Node(id)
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
	for _, s := range g.Subgraphs() {
		applyTypeMigrations(s.Graph, reg)
	}
}

// checkStructure rejects a document whose references cannot be drawn. It does
// not apply the graph's policy rules; Validate reports those so a user can see
// and fix them.
func checkStructure(g *Graph) error {
	for _, n := range g.Nodes() {
		for _, pid := range n.Ports {
			p := g.Port(pid)
			if p == nil {
				return fmt.Errorf("graph: node %d lists missing port %d", n.ID, pid)
			}
			if p.Node != n.ID {
				return fmt.Errorf("graph: node %d lists port %d of node %d", n.ID, pid, p.Node)
			}
		}
	}
	for _, p := range g.Ports() {
		if g.Node(p.Node) == nil {
			return fmt.Errorf("graph: port %d refers to missing node %d", p.ID, p.Node)
		}
	}
	for _, e := range g.Edges() {
		a, b := g.Port(e.From), g.Port(e.To)
		if a == nil || b == nil {
			return fmt.Errorf("graph: edge %d has a dangling port", e.ID)
		}
		if g.Node(a.Node) == nil || g.Node(b.Node) == nil {
			return fmt.Errorf("graph: edge %d has a dangling node", e.ID)
		}
	}
	for _, n := range g.Nodes() {
		if n.Subgraph != 0 && g.Subgraph(n.Subgraph) == nil {
			return fmt.Errorf("graph: node %d refers to missing subgraph %d", n.ID, n.Subgraph)
		}
	}
	for _, b := range g.Bundles() {
		if b == nil || b.ID == 0 {
			return fmt.Errorf("graph: bundle has zero ID")
		}
		for _, e := range b.Edges {
			if g.Edge(e) == nil {
				return fmt.Errorf("graph: bundle %d refers to missing edge %d", b.ID, e)
			}
		}
	}
	for _, s := range g.Subgraphs() {
		if s.Graph == nil {
			return fmt.Errorf("graph: subgraph %d has no graph", s.ID)
		}
		if err := checkStructure(s.Graph); err != nil {
			return err
		}
	}
	return nil
}
