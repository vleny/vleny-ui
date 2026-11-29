package vlenyui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

func TestInputLook(t *testing.T) {
	tk := theme.Dark()
	tests := []struct {
		name                string
		readOnly            bool
		bg, fg, placeholder ui.Color
	}{
		{
			"editable",
			false,
			tk.BgContainer, tk.Text, tk.TextPlaceholder,
		},
		{
			"read only",
			true,
			tk.BgContainerSecondary, tk.TextSecondary, tk.TextPlaceholder,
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
	if m.radius != tk.BorderRadiusSM {
		t.Fatalf("input radius = %v, want the BorderRadiusSM token %v", m.radius, tk.BorderRadiusSM)
	}
}

func TestInputNilValue(t *testing.T) {
	// Input checks value before it reads c, so the nil context never matters.
	msg, panicked := recoverMessage(func() { Input(nil, nil, InputProps{}) })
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
	if tr.Duration != MotionFast {
		t.Errorf("duration = %v, want %v", tr.Duration, MotionFast)
	}
	if tr.Ease == nil {
		t.Error("ease is nil, want the standard curve")
	}
	if !tr.Colors {
		t.Error("Colors is off: the border would snap")
	}
	if tr.Position || tr.Size || tr.Shadows {
		t.Errorf("Position %v, Size %v, Shadows %v; want colors only",
			tr.Position, tr.Size, tr.Shadows)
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
