package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestPageMargin_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.PageMargin
		expected string
	}{
		{
			name: "All attributes",
			input: ctypes.PageMargin{
				Left:   stypes.NewInt(1440),
				Right:  stypes.NewInt(1440),
				Gutter: stypes.NewInt(0),
				Header: stypes.NewInt(720),
				Top:    stypes.NewInt(1440),
				Footer: stypes.NewInt(720),
				Bottom: stypes.NewInt(1440),
			},
			expected: `<w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"></w:pgMar>`,
		},
		{
			name: "Some attributes",
			input: ctypes.PageMargin{
				Left:   stypes.NewInt(1440),
				Right:  stypes.NewInt(1440),
				Top:    stypes.NewInt(1440),
				Bottom: stypes.NewInt(1440),
			},
			expected: `<w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440"></w:pgMar>`,
		},
		{
			name:     "No attributes",
			input:    ctypes.PageMargin{},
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
		expected ctypes.PageMargin
	}{
		{
			name:     "All attributes",
			inputXML: `<w:pgMar w:left="1440" w:right="1440" w:gutter="0" w:header="720" w:top="1440" w:footer="720" w:bottom="1440"></w:pgMar>`,
			expected: ctypes.PageMargin{
				Left:   stypes.NewInt(1440),
				Right:  stypes.NewInt(1440),
				Gutter: stypes.NewInt(0),
				Header: stypes.NewInt(720),
				Top:    stypes.NewInt(1440),
				Footer: stypes.NewInt(720),
				Bottom: stypes.NewInt(1440),
			},
		},
		{
			name:     "Some attributes",
			inputXML: `<w:pgMar w:left="1440" w:right="1440" w:top="1440" w:bottom="1440"></w:pgMar>`,
			expected: ctypes.PageMargin{
				Left:   stypes.NewInt(1440),
				Right:  stypes.NewInt(1440),
				Top:    stypes.NewInt(1440),
				Bottom: stypes.NewInt(1440),
			},
		},
		{
			name:     "No attributes",
			inputXML: `<w:pgMar></w:pgMar>`,
			expected: ctypes.PageMargin{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.PageMargin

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
