package uikit

import (
	"testing"

	"github.com/vleny/vleny-ui/theme"
)

// A toast's Type selects the message tone and icon it shares with the message
// bar, so one severity reads the same in both places. An unknown or empty
// type falls back to information rather than drawing nothing.
func TestToastKindAndTone(t *testing.T) {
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
		tone, want := toastTone(&tk, tc.typ), MessageToneOf(&tk, tc.kind)
		if tone != want {
			t.Errorf("type %q tone %+v, want %+v", tc.typ, tone, want)
		}
		if tone.icon != Icon(tc.iconName) {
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

// Every toast takes the same frame; the corner comes from the token ladder,
// and the width stays capped so a long description wraps.
func TestToastMetrics(t *testing.T) {
	tk := theme.Dark()
	m := toastMetricsOf(&tk)
	if m.radius != tk.BorderRadiusLG {
		t.Errorf("radius %v, want %v", m.radius, tk.BorderRadiusLG)
	}
	if m.maxWidth != ToastMaxWidth || m.maxWidth <= 0 {
		t.Errorf("max width %v, want %v", m.maxWidth, ToastMaxWidth)
	}
	if m.viewportPadding != ToastViewportPadding || m.viewportGap != ToastViewportGap {
		t.Errorf("viewport %v/%v, want %v/%v",
			m.viewportPadding, m.viewportGap, ToastViewportPadding, ToastViewportGap)
	}
	if m.gap != ToastGap || m.textGap != ToastTextGap {
		t.Errorf("gaps %v/%v, want %v/%v", m.gap, m.textGap, ToastGap, ToastTextGap)
	}
	if m.padY != ToastPaddingY || m.padX != ToastPaddingX || m.iconSize != ToastIconSize {
		t.Errorf("padding/icon %v/%v/%v, want %v/%v/%v",
			m.padY, m.padX, m.iconSize, ToastPaddingY, ToastPaddingX, ToastIconSize)
	}
}
