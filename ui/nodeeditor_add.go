package vlenyui

import (
	"slices"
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
	s.addOpen.Set(true)
	s.addQuery.Set("")
	s.addCursor.Set(0)
	s.addWorld = world
	s.addAnchor = screen
	return true
}

// closeAdd dismisses the palette. focus returns the keyboard to the canvas so
// the shortcuts work again once the input releases the keyboard.
func (s *NodeEditorState) closeAdd(focus bool) {
	if s == nil || !s.addOpen.Peek() {
		return
	}
	s.addOpen.Set(false)
	s.addQuery.Set("")
	s.addCursor.Set(0)
	if focus && s.ctx != nil && s.area.Valid() {
		area := s.area
		s.ctx.Post(func() {
			if area.Valid() {
				area.Focus()
			}
		})
	}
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
	if s == nil || s.ctx == nil || s.active == nil || s.props.Registry == nil {
		return
	}
	types := s.props.Registry.NodeTypes()
	if len(types) == 0 {
		return
	}
	tk, labels := theme.Of(), s.props.Labels
	commands := addCommands(types)
	// A finger needs a full touch target per row; a mouse keeps the denser
	// list it is used to.
	rowH := float32(InlineHeight)
	if s.coarse {
		rowH = nodeTouchRowHeight
	}
	matches := commandMatches(commands, s.addQuery.Peek(), false)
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
	maxList := max(availH-chrome, 0)
	listH = min(listH, maxList)
	width := min(nodeAddWidth, availW)
	x, y := s.addOrigin(width, chrome+listH)

	panel := ui.Box().Key(nodeAddPanelKey{}).
		Style(
			style.Position(style.Absolute),
			style.Left(x),
			style.Top(y),
			style.Width(width),
			style.Padding(selectPopupPadding),
			style.Gap(popoverGap),
			style.Dynamic(func() style.Attr {
				tk := theme.Of()
				return style.Of(
					style.Background(tk.SurfaceRaised),
					style.BorderWidth(1),
					style.BorderColor(tk.BorderHairline),
					style.Radius(tk.RadiusLG),
					style.TextColor(tk.TextPrimary),
				)
			}),
		).
		Style(overlayEnter(0, -MotionOverlayY))
	tk.Elevate(panel, theme.ElevationOverlay)
	if labels.AddTitle != "" {
		panel.Label(labels.AddTitle)
	}
	panel.Children(func() {
		if labels.AddTitle != "" {
			ui.Text(labels.AddTitle).Style(style.FontSize(MetaSize), style.FixedLineHeight(MetaLine), style.FontWeight(style.Weight(
				fontWeightMedium)), style.TextColor(func() style.Color { return theme.Of().TextTertiary }), style.SingleLine(true))
		}
		in := ui.TextInput(s.addQuery).Placeholder(labels.AddPlaceholder)
		if s.coarse {
			in.Style(style.Height(rowH))
		}
		in.AutoFocus()
		in.OnTextKey(func(k ui.TextKey) bool {
			// The field may hold text ahead of the bound query, so match the
			// keys against the text as it comes.
			found := commandMatches(commands, k.Text(), false)
			cursor := s.addCursor.Peek()
			switch k.Key {
			case ui.KeyDown:
				s.addCursor.Set(clampMatch(cursor+1, len(found)))
			case ui.KeyUp:
				s.addCursor.Set(clampMatch(cursor-1, len(found)))
			case ui.KeyHome:
				s.addCursor.Set(0)
			case ui.KeyEnd:
				s.addCursor.Set(max(len(found)-1, 0))
			case ui.KeyEnter:
				if len(found) > 0 {
					s.chooseAdd(types[found[clampMatch(cursor, len(found))]].ID)
				}
			case ui.KeyEscape:
				s.closeAdd(true)
			default:
				return false
			}
			return true
		})
		Divider()
		s.addList(tk, types, commands, labels.AddEmpty, rowH, maxList)
	})
}

// nodeAddMatch is one palette row: the type it adds, its place in the filtered
// list and that list's length, which clamps the chosen row.
type nodeAddMatch struct {
	index int
	pos   int
	count int
	query string
}

func nodeAddMatchesEqual(a, b []nodeAddMatch) bool { return slices.Equal(a, b) }

// addList draws the matching rows and wires a click to the same insertion path
// Enter takes.
func (s *NodeEditorState) addList(
	tk *theme.Tokens, types []*graph.NodeType, commands []Command,
	emptyText string, rowH, maxH float32,
) {
	matches := ui.NewMemoFunc(func() []nodeAddMatch {
		query := s.addQuery.Get()
		found := commandMatches(commands, query, false)
		out := make([]nodeAddMatch, len(found))
		for i, idx := range found {
			out[i] = nodeAddMatch{index: idx, pos: i, count: len(found), query: query}
		}
		return out
	}, nodeAddMatchesEqual)
	ui.Show(func() bool { return len(matches.Get()) == 0 }, func() {
		if emptyText == "" {
			return
		}
		ui.Row().Style(style.Height(commandPaletteEmptyHeight), style.Width(style.Fill), style.Justify(style.Center), style.Align(style.Center)).Children(func() {
			ui.Text(emptyText).Style(style.FontSize(MetaSize), style.FixedLineHeight(MetaLine), style.TextColor(func() style.Color { return theme.Of().TextTertiary }))
		})
	})
	ui.Show(func() bool { return len(matches.Get()) > 0 }, func() {
		scroll := ui.ScrollView().Style(style.Height(func() style.Length {
			h := min(float32(len(matches.Get()))*rowH, nodeAddMaxHeight, maxH)
			return style.Px(h)
		}), style.Width(style.Fill))
		scroll.Children(func() {
			ui.Column().Style(style.Width(style.Fill)).Role(ui.RoleListBox).Label(s.props.Labels.AddTitle).Children(func() {
				ui.For(matches, func(m nodeAddMatch) string {
					return string(types[m.index].ID) + "\x00" + m.query
				}, func(m nodeAddMatch) {
					s.addRow(tk, types[m.index], commands[m.index], m, rowH)
				})
			})
		})
	})
}

// addRow draws one node type. The name is highlighted by the query, and the
// category, or the ID when it has none, reads as the secondary text.
func (s *NodeEditorState) addRow(
	tk *theme.Tokens, t *graph.NodeType, cmd Command,
	m nodeAddMatch, rowH float32,
) {
	chosen := func() bool { return clampMatch(s.addCursor.Get(), m.count) == m.pos }
	row := ui.ButtonBase().Key(nodeAddRowKey(t.ID)).Label(cmd.Label).
		Style(
			style.Height(rowH),
			style.Width(style.Fill),
			style.Padding(0, SelectItemPadX),
			style.Align(style.Center),
			style.Gap(selectGap),
			style.Dynamic(func() style.Attr {
				tk := theme.Of()
				attrs := []style.Attr{style.Radius(tk.RadiusSM)}
				if chosen() {
					attrs = append(attrs, style.Background(tk.FillStrong))
				} else {
					attrs = append(attrs, style.Hover(style.Background(tk.FillSubtle)))
				}
				return style.Of(attrs...)
			}),
			RowTransition,
		).
		Role(ui.RoleOption).
		Checked(chosen)
	ui.Effect(func() {
		if chosen() {
			row.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	})
	row.Children(func() {
		commandLabel(tk, cmd, m.query, false, tk.TextPrimary)
		meta := t.Category
		if meta == "" && string(t.ID) != cmd.Label {
			meta = string(t.ID)
		}
		if meta != "" && meta != cmd.Label {
			ui.Text(meta).Style(style.FontSize(MetaSize), style.FixedLineHeight(MetaLine), style.TextColor(func() style.Color { return theme.Of().TextTertiary }), style.SingleLine(true))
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
