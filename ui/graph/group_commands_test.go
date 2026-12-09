package graph

import "testing"

func TestGroupCommands(t *testing.T) {
	r := testRegistry()
	g := New()
	a := mustNode(t, g, r, "source", 0, 0)
	b := mustNode(t, g, r, "sink", 200, 0)

	var h History
	cmd := NewEmptyGroupCommand(g, Rect{X: 10, Y: 20, W: 120, H: 60}, "Region")
	if err := h.Do(g, cmd); err != nil {
		t.Fatalf("new group: %v", err)
	}
	if g.GroupCount() != 1 {
		t.Fatalf("groups = %d, want 1", g.GroupCount())
	}
	var id GroupID
	for gid := range g.Groups() {
		id = gid
	}

	members := NewSetNodeGroups(
		map[NodeID]GroupID{a.ID: 0, b.ID: 0},
		map[NodeID]GroupID{a.ID: id, b.ID: id},
		"", "Join",
	)
	if err := h.Do(g, members); err != nil {
		t.Fatalf("join: %v", err)
	}
	if a.Group != id || b.Group != id {
		t.Fatalf("membership = %d/%d, want %d", a.Group, b.Group, id)
	}

	before := StateOfGroup(g.Group(id))
	after := before
	after.Title = "Renamed"
	after.Color = "warm"
	if err := h.Do(g, NewSetGroupStates(
		map[GroupID]GroupState{id: before},
		map[GroupID]GroupState{id: after},
		"", "Rename",
	)); err != nil {
		t.Fatalf("set state: %v", err)
	}
	if got := g.Group(id); got.Title != "Renamed" || got.Color != "warm" {
		t.Fatalf("group = %q/%q", got.Title, got.Color)
	}

	h.Undo(g)
	if got := g.Group(id); got.Title != "Region" || got.Color != "" {
		t.Fatalf("undo left %q/%q, want the creation title", got.Title, got.Color)
	}
	h.Undo(g)
	if a.Group != 0 || b.Group != 0 {
		t.Fatalf("undo membership left %d/%d", a.Group, b.Group)
	}
	h.Undo(g)
	if g.GroupCount() != 0 {
		t.Fatalf("undo creation left %d groups", g.GroupCount())
	}
}

func TestSetNodeGroupsRejectsMissingGroup(t *testing.T) {
	r := testRegistry()
	g := New()
	a := mustNode(t, g, r, "source", 0, 0)

	var h History
	err := h.Do(g, NewSetNodeGroups(nil, map[NodeID]GroupID{a.ID: 42}, "", "Join"))
	if err == nil {
		t.Fatal("joining a missing group succeeded")
	}
	if a.Group != 0 {
		t.Fatalf("rejected command changed membership to %d", a.Group)
	}
}

func TestSetGroupStatesMergesGesture(t *testing.T) {
	r := testRegistry()
	g := New()
	a := mustNode(t, g, r, "source", 0, 0)
	gr := g.GroupNodes([]NodeID{a.ID}, "", r)

	var h History
	one := StateOfGroup(gr)
	two := one
	two.Rect.W += 10
	three := two
	three.Rect.W += 10
	if err := h.Do(g, NewSetGroupStates(
		map[GroupID]GroupState{gr.ID: one},
		map[GroupID]GroupState{gr.ID: two},
		"g1", "Resize",
	)); err != nil {
		t.Fatal(err)
	}
	if err := h.Do(g, NewSetGroupStates(
		map[GroupID]GroupState{gr.ID: two},
		map[GroupID]GroupState{gr.ID: three},
		"g1", "Resize",
	)); err != nil {
		t.Fatal(err)
	}
	if depth, _ := h.Depth(); depth != 1 {
		t.Fatalf("history depth = %d, want one merged step", depth)
	}
	h.Undo(g)
	if got := g.Group(gr.ID).Rect.W; got != one.Rect.W {
		t.Fatalf("undo left width %v, want the gesture start %v", got, one.Rect.W)
	}
}
