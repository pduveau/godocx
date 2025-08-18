package dmlprops_test

import (
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/dml/dmlprops"
	"github.com/pduveau/godocx/dml/dmlst"
)

func TestMarshalPicLocks(t *testing.T) {
	tests := []struct {
		picLocks    *dmlprops.PicLocks
		expectedXML string
	}{
		{
			picLocks: &dmlprops.PicLocks{
				DisallowShadowGrouping: dmlst.NewOptBool(true),
				NoSelect:               dmlst.NewOptBool(false),
				NoRot:                  dmlst.NewOptBool(true),
				NoChangeAspect:         dmlst.NewOptBool(false),
				NoMove:                 dmlst.NewOptBool(true),
				NoResize:               dmlst.NewOptBool(true),
				NoEditPoints:           dmlst.NewOptBool(false),
				NoAdjustHandles:        dmlst.NewOptBool(true),
				NoChangeArrowheads:     dmlst.NewOptBool(false),
				NoChangeShapeType:      dmlst.NewOptBool(true),
				NoCrop:                 dmlst.NewOptBool(false),
			},
			expectedXML: `<a:picLocks noGrp="1" noSelect="0" noRot="1" noChangeAspect="0" noMove="1" noResize="1" noEditPoints="0" noAdjustHandles="1" noChangeArrowheads="0" noChangeShapeType="1" noCrop="0"></a:picLocks>`,
		},
		{
			picLocks:    &dmlprops.PicLocks{},
			expectedXML: `<a:picLocks></a:picLocks>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.expectedXML, func(t *testing.T) {
			generatedXML, err := xml.Marshal(tt.picLocks)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			if string(generatedXML) != tt.expectedXML {
				t.Errorf("Expected XML:\n%s\nBut got:\n%s", tt.expectedXML, generatedXML)
			}
		})
	}
}

func TestUnmarshalPicLocks(t *testing.T) {
	tests := []struct {
		inputXML string
		expected dmlprops.PicLocks
	}{
		{
			inputXML: `<a:picLocks noGrp="1" noSelect="0" noRot="1" noChangeAspect="0" noMove="1" noResize="1" noEditPoints="0" noAdjustHandles="1" noChangeArrowheads="0" noChangeShapeType="1" noCrop="0"></a:picLocks>`,
			expected: dmlprops.PicLocks{
				DisallowShadowGrouping: dmlst.NewOptBool(true),
				NoSelect:               dmlst.NewOptBool(false),
				NoRot:                  dmlst.NewOptBool(true),
				NoChangeAspect:         dmlst.NewOptBool(false),
				NoMove:                 dmlst.NewOptBool(true),
				NoResize:               dmlst.NewOptBool(true),
				NoEditPoints:           dmlst.NewOptBool(false),
				NoAdjustHandles:        dmlst.NewOptBool(true),
				NoChangeArrowheads:     dmlst.NewOptBool(false),
				NoChangeShapeType:      dmlst.NewOptBool(true),
				NoCrop:                 dmlst.NewOptBool(false),
			},
		},
		{
			inputXML: `<a:picLocks></a:picLocks>`,
			expected: dmlprops.PicLocks{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			var result dmlprops.PicLocks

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
