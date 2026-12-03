package graph

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// CatalogFormat marks a serialized node type catalog, so reading an archive or
// a clipboard document never loads the wrong shape.
const CatalogFormat = "vleny.nodegraph.catalog"

// CatalogVersion is the current catalog document version.
const CatalogVersion = 1

// catalogDoc is the file shape of a catalog. Nodes are values so a decoded
// document cannot contain nil definitions.
type catalogDoc struct {
	Format      string       `json:"format"`
	Version     int          `json:"version"`
	Types       []DataType   `json:"types,omitempty"`
	Nodes       []NodeType   `json:"nodes,omitempty"`
	Conversions []Conversion `json:"conversions,omitempty"`
}

// EncodeCatalog writes the declarative part of a Registry as JSON: data types,
// node definitions and conversions. Node type migrations are functions and are
// not included; register those in code. Output is deterministic: types and
// nodes are ordered by ID and conversions by From then To. A nil Registry
// encodes an empty catalog.
func EncodeCatalog(reg *Registry) ([]byte, error) {
	doc := catalogDoc{
		Format:      CatalogFormat,
		Version:     CatalogVersion,
		Types:       reg.DataTypes(),
		Conversions: reg.sortedConversions(),
	}
	nodes := reg.NodeTypes()
	doc.Nodes = make([]NodeType, 0, len(nodes))
	for _, n := range nodes {
		cp := *n
		// Outputs never carry Required at run time; normalizing here keeps
		// encode and decode canonical and makes repeated saves stable.
		cp.Outputs = append([]PortSpec(nil), n.Outputs...)
		for i := range cp.Outputs {
			cp.Outputs[i].Required = false
		}
		doc.Nodes = append(doc.Nodes, cp)
	}
	return json.Marshal(doc)
}

// DecodeCatalog reads a catalog document into a new Registry. The registry has
// no node type migrations, so a saved node older than its type version becomes
// a placeholder until the caller registers the missing steps. Malformed
// documents return an error instead of panicking.
func DecodeCatalog(data []byte) (*Registry, error) {
	var doc catalogDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("graph: decode catalog: %w", err)
	}
	if doc.Format != CatalogFormat {
		return nil, errors.New("graph: not a catalog document")
	}
	if doc.Version > CatalogVersion {
		return nil, fmt.Errorf("graph: catalog version %d is newer than this build's %d", doc.Version, CatalogVersion)
	}
	reg := NewRegistry()
	seenType := make(map[DataTypeID]bool, len(doc.Types))
	for _, t := range doc.Types {
		if t.ID == "" {
			return nil, errors.New("graph: catalog: data type has empty ID")
		}
		if seenType[t.ID] {
			return nil, fmt.Errorf("graph: catalog: duplicate data type %q", t.ID)
		}
		seenType[t.ID] = true
		reg.RegisterType(t)
	}
	seenNode := make(map[NodeTypeID]bool, len(doc.Nodes))
	for i := range doc.Nodes {
		n := &doc.Nodes[i]
		if n.ID == "" {
			return nil, errors.New("graph: catalog: node type has empty ID")
		}
		if seenNode[n.ID] {
			return nil, fmt.Errorf("graph: catalog: duplicate node type %q", n.ID)
		}
		seenNode[n.ID] = true
		if err := checkCatalogPorts(n); err != nil {
			return nil, fmt.Errorf("graph: catalog: node type %q: %w", n.ID, err)
		}
		if n.Version <= 0 {
			n.Version = 1
		}
		for j := range n.Inputs {
			n.Inputs[j].Direction = In
		}
		for j := range n.Outputs {
			n.Outputs[j].Direction = Out
			n.Outputs[j].Required = false
		}
		reg.RegisterNode(*n)
	}
	seenConv := make(map[[2]DataTypeID]bool, len(doc.Conversions))
	for _, c := range doc.Conversions {
		if c.From == "" || c.To == "" {
			return nil, errors.New("graph: catalog: conversion needs both types")
		}
		if c.From == AnyType || c.To == AnyType {
			return nil, errors.New("graph: catalog: AnyType already matches every type")
		}
		key := [2]DataTypeID{c.From, c.To}
		if seenConv[key] {
			return nil, fmt.Errorf("graph: catalog: duplicate conversion %q -> %q", c.From, c.To)
		}
		seenConv[key] = true
		reg.RegisterConversion(c)
	}
	return reg, nil
}

func checkCatalogPorts(n *NodeType) error {
	keys := make(map[string]bool, len(n.Inputs)+len(n.Outputs))
	for _, list := range [][]PortSpec{n.Inputs, n.Outputs} {
		for _, p := range list {
			if p.Key == "" {
				return errors.New("port has empty key")
			}
			if keys[p.Key] {
				return fmt.Errorf("duplicate port key %q", p.Key)
			}
			keys[p.Key] = true
		}
	}
	return nil
}

// sortedConversions returns every registered conversion ordered by From then
// To, so a catalog encodes deterministically.
func (r *Registry) sortedConversions() []Conversion {
	if r == nil {
		return nil
	}
	out := make([]Conversion, 0)
	for _, list := range r.conversions {
		for _, c := range list {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].From != out[j].From {
			return out[i].From < out[j].From
		}
		return out[i].To < out[j].To
	})
	return out
}
