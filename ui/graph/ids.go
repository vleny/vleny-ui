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

// EntityKind names the kind of a diagnostic target.
type EntityKind uint8

const (
	EntityNode EntityKind = iota + 1
	EntityPort
	EntityEdge
	EntityGroup
	EntityAnnotation
	EntityBookmark
	EntitySubgraph
	EntityVariable
	EntityBundle
)

// EntityRef points at one entity in a graph. Only the field for Kind is set.
type EntityRef struct {
	Kind       EntityKind
	Node       NodeID
	Port       PortID
	Edge       EdgeID
	Group      GroupID
	Annotation AnnotationID
	Bookmark   BookmarkID
	Subgraph   SubgraphID
	Variable   int
	Bundle     BundleID
}

// NodeRef, PortRef, EdgeRef, GroupRef and AnnotationRef build refs for the
// entities an editor reports and reveals.
func NodeRef(id NodeID) EntityRef   { return EntityRef{Kind: EntityNode, Node: id} }
func PortRef(id PortID) EntityRef   { return EntityRef{Kind: EntityPort, Port: id} }
func EdgeRef(id EdgeID) EntityRef   { return EntityRef{Kind: EntityEdge, Edge: id} }
func GroupRef(id GroupID) EntityRef { return EntityRef{Kind: EntityGroup, Group: id} }
func AnnotationRef(id AnnotationID) EntityRef {
	return EntityRef{Kind: EntityAnnotation, Annotation: id}
}
func SubgraphRef(id SubgraphID) EntityRef { return EntityRef{Kind: EntitySubgraph, Subgraph: id} }
func BundleRef(id BundleID) EntityRef     { return EntityRef{Kind: EntityBundle, Bundle: id} }
