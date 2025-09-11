package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestEffect_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.Effect
		expected string
	}{
		{
			name:     "With value",
			input:    wml.Effect{Val: TextEffectPtr(wml.TextEffectBlinkBackground)},
			expected: `<w:effect w:val="blinkBackground"></w:effect>`,
		},
		{
			name:     "Without value",
			input:    wml.Effect{},
			expected: `<w:effect></w:effect>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:effect"}}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			encoder.Flush()

			if result.String() != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, result.String())
			}
		})
	}
}

func TestEffect_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.Effect
	}{
		{
			name:     "With value",
			inputXML: `<w:effect w:val="blinkBackground"></w:effect>`,
			expected: wml.Effect{Val: TextEffectPtr(wml.TextEffectBlinkBackground)},
		},
		{
			name:     "Without value",
			inputXML: `<w:effect></w:effect>`,
			expected: wml.Effect{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.Effect

			err := xml.Unmarshal([]byte(tt.inputXML), &result)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}

func TextEffectPtr(value wml.TextEffect) *wml.TextEffect {
	return &value
}
