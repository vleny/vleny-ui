package vlenyui

import (
	"strings"
	"testing"

	"github.com/vleny/vleny-ui/theme"
)

func TestTextAreaMetrics(t *testing.T) {
	tk := theme.Dark()
	m := textAreaMetrics(&tk)
	if m.minHeight < InlineHeight {
		t.Fatalf("text area min height = %v, shorter than an inline control (%v)", m.minHeight, InlineHeight)
	}
	if m.radius != tk.BorderRadiusSM {
		t.Fatalf("text area radius = %v, want the BorderRadiusSM token %v", m.radius, tk.BorderRadiusSM)
	}
}

func TestTextAreaNilValue(t *testing.T) {
	// TextArea checks value before it reads c, so the nil context never matters.
	msg, panicked := recoverMessage(func() { TextArea(nil, nil, TextAreaProps{}) })
	if !panicked {
		t.Fatal("TextArea with a nil value did not panic")
	}
	if !strings.Contains(msg, "TextArea") || !strings.Contains(msg, "nil value") {
		t.Fatalf("panic message = %q, want it to name TextArea and the nil value", msg)
	}
}
