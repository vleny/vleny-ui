package uikit

import (
	"slices"
	"testing"
)

func TestFieldMessages(t *testing.T) {
	tests := []struct {
		name string
		p    FieldProps
		want []string
	}{
		{"zero", FieldProps{}, nil},
		{"description", FieldProps{Description: "hint"}, []string{"hint"}},
		{"error", FieldProps{Error: "bad"}, []string{"bad"}},
		{"both", FieldProps{Description: "hint", Error: "bad"}, []string{"hint", "bad"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fieldMessages(tt.p)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("fieldMessages(%+v) = %q, want %q", tt.p, got, tt.want)
			}
		})
	}
}
