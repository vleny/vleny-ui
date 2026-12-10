package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A password field edits its value but never paints it: the text is masked,
// while the caller's signal holds what was typed.
func TestPasswordFieldMasksItsText(t *testing.T) {
	value := ui.NewSignal("")
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			Input(value, InputProps{Password: true}).Label("Pass")
		})
	}, 300, 120)
	tr.Frame()
	if err := tr.Focus("Pass"); err != nil {
		t.Fatal(err)
	}
	tr.Type("secret")
	tr.Frame()
	if got := value.Get(); got != "secret" {
		t.Fatalf("the password field holds %q, want secret", got)
	}
	if tr.HasText("secret") {
		t.Error("the password field painted what it holds")
	}
}

// A hyperlink is a button in the link look: a click runs its handler.
func TestHyperlinkRunsOnClick(t *testing.T) {
	clicks := 0
	tr := ui.NewTester(func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			Button("Link", ButtonProps{Variant: Link}).OnClick(func() { clicks++ })
		})
	}, 300, 120)
	tr.Frame()
	if err := tr.Click("Link"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if clicks != 1 {
		t.Errorf("the hyperlink ran its handler %d times, want 1", clicks)
	}
}

// A drop-down button opens its menu and reports the item chosen.
func TestDropDownButtonChoosesAnItem(t *testing.T) {
	picked := -1
	tr := ui.NewTester(func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			MenuButton("Menu", []MenuItemProps{{Label: "One"}, {Label: "Two"}}, func(i int) { picked = i })
		})
	}, 300, 220)
	tr.Frame()
	if err := tr.Click("Menu"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if !tr.HasText("Two") {
		t.Fatal("the menu did not open")
	}
	if err := tr.Click("Two"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if picked != 1 {
		t.Errorf("the drop-down reported %d, want 1", picked)
	}
}

// A dialog's primary action commits and closes it; Escape closes it without
// the action.
func TestDialogActionsAndEscape(t *testing.T) {
	open := ui.NewSignal(true)
	committed := 0
	tr := ui.NewTester(func() {
		Dialog(open, DialogProps{
			Title:   "Title",
			Primary: DialogButton{Label: "OK", OnClick: func() { committed++ }},
			Close:   DialogButton{Label: "Cancel"},
		}, func() { ui.Text("Body") })
	}, 400, 300)
	tr.Frame()
	if !tr.HasText("Body") {
		t.Fatal("the dialog did not open")
	}
	if err := tr.Click("OK"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if committed != 1 {
		t.Errorf("the primary action ran %d times, want 1", committed)
	}
	if open.Get() {
		t.Error("the dialog stayed open after its primary action")
	}
	open.Set(true)
	tr.Frame()
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if open.Get() {
		t.Error("Escape did not close the dialog")
	}
	if committed != 1 {
		t.Errorf("Escape ran the primary action: %d calls", committed)
	}
}
