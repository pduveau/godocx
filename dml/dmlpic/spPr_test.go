package dmlpic_test

import (
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/dml/dmlpic"
)

func TestMarshalPicShapeProp(t *testing.T) {
	bwMode := dmlpic.BlackWhiteModeGray

	tests := []struct {
		picShapeProp *dmlpic.PicShapeProp
		expectedXML  string
	}{
		{
			picShapeProp: &dmlpic.PicShapeProp{
				BwMode:         &bwMode,
				TransformGroup: &dmlpic.TransformGroup{},
				PresetGeometry: &dmlpic.PresetGeometry{
					Preset: "rect",
				},
			},
			expectedXML: `<pic:spPr bwMode="gray"><a:xfrm></a:xfrm><a:prstGeom prst="rect"></a:prstGeom></pic:spPr>`,
		},
		{
			picShapeProp: &dmlpic.PicShapeProp{},
			expectedXML:  `<pic:spPr></pic:spPr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.expectedXML, func(t *testing.T) {
			generatedXML, err := xml.Marshal(tt.picShapeProp)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			if string(generatedXML) != tt.expectedXML {
				t.Errorf("Expected XML:\n%s\nBut got:\n%s", tt.expectedXML, generatedXML)
			}
		})
	}
}

func TestUnmarshalPicShapeProp(t *testing.T) {
	bwMode := dmlpic.BlackWhiteModeGray

	tests := []struct {
		inputXML string
		expected dmlpic.PicShapeProp
	}{
		{
			inputXML: `<pic:spPr bwMode="gray"><a:xfrm></a:xfrm><a:prstGeom></a:prstGeom></pic:spPr>`,
			expected: dmlpic.PicShapeProp{
				BwMode:         &bwMode,
				TransformGroup: &dmlpic.TransformGroup{},
				PresetGeometry: &dmlpic.PresetGeometry{},
			},
		},
		{
			inputXML: `<pic:spPr></pic:spPr>`,
			expected: dmlpic.PicShapeProp{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			var result dmlpic.PicShapeProp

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
