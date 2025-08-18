package dmlct_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/dml/dmlct"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestRelativeRect_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    dmlct.RelativeRect
		expected string
	}{
		{
			name: "All fields set",
			input: dmlct.RelativeRect{
				Left:   stypes.NewInt(10),
				Right:  stypes.NewInt(20),
				Top:    stypes.NewInt(30),
				Bottom: stypes.NewInt(40),
			},
			expected: `<RelativeRect t="30" l="10" b="40" r="20"></RelativeRect>`,
		},
		{
			name: "Some fields set",
			input: dmlct.RelativeRect{
				Top:    stypes.NewInt(30),
				Bottom: stypes.NewInt(40),
			},
			expected: `<RelativeRect t="30" b="40"></RelativeRect>`,
		},
		{
			name:     "No fields set",
			input:    dmlct.RelativeRect{},
			expected: `<RelativeRect></RelativeRect>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)

			start := xml.StartElement{Name: xml.Name{Local: "RelativeRect"}}
			if err := tt.input.MarshalXML(encoder, start); err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			encoder.Flush()

			got := strings.TrimSpace(result.String())
			if got != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, got)
			}
		})
	}
}

func TestRelativeRect_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected dmlct.RelativeRect
	}{
		{
			name:     "All fields set",
			inputXML: `<RelativeRect l="10" r="20" t="30" b="40"></RelativeRect>`,
			expected: dmlct.RelativeRect{
				Left:   stypes.NewInt(10),
				Right:  stypes.NewInt(20),
				Top:    stypes.NewInt(30),
				Bottom: stypes.NewInt(40),
			},
		},
		{
			name:     "Some fields set",
			inputXML: `<RelativeRect t="30" b="40"></RelativeRect>`,
			expected: dmlct.RelativeRect{
				Top:    stypes.NewInt(30),
				Bottom: stypes.NewInt(40),
			},
		},
		{
			name:     "No fields set",
			inputXML: `<RelativeRect></RelativeRect>`,
			expected: dmlct.RelativeRect{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result dmlct.RelativeRect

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
