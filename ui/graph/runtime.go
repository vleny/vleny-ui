package graph

// Runtime is an execution overlay: which node and edge are active, where a
// node failed, the live value of a port, and which nodes carry a breakpoint.
// It is deliberately separate from Graph, so a debugger or workflow engine can
// publish state without touching the file a user saves.
//
// The zero value is idle. Revision changes on every setter, so a projection
// can tell when visible run state changed.
type Runtime struct {
	ActiveNodes map[NodeID]bool
	ActiveEdges map[EdgeID]bool
	// Errors maps a node to the message to show for it.
	Errors map[NodeID]string
	// PortValues maps a port to a value the host wants to display.
	PortValues  map[PortID]any
	Breakpoints map[NodeID]bool
	Paused      bool
	// Current is the node a stepper is stopped on, if any.
	Current NodeID

	Revision uint64
}

// Touch marks a change when the host edits the exported maps directly.
func (r *Runtime) Touch() {
	if r != nil {
		r.Revision++
	}
}

// ClearRun removes active nodes, active edges, errors and values, keeping
// breakpoints and the pause flag.
func (r *Runtime) ClearRun() {
	if r == nil {
		return
	}
	r.ActiveNodes = nil
	r.ActiveEdges = nil
	r.Errors = nil
	r.PortValues = nil
	r.Current = 0
	r.Revision++
}

// SetActiveNode marks a node as executing, or clears it.
func (r *Runtime) SetActiveNode(id NodeID, active bool) {
	if r == nil {
		return
	}
	if active {
		if r.ActiveNodes == nil {
			r.ActiveNodes = map[NodeID]bool{}
		}
		if !r.ActiveNodes[id] {
			r.ActiveNodes[id] = true
			r.Revision++
		}
		return
	}
	if r.ActiveNodes[id] {
		delete(r.ActiveNodes, id)
		r.Revision++
	}
}

// SetActiveEdge marks an edge as carrying a value.
func (r *Runtime) SetActiveEdge(id EdgeID, active bool) {
	if r == nil {
		return
	}
	if active {
		if r.ActiveEdges == nil {
			r.ActiveEdges = map[EdgeID]bool{}
		}
		if !r.ActiveEdges[id] {
			r.ActiveEdges[id] = true
			r.Revision++
		}
		return
	}
	if r.ActiveEdges[id] {
		delete(r.ActiveEdges, id)
		r.Revision++
	}
}

// SetError attaches or clears a node's error text.
func (r *Runtime) SetError(id NodeID, message string) {
	if r == nil {
		return
	}
	if message == "" {
		if _, ok := r.Errors[id]; ok {
			delete(r.Errors, id)
			r.Revision++
		}
		return
	}
	if r.Errors == nil {
		r.Errors = map[NodeID]string{}
	}
	if r.Errors[id] != message {
		r.Errors[id] = message
		r.Revision++
	}
}

// SetPortValue publishes a port's current value for a node body renderer.
func (r *Runtime) SetPortValue(id PortID, value any) {
	if r == nil {
		return
	}
	if r.PortValues == nil {
		r.PortValues = map[PortID]any{}
	}
	r.PortValues[id] = value
	r.Revision++
}

// SetBreakpoint adds or removes a breakpoint.
func (r *Runtime) SetBreakpoint(id NodeID, on bool) {
	if r == nil {
		return
	}
	if on {
		if r.Breakpoints == nil {
			r.Breakpoints = map[NodeID]bool{}
		}
		if !r.Breakpoints[id] {
			r.Breakpoints[id] = true
			r.Revision++
		}
		return
	}
	if r.Breakpoints[id] {
		delete(r.Breakpoints, id)
		r.Revision++
	}
}

// SetPaused records whether the engine is paused.
func (r *Runtime) SetPaused(paused bool) {
	if r != nil && r.Paused != paused {
		r.Paused = paused
		r.Revision++
	}
}

// SetCurrent records the node a stepper stopped on.
func (r *Runtime) SetCurrent(id NodeID) {
	if r != nil && r.Current != id {
		r.Current = id
		r.Revision++
	}
}
