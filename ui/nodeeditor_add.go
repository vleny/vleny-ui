package vlenyui

import (
	"strings"

	"github.com/egoist/mygo/style"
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

	// TODO(mygo 1.0): .Left(x) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Width(width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(tk.BorderHairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(tk.RadiusLG) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	panel := ui.Box(c).Key(nodeAddPanelKey{}).Style(style.Position(style.Absolute), style.Left(x), style.Top(y), style.Width(width), style.Padding(selectPopupPadding), style.Gap(popoverGap), style.Background(tk.SurfaceRaised), style.BorderWidth(1), style.BorderColor(tk.BorderHairline), style.Radius(tk.RadiusLG), style.TextColor(tk.TextPrimary)).
		Transition(overlayEnter(0, -MotionOverlayY))
	tk.Elevate(panel, theme.ElevationOverlay)
	if labels.AddTitle != "" {
		panel.Label(labels.AddTitle)
	}
	panel.Children(func() {
		if labels.AddTitle != "" {
			// TODO(mygo 1.0): .TextColor(tk.TextTertiary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(c, labels.AddTitle).Style(style.FontSize(MetaSize), style.FixedLineHeight(MetaLine), style.FontWeight(style.Weight(
				fontWeightMedium)), style.TextColor(tk.TextTertiary), style.SingleLine(true))
		}
		in := Input(c, &s.addQuery, InputProps{Placeholder: labels.AddPlaceholder})
		if s.coarse {
			// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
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
	tk *theme.Tokens, types []*graph.NodeType, commands []Command,
	matches []int, emptyText string, height, rowH float32,
) {
	if len(matches) == 0 {
		if emptyText == "" {
			return
		}
		ui.Row().Style(style.Height(commandPaletteEmptyHeight), style.Width(style.Fill), style.Justify(style.Center), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(tk.TextTertiary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(emptyText).Style(style.FontSize(MetaSize), style.FixedLineHeight(MetaLine), style.TextColor(tk.TextTertiary))
		})
		return
	}
	scroll := ui.ScrollView().Style(style.Height(height), style.Width(style.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.Local(scroll, "cursor", func() int { return -1 })
	jumped := *last != s.addCursor
	*last = s.addCursor
	scroll.Children(func() {
		ui.Column().Style(style.Width(style.Fill)).Role(ui.RoleListBox).Label(s.props.Labels.AddTitle).Children(func() {
			for k, i := range matches {
				s.addRow(tk, types[i], commands[i], k == s.addCursor, jumped, rowH)
			}
		})
	})
}

// addRow draws one node type. The name is highlighted by the query, and the
// category, or the ID when it has none, reads as the secondary text.
func (s *NodeEditorState) addRow(
	tk *theme.Tokens, t *graph.NodeType, cmd Command,
	chosen, jumped bool, rowH float32,
) {
	// TODO(mygo 1.0): .Radius(tk.RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	row := ui.ButtonBase().Key(nodeAddRowKey(t.ID)).Label(cmd.Label).
		Style(style.Height(rowH), style.Width(style.Fill), style.Padding(0, SelectItemPadX), style.Radius(tk.RadiusSM), style.Align(style.Center), style.Gap(selectGap)).
		Role(ui.RoleOption).Checked(chosen).Transition(RowTransition)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case chosen:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Background(tk.FillStrong)
	case row.Hovered():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Background(tk.FillSubtle)
	}
	if jumped && chosen {
		// TODO(mygo 1.0): .ScrollIntoView takes ui.ScrollIntoViewOptions{Align: …} in 1.0 (zero: as little as shows it) and returns nothing
		row.ScrollIntoView()
	}
	row.Children(func() {
		commandLabel(tk, cmd, s.addQuery, false, tk.TextPrimary)
		meta := t.Category
		if meta == "" && string(t.ID) != cmd.Label {
			meta = string(t.ID)
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if meta != "" && meta != cmd.Label {
			// TODO(mygo 1.0): .TextColor(tk.TextTertiary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(meta).Style(style.FontSize(MetaSize), style.FixedLineHeight(MetaLine), style.TextColor(tk.TextTertiary), style.SingleLine(true))
		}
	})
	row.OnClick(func() {
		s.chooseAdd(t.ID)
	})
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
