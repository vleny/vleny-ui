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

// CheckboxGroup is a set of independent choices over selected. Each box is
// its own stop of Tab, as a check box is, unlike RadioGroup's one stop; MyGo
// owns the box, Space, the focus and the accessible group. The caller owns the
// selected values; a value that is not among options is simply not drawn.
// An empty options list draws an empty group.
//
// The group composes a plain role group rather than MyGo's CheckboxGroup,
// whose heading is a select-all box; a caller that wants select-all can draw
// that box with CheckboxStateBase over the same slice.
func CheckboxGroup[T comparable](selected *ui.Signal[[]T], options []CheckboxOption[T], p CheckboxGroupProps) ui.Element {
	if len(options) > 0 && selected == nil {
		panic("vlenyui: CheckboxGroup needs a non-nil selected signal")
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
// base writes as the user toggles it; the slice follows through OnChange, and
// a slice changed outside the group moves the box back. Keying the box by
// place keeps the focus and animation state on its option as the list grows
// and shrinks, as RadioGroup does.
func checkboxGroupRow[T comparable](selected *ui.Signal[[]T], opt CheckboxOption[T], key int) ui.Element {
	on := ui.NewSignal(slices.Contains(selected.Peek(), opt.Value))
	// A slice changed outside the group moves the box; the base's own write
	// to on has already run by the time OnChange updates the slice, so its
	// click is not undone here.
	ui.WatchFunc(func() []T { return selected.Get() }, func(values, _ []T) {
		on.Set(slices.Contains(values, opt.Value))
	}, slices.Equal)
	row := styleCheckboxRow(ui.CheckboxBase(on).Key(key), on, opt.Label)
	row.OnChange(func() {
		selected.Update(func(values []T) []T {
			if on.Peek() {
				if slices.Contains(values, opt.Value) {
					return values
				}
				return append(slices.Clone(values), opt.Value)
			}
			return slices.DeleteFunc(slices.Clone(values), func(v T) bool {
				return v == opt.Value
			})
		})
	})
	return row
}
