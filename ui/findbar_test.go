package vlenyui

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// findBarView shows the kit's find bar over a text, with Cmd+F opening it and
// returning to its field.
func findBarView(open *ui.Signal[bool], query *ui.Signal[string], current *ui.Signal[int], text string) (*ui.Tester, *ui.FindBarElement) {
	var bar *ui.FindBarElement
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Grow(1)).Children(func() {
			bar = FindBar(open, query, func() int {
				if q := query.Get(); q != "" {
					return strings.Count(text, q)
				}
				return 0
			}, current)
			ui.Shortcut(ui.Cmd, ui.KeyF, func() {
				open.Set(true)
				bar.Focus()
			})
			ui.Text(text)
		})
	}, 600, 300)
	return tt, bar
}

// The bar opens on the shortcut with its field focused, follows the query's
// match count and the current match, and closes on Escape and Done.
func TestFindBarOpensCountsAndCloses(t *testing.T) {
	open, query, current := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal(0)
	tt, _ := findBarView(open, query, current, "the cat sat on the mat with the hat")
	tt.Frame()

	if tt.HasText("1 of 3") {
		t.Fatalf("the closed bar shows its count: %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyF)
	if !open.Peek() {
		t.Fatal("Cmd+F did not open the bar")
	}
	info, ok := tt.AccessByRole(ui.RoleTextField, "Find")
	if !ok || !info.Focused {
		t.Fatalf("the find field is not focused: %+v, ok %v", info, ok)
	}
	tt.Type("the")
	if !tt.HasText("1 of 3") {
		t.Fatalf("typed: %q, want 1 of 3", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if current.Peek() != 1 || !tt.HasText("2 of 3") {
		t.Fatalf("Enter: current %d, texts %q", current.Peek(), tt.Texts())
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	if current.Peek() != 0 {
		t.Fatalf("Shift+Enter: current %d, want 0", current.Peek())
	}
	tt.Click("Next")
	if current.Peek() != 1 {
		t.Fatalf("Next: current %d, want 1", current.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape left the bar open")
	}
	if tt.HasText("1 of 3") {
		t.Errorf("the closed bar still shows its count: %q", tt.Texts())
	}

	// Opening again focuses the field with the last query selected.
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("x")
	if query.Peek() != "x" {
		t.Errorf("typed over the last query: %q", query.Peek())
	}
	if !tt.HasText("No matches") {
		t.Errorf("no matches: %q", tt.Texts())
	}
	tt.Click("Done")
	if open.Peek() {
		t.Error("Done left the bar open")
	}
}

// Calling Focus beside opening the bar returns to the field with its query
// selected, and Focus while closed does nothing.
func TestFindBarFocusAgain(t *testing.T) {
	open, query, current := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal(0)
	text := ui.NewSignal("")
	var focusText func()
	var bar *ui.FindBarElement
	tt := ui.NewTester(func() {
		ui.Shortcut(ui.Cmd, ui.KeyF, func() {
			open.Set(true)
			bar.Focus()
		})
		ui.Column().Children(func() {
			bar = FindBar(open, query, func() int { return 0 }, current)
			in := ui.TextInput(text).Label("Text")
			focusText = func() { in.Focus() }
		})
	}, 600, 300)
	tt.Frame()
	bar.Focus() // closed: no field to focus, and nothing panics
	tt.Frame()

	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("a")
	focusText()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	tt.Type("b")
	if query.Peek() != "b" || text.Peek() != "" {
		t.Fatalf("Cmd+F from the document: query %q, text %q", query.Peek(), text.Peek())
	}
}

// A nil signal or matches function is a programming error.
func TestFindBarNilPanics(t *testing.T) {
	ok := ui.NewSignal(false)
	q := ui.NewSignal("")
	c := ui.NewSignal(0)
	m := func() int { return 0 }
	cases := map[string]func(){
		"open":    func() { FindBar(nil, q, m, c) },
		"query":   func() { FindBar(ok, nil, m, c) },
		"matches": func() { FindBar(ok, q, nil, c) },
		"current": func() { FindBar(ok, q, m, nil) },
	}
	for name, fn := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("a nil argument did not panic")
				}
			}()
			tt := ui.NewTester(func() { fn() }, 300, 200)
			tt.Frame()
		})
	}
}
