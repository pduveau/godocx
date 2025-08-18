package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestExpaComp_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.ExpaComp
		expected string
	}{
		{
			name:     "With value",
			input:    ctypes.ExpaComp{Val: TextScalePtr(24)},
			expected: `<w:sz w:val="24"></w:sz>`,
		},
		{
			name:     "Without value",
			input:    ctypes.ExpaComp{},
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
		expected ctypes.ExpaComp
	}{
		{
			name:     "With value",
			inputXML: `<w:w w:val="24"></w:w>`,
			expected: ctypes.ExpaComp{Val: TextScalePtr(24)},
		},
		{
			name:     "Without value",
			inputXML: `<w:w></w:w>`,
			expected: ctypes.ExpaComp{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.ExpaComp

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

func TextScalePtr(value uint16) *stypes.TextScale {
	ts := stypes.TextScale(value)
	return &ts
}
