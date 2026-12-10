package vlenyui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	"github.com/vleny/vleny-ui/ui/graph"
)

// openAnnotationEditor starts the inline note editor. It refuses a read-only
// editor, a missing note and an empty frame.
func (s *NodeEditorState) openAnnotationEditor(id graph.AnnotationID) bool {
	if s == nil || !s.props.Behavior.InlineTextEditing || s.props.Behavior.ReadOnly || s.active == nil {
		return false
	}
	a := s.active.Annotation(id)
	if a == nil || a.Rect.Empty() {
		return false
	}
	s.beginEdit(editAnnotation, a.Text, a.Rect)
	s.overlay.editNote = id
	return true
}

// openGroupTitleEditor starts the inline title editor over a group's header.
func (s *NodeEditorState) openGroupTitleEditor(id graph.GroupID) bool {
	if s == nil || !s.props.Behavior.InlineTextEditing || s.props.Behavior.ReadOnly || s.active == nil {
		return false
	}
	gr := s.active.Group(id)
	if gr == nil {
		return false
	}
	r := groupFrame(gr)
	if r.Empty() {
		return false
	}
	h := float64(nodeGroupHeader)
	if gr.Collapsed || h > r.H {
		h = r.H
	}
	s.beginEdit(editGroupTitle, gr.Title, graph.Rect{X: r.X, Y: r.Y, W: r.W, H: h})
	s.overlay.editGroup = id
	return true
}

func (s *NodeEditorState) beginEdit(kind nodeEditorEditKind, text string, rect graph.Rect) {
	s.closeAdd(false)
	s.overlay.editKind = kind
	s.overlay.editNote = 0
	s.overlay.editGroup = 0
	s.overlay.editRect = rect
	s.overlay.editValue.Set(text)
	s.overlay.editOpen.Set(true)
}

// closeEdit dismisses the inline field and, when commit is set, writes the
// text through the same history the canvas uses.
func (s *NodeEditorState) closeEdit(commit bool) {
	if s == nil || !s.overlay.editOpen.Peek() {
		return
	}
	kind, note, group, value := s.overlay.editKind, s.overlay.editNote, s.overlay.editGroup, s.overlay.editValue.Peek()
	s.overlay.editKind = editNone
	s.overlay.editNote = 0
	s.overlay.editGroup = 0
	s.overlay.editOpen.Set(false)
	if commit {
		s.commitEdit(kind, note, group, value)
	}
	if s.ctx != nil && s.area.Valid() {
		area := s.area
		s.ctx.Post(func() {
			if area.Valid() {
				area.Focus()
			}
		})
	}
}

func (s *NodeEditorState) commitEdit(kind nodeEditorEditKind, note graph.AnnotationID, group graph.GroupID, value string) {
	g := s.active
	if g == nil {
		return
	}
	switch kind {
	case editAnnotation:
		a := g.Annotation(note)
		if a == nil {
			return
		}
		before := graph.StateOfAnnotation(a)
		after := before
		after.Text = value
		if before == after {
			return
		}
		cmd := graph.NewSetAnnotationStates(
			map[graph.AnnotationID]graph.AnnotationState{note: before},
			map[graph.AnnotationID]graph.AnnotationState{note: after},
			"", "Edit note",
		)
		if err := s.History.Do(g, cmd); err != nil {
			return
		}
		s.pendingChange(NodeEditorChangeProperty, "Edit note", nil, nil, graph.AnnotationRef(note))
	case editGroupTitle:
		gr := g.Group(group)
		if gr == nil {
			return
		}
		before := graph.StateOfGroup(gr)
		after := before
		after.Title = value
		if before == after {
			return
		}
		cmd := graph.NewSetGroupStates(
			map[graph.GroupID]graph.GroupState{group: before},
			map[graph.GroupID]graph.GroupState{group: after},
			"", "Rename group",
		)
		if err := s.History.Do(g, cmd); err != nil {
			return
		}
		s.pendingChange(NodeEditorChangeGroup, "Rename group", nil, nil, graph.GroupRef(group))
	default:
		return
	}
	s.invalidate()
}

// buildTextEditor places the inline field over the note or group title. It is
// a real sibling of the canvas, so it owns the keyboard and pointer while it
// is open.
func (s *NodeEditorState) buildTextEditor() {
	if s == nil || s.ctx == nil || s.active == nil || !s.overlay.editOpen.Peek() {
		return
	}
	tk := theme.Snapshot()
	base := s.View.WorldRectToScreen(s.overlay.editRect)
	w, h := float32(base.W), float32(base.H)
	switch s.overlay.editKind {
	case editAnnotation:
		w = max(w, 220)
		h = max(h, 88)
	case editGroupTitle:
		w = max(w, 180)
		h = max(h, InlineHeight)
	default:
		return
	}
	availW, availH := float32(s.size.W), float32(s.size.H)
	if availW <= 0 || availH <= 0 {
		availW, availH = 800, 600
	}
	w, h = min(w, availW), min(h, availH)
	x := clampf32(float32(base.X), 0, max(availW-w, 0))
	y := clampf32(float32(base.Y), 0, max(availH-h, 0))

	panel := ui.Column().
		Key(nodeTextEditorKey{}).
		Style(
			style.Position(style.Absolute),
			style.Left(x),
			style.Top(y),
			style.Width(w),
			style.Height(h),
			style.Padding(6),
			style.Dynamic(func() style.Attr {
				tk := theme.Snapshot()
				return style.Of(
					style.Background(tk.SurfaceOverlay),
					style.BorderWidth(1),
					style.BorderColor(tk.Accent),
					style.Radius(tk.RadiusMD),
				)
			}),
		)
	tk.Elevate(panel, theme.ElevationOverlay)
	panel.Children(func() {
		switch s.overlay.editKind {
		case editAnnotation:
			ta := TextArea(s.overlay.editValue, TextAreaProps{})
			ta = ta.Lines(2, 8)
			ta.Style(style.Width(style.Fill), style.Height(style.Fill))
			ta.AutoFocus()
			ta.OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEscape {
					s.closeEdit(false)
					return true
				}
				return false
			})
			ta.OnSubmit(func() { s.closeEdit(true) })
			ta.OnFocusLeave(func() { s.closeEdit(true) })
		case editGroupTitle:
			in := Input(s.overlay.editValue, InputProps{})
			in.Style(style.Width(style.Fill))
			in.AutoFocus()
			in.OnTextKey(func(k ui.TextKey) bool {
				switch k.Key {
				case ui.KeyEscape:
					s.closeEdit(false)
					return true
				case ui.KeyEnter:
					s.closeEdit(true)
					return true
				}
				return false
			})
			in.OnFocusLeave(func() { s.closeEdit(true) })
		}
	})
}

type nodeTextEditorKey struct{}

func clampf32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
