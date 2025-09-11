package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestSym_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.Sym
		expected string
	}{
		{
			name:     "Test with Font only",
			input:    wml.Sym{Font: wml.NewString("Arial")},
			expected: `<w:sym w:font="Arial"></w:sym>`,
		},
		{
			name:     "Test with Char only",
			input:    wml.Sym{Char: wml.NewString("F0")},
			expected: `<w:sym w:char="F0"></w:sym>`,
		},
		{
			name:     "Test with Font and Char",
			input:    wml.Sym{Font: wml.NewString("Times New Roman"), Char: wml.NewString("03")},
			expected: `<w:sym w:font="Times New Roman" w:char="03"></w:sym>`,
		},
		{
			name:     "Test with nil values",
			input:    wml.Sym{},
			expected: `<w:sym></w:sym>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:sym"}}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			if err = encoder.Flush(); err != nil {
				t.Fatalf("Error flushing XML encoder: %v", err)
			}

			if result.String() != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, result.String())
			}
		})
	}
}

func TestSym_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name       string
		inputXML   string
		expected   wml.Sym
		expectFail bool // Whether unmarshalling is expected to fail
	}{
		{
			name:     "Test with Font attribute",
			inputXML: `<w:sym w:font="Verdana"></w:sym>`,
			expected: wml.Sym{Font: wml.NewString("Verdana")},
		},
		{
			name:     "Test with Char attribute",
			inputXML: `<w:sym w:char="0E"></w:sym>`,
			expected: wml.Sym{Char: wml.NewString("0E")},
		},
		{
			name:     "Test with Font and Char attributes",
			inputXML: `<w:sym w:font="Arial" w:char="F2"></w:sym>`,
			expected: wml.Sym{Font: wml.NewString("Arial"), Char: wml.NewString("F2")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.Sym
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
