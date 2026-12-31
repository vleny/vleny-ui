package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A drop target takes files dropped on it, reports the drag over state as
// files come and leave, and returns the target itself so the caller styles it.
func TestFileDropTargetTakesFiles(t *testing.T) {
	var got []string
	var overs []bool
	tt := ui.NewTester(func() {
		target := ui.Box().Style(s.Width(200), s.Height(120), s.Background(s.RGB(40, 44, 52)))
		FileDropTarget(target, FileDropProps{
			OnDrop:     func(files []string) { got = append(got, files...) },
			OnDragOver: func(over bool) { overs = append(overs, over) },
		})
	}, 300, 200)
	tt.Frame()

	at := ui.Point{X: 100, Y: 60}
	if !tt.DragFiles(at) {
		t.Fatal("the target does not take files dragged over it")
	}
	if len(overs) == 0 || !overs[len(overs)-1] {
		t.Fatalf("drag over = %v, want true", overs)
	}
	if !tt.DropFiles(at, "a.txt", "b.png") {
		t.Fatal("the target does not take the drop")
	}
	if len(got) != 2 || got[0] != "a.txt" || got[1] != "b.png" {
		t.Fatalf("dropped files = %v, want [a.txt b.png]", got)
	}
	if len(overs) == 0 || overs[len(overs)-1] {
		t.Errorf("drag over after the drop = %v, want false", overs)
	}
}

// A passive hover observer reports a file drag over a descendant without
// taking it, and a target with no OnDrop does not take files.
func TestFileDropHoverObservesWithoutTaking(t *testing.T) {
	var overs []bool
	tt := ui.NewTester(func() {
		box := ui.Box().Style(s.Width(200), s.Height(120))
		FileDropHover(box, func(over bool) { overs = append(overs, over) })
		box.Children(func() {
			ui.Text("Drop zone").Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}, 300, 200)
	tt.Frame()

	at := ui.Point{X: 100, Y: 60}
	if tt.DragFiles(at) {
		t.Fatal("a hover observer took the files")
	}
	if len(overs) == 0 || !overs[len(overs)-1] {
		t.Fatalf("hover = %v, want true", overs)
	}
	tt.DragFilesOut()
	if len(overs) == 0 || overs[len(overs)-1] {
		t.Errorf("hover after leaving = %v, want false", overs)
	}
}

// A nil or invalid target is a programming error.
func TestFileDropInvalidTargetPanics(t *testing.T) {
	for name, fn := range map[string]func(){
		"FileDropTarget": func() { FileDropTarget(ui.Element{}, FileDropProps{OnDrop: func([]string) {}}) },
		"FileDropHover":  func() { FileDropHover(ui.Element{}, func(bool) {}) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("an invalid target did not panic")
				}
			}()
			fn()
		})
	}
}
