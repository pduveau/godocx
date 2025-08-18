package dmlct_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/dml/dmlct"
	"github.com/pduveau/godocx/dml/dmlst"
)

func TestOptBoolElem_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    dmlct.OptBoolElem
		expected string
	}{
		{
			name:     "Valid true",
			input:    dmlct.OptBoolElem{Val: dmlst.NewOptBool(true)},
			expected: `<w:b w:val="true"></w:b>`,
		},
		{
			name:     "Valid false",
			input:    dmlct.OptBoolElem{Val: dmlst.NewOptBool(false)},
			expected: `<w:b w:val="false"></w:b>`,
		},
		{
			name:     "Invalid",
			input:    dmlct.OptBoolElem{Val: dmlst.OptBool{Valid: false}},
			expected: `<w:b></w:b>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)
			start := xml.StartElement{Name: xml.Name{Local: "w:b"}}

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

func TestOptBoolElem_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected dmlct.OptBoolElem
	}{
		{
			name:     "Valid true",
			inputXML: `<w:b w:val="true"></w:b>`,
			expected: dmlct.OptBoolElem{Val: dmlst.NewOptBool(true)},
		},
		{
			name:     "Valid false",
			inputXML: `<w:b w:val="false"></w:b>`,
			expected: dmlct.OptBoolElem{Val: dmlst.NewOptBool(false)},
		},
		{
			name:     "Invalid",
			inputXML: `<w:b></w:b>>`,
			expected: dmlct.OptBoolElem{Val: dmlst.OptBool{Valid: false}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result dmlct.OptBoolElem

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
