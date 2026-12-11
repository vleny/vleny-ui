package graph

import (
	"cmp"
	"iter"
	"slices"
	"sync/atomic"
)

// setRevision gives every mutation a unique, increasing stamp. Selection uses
// the sum of its five set revisions as a cheap change signal, so a frame never
// has to hash or sort the selection.
var setRevision atomic.Uint64

// Set is an ordered ID set. Its zero value is empty and ready to use. The map
// is private so a selection cannot be mutated behind the editor's back.
type Set[K cmp.Ordered] struct {
	m   map[K]struct{}
	rev uint64
}

// Add inserts id.
func (s *Set[K]) Add(id K) {
	if s.m == nil {
		s.m = map[K]struct{}{}
	}
	if _, exists := s.m[id]; exists {
		return
	}
	s.m[id] = struct{}{}
	s.rev = setRevision.Add(1)
}

// Remove deletes id.
func (s *Set[K]) Remove(id K) {
	if _, exists := s.m[id]; !exists {
		return
	}
	delete(s.m, id)
	s.rev = setRevision.Add(1)
}

// Toggle flips membership and reports whether id is present afterwards.
func (s *Set[K]) Toggle(id K) bool {
	if s.Has(id) {
		s.Remove(id)
		return false
	}
	s.Add(id)
	return true
}

// Has reports whether id is present.
func (s *Set[K]) Has(id K) bool {
	_, ok := s.m[id]
	return ok
}

// Len is the number of members.
func (s *Set[K]) Len() int { return len(s.m) }

// Clear empties the set.
func (s *Set[K]) Clear() {
	if len(s.m) == 0 {
		return
	}
	s.m = nil
	s.rev = setRevision.Add(1)
}

// All iterates the members in unspecified order.
func (s *Set[K]) All() iter.Seq[K] {
	return func(yield func(K) bool) {
		for id := range s.m {
			if !yield(id) {
				return
			}
		}
	}
}

// IDs returns the members ordered by ID.
func (s *Set[K]) IDs() []K {
	out := make([]K, 0, len(s.m))
	for id := range s.m {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// Clone returns a detached copy.
func (s *Set[K]) Clone() Set[K] {
	out := Set[K]{rev: s.rev, m: make(map[K]struct{}, len(s.m))}
	for id := range s.m {
		out.m[id] = struct{}{}
	}
	return out
}

// Revision is a monotonic change stamp. Two sets with the same revision hold
// the same contents, and any mutation increases it.
func (s *Set[K]) Revision() uint64 {
	if s == nil {
		return 0
	}
	return s.rev
}

// Union adds every member of other.
func (s *Set[K]) Union(other Set[K]) {
	for id := range other.All() {
		s.Add(id)
	}
}

// Selection is one editor's chosen entities. Its zero value is empty. The
// editor owns it and writes back through these methods, so a program can
// persist or inspect it without seeing the graph's internal maps.
type Selection struct {
	Nodes       Set[NodeID]
	Edges       Set[EdgeID]
	Groups      Set[GroupID]
	Annotations Set[AnnotationID]
	Bundles     Set[BundleID]
}

// Revision is a cheap change signal: every mutation in any of the five sets
// increases it.
func (s *Selection) Revision() uint64 {
	if s == nil {
		return 0
	}
	return s.Nodes.Revision() + s.Edges.Revision() + s.Groups.Revision() +
		s.Annotations.Revision() + s.Bundles.Revision()
}

// Empty reports whether nothing is selected.
func (s *Selection) Empty() bool {
	return s == nil || s.Count() == 0
}

// Count is the number of selected entities.
func (s *Selection) Count() int {
	if s == nil {
		return 0
	}
	return s.Nodes.Len() + s.Edges.Len() + s.Groups.Len() + s.Annotations.Len() + s.Bundles.Len()
}

// Clear removes every selection.
func (s *Selection) Clear() {
	if s == nil {
		return
	}
	s.Nodes.Clear()
	s.Edges.Clear()
	s.Groups.Clear()
	s.Annotations.Clear()
	s.Bundles.Clear()
}

// HasNode, HasEdge, HasGroup, HasAnnotation and HasBundle report membership.
func (s *Selection) HasNode(id NodeID) bool             { return s != nil && s.Nodes.Has(id) }
func (s *Selection) HasEdge(id EdgeID) bool             { return s != nil && s.Edges.Has(id) }
func (s *Selection) HasGroup(id GroupID) bool           { return s != nil && s.Groups.Has(id) }
func (s *Selection) HasAnnotation(id AnnotationID) bool { return s != nil && s.Annotations.Has(id) }
func (s *Selection) HasBundle(id BundleID) bool         { return s != nil && s.Bundles.Has(id) }

// AddNode and ToggleNode change node membership.
func (s *Selection) AddNode(id NodeID) {
	if s != nil {
		s.Nodes.Add(id)
	}
}
func (s *Selection) ToggleNode(id NodeID) {
	if s != nil {
		s.Nodes.Toggle(id)
	}
}

// AddEdge and ToggleEdge change edge membership.
func (s *Selection) AddEdge(id EdgeID) {
	if s != nil {
		s.Edges.Add(id)
	}
}
func (s *Selection) ToggleEdge(id EdgeID) {
	if s != nil {
		s.Edges.Toggle(id)
	}
}
func (s *Selection) RemoveEdge(id EdgeID) {
	if s != nil {
		s.Edges.Remove(id)
	}
}

// AddGroup and ToggleGroup change group membership.
func (s *Selection) AddGroup(id GroupID) {
	if s != nil {
		s.Groups.Add(id)
	}
}
func (s *Selection) ToggleGroup(id GroupID) {
	if s != nil {
		s.Groups.Toggle(id)
	}
}

// AddAnnotation and ToggleAnnotation change annotation membership.
func (s *Selection) AddAnnotation(id AnnotationID) {
	if s != nil {
		s.Annotations.Add(id)
	}
}
func (s *Selection) ToggleAnnotation(id AnnotationID) {
	if s != nil {
		s.Annotations.Toggle(id)
	}
}

// AddBundle and ToggleBundle change bundle membership.
func (s *Selection) AddBundle(id BundleID) {
	if s != nil {
		s.Bundles.Add(id)
	}
}
func (s *Selection) ToggleBundle(id BundleID) {
	if s != nil {
		s.Bundles.Toggle(id)
	}
}

// SetNodes replaces the node selection.
func (s *Selection) SetNodes(ids []NodeID) {
	if s == nil {
		return
	}
	s.Nodes.Clear()
	for _, id := range ids {
		s.Nodes.Add(id)
	}
}

// NodeIDs, EdgeIDs, GroupIDs, AnnotationIDs and BundleIDs return the selected
// IDs ordered by ID.
func (s *Selection) NodeIDs() []NodeID {
	if s == nil {
		return nil
	}
	return s.Nodes.IDs()
}
func (s *Selection) EdgeIDs() []EdgeID {
	if s == nil {
		return nil
	}
	return s.Edges.IDs()
}
func (s *Selection) GroupIDs() []GroupID {
	if s == nil {
		return nil
	}
	return s.Groups.IDs()
}
func (s *Selection) AnnotationIDs() []AnnotationID {
	if s == nil {
		return nil
	}
	return s.Annotations.IDs()
}
func (s *Selection) BundleIDs() []BundleID {
	if s == nil {
		return nil
	}
	return s.Bundles.IDs()
}

// Clone returns a detached copy, for a host that keeps a previous selection.
func (s *Selection) Clone() Selection {
	out := Selection{}
	if s == nil {
		return out
	}
	out.Nodes = s.Nodes.Clone()
	out.Edges = s.Edges.Clone()
	out.Groups = s.Groups.Clone()
	out.Annotations = s.Annotations.Clone()
	out.Bundles = s.Bundles.Clone()
	return out
}

// Union adds every selected entity of other.
func (s *Selection) Union(other *Selection) {
	if s == nil || other == nil {
		return
	}
	s.Nodes.Union(other.Nodes)
	s.Edges.Union(other.Edges)
	s.Groups.Union(other.Groups)
	s.Annotations.Union(other.Annotations)
	s.Bundles.Union(other.Bundles)
}

// Contains reports whether the selection holds the ref's entity.
func (s *Selection) Contains(ref EntityRef) bool {
	switch ref.Kind {
	case EntityNode:
		return s.HasNode(ref.Node())
	case EntityEdge:
		return s.HasEdge(ref.Edge())
	case EntityGroup:
		return s.HasGroup(ref.Group())
	case EntityAnnotation:
		return s.HasAnnotation(ref.Annotation())
	case EntityBundle:
		return s.HasBundle(ref.Bundle())
	}
	return false
}
