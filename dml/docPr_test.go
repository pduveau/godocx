package dml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/dml"
)

func TestMarshalDocProp(t *testing.T) {
	tests := []struct {
		docProp     *dml.DocProp
		expectedXML string
	}{
		{
			docProp: &dml.DocProp{
				ID:          1,
				Name:        "Document1",
				Description: "Description of Document1",
			},
			expectedXML: `<wp:docPr id="1" name="Document1" descr="Description of Document1"></wp:docPr>`,
		},
		{
			docProp: &dml.DocProp{
				ID:   2,
				Name: "Document2",
			},
			expectedXML: `<wp:docPr id="2" name="Document2"></wp:docPr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.expectedXML, func(t *testing.T) {
			generatedXML, err := xml.Marshal(tt.docProp)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			if strings.TrimSpace(string(generatedXML)) != tt.expectedXML {
				t.Errorf("Expected XML:\n%s\nBut got:\n%s", tt.expectedXML, generatedXML)
			}
		})
	}
}

func TestUnmarshalDocProp(t *testing.T) {
	tests := []struct {
		inputXML string
		expected dml.DocProp
	}{
		{
			inputXML: `<wp:docPr id="1" name="Document1" descr="Description of Document1"></wp:docPr>`,
			expected: dml.DocProp{
				ID:          1,
				Name:        "Document1",
				Description: "Description of Document1",
			},
		},
		{
			inputXML: `<wp:docPr id="2" name="Document2"></wp:docPr>`,
			expected: dml.DocProp{
				ID:   2,
				Name: "Document2",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			var result dml.DocProp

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
