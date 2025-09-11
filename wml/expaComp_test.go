package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestExpaComp_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.ExpaComp
		expected string
	}{
		{
			name:     "With value",
			input:    wml.ExpaComp{Val: TextScalePtr(24)},
			expected: `<w:sz w:val="24"></w:sz>`,
		},
		{
			name:     "Without value",
			input:    wml.ExpaComp{},
			expected: `<w:sz></w:sz>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:sz"}}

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

func TestExpaComp_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.ExpaComp
	}{
		{
			name:     "With value",
			inputXML: `<w:w w:val="24"></w:w>`,
			expected: wml.ExpaComp{Val: TextScalePtr(24)},
		},
		{
			name:     "Without value",
			inputXML: `<w:w></w:w>`,
			expected: wml.ExpaComp{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.ExpaComp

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

func TextScalePtr(value uint16) *wml.TextScale {
	ts := wml.TextScale(value)
	return &ts
}
