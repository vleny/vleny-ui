package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// A toast's Type selects the message kind, and so the icon, it shares with the
// message bar. An unknown or empty type falls back to information rather than
// drawing nothing.
func TestToastTypeMapping(t *testing.T) {
	tk := theme.Dark()
	cases := []struct {
		typ      string
		kind     MessageKind
		iconName string
	}{
		{"success", MessageSuccess, "circle-check"},
		{"error", MessageError, "circle-alert"},
		{"warning", MessageWarning, "triangle-alert"},
		{"info", MessageInfo, "info"},
		{"", MessageInfo, "info"},
		{"nonsense", MessageInfo, "info"},
	}
	for _, tc := range cases {
		if got := toastKind(tc.typ); got != tc.kind {
			t.Errorf("type %q chose kind %v, want %v", tc.typ, got, tc.kind)
			continue
		}
		if got := toastTone(&tk, tc.typ).icon; got != Icon(tc.iconName) {
			t.Errorf("type %q icon is not %q", tc.typ, tc.iconName)
		}
	}
}

// The close button draws the embedded "x". Touching it here catches a missing
// file at test time rather than at the first toast.
func TestToastCloseIcon(t *testing.T) {
	if Icon("x") == nil {
		t.Fatal("the x icon is missing from icons/")
	}
}

// The close button appears only when the caller names it, and takes that name.
// An empty label leaves no unnamed button in the toast.
func TestToastCloseButton(t *testing.T) {
	const label = "Dismiss"
	cases := []struct {
		name       string
		closeLabel string
		want       bool
	}{
		{"unnamed", "", false},
		{"named", label, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			added := false
			tr := ui.NewTester(func(c *ui.Context) {
				if !added {
					added = true
					c.AddToast(ui.Toast{ID: "toast-test", Title: "Saved", Timeout: -1})
				}
				ToastViewport(c, ToastViewportProps{CloseLabel: tc.closeLabel})
			}, 800, 600)
			tr.Frame()
			info, found := tr.AccessByRole(ui.RoleButton, tc.closeLabel)
			if found != tc.want {
				t.Fatalf("close button found %v, want %v", found, tc.want)
			}
			if tc.want && info.Name != label {
				t.Errorf("close button name %q, want %q", info.Name, label)
			}
		})
	}
}
