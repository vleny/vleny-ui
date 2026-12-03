package vlenyui

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeAddPanelKey and nodeAddRowKey keep the palette's absolute panel and its
// rows apart from the canvas's other children across frames.
type nodeAddPanelKey struct{}
type nodeAddRowKey string

// openAdd opens the add-node palette at a world point and its screen anchor.
// It refuses a read-only editor, a missing type system and an empty one: a
// palette with no rows has nothing to add.
func (s *NodeEditorState) openAdd(world, screen graph.Point) bool {
	if s == nil || !s.props.AddSearch || s.props.ReadOnly {
		return false
	}
	if s.activeGraph() == nil || s.props.Registry == nil {
		return false
	}
	if len(s.props.Registry.NodeTypes()) == 0 {
		return false
	}
	s.addOpen = true
	s.addQuery = ""
	s.addLast = ""
	s.addCursor = 0
	s.addWorld = world
	s.addAnchor = screen
	s.invalidate()
	return true
}

// closeAdd dismisses the palette. focus returns the keyboard to the canvas so
// the shortcuts work again on the next frame.
func (s *NodeEditorState) closeAdd(focus bool) {
	if s == nil || !s.addOpen {
		return
	}
	s.addOpen = false
	s.addQuery = ""
	s.addLast = ""
	s.addCursor = 0
	// Focus moves on the canvas's next build: this may run while the input
	// owns the keyboard, and the area element from the last pass is gone by
	// then.
	s.addReturn = focus
	s.invalidate()
}

// chooseAdd inserts one node of typeID at the palette's world point and
// closes it. The node goes in through the editor's history, so one undo
// removes it.
func (s *NodeEditorState) chooseAdd(typeID graph.NodeTypeID) bool {
	if s == nil {
		return false
	}
	g := s.activeGraph()
	reg := s.props.Registry
	if s.props.ReadOnly || g == nil || reg == nil {
		return false
	}
	if _, ok := reg.Node(typeID); !ok {
		return false
	}
	// Build the node on a clone and capture it with the same command a host
	// uses, so the live graph is untouched until History applies it.
	staged := g.Clone()
	n, err := staged.NewNode(reg, typeID, s.addWorld)
	if err != nil || n == nil {
		return false
	}
	cmd := graph.NewAddNode(staged, n.ID)
	cmd.Name = "Add node"
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.Selection.Clear()
	s.Selection.AddNode(n.ID)
	s.selectionChanged()
	s.fullGeometry()
	s.diagRev = 0
	label := n.Title
	if label == "" {
		label = cmd.Name
	}
	s.pendingChange(NodeEditorChangeAdd, label, []graph.NodeID{n.ID}, nil)
	s.closeAdd(true)
	return true
}

// addCommands turns the registered types into palette rows. The label is the
// type name, falling back to its ID; the category and ID are searchable.
func addCommands(types []*graph.NodeType) []Command {
	out := make([]Command, len(types))
	for i, t := range types {
		label := t.Name
		if label == "" {
			label = string(t.ID)
		}
		out[i] = Command{
			ID:       string(t.ID),
			Label:    label,
			Keywords: strings.TrimSpace(t.Category + " " + string(t.ID)),
		}
	}
	return out
}

// buildAddPalette draws the palette as a real sibling of the canvas: the
// search field and the rows take their own keys and clicks, and the canvas
// never interprets them.
func (s *NodeEditorState) buildAddPalette() {
	if s == nil || !s.addOpen || s.ctx == nil || s.active == nil {
		return
	}
	types := s.props.Registry.NodeTypes()
	if len(types) == 0 {
		s.closeAdd(false)
		return
	}
	c, tk, labels := s.ctx, s.tk, s.props.Labels
	if tk == nil {
		tk = theme.Of(c)
	}
	commands := addCommands(types)
	if s.addQuery != s.addLast {
		// A new query points at another list, so the cursor starts at the top.
		s.addLast = s.addQuery
		s.addCursor = 0
	}
	matches := commandMatches(commands, s.addQuery, false)
	s.addCursor = clampMatch(s.addCursor, len(matches))

	// A finger needs a full touch target per row; a mouse keeps the denser
	// list it is used to.
	rowH := float32(InlineHeight)
	if s.coarse {
		rowH = nodeTouchRowHeight
	}
	listH := float32(0)
	switch {
	case len(matches) == 0 && labels.AddEmpty != "":
		listH = commandPaletteEmptyHeight
	case len(matches) > 0:
		listH = min(float32(len(matches))*rowH, nodeAddMaxHeight)
	}
	children := 3 // the field, the rule and the list area
	if labels.AddTitle != "" {
		children++
	}
	chrome := 2*selectPopupPadding + rowH + ruleHeight +
		float32(children-1)*popoverGap
	if labels.AddTitle != "" {
		chrome += MetaLine
	}
	availW, availH := float32(s.size.W), float32(s.size.H)
	if availW <= 0 || availH <= 0 {
		availW, availH = 800, 600
	}
	// Keep the whole panel on the canvas even when it is shorter than the
	// full list's cap.
	listH = min(listH, max(availH-chrome, 0))
	width := min(nodeAddWidth, availW)
	x, y := s.addOrigin(width, chrome+listH)

	panel := ui.Box(c).Key(nodeAddPanelKey{}).Absolute().
		Left(x).Top(y).Width(width).
		Padding(selectPopupPadding).Gap(popoverGap).
		Background(tk.SurfaceRaised).Border(1, tk.BorderHairline).
		Radius(tk.RadiusLG).TextColor(tk.TextPrimary).
		Transition(overlayEnter(0, -MotionOverlayY))
	tk.Elevate(panel, theme.ElevationOverlay)
	if labels.AddTitle != "" {
		panel.Label(labels.AddTitle)
	}
	panel.Children(func() {
		if labels.AddTitle != "" {
			ui.Text(c, labels.AddTitle).FontSize(MetaSize).FixedLineHeight(MetaLine).
				FontWeight(fontWeightMedium).TextColor(tk.TextTertiary).SingleLine()
		}
		in := Input(c, &s.addQuery, InputProps{Placeholder: labels.AddPlaceholder})
		if s.coarse {
			in.Height(rowH)
		}
		in.AutoFocus()
		in.OnTextKey(func(k ui.TextKey) bool {
			// The field may hold text ahead of the bound query, so match the
			// keys against the text as it comes.
			found := commandMatches(commands, k.Text(), false)
			switch k.Key {
			case ui.KeyDown:
				s.addCursor = clampMatch(s.addCursor+1, len(found))
			case ui.KeyUp:
				s.addCursor = clampMatch(s.addCursor-1, len(found))
			case ui.KeyHome:
				s.addCursor = 0
			case ui.KeyEnd:
				s.addCursor = max(len(found)-1, 0)
			case ui.KeyEnter:
				if len(found) > 0 {
					s.chooseAdd(types[found[clampMatch(s.addCursor, len(found))]].ID)
				}
			case ui.KeyEscape:
				s.closeAdd(true)
			default:
				return false
			}
			return true
		})
		Divider(c)
		s.addList(c, tk, types, commands, matches, labels.AddEmpty, listH, rowH)
	})
}

// addList draws the matching rows and wires a click to the same insertion path
// Enter takes.
func (s *NodeEditorState) addList(
	c *ui.Context, tk *theme.Tokens, types []*graph.NodeType, commands []Command,
	matches []int, emptyText string, height, rowH float32,
) {
	if len(matches) == 0 {
		if emptyText == "" {
			return
		}
		ui.Row(c).Height(commandPaletteEmptyHeight).FillWidth().
			Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			ui.Text(c, emptyText).FontSize(MetaSize).FixedLineHeight(MetaLine).
				TextColor(tk.TextTertiary)
		})
		return
	}
	scroll := ui.Scroll(c).Height(height).FillWidth()
	last := ui.Local(scroll, "cursor", func() int { return -1 })
	jumped := *last != s.addCursor
	*last = s.addCursor
	scroll.Children(func() {
		ui.Column(c).FillWidth().Role(ui.RoleListBox).Label(s.props.Labels.AddTitle).Children(func() {
			for k, i := range matches {
				s.addRow(c, tk, types[i], commands[i], k == s.addCursor, jumped, rowH)
			}
		})
	})
}

// addRow draws one node type. The name is highlighted by the query, and the
// category, or the ID when it has none, reads as the secondary text.
func (s *NodeEditorState) addRow(
	c *ui.Context, tk *theme.Tokens, t *graph.NodeType, cmd Command,
	chosen, jumped bool, rowH float32,
) {
	row := ui.ButtonBase(c).Key(nodeAddRowKey(t.ID)).Label(cmd.Label).
		Height(rowH).FillWidth().Padding(0, SelectItemPadX).
		Radius(tk.RadiusSM).AlignItems(ui.Center).Gap(selectGap).
		Role(ui.RoleOption).Checked(chosen).Transition(RowTransition)
	switch {
	case chosen:
		row.Background(tk.FillStrong)
	case row.Hovered():
		row.Background(tk.FillSubtle)
	}
	if jumped && chosen {
		row.ScrollIntoView()
	}
	row.Children(func() {
		commandLabel(c, tk, cmd, s.addQuery, false, tk.TextPrimary)
		meta := t.Category
		if meta == "" && string(t.ID) != cmd.Label {
			meta = string(t.ID)
		}
		if meta != "" && meta != cmd.Label {
			ui.Text(c, meta).FontSize(MetaSize).FixedLineHeight(MetaLine).
				TextColor(tk.TextTertiary).SingleLine()
		}
	})
	if row.Clicked() {
		s.chooseAdd(t.ID)
	}
}

// addOrigin places the panel beside the pointer and clamps it inside the
// canvas, so a double click near an edge does not open it off the canvas.
func (s *NodeEditorState) addOrigin(w, h float32) (float32, float32) {
	availW, availH := float32(s.size.W), float32(s.size.H)
	if availW <= 0 || availH <= 0 {
		availW, availH = 800, 600
	}
	w, h = min(w, availW), min(h, availH)
	ax, ay := float32(s.addAnchor.X), float32(s.addAnchor.Y)
	x, y := ax+nodeAddOffset, ay+nodeAddOffset
	if x+w > availW {
		x = ax - nodeAddOffset - w
	}
	if y+h > availH {
		y = ay - nodeAddOffset - h
	}
	x = float32(clampf(float64(x), 0, float64(max(availW-w, 0))))
	y = float32(clampf(float64(y), 0, float64(max(availH-h, 0))))
	return x, y
}
