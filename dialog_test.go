package uikit

import (
	"testing"

	"github.com/vleny/vleny-ui/theme"
)

// A dialog that measured no width takes the kit's default tier, and every
// dialog takes the same frame from the tokens.
func TestDialogMetrics(t *testing.T) {
	tk := theme.Dark()
	for _, width := range []float32{0, -1} {
		m := dialogMetricsOf(&tk, width)
		if m.width != DialogWidthDefault {
			t.Errorf("width %v fell back to %v, want %v", width, m.width, DialogWidthDefault)
		}
	}
	if m := dialogMetricsOf(&tk, 600); m.width != 600 {
		t.Errorf("width 600 became %v", m.width)
	}
	m := dialogMetricsOf(&tk, 0)
	if m.radius != tk.BorderRadiusLG {
		t.Errorf("radius %v, want %v", m.radius, tk.BorderRadiusLG)
	}
	if m.padY != DialogPaddingY || m.padX != DialogPaddingX {
		t.Errorf("padding %v/%v, want %v/%v", m.padY, m.padX, DialogPaddingY, DialogPaddingX)
	}
	if m.sectionGap != DialogSectionGap || m.headerGap != DialogHeaderGap || m.footerGap != DialogFooterGap {
		t.Errorf("gaps %v/%v/%v, want %v/%v/%v",
			m.sectionGap, m.headerGap, m.footerGap,
			DialogSectionGap, DialogHeaderGap, DialogFooterGap)
	}
}
