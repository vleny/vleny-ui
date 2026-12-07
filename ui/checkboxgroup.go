package vlenyui

import (
	"slices"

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

// checkboxGroupState is one option's bool as its base edits it, and the value
// the caller's slice showed when the row last drew. Keeping both apart lets a
// click this frame reach the slice, while a slice changed from outside the
// group still moves the box.
type checkboxGroupState struct {
	on, shown bool
}

// CheckboxGroup is a set of independent choices over *selected. Each box is
// its own stop of Tab, as a check box is, unlike RadioGroup's one stop; MyGo
// owns the box, Space, the focus and the accessible group. The caller owns the
// selected values; a value that is not among options is simply not drawn.
// An empty options list draws an empty group.
//
// The group composes a plain role group rather than MyGo's CheckboxGroup,
// whose heading is a select-all box; a caller that wants select-all can draw
// that box with CheckboxStateBase over the same slice.
func CheckboxGroup[T comparable](selected *[]T, options []CheckboxOption[T], p CheckboxGroupProps) ui.Element {
	if len(options) > 0 && selected == nil {
		panic("vlenyui: CheckboxGroup needs a non-nil selected pointer")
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

// checkboxGroupRow builds one choice. The bool the base writes lives on a
// zero-size box ahead of the row, since MyGo needs the pointer before the row
// exists. Keying both by place keeps the state on its option as the list
// grows and shrinks, as RadioGroup does.
func checkboxGroupRow[T comparable](selected *[]T, opt CheckboxOption[T], key int) ui.Element {
	on := slices.Contains(*selected, opt.Value)
	st := detachedState(checkboxGroupStateKey(key), func() checkboxGroupState {
		return checkboxGroupState{on: on, shown: on}
	})
	// A slice changed outside the group moves the box; the base's input has
	// already run, so its own click is not undone here.
	if st.shown != on {
		st.on, st.shown = on, on
	}
	// TODO(mygo 1.0): ui.CheckboxBase takes a signal in 1.0, not a pointer: keep st.on in a *ui.Signal and pass it
	row := styleCheckboxRow(ui.CheckboxBase(&st.on).Key(key), &st.on, opt.Label)
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	if row.Changed() {
		st.shown = st.on
		if st.on {
			if !slices.Contains(*selected, opt.Value) {
				*selected = append(*selected, opt.Value)
			}
		} else {
			*selected = slices.DeleteFunc(*selected, func(v T) bool {
				return v == opt.Value
			})
		}
	}
	return row
}

// checkboxGroupStateKey names an option's state box, apart from the row's own
// key, so the two siblings never share a key.
type checkboxGroupStateKey int
