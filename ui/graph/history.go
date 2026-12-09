package graph

// DefaultHistoryLimit is how many undo steps a History keeps when its Limit is
// zero.
const DefaultHistoryLimit = 100

// History is a bounded undo and redo stack. The zero value works and keeps the
// default limit. Commands that share a gesture merge as they arrive, so a drag
// is one step rather than one per frame.
//
// History is not safe for concurrent use, and it does not watch the graph: a
// change made outside a command is invisible to it.
type History struct {
	// Limit caps the undo stack; zero means DefaultHistoryLimit.
	Limit int
	undo  []Command
	redo  []Command
	dirty bool
	// skipMerge is set once after a redo so the restored command is not
	// folded into the one before it.
	skipMerge bool
}

// Do applies cmd and records it. When the previous command accepts the merge,
// no new step is pushed; the previous command's captured state remains the
// gesture's start.
func (h *History) Do(g *Graph, cmd Command) error {
	if cmd == nil {
		return nil
	}
	if err := cmd.Apply(g); err != nil {
		// The gesture never landed, so the next command is a fresh step.
		h.skipMerge = false
		return err
	}
	if !h.skipMerge && len(h.undo) > 0 && h.undo[len(h.undo)-1].Merge(cmd) {
		h.redo = nil
		h.dirty = true
		return nil
	}
	h.skipMerge = false
	h.undo = append(h.undo, cmd)
	h.redo = nil
	h.dirty = true
	h.trim()
	return nil
}

func (h *History) trim() {
	limit := h.Limit
	if limit <= 0 {
		limit = DefaultHistoryLimit
	}
	if len(h.undo) > limit {
		drop := len(h.undo) - limit
		h.undo = append([]Command(nil), h.undo[drop:]...)
	}
}

// Undo reverts the latest command and returns whether one ran.
func (h *History) Undo(g *Graph) bool {
	if len(h.undo) == 0 {
		return false
	}
	cmd := h.undo[len(h.undo)-1]
	h.undo = h.undo[:len(h.undo)-1]
	cmd.Revert(g)
	h.redo = append(h.redo, cmd)
	h.dirty = true
	h.skipMerge = true
	return true
}

// Redo reapplies the latest undone command.
func (h *History) Redo(g *Graph) bool {
	if len(h.redo) == 0 {
		return false
	}
	cmd := h.redo[len(h.redo)-1]
	if err := cmd.Apply(g); err != nil {
		return false
	}
	h.redo = h.redo[:len(h.redo)-1]
	h.undo = append(h.undo, cmd)
	h.dirty = true
	h.skipMerge = true
	return true
}

// CanUndo and CanRedo report whether a stack has a step.
func (h *History) CanUndo() bool { return len(h.undo) > 0 }
func (h *History) CanRedo() bool { return len(h.redo) > 0 }

// UndoLabel and RedoLabel name the next step, for a menu item.
func (h *History) UndoLabel() string {
	if len(h.undo) == 0 {
		return ""
	}
	return h.undo[len(h.undo)-1].Label()
}

func (h *History) RedoLabel() string {
	if len(h.redo) == 0 {
		return ""
	}
	return h.redo[len(h.redo)-1].Label()
}

// Dirty reports whether a command ran since Clear or MarkSaved.
func (h *History) Dirty() bool { return h.dirty }

// MarkSaved records that the current graph was saved.
func (h *History) MarkSaved() { h.dirty = false }

// Clear drops both stacks and the dirty flag.
func (h *History) Clear() {
	h.undo, h.redo = nil, nil
	h.dirty = false
	h.skipMerge = false
}

// Depth returns the undo and redo stack sizes.
func (h *History) Depth() (undo, redo int) { return len(h.undo), len(h.redo) }
