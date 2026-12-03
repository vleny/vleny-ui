package graph

import (
	"fmt"
	"sort"
)

// DataTypeID names a value type. AnyType matches every type, for a port whose
// node does not care what flows through it.
type DataTypeID string

const AnyType DataTypeID = "*"

// NodeTypeID names a registered node kind.
type NodeTypeID string

// DataType describes a value type for pickers and diagnostics. The model does
// not interpret Name.
type DataType struct {
	ID   DataTypeID `json:"id"`
	Name string     `json:"name,omitempty"`
}

// Conversion allows an edge from one type to another. Explicit conversions are
// accepted but reported as a conversion in ConnectCheck, so an editor can draw
// a different preview or ask the user.
type Conversion struct {
	From     DataTypeID `json:"from"`
	To       DataTypeID `json:"to"`
	Explicit bool       `json:"explicit,omitempty"`
}

// PortSpec is one declared port of a node type, or a port added at run time.
// Direction is implied by an enclosing NodeType's Inputs or Outputs, so a
// catalog document does not repeat it per port.
type PortSpec struct {
	Key            string     `json:"key"`
	Name           string     `json:"name,omitempty"`
	Direction      Direction  `json:"-"`
	DataType       DataTypeID `json:"dataType,omitempty"`
	MaxConnections int        `json:"maxConnections,omitempty"`
	Required       bool       `json:"required,omitempty"`
	Default        any        `json:"default,omitempty"`
}

// NodeType is a registered node definition: its default size, its ports and
// the version used to migrate saved instances.
type NodeType struct {
	ID       NodeTypeID `json:"id"`
	Name     string     `json:"name,omitempty"`
	Version  int        `json:"version,omitempty"`
	Category string     `json:"category,omitempty"`
	Size     Size       `json:"size,omitzero"`
	Inputs   []PortSpec `json:"inputs,omitempty"`
	Outputs  []PortSpec `json:"outputs,omitempty"`
}

// NodeTypeMigration upgrades a saved node of one type version. It may rewrite
// Data, ports and edges, but must leave referenced IDs valid.
type NodeTypeMigration struct {
	Type  NodeTypeID
	From  int
	To    int
	Apply func(*Graph, *Node) error
}

// Registry holds the graph's type system: data types, conversions and node
// definitions. Build it once, before editing; it is not safe for concurrent
// writes. A nil Registry accepts unknown types, which keeps the model usable
// without a type system.
type Registry struct {
	types       map[DataTypeID]DataType
	conversions map[DataTypeID]map[DataTypeID]Conversion
	nodes       map[NodeTypeID]*NodeType
	migrations  map[NodeTypeID]map[int]NodeTypeMigration
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{
		types:       map[DataTypeID]DataType{},
		conversions: map[DataTypeID]map[DataTypeID]Conversion{},
		nodes:       map[NodeTypeID]*NodeType{},
		migrations:  map[NodeTypeID]map[int]NodeTypeMigration{},
	}
}

func (r *Registry) ensure() {
	if r.types == nil {
		r.types = map[DataTypeID]DataType{}
	}
	if r.conversions == nil {
		r.conversions = map[DataTypeID]map[DataTypeID]Conversion{}
	}
	if r.nodes == nil {
		r.nodes = map[NodeTypeID]*NodeType{}
	}
	if r.migrations == nil {
		r.migrations = map[NodeTypeID]map[int]NodeTypeMigration{}
	}
}

// RegisterType adds a data type. Registering the same ID twice replaces the
// description; AnyType cannot be replaced with a narrower rule.
func (r *Registry) RegisterType(t DataType) {
	if r == nil {
		return
	}
	r.ensure()
	if t.ID == "" {
		panic("graph: data type needs an ID")
	}
	r.types[t.ID] = t
}

// RegisterConversion allows from to flow into to. Registering AnyType on
// either side would make every pair convertible, so it is rejected.
func (r *Registry) RegisterConversion(c Conversion) {
	if r == nil {
		return
	}
	if c.From == "" || c.To == "" {
		panic("graph: conversion needs both types")
	}
	if c.From == AnyType || c.To == AnyType {
		panic("graph: AnyType already matches every type")
	}
	r.ensure()
	list := r.conversions[c.From]
	if list == nil {
		list = map[DataTypeID]Conversion{}
		r.conversions[c.From] = list
	}
	list[c.To] = c
}

// RegisterNode adds a node definition. Duplicate type IDs and duplicate port
// keys are programming errors and panic.
func (r *Registry) RegisterNode(t NodeType) *NodeType {
	if r == nil {
		return nil
	}
	r.ensure()
	if t.ID == "" {
		panic("graph: node type needs an ID")
	}
	if _, exists := r.nodes[t.ID]; exists {
		panic(fmt.Sprintf("graph: node type %q already registered", t.ID))
	}
	keys := map[string]bool{}
	for _, list := range [][]PortSpec{t.Inputs, t.Outputs} {
		for _, p := range list {
			if p.Key == "" {
				panic(fmt.Sprintf("graph: node type %q has a port without a key", t.ID))
			}
			if keys[p.Key] {
				panic(fmt.Sprintf("graph: node type %q repeats port key %q", t.ID, p.Key))
			}
			keys[p.Key] = true
		}
	}
	if t.Version <= 0 {
		t.Version = 1
	}
	cp := t
	cp.Inputs = append([]PortSpec(nil), t.Inputs...)
	cp.Outputs = append([]PortSpec(nil), t.Outputs...)
	r.nodes[t.ID] = &cp
	return &cp
}

// RegisterMigration adds one version step for a node type. Registering the
// same From twice replaces the step.
func (r *Registry) RegisterMigration(m NodeTypeMigration) {
	if r == nil {
		return
	}
	if m.Type == "" || m.From < 0 || m.To <= m.From || m.Apply == nil {
		panic("graph: migration needs a type, an increasing version range and an Apply")
	}
	r.ensure()
	steps := r.migrations[m.Type]
	if steps == nil {
		steps = map[int]NodeTypeMigration{}
		r.migrations[m.Type] = steps
	}
	steps[m.From] = m
}

// Node returns a node definition.
func (r *Registry) Node(id NodeTypeID) (*NodeType, bool) {
	if r == nil || r.nodes == nil {
		return nil, false
	}
	n, ok := r.nodes[id]
	return n, ok
}

// Type returns a data type.
func (r *Registry) Type(id DataTypeID) (DataType, bool) {
	if r == nil || r.types == nil {
		return DataType{}, false
	}
	t, ok := r.types[id]
	return t, ok
}

// DataTypes returns every registered type ordered by ID.
func (r *Registry) DataTypes() []DataType {
	if r == nil {
		return nil
	}
	out := make([]DataType, 0, len(r.types))
	for _, t := range r.types {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// NodeTypes returns every registered definition ordered by ID.
func (r *Registry) NodeTypes() []*NodeType {
	if r == nil {
		return nil
	}
	out := make([]*NodeType, 0, len(r.nodes))
	for _, n := range r.nodes {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Conversion returns the conversion from one type to another.
func (r *Registry) Conversion(from, to DataTypeID) (Conversion, bool) {
	if r == nil || r.conversions == nil {
		return Conversion{}, false
	}
	c, ok := r.conversions[from][to]
	return c, ok
}

// migrateNode tries to bring a node up to its definition's version. It returns
// false when no chain exists or a step fails; the caller then keeps the node's
// data and makes it a placeholder.
func (r *Registry) migrateNode(g *Graph, n *Node) bool {
	if r == nil || n == nil {
		return false
	}
	def, ok := r.Node(n.Type)
	if !ok {
		return false
	}
	if n.TypeVersion >= def.Version {
		if n.TypeVersion > def.Version {
			return false
		}
		return true
	}
	version := n.TypeVersion
	if version <= 0 {
		version = 1
	}
	for version < def.Version {
		step, ok := r.migrations[n.Type][version]
		if !ok || step.To <= version {
			return false
		}
		if err := step.Apply(g, n); err != nil {
			return false
		}
		version = step.To
		if version > def.Version {
			version = def.Version
		}
	}
	n.TypeVersion = def.Version
	return true
}
