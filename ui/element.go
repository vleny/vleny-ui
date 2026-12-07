package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// live reports whether e belongs to the pass the window is painting. A Draw or
// DrawOver callback asks e about its focus, hover and lay-out only while live:
// MyGo replays a leaving element's callbacks from the pass that built it, where
// e is expired, and reading it there panics in a development build (L-030).
// The copy only fades out, so it draws without the state.
func live(e ui.Element) bool { return e.Valid() }

// withWidth gives e width when it is positive; a zero width leaves the
// element to its parent's layout, the kit's zero-value contract.
func withWidth(e ui.Element, width float32) ui.Element {
	if width > 0 {
		return e.Style(s.Width(width))
	}
	return e
}

// withLabel names e when label is not empty; an empty label leaves the
// element's own name, or none.
func withLabel(e ui.Element, label string) ui.Element {
	if label != "" {
		return e.Label(label)
	}
	return e
}

// detachedState returns the state of a control that MyGo needs before the
// control exists, as a menu button's open state or a color field's picker. A
// signal lives as long as the component that makes it, so the state is made in
// place.
//
// The state need not be comparable: a picker holds a slice of recent colors.
// The signal therefore wakes its readers on every Set, as ui.NewSignalFunc
// with no equality does; new code with a comparable value can use
// ui.NewSignal directly to skip a Set of an equal value.
func detachedState[T any](init func() T) *ui.Signal[T] {
	return ui.NewSignalFunc(init(), nil)
}

// listReader returns a function reading a ListValue. A slice is returned as
// it is; a function, signal, memo or async list is followed, so a reader that
// takes part in a binding runs again as the list changes.
func listReader[T any, V ui.ListValue[T]](v V) func() []T {
	switch x := any(v).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	case *ui.Signal[[]T]:
		return x.Get
	case *ui.Memo[[]T]:
		return x.Get
	default:
		if a, ok := any(v).(*ui.Async[[]T]); ok {
			return a.Get
		}
	}
	return func() []T { return nil }
}

// optionKey identifies a popup row by its text and its occurrence among the
// rows showing that text. Two equal options are separate rows, so the text
// alone cannot key them.
type optionKey struct {
	text string
	nth  int
}

// listRow pairs an item of a ListValue with its key.
type listRow[T any] struct {
	item T
	key  optionKey
}

// listRows turns a ListValue into popup rows keyed by text and occurrence,
// following the list as it changes. text gives the row text that names the
// item and keys it; the caller's options are read as given, not deduplicated.
func listRows[T any, V ui.ListValue[T]](items V, text func(T) string) func() []listRow[T] {
	read := listReader[T](items)
	return func() []listRow[T] {
		list := read()
		seen := make(map[string]int, len(list))
		rows := make([]listRow[T], len(list))
		for i, item := range list {
			t := text(item)
			n := seen[t]
			seen[t] = n + 1
			rows[i] = listRow[T]{item: item, key: optionKey{text: t, nth: n}}
		}
		return rows
	}
}
