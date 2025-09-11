package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestPageMargin_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.PageMargin
		expected string
	}{
		{
			name: "All attributes",
			input: wml.PageMargin{
				Left:   wml.NewInt(1440),
				Right:  wml.NewInt(1440),
				Gutter: wml.NewInt(0),
				Header: wml.NewInt(720),
				Top:    wml.NewInt(1440),
				Footer: wml.NewInt(720),
				Bottom: wml.NewInt(1440),
			},
			expected: `<w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"></w:pgMar>`,
		},
		{
			name: "Some attributes",
			input: wml.PageMargin{
				Left:   wml.NewInt(1440),
				Right:  wml.NewInt(1440),
				Top:    wml.NewInt(1440),
				Bottom: wml.NewInt(1440),
			},
			expected: `<w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440"></w:pgMar>`,
		},
		{
			name:     "No attributes",
			input:    wml.PageMargin{},
			expected: `<w:pgMar></w:pgMar>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:titlePg"}}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			if result.String() != tt.expected {
				t.Errorf("Expected XML:\n%s\n\nGot:\n%s", tt.expected, result.String())
			}
		})
	}
}

func TestPageMargin_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected wml.PageMargin
	}{
		{
			name:     "All attributes",
			inputXML: `<w:pgMar w:left="1440" w:right="1440" w:gutter="0" w:header="720" w:top="1440" w:footer="720" w:bottom="1440"></w:pgMar>`,
			expected: wml.PageMargin{
				Left:   wml.NewInt(1440),
				Right:  wml.NewInt(1440),
				Gutter: wml.NewInt(0),
				Header: wml.NewInt(720),
				Top:    wml.NewInt(1440),
				Footer: wml.NewInt(720),
				Bottom: wml.NewInt(1440),
			},
		},
		{
			name:     "Some attributes",
			inputXML: `<w:pgMar w:left="1440" w:right="1440" w:top="1440" w:bottom="1440"></w:pgMar>`,
			expected: wml.PageMargin{
				Left:   wml.NewInt(1440),
				Right:  wml.NewInt(1440),
				Top:    wml.NewInt(1440),
				Bottom: wml.NewInt(1440),
			},
		},
		{
			name:     "No attributes",
			inputXML: `<w:pgMar></w:pgMar>`,
			expected: wml.PageMargin{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.PageMargin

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
