package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestPageNumbering_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.PageNumbering
		expected string
	}{
		{
			name:     "With format",
			input:    wml.PageNumbering{Format: wml.NumFmtDecimal},
			expected: `<w:pgNumType w:fmt="decimal"></w:pgNumType>`,
		},
		{
			name:     "Without format",
			input:    wml.PageNumbering{},
			expected: `<w:pgNumType></w:pgNumType>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:pgNumType"}}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			encoder.Flush()

			if result.String() != tt.expected {
				t.Errorf("Expected XML:\n%s\n\nGot:\n%s", tt.expected, result.String())
			}
		})
	}
}

func TestPageNumbering_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.PageNumbering
	}{
		{
			name:     "With format",
			inputXML: `<w:pgNumType w:fmt="decimal"></w:pgNumType>`,
			expected: wml.PageNumbering{Format: wml.NumFmtDecimal},
		},
		{
			name:     "Without format",
			inputXML: `<w:pgNumType></w:pgNumType>`,
			expected: wml.PageNumbering{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.PageNumbering

			err := xml.Unmarshal([]byte(tt.inputXML), &result)
			if err != nil {
				t.Fatalf("Error during unmarshaling: %v", err)
			}

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
