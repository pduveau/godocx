package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestOnOff_MarshalXML(t *testing.T) {

	tests := []struct {
		name     string
		input    *ctypes.OnOff
		expected string
	}{
		{
			name:     "With value",
			input:    ctypes.NewOnOffStruct(stypes.OnOffFalse),
			expected: `<w:rStyle w:val="false"></w:rStyle>`,
		},
		{
			name:     "Empty value",
			input:    &ctypes.OnOff{Val: nil},
			expected: `<w:rStyle></w:rStyle>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:rStyle"}}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			// Finalize encoding
			encoder.Flush()

			if result.String() != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, result.String())
			}
		})
	}
}

func TestOnOff_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected *ctypes.OnOff
	}{
		{
			name:     "With value",
			inputXML: `<w:rStyle w:val="true"></w:rStyle>`,
			expected: ctypes.NewOnOffStruct(stypes.OnOffTrue),
		},
		{
			name:     "Empty value",
			inputXML: `<w:rStyle></w:rStyle>`,
			expected: &ctypes.OnOff{Val: nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.OnOff

			err := xml.Unmarshal([]byte(tt.inputXML), &result)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, &result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
