package vlenyui

import (
	"github.com/egoist/mygo/ui"
)

// FileDropProps is what a file drop target reports. Every callback is
// optional: a nil one is not wired, so the target takes no drags and reports
// nothing for it.
type FileDropProps struct {
	// OnDrop runs with the paths of files dropped from another app on the
	// target. A nil OnDrop leaves the target taking no files.
	OnDrop func(files []string)
	// OnDragOver runs with true as files dragged from another app come over
	// the target, which takes them, and with false as they leave it or are
	// dropped. It runs only while OnDrop is set.
	OnDragOver func(over bool)
	// OnDragMove runs with where, in the window, files dragged from another
	// app are as they come over the target and move over it. It runs only
	// while OnDrop is set.
	OnDragMove func(at ui.Point)
}

// FileDropTarget makes target take files dragged from another app, such as
// Finder or Explorer: MyGo owns the drag, the drop and the hit testing, and
// the kit only wires the callbacks. It returns target so the caller keeps
// styling it.
//
// A nil target, an invalid element, is a programming error and panics.
func FileDropTarget(target ui.Element, p FileDropProps) ui.Element {
	if !target.Valid() {
		panic("vlenyui: FileDropTarget: invalid target")
	}
	if p.OnDrop != nil {
		target.OnFileDrop(p.OnDrop)
	}
	if p.OnDragOver != nil {
		target.OnFileDragOver(p.OnDragOver)
	}
	if p.OnDragMove != nil {
		target.OnFileDragMove(p.OnDragMove)
	}
	return target
}

// FileDropHover lets target observe a native drag that offers files without
// taking it, negotiating copy or move, or reading file data: fn runs with
// true while the drag is over target or a descendant, and with false when it
// leaves, the target is disabled or covered, or after a drop is delivered.
// It returns target so the caller keeps styling it.
//
// A nil fn removes the observer. A nil target, an invalid element, is a
// programming error and panics.
func FileDropHover(target ui.Element, fn func(over bool)) ui.Element {
	if !target.Valid() {
		panic("vlenyui: FileDropHover: invalid target")
	}
	return target.OnFileDragHover(fn)
}
