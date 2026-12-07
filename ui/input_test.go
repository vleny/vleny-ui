package vlenyui

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

func TestInputLook(t *testing.T) {
	tk := theme.Dark()
	tests := []struct {
		name                string
		readOnly            bool
		bg, fg, placeholder s.Color
	}{
		{
			"editable",
			false,
			tk.SurfaceInput, tk.TextPrimary, tk.TextPlaceholder,
		},
		{
			"read only",
			true,
			tk.Surface, tk.TextSecondary, tk.TextPlaceholder,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bg, fg, placeholder := inputLook(&tk, tt.readOnly)
			if bg != tt.bg || fg != tt.fg || placeholder != tt.placeholder {
				t.Fatalf("inputLook(%v) = (%v, %v, %v), want (%v, %v, %v)",
					tt.readOnly, bg, fg, placeholder, tt.bg, tt.fg, tt.placeholder)
			}
		})
	}
}

func TestInputMetrics(t *testing.T) {
	tk := theme.Dark()
	m := inputMetrics(&tk)
	if m.height != InlineHeight {
		t.Fatalf("input height = %v, want the InlineHeight token %v", m.height, InlineHeight)
	}
	if m.radius != tk.RadiusSM {
		t.Fatalf("input radius = %v, want the BorderRadiusSM token %v", m.radius, tk.RadiusSM)
	}
}

func TestInputNilValue(t *testing.T) {
	// Input checks value before it reads c, so the nil context never matters.
	msg, panicked := recoverMessage(func() { Input(nil, InputProps{}) })
	if !panicked {
		t.Fatal("Input with a nil value did not panic")
	}
	if !strings.Contains(msg, "Input") || !strings.Contains(msg, "nil value") {
		t.Fatalf("panic message = %q, want it to name Input and the nil value", msg)
	}
}

// A control's border and fill fade between states on the button's tempo and
// curve, and only colors move: a field must not animate its bounds as it
// focuses.
func TestControlTransition(t *testing.T) {
	tr := controlTransition
	if tr.Animation.Duration != MotionFast {
		t.Errorf("duration = %v, want %v", tr.Animation.Duration, MotionFast)
	}
	if tr.Animation.Ease == nil {
		t.Error("ease is nil, want the standard curve")
	}
	if !tr.Colors {
		t.Error("Colors is off: the border would snap")
	}
	if tr.Position || tr.Size || tr.Shadow {
		t.Errorf("Position %v, Size %v, Shadow %v; want colors only",
			tr.Position, tr.Size, tr.Shadow)
	}
}

// Password marks the field as a password to assistive technology and keeps the
// text out of its accessible value; typing still writes value. Without the flag
// the input reports itself as plain and shows its text.
func TestInputPasswordHidesText(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		Input(value, InputProps{Password: true}).Label("Password")
	}, 320, 240)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleTextField, "Password")
	if !ok {
		t.Fatal("the input is not named Password")
	}
	if !info.Password {
		t.Error("the accessible info does not report a password field")
	}

	tt.Key(0, ui.KeyTab)
	tt.Type("s3cret")
	tt.Frame()
	if got := value.Get(); got != "s3cret" {
		t.Errorf("typed value = %q, want s3cret", got)
	}
	if info, ok := tt.AccessByRole(ui.RoleTextField, "Password"); !ok || info.Value != "" {
		t.Errorf("password field accessible value = %q, want it empty", info.Value)
	}

	plain := ui.NewSignal("")
	pt := ui.NewTester(func() {
		Input(plain, InputProps{}).Label("Name")
	}, 320, 240)
	pt.Frame()
	if info, ok := pt.AccessByRole(ui.RoleTextField, "Name"); !ok || info.Password {
		t.Error("a plain input reports itself as a password field")
	}
}

// TextAreaProps is InputProps, so Password reaches a text area too, but MyGo
// hides text only in a single-line input: the area stays a plain multi-line
// field.
func TestTextAreaPasswordDoesNothing(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		TextArea(value, TextAreaProps{Password: true}).Label("Notes")
	}, 320, 240)
	tt.Frame()

	info, ok := tt.AccessNamed("Notes")
	if !ok {
		t.Fatal("the text area is not named Notes")
	}
	if info.Password {
		t.Error("a text area with Password reports itself as a password field")
	}
	if !info.Multiline {
		t.Error("the text area does not report that it takes several lines")
	}
}

// recoverMessage runs fn and returns the recovered panic message, reporting
// whether it panicked.
func recoverMessage(fn func()) (msg string, panicked bool) {
	defer func() {
		if r := recover(); r != nil {
			panicked = true
			msg, _ = r.(string)
		}
	}()
	fn()
	return
}
