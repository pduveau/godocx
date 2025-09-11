package wml_test

import (
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestNewRunStyle(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected *wml.CTString
	}{
		{
			name:     "Custom RunStyle",
			value:    "CustomStyle",
			expected: wml.NewCTString("CustomStyle"),
		},
		{
			name:     "Empty RunStyle",
			value:    "",
			expected: wml.NewCTString(""),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := wml.NewRunStyle(tt.value)

			if result.Val != tt.expected.Val {
				t.Errorf("Expected Val %s but got %s", tt.expected.Val, result.Val)
			}
		})
	}
}

func TestDefaultRunStyle(t *testing.T) {
	expected := wml.NewCTString("Normal")
	result := wml.DefaultRunStyle()

	if result.Val != expected.Val {
		t.Errorf("Expected Val %s but got %s", expected.Val, result.Val)
	}
}
