package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestColumn_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.Column
		expected string
	}{
		{
			name:     "With Width",
			input:    wml.Column{Width: wml.NewUint64((500))},
			expected: `<w:gridCol w:w="500"></w:gridCol>`,
		},
		{
			name:     "Without Width",
			input:    wml.Column{},
			expected: `<w:gridCol></w:gridCol>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:gridCol"}}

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

func TestColumn_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.Column
	}{
		{
			name:     "With Width",
			inputXML: `<w:gridCol w:w="750"></w:gridCol>`,
			expected: wml.Column{Width: wml.NewUint64(750)},
		},
		{
			name:     "Without Width",
			inputXML: `<w:gridCol></w:gridCol>`,
			expected: wml.Column{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.Column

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
