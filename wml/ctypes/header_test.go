package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestHeaderReference_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.HeaderReference
		expected string
	}{
		{
			name: "Marshal with ID and Type",
			input: ctypes.HeaderReference{
				ID:   "rId1",
				Type: stypes.HdrFtrFirst,
			},
			expected: `<w:headerReference w:type="first" r:id="rId1"></w:headerReference>`,
		},
		{
			name: "Marshal with Type only",
			input: ctypes.HeaderReference{
				Type: stypes.HdrFtrEven,
			},
			expected: `<w:headerReference w:type="even"></w:headerReference>`,
		},
		{
			name: "Marshal with ID only",
			input: ctypes.HeaderReference{
				ID: "rId2",
			},
			expected: `<w:headerReference r:id="rId2"></w:headerReference>`,
		},
		{
			name:     "Marshal with neither ID nor Type",
			input:    ctypes.HeaderReference{},
			expected: `<w:headerReference></w:headerReference>`,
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

func TestHeaderReference_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected ctypes.HeaderReference
	}{
		{
			name:     "Unmarshal with ID and Type",
			inputXML: `<w:headerReference w:type="first" r:id="rId1"></w:headerReference>`,
			expected: ctypes.HeaderReference{
				ID:   "rId1",
				Type: stypes.HdrFtrFirst,
			},
		},
		{
			name:     "Unmarshal with Type only",
			inputXML: `<w:headerReference w:type="even"></w:headerReference>`,
			expected: ctypes.HeaderReference{
				Type: stypes.HdrFtrEven,
			},
		},
		{
			name:     "Unmarshal with ID only",
			inputXML: `<w:headerReference r:id="rId2"></w:headerReference>`,
			expected: ctypes.HeaderReference{
				ID: "rId2",
			},
		},
		{
			name:     "Unmarshal with neither ID nor Type",
			inputXML: `<w:headerReference></w:headerReference>`,
			expected: ctypes.HeaderReference{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.HeaderReference

			err := xml.Unmarshal([]byte(tt.inputXML), &result)
			if err != nil {
				t.Fatalf("Error during unmarshaling: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
