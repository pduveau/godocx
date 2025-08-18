package dmlct_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/dml/dmlct"
)

func TestMarshalCNvPr(t *testing.T) {
	tests := []struct {
		cnvpr       *dmlct.CNvPr
		expectedXML string
	}{
		{
			cnvpr: &dmlct.CNvPr{
				ID:          1,
				Name:        "Drawing1",
				Description: "Description of Drawing1",
			},
			expectedXML: `<pic:cNvPr id="1" name="Drawing1" descr="Description of Drawing1"></pic:cNvPr>`,
		},
		{
			cnvpr: &dmlct.CNvPr{
				ID:   2,
				Name: "Drawing2",
			},
			expectedXML: `<pic:cNvPr id="2" name="Drawing2" descr=""></pic:cNvPr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.expectedXML, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)

			start := xml.StartElement{Name: xml.Name{Local: "pic:cNvPr"}}
			err := tt.cnvpr.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			err = encoder.Flush()
			if err != nil {
				t.Errorf("Error flushing encoder: %v", err)
			}

			if result.String() != tt.expectedXML {
				t.Errorf("Expected XML:\n%s\nBut got:\n%s", tt.expectedXML, result.String())
			}
		})
	}
}

func TestUnmarshalCNvPr(t *testing.T) {
	tests := []struct {
		inputXML      string
		expectedCNvPr dmlct.CNvPr
	}{
		{
			inputXML: `<pic:cNvPr id="1" name="Drawing1" descr="Description of Drawing1"></pic:cNvPr>`,
			expectedCNvPr: dmlct.CNvPr{
				ID:          1,
				Name:        "Drawing1",
				Description: "Description of Drawing1",
			},
		},
		{
			inputXML: `<pic:cNvPr id="2" name="Drawing2"></pic:cNvPr>`,
			expectedCNvPr: dmlct.CNvPr{
				ID:   2,
				Name: "Drawing2",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			var cnvpr dmlct.CNvPr

			err := xml.Unmarshal([]byte(tt.inputXML), &cnvpr)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expectedCNvPr, cnvpr, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
