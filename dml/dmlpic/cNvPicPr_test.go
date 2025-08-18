package dmlpic_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/dml/dmlct"
	"github.com/pduveau/godocx/dml/dmlpic"
	"github.com/pduveau/godocx/dml/dmlprops"
	"github.com/pduveau/godocx/dml/dmlst"
)

func TestMarshalNonVisualPicProp(t *testing.T) {
	tests := []struct {
		prop        *dmlpic.NonVisualPicProp
		expectedXML string
	}{
		{
			prop: &dmlpic.NonVisualPicProp{
				CNvPr: dmlct.CNvPr{
					ID:          1,
					Name:        "Pic1",
					Description: "Description of Pic1",
				},
				CNvPicPr: dmlpic.CNvPicPr{
					PicLocks: &dmlprops.PicLocks{
						NoChangeAspect: dmlst.NewOptBool(true),
					},
				},
			},
			expectedXML: `<pic:nvPicPr><pic:cNvPr id="1" name="Pic1" descr="Description of Pic1"></pic:cNvPr><pic:cNvPicPr><a:picLocks noChangeAspect="1"></a:picLocks></pic:cNvPicPr></pic:nvPicPr>`,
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

func TestUnmarshalNonVisualPicProp(t *testing.T) {
	tests := []struct {
		inputXML string
		expected dmlpic.NonVisualPicProp
	}{
		{
			inputXML: `<pic:nvPicPr><pic:cNvPr id="1" name="Pic1" descr="Description of Pic1"></pic:cNvPr><pic:cNvPicPr><a:picLocks noChangeAspect="1"></a:picLocks></pic:cNvPicPr></pic:nvPicPr>`,
			expected: dmlpic.NonVisualPicProp{
				CNvPr: dmlct.CNvPr{
					ID:          1,
					Name:        "Pic1",
					Description: "Description of Pic1",
				},
				CNvPicPr: dmlpic.CNvPicPr{
					PicLocks: &dmlprops.PicLocks{
						NoChangeAspect: dmlst.NewOptBool(true),
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			var result dmlpic.NonVisualPicProp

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
