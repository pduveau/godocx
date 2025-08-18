package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestTableRowHeight_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.TableRowHeight
		expected string
	}{
		{
			name:     "Test with Val only",
			input:    ctypes.TableRowHeight{Val: stypes.NewInt(500)},
			expected: `<w:val w:val="500"></w:val>`,
		},
		{
			name:     "Test with HRule only",
			input:    ctypes.TableRowHeight{HRule: stypes.NewHeightRule(stypes.HeightRuleAtLeast)},
			expected: `<w:val w:hRule="atLeast"></w:val>`,
		},
		{
			name:     "Test with Val and HRule",
			input:    ctypes.TableRowHeight{Val: stypes.NewInt(1000), HRule: stypes.NewHeightRule(stypes.HeightRuleExact)},
			expected: `<w:val w:val="1000" w:hRule="exact"></w:val>`,
		},
		{
			name:     "Test with nil values",
			input:    ctypes.TableRowHeight{},
			expected: `<w:val></w:val>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:val"}}

			err := tt.input.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			if err = encoder.Flush(); err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			if result.String() != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, result.String())
			}
		})
	}
}

func TestTableRowHeight_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name       string
		inputXML   string
		expected   ctypes.TableRowHeight
		expectFail bool // Whether unmarshalling is expected to fail
	}{
		{
			name:     "Test with Val attribute",
			inputXML: `<w:val w:val="750"></w:val>`,
			expected: ctypes.TableRowHeight{Val: stypes.NewInt(750)},
		},
		{
			name:     "Test with HRule attribute",
			inputXML: `<w:val w:hRule="auto"></w:val>`,
			expected: ctypes.TableRowHeight{HRule: stypes.NewHeightRule(stypes.HeightRuleAuto)},
		},
		{
			name:     "Test with Val and HRule attributes",
			inputXML: `<w:val w:val="500" w:hRule="atLeast"></w:val>`,
			expected: ctypes.TableRowHeight{Val: stypes.NewInt(500), HRule: stypes.NewHeightRule(stypes.HeightRuleAtLeast)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.TableRowHeight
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
