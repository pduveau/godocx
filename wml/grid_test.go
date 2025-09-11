package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestGrid_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.Grid
		expected string
	}{
		{
			name: "With Columns and GridChange",
			input: wml.Grid{
				Col: []wml.Column{
					{Width: wml.NewUint64(500)},
					{Width: wml.NewUint64(750)},
				},
				GridChange: &wml.GridChange{ID: 1},
			},
			expected: `<w:tblGrid><w:gridCol w:w="500"></w:gridCol><w:gridCol w:w="750"></w:gridCol><w:tblGridChange w:id="1"></w:tblGridChange></w:tblGrid>`,
		},
		{
			name: "With Columns, without GridChange",
			input: wml.Grid{
				Col: []wml.Column{
					{Width: wml.NewUint64(300)},
					{Width: wml.NewUint64(600)},
				},
			},
			expected: `<w:tblGrid><w:gridCol w:w="300"></w:gridCol><w:gridCol w:w="600"></w:gridCol></w:tblGrid>`,
		},
		{
			name:     "Empty  wml.Grid",
			input:    wml.Grid{},
			expected: `<w:tblGrid></w:tblGrid>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:tblGrid"}}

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

func TestGrid_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.Grid
	}{
		{
			name:     "With Columns and GridChange",
			inputXML: `<w:tblGrid><w:gridCol w:w="500"></w:gridCol><w:gridCol w:w="750"></w:gridCol><w:tblGridChange w:id="1"></w:tblGridChange></w:tblGrid>`,
			expected: wml.Grid{
				Col: []wml.Column{
					{Width: wml.NewUint64(500)},
					{Width: wml.NewUint64(750)},
				},
				GridChange: &wml.GridChange{ID: 1},
			},
		},
		{
			name:     "With Columns, without GridChange",
			inputXML: `<w:tblGrid><w:gridCol w:w="300"></w:gridCol><w:gridCol w:w="600"></w:gridCol></w:tblGrid>`,
			expected: wml.Grid{
				Col: []wml.Column{
					{Width: wml.NewUint64(300)},
					{Width: wml.NewUint64(600)},
				},
			},
		},
		{
			name:     "Empty Grid",
			inputXML: `<w:tblGrid></w:tblGrid>`,
			expected: wml.Grid{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.Grid

			err := xml.Unmarshal([]byte(tt.inputXML), &result)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
