// Package industrial draws plant indicators over the kit's tokens and bind's
// source contract.
//
// It carries no protocol client and no plant state. A caller passes a literal
// value or a bind.Source; an adapter publishes readings into a bind.Tag from a
// subscription or poll loop. The controls only draw what the snapshot says and
// never wait on a device while building a frame.
package industrial
