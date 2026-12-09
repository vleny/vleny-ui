package graph

import "fmt"

// Entity identifiers are typed so a node ID cannot be passed where a port or
// an edge belongs. Zero is never a valid entity ID.
type (
	NodeID       uint64
	PortID       uint64
	EdgeID       uint64
	GroupID      uint64
	AnnotationID uint64
	BookmarkID   uint64
	SubgraphID   uint64
	BundleID     uint64
)

// Valid reports whether the ID names an entity.
func (id NodeID) Valid() bool       { return id != 0 }
func (id PortID) Valid() bool       { return id != 0 }
func (id EdgeID) Valid() bool       { return id != 0 }
func (id GroupID) Valid() bool      { return id != 0 }
func (id AnnotationID) Valid() bool { return id != 0 }
func (id BookmarkID) Valid() bool   { return id != 0 }
func (id SubgraphID) Valid() bool   { return id != 0 }
func (id BundleID) Valid() bool     { return id != 0 }

func (id NodeID) String() string       { return fmt.Sprintf("node:%d", uint64(id)) }
func (id PortID) String() string       { return fmt.Sprintf("port:%d", uint64(id)) }
func (id EdgeID) String() string       { return fmt.Sprintf("edge:%d", uint64(id)) }
func (id GroupID) String() string      { return fmt.Sprintf("group:%d", uint64(id)) }
func (id AnnotationID) String() string { return fmt.Sprintf("annotation:%d", uint64(id)) }
func (id BookmarkID) String() string   { return fmt.Sprintf("bookmark:%d", uint64(id)) }
func (id SubgraphID) String() string   { return fmt.Sprintf("subgraph:%d", uint64(id)) }
func (id BundleID) String() string     { return fmt.Sprintf("bundle:%d", uint64(id)) }

// Direction is which side of a node a port belongs to.
type Direction uint8

const (
	// In is an input port: an edge ends there.
	In Direction = iota + 1
	// Out is an output port: an edge starts there.
	Out
)

func (d Direction) String() string {
	switch d {
	case In:
		return "in"
	case Out:
		return "out"
	default:
		return "unknown"
	}
}

// EntityKind names the kind of an entity reference.
type EntityKind uint8

const (
	// EntityNone is the zero kind: no entity.
	EntityNone EntityKind = 0

	EntityNode EntityKind = iota + 1
	EntityPort
	EntityEdge
	EntityGroup
	EntityAnnotation
	EntityBookmark
	EntitySubgraph
	EntityBundle
)

func (k EntityKind) String() string {
	switch k {
	case EntityNode:
		return "node"
	case EntityPort:
		return "port"
	case EntityEdge:
		return "edge"
	case EntityGroup:
		return "group"
	case EntityAnnotation:
		return "annotation"
	case EntityBookmark:
		return "bookmark"
	case EntitySubgraph:
		return "subgraph"
	case EntityBundle:
		return "bundle"
	default:
		return "none"
	}
}

// EntityRef points at one entity. ID is the entity's typed ID widened to uint64;
// the accessor matching Kind converts it back. Keeping one tagged pair instead
// of a field per entity makes refs comparable, cheap to store and impossible to
// fill with two conflicting values.
type EntityRef struct {
	Kind EntityKind
	ID   uint64
}

func (r EntityRef) Valid() bool { return r.Kind != 0 && r.ID != 0 }

func (r EntityRef) Node() NodeID             { return nodeIDIf(r, EntityNode) }
func (r EntityRef) Port() PortID             { return portIDIf(r, EntityPort) }
func (r EntityRef) Edge() EdgeID             { return edgeIDIf(r, EntityEdge) }
func (r EntityRef) Group() GroupID           { return groupIDIf(r, EntityGroup) }
func (r EntityRef) Annotation() AnnotationID { return annotationIDIf(r, EntityAnnotation) }
func (r EntityRef) Bookmark() BookmarkID     { return bookmarkIDIf(r, EntityBookmark) }
func (r EntityRef) Subgraph() SubgraphID     { return subgraphIDIf(r, EntitySubgraph) }
func (r EntityRef) Bundle() BundleID         { return bundleIDIf(r, EntityBundle) }

func (r EntityRef) String() string { return fmt.Sprintf("%s:%d", r.Kind, r.ID) }

func nodeIDIf(r EntityRef, kind EntityKind) NodeID {
	if r.Kind == kind {
		return NodeID(r.ID)
	}
	return 0
}
func portIDIf(r EntityRef, kind EntityKind) PortID {
	if r.Kind == kind {
		return PortID(r.ID)
	}
	return 0
}
func edgeIDIf(r EntityRef, kind EntityKind) EdgeID {
	if r.Kind == kind {
		return EdgeID(r.ID)
	}
	return 0
}
func groupIDIf(r EntityRef, kind EntityKind) GroupID {
	if r.Kind == kind {
		return GroupID(r.ID)
	}
	return 0
}
func annotationIDIf(r EntityRef, kind EntityKind) AnnotationID {
	if r.Kind == kind {
		return AnnotationID(r.ID)
	}
	return 0
}
func bookmarkIDIf(r EntityRef, kind EntityKind) BookmarkID {
	if r.Kind == kind {
		return BookmarkID(r.ID)
	}
	return 0
}
func subgraphIDIf(r EntityRef, kind EntityKind) SubgraphID {
	if r.Kind == kind {
		return SubgraphID(r.ID)
	}
	return 0
}
func bundleIDIf(r EntityRef, kind EntityKind) BundleID {
	if r.Kind == kind {
		return BundleID(r.ID)
	}
	return 0
}

// NodeRef, PortRef, EdgeRef, GroupRef, AnnotationRef, SubgraphRef and BundleRef
// build refs for the entities an editor reports and reveals.
func NodeRef(id NodeID) EntityRef   { return EntityRef{Kind: EntityNode, ID: uint64(id)} }
func PortRef(id PortID) EntityRef   { return EntityRef{Kind: EntityPort, ID: uint64(id)} }
func EdgeRef(id EdgeID) EntityRef   { return EntityRef{Kind: EntityEdge, ID: uint64(id)} }
func GroupRef(id GroupID) EntityRef { return EntityRef{Kind: EntityGroup, ID: uint64(id)} }
func AnnotationRef(id AnnotationID) EntityRef {
	return EntityRef{Kind: EntityAnnotation, ID: uint64(id)}
}
func BookmarkRef(id BookmarkID) EntityRef { return EntityRef{Kind: EntityBookmark, ID: uint64(id)} }
func SubgraphRef(id SubgraphID) EntityRef { return EntityRef{Kind: EntitySubgraph, ID: uint64(id)} }
func BundleRef(id BundleID) EntityRef     { return EntityRef{Kind: EntityBundle, ID: uint64(id)} }
