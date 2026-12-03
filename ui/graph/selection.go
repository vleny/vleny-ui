package graph

import "sort"

// Selection is one editor's chosen entities. Its zero value is an empty
// selection; Add and Toggle create the maps they need. The editor owns it and
// writes back through these methods, so a program can persist or inspect it.
type Selection struct {
	Nodes       map[NodeID]struct{}
	Edges       map[EdgeID]struct{}
	Groups      map[GroupID]struct{}
	Annotations map[AnnotationID]struct{}
	Bundles     map[BundleID]struct{}
}

func addID[K comparable](m *map[K]struct{}, id K) {
	if *m == nil {
		*m = map[K]struct{}{}
	}
	(*m)[id] = struct{}{}
}

func delID[K comparable](m *map[K]struct{}, id K) {
	delete(*m, id)
	if len(*m) == 0 {
		*m = nil
	}
}

func hasID[K comparable](m map[K]struct{}, id K) bool {
	_, ok := m[id]
	return ok
}

// Empty reports whether nothing is selected.
func (s *Selection) Empty() bool {
	if s == nil {
		return true
	}
	return len(s.Nodes) == 0 && len(s.Edges) == 0 && len(s.Groups) == 0 &&
		len(s.Annotations) == 0 && len(s.Bundles) == 0
}

// Count is the number of selected entities.
func (s *Selection) Count() int {
	if s == nil {
		return 0
	}
	return len(s.Nodes) + len(s.Edges) + len(s.Groups) + len(s.Annotations) + len(s.Bundles)
}

// Clear removes every selection.
func (s *Selection) Clear() {
	if s == nil {
		return
	}
	s.Nodes, s.Edges, s.Groups, s.Annotations, s.Bundles = nil, nil, nil, nil, nil
}

// HasNode, HasEdge, HasGroup, HasAnnotation and HasBundle report membership.
func (s *Selection) HasNode(id NodeID) bool             { return s != nil && hasID(s.Nodes, id) }
func (s *Selection) HasEdge(id EdgeID) bool             { return s != nil && hasID(s.Edges, id) }
func (s *Selection) HasGroup(id GroupID) bool           { return s != nil && hasID(s.Groups, id) }
func (s *Selection) HasAnnotation(id AnnotationID) bool { return s != nil && hasID(s.Annotations, id) }
func (s *Selection) HasBundle(id BundleID) bool         { return s != nil && hasID(s.Bundles, id) }

// AddNode and ToggleNode change node membership.
func (s *Selection) AddNode(id NodeID) { addID(&s.Nodes, id) }
func (s *Selection) ToggleNode(id NodeID) {
	if s == nil {
		return
	}
	if s.HasNode(id) {
		delID(&s.Nodes, id)
	} else {
		addID(&s.Nodes, id)
	}
}

// AddEdge and ToggleEdge change edge membership.
func (s *Selection) AddEdge(id EdgeID) { addID(&s.Edges, id) }
func (s *Selection) ToggleEdge(id EdgeID) {
	if s == nil {
		return
	}
	if s.HasEdge(id) {
		delID(&s.Edges, id)
	} else {
		addID(&s.Edges, id)
	}
}

// AddGroup and ToggleGroup change group membership.
func (s *Selection) AddGroup(id GroupID) { addID(&s.Groups, id) }
func (s *Selection) ToggleGroup(id GroupID) {
	if s == nil {
		return
	}
	if s.HasGroup(id) {
		delID(&s.Groups, id)
	} else {
		addID(&s.Groups, id)
	}
}

// AddAnnotation and ToggleAnnotation change annotation membership.
func (s *Selection) AddAnnotation(id AnnotationID) { addID(&s.Annotations, id) }
func (s *Selection) ToggleAnnotation(id AnnotationID) {
	if s == nil {
		return
	}
	if s.HasAnnotation(id) {
		delID(&s.Annotations, id)
	} else {
		addID(&s.Annotations, id)
	}
}

// AddBundle and ToggleBundle change bundle membership.
func (s *Selection) AddBundle(id BundleID) { addID(&s.Bundles, id) }
func (s *Selection) ToggleBundle(id BundleID) {
	if s == nil {
		return
	}
	if s.HasBundle(id) {
		delID(&s.Bundles, id)
	} else {
		addID(&s.Bundles, id)
	}
}

// SetNodes replaces the node selection.
func (s *Selection) SetNodes(ids []NodeID) {
	s.Nodes = nil
	for _, id := range ids {
		addID(&s.Nodes, id)
	}
}

// NodeIDs returns the selected nodes ordered by ID.
func (s *Selection) NodeIDs() []NodeID {
	if s == nil {
		return nil
	}
	out := make([]NodeID, 0, len(s.Nodes))
	for id := range s.Nodes {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// EdgeIDs returns selected edges ordered by ID.
func (s *Selection) EdgeIDs() []EdgeID {
	if s == nil {
		return nil
	}
	out := make([]EdgeID, 0, len(s.Edges))
	for id := range s.Edges {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// GroupIDs returns selected groups ordered by ID.
func (s *Selection) GroupIDs() []GroupID {
	if s == nil {
		return nil
	}
	out := make([]GroupID, 0, len(s.Groups))
	for id := range s.Groups {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// AnnotationIDs returns selected annotations ordered by ID.
func (s *Selection) AnnotationIDs() []AnnotationID {
	if s == nil {
		return nil
	}
	out := make([]AnnotationID, 0, len(s.Annotations))
	for id := range s.Annotations {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// BundleIDs returns selected bundles ordered by ID.
func (s *Selection) BundleIDs() []BundleID {
	if s == nil {
		return nil
	}
	out := make([]BundleID, 0, len(s.Bundles))
	for id := range s.Bundles {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Clone returns a copy, for a host that keeps a previous selection.
func (s *Selection) Clone() *Selection {
	out := &Selection{}
	if s == nil {
		return out
	}
	out.Nodes = cloneSet(s.Nodes)
	out.Edges = cloneSet(s.Edges)
	out.Groups = cloneSet(s.Groups)
	out.Annotations = cloneSet(s.Annotations)
	out.Bundles = cloneSet(s.Bundles)
	return out
}

func cloneSet[K comparable](m map[K]struct{}) map[K]struct{} {
	if m == nil {
		return nil
	}
	out := make(map[K]struct{}, len(m))
	for k := range m {
		out[k] = struct{}{}
	}
	return out
}

// Contains reports whether the selection holds the ref's entity.
func (s *Selection) Contains(ref EntityRef) bool {
	switch ref.Kind {
	case EntityNode:
		return s.HasNode(ref.Node)
	case EntityPort:
		return false
	case EntityEdge:
		return s.HasEdge(ref.Edge)
	case EntityGroup:
		return s.HasGroup(ref.Group)
	case EntityAnnotation:
		return s.HasAnnotation(ref.Annotation)
	case EntityBundle:
		return s.HasBundle(ref.Bundle)
	}
	return false
}
