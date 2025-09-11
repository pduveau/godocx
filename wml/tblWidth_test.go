package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestTableWidth_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    *wml.TableWidth
		expected string
	}{
		{
			name:     "Test with Width only",
			input:    &wml.TableWidth{Width: wml.NewInt(500)},
			expected: `<w:tblW w:w="500"></w:tblW>`,
		},
		{
			name:     "Test with Type only",
			input:    &wml.TableWidth{WidthType: wml.NewTableWidthType(wml.TableWidthDxa)},
			expected: `<w:tblW w:type="dxa"></w:tblW>`,
		},
		{
			name:     "Test with Width and Type",
			input:    wml.NewTableWidth(1000, wml.TableWidthAuto),
			expected: `<w:tblW w:w="1000" w:type="auto"></w:tblW>`,
		},
		{
			name:     "Test with nil values",
			input:    &wml.TableWidth{},
			expected: `<w:tblW></w:tblW>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:tblW"}}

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

func TestTableWidth_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name       string
		inputXML   string
		expected   *wml.TableWidth
		expectFail bool // Whether unmarshalling is expected to fail
	}{
		{
			name:     "Test with Width attribute",
			inputXML: `<w:tblW w:w="750"></w:tblW>`,
			expected: &wml.TableWidth{Width: wml.NewInt(750)},
		},
		{
			name:     "Test with Type attribute",
			inputXML: `<w:tblW w:type="dxa"></w:tblW>`,
			expected: &wml.TableWidth{WidthType: wml.NewTableWidthType(wml.TableWidthDxa)},
		},
		{
			name:     "Test with Width and Type attributes",
			inputXML: `<w:tblW w:w="500" w:type="pct"></w:tblW>`,
			expected: wml.NewTableWidth(500, wml.TableWidthPct),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result wml.TableWidth
			err := xml.Unmarshal([]byte(tt.inputXML), &result)

			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(*(tt.expected), result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
