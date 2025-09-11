package wml_test

import (
	"bytes"
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestDocDefault_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		doc      wml.DocDefault
		expected string
	}{
		{
			name: "Marshal DocDefault with RunPropDefault and ParaPropDefault",
			doc: wml.DocDefault{
				RunProp: &wml.RunPropDefault{
					RunProp: &wml.RunProperty{},
				},
				ParaProp: &wml.ParaPropDefault{
					ParaProp: &wml.ParagraphProp{},
				},
			},
			expected: `<w:docDefaults><w:rPrDefault></w:rPrDefault><w:pPrDefault></w:pPrDefault></w:docDefaults>`,
		},
		{
			name:     "Marshal DocDefault with nil RunPropDefault and ParaPropDefault",
			doc:      wml.DocDefault{},
			expected: `<w:docDefaults></w:docDefaults>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			encoder := xml.NewEncoder(&buf)

			start := xml.StartElement{Name: xml.Name{Local: "w:docDefaults"}}
			if err := tt.doc.MarshalXML(encoder, start); err != nil {
				t.Fatalf("Failed to marshal DocDefault: %v", err)
			}

			if err := encoder.Flush(); err != nil {
				t.Fatalf("Failed to flush encoder: %v", err)
			}

			got := buf.String()
			if got != tt.expected {
				t.Errorf("MarshalXML output:\n%s\nExpected:\n%s", got, tt.expected)
			}
		})
	}
}

func TestRunPropDefault_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		runProp  wml.RunPropDefault
		expected string
	}{
		{
			name: "Marshal RunPropDefault with RunProperty",
			runProp: wml.RunPropDefault{
				RunProp: &wml.RunProperty{},
			},
			expected: `<w:rPrDefault></w:rPrDefault>`,
		},
		{
			name:     "Marshal RunPropDefault with nil RunProperty",
			runProp:  wml.RunPropDefault{},
			expected: `<w:rPrDefault></w:rPrDefault>`,
		},
		// Add more test cases as needed
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			encoder := xml.NewEncoder(&buf)

			start := xml.StartElement{Name: xml.Name{Local: "w:rPrDefault"}}
			if err := tt.runProp.MarshalXML(encoder, start); err != nil {
				t.Fatalf("Failed to marshal RunPropDefault: %v", err)
			}

			if err := encoder.Flush(); err != nil {
				t.Fatalf("Failed to flush encoder: %v", err)
			}

			got := buf.String()
			if got != tt.expected {
				t.Errorf("MarshalXML output:\n%s\nExpected:\n%s", got, tt.expected)
			}
		})
	}
}

func TestParaPropDefault_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		paraProp wml.ParaPropDefault
		expected string
	}{
		{
			name: "Marshal ParaPropDefault with ParagraphProp",
			paraProp: wml.ParaPropDefault{
				ParaProp: &wml.ParagraphProp{},
			},
			expected: `<w:pPrDefault></w:pPrDefault>`,
		},
		{
			name:     "Marshal ParaPropDefault with nil ParagraphProp",
			paraProp: wml.ParaPropDefault{},
			expected: `<w:pPrDefault></w:pPrDefault>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			encoder := xml.NewEncoder(&buf)

			start := xml.StartElement{Name: xml.Name{Local: "w:pPrDefault"}}
			if err := tt.paraProp.MarshalXML(encoder, start); err != nil {
				t.Fatalf("Failed to marshal ParaPropDefault: %v", err)
			}

			if err := encoder.Flush(); err != nil {
				t.Fatalf("Failed to flush encoder: %v", err)
			}

			got := buf.String()
			if got != tt.expected {
				t.Errorf("MarshalXML output:\n%s\nExpected:\n%s", got, tt.expected)
			}
		})
	}
}
func TestDocDefault_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		xml      string
		expected wml.DocDefault
	}{
		{
			name: "Unmarshal DocDefault with RunPropDefault and ParaPropDefault",
			xml:  `<w:docDefaults><w:rPrDefault><w:rPr></w:rPr></w:rPrDefault><w:pPrDefault><w:pPr></w:pPr></w:pPrDefault></w:docDefaults>`,
			expected: wml.DocDefault{
				RunProp: &wml.RunPropDefault{
					RunProp: &wml.RunProperty{},
				},
				ParaProp: &wml.ParaPropDefault{
					ParaProp: &wml.ParagraphProp{},
				},
			},
		},
		{
			name:     "Unmarshal DocDefault with empty elements",
			xml:      `<w:docDefaults></w:docDefaults>`,
			expected: wml.DocDefault{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var doc wml.DocDefault
			if err := xml.Unmarshal([]byte(tt.xml), &doc); err != nil {
				t.Fatalf("Failed to unmarshal DocDefault XML: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, doc, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}

func TestRunPropDefault_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		xml      string
		expected wml.RunPropDefault
	}{
		{
			name: "Unmarshal RunPropDefault with RunProperty",
			xml:  `<w:rPrDefault><w:rPr></w:rPr></w:rPrDefault>`,
			expected: wml.RunPropDefault{
				RunProp: &wml.RunProperty{},
			},
		},
		{
			name:     "Unmarshal RunPropDefault with empty element",
			xml:      `<w:rPrDefault></w:rPrDefault>`,
			expected: wml.RunPropDefault{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var runProp wml.RunPropDefault
			if err := xml.Unmarshal([]byte(tt.xml), &runProp); err != nil {
				t.Fatalf("Failed to unmarshal RunPropDefault XML: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, runProp, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}

func TestParaPropDefault_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		xml      string
		expected wml.ParaPropDefault
	}{
		{
			name: "Unmarshal ParaPropDefault with ParagraphProp",
			xml:  `<w:pPrDefault><w:pPr></w:pPr></w:pPrDefault>`,
			expected: wml.ParaPropDefault{
				ParaProp: &wml.ParagraphProp{},
			},
		},
		{
			name:     "Unmarshal ParaPropDefault with empty element",
			xml:      `<w:pPrDefault></w:pPrDefault>`,
			expected: wml.ParaPropDefault{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var paraProp wml.ParaPropDefault
			if err := xml.Unmarshal([]byte(tt.xml), &paraProp); err != nil {
				t.Fatalf("Failed to unmarshal ParaPropDefault XML: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, paraProp, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
