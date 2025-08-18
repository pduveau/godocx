package dml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/dml"
	"github.com/pduveau/godocx/dml/dmlst"
)

func TestMarshalNonVisualGraphicFrameProp(t *testing.T) {
	tests := []struct {
		prop        *dml.NonVisualGraphicFrameProp
		expectedXML string
	}{
		{
			prop: &dml.NonVisualGraphicFrameProp{
				GraphicFrameLocks: &dml.GraphicFrameLocks{
					NoChangeAspect: dmlst.NewOptBool(true),
				},
			},
			expectedXML: `<wp:cNvGraphicFramePr><a:graphicFrameLocks xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" noChangeAspect="1"></a:graphicFrameLocks></wp:cNvGraphicFramePr>`,
		},
		{
			prop:        &dml.NonVisualGraphicFrameProp{},
			expectedXML: `<wp:cNvGraphicFramePr></wp:cNvGraphicFramePr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.expectedXML, func(t *testing.T) {
			generatedXML, err := xml.Marshal(tt.prop)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			if strings.TrimSpace(string(generatedXML)) != tt.expectedXML {
				t.Errorf("Expected XML:\n%s\nBut got:\n%s", tt.expectedXML, generatedXML)
			}
		})
	}
}

func TestUnmarshalNonVisualGraphicFrameProp(t *testing.T) {
	tests := []struct {
		inputXML string
		expected dml.NonVisualGraphicFrameProp
	}{
		{
			inputXML: `<wp:cNvGraphicFramePr><a:graphicFrameLocks noChangeAspect="1"></a:graphicFrameLocks></wp:cNvGraphicFramePr>`,
			expected: dml.NonVisualGraphicFrameProp{
				GraphicFrameLocks: &dml.GraphicFrameLocks{
					NoChangeAspect: dmlst.NewOptBool(true),
				},
			},
		},
		{
			inputXML: `<wp:cNvGraphicFramePr></wp:cNvGraphicFramePr>`,
			expected: dml.NonVisualGraphicFrameProp{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			var result dml.NonVisualGraphicFrameProp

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
