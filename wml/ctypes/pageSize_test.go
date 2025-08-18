package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestPageSize_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.PageSize
		expected string
	}{
		{
			name: "All attributes",
			input: ctypes.PageSize{
				Width:  stypes.NewUint64(12240),
				Height: stypes.NewUint64(15840),
				Orient: stypes.PageOrientLandscape,
				Code:   stypes.NewInt(1),
			},
			expected: `<w:pgSz w:w="12240" w:h="15840" w:orient="landscape" w:code="1"></w:pgSz>`,
		},
		{
			name: "Some attributes",
			input: ctypes.PageSize{
				Width:  stypes.NewUint64(12240),
				Height: stypes.NewUint64(15840),
			},
			expected: `<w:pgSz w:w="12240" w:h="15840"></w:pgSz>`,
		},
		{
			name:     "No attributes",
			input:    ctypes.PageSize{},
			expected: `<w:pgSz></w:pgSz>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:pgSz"}}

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

func TestPageSize_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected ctypes.PageSize
	}{
		{
			name:     "All attributes",
			inputXML: `<w:pgSz w:w="12240" w:h="15840" w:orient="landscape" w:code="1"></w:pgSz>`,
			expected: ctypes.PageSize{
				Width:  stypes.NewUint64(12240),
				Height: stypes.NewUint64(15840),
				Orient: stypes.PageOrientLandscape,
				Code:   stypes.NewInt(1),
			},
		},
		{
			name:     "Some attributes",
			inputXML: `<w:pgSz w:w="12240" w:h="15840"></w:pgSz>`,
			expected: ctypes.PageSize{
				Width:  stypes.NewUint64(12240),
				Height: stypes.NewUint64(15840),
			},
		},
		{
			name:     "No attributes",
			inputXML: `<w:pgSz></w:pgSz>`,
			expected: ctypes.PageSize{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.PageSize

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
