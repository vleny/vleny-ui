// Package graph is the node editor's data model: nodes, ports, edges, groups,
// annotations, bundles, bookmarks, variables and subgraphs, with type registries,
// connection rules, spatial indexes, commands, versioned serialization and a
// declarative type catalog other tools can read.
//
// The package depends only on the standard library. It knows nothing about
// drawing, input or the window a graph is edited in; the NodeEditor control in
// the parent package projects this model. That split is what lets a program
// store, diff, validate, migrate and execute a graph without a window.
//
// A Graph owns its entities and is not safe for concurrent use. Read through
// its lookup methods and iterators; change it through its methods, a Command or
// the History, so that indexes, references and the revision stay consistent.
// The entity maps are private, which keeps every caller on that path.
package graph
