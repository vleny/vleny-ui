package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckboxOption is one choice of a CheckboxGroup.
type CheckboxOption[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
}

// CheckboxGroupProps is a check box group's look. The zero value is an
// unnamed, vertical group. Label names the group for assistive technology
// only; it is not drawn, so a visible title stays with the caller.
type CheckboxGroupProps struct {
	Label      string
	Horizontal bool
}

// CheckboxGroup is a set of independent choices over selected. Each box is
// its own stop of Tab, as a check box is, unlike RadioGroup's one stop; MyGo
// owns the box, Space, the focus and the accessible group. The caller owns the
// selected values; a value that is not among options is simply not drawn.
// An empty options list draws an empty group.
//
// The group composes a plain role group rather than MyGo's CheckboxGroup,
// whose heading is a select-all box; a caller that wants select-all can draw
// that box with CheckboxStateBase over the same set.
func CheckboxGroup[T comparable](selected *ui.Set[T], options []CheckboxOption[T], p CheckboxGroupProps) ui.Element {
	if len(options) > 0 && selected == nil {
		panic("vlenyui: CheckboxGroup: nil selected")
	}
	g := applyGroupLook(ui.Column().Style(s.NoShrink(true)).Role(ui.RoleGroup), p.Label, p.Horizontal)
	g.Children(func() {
		if selected == nil {
			return
		}
		for i, opt := range options {
			row := checkboxGroupRow(selected, opt, i)
			row.Disabled(opt.Disabled)
		}
	})
	return g
}

// checkboxGroupRow builds one choice. Each box gets its own bool, which the
// base writes as the user toggles it; a watch follows the set so a change made
// outside the group moves the box back, and OnChange writes the box's state
// back into the set. Keying the box by place keeps the focus and animation
// state on its option as the list grows and shrinks, as RadioGroup does.
func checkboxGroupRow[T comparable](selected *ui.Set[T], opt CheckboxOption[T], key int) ui.Element {
	on := ui.NewSignal(selected.PeekHas(opt.Value))
	// The set may change outside the group: follow its answer for this one
	// value into the box's own signal. Watch's apply may write a signal; an
	// Effect may not.
	ui.Watch(func() bool { return selected.Has(opt.Value) }, func(checked, _ bool) {
		on.Set(checked)
	})
	row := styleCheckboxRow(ui.CheckboxBase(on).Key(key), on, opt.Label)
	row.OnChange(func() {
		selected.Set(opt.Value, on.Peek())
	})
	return row
}
