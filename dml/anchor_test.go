package dml_test

import (
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/dml"
	"github.com/pduveau/godocx/dml/dmlct"
	"github.com/pduveau/godocx/dml/dmlst"
)

func TestMarshalAnchor(t *testing.T) {

	simplePos := 1

	tests := []struct {
		name        string
		anchor      *dml.Anchor
		expectedXML string
		xmlName     string
	}{
		{
			name: "Marshal anchor",
			anchor: &dml.Anchor{
				SimplePosAttr:  &simplePos,
				DistT:          2,
				DistB:          3,
				DistL:          4,
				DistR:          5,
				LayoutInCell:   6,
				AllowOverlap:   7,
				RelativeHeight: 8,
				BehindDoc:      9,
				Locked:         10,
				Extent: dmlct.PSize2D{
					Width:  100,
					Height: 200,
				},
				EffectExtent: &dml.EffectExtent{
					LeftEdge:   1,
					TopEdge:    2,
					RightEdge:  3,
					BottomEdge: 4,
				},
				WrapNone: &dml.WrapNone{},
				PositionH: dml.PositionH{
					RelativeFrom: dmlst.RelFromHColumn,
				},
				PositionV: dml.PositionV{
					RelativeFrom: dmlst.RelFromVLine,
				},
				DocProp: dml.DocProp{
					ID:   1,
					Name: "test",
				},
			},
			expectedXML: `<wp:anchor simplePos="1" distT="2" distB="3" distL="4" distR="5" layoutInCell="6" allowOverlap="7" relativeHeight="8" behindDoc="9" locked="10"><wp:simplePos x="0" y="0"></wp:simplePos><wp:positionH relativeFrom="column"><wp:posOffset>0</wp:posOffset></wp:positionH><wp:positionV relativeFrom="line"><wp:posOffset>0</wp:posOffset></wp:positionV><wp:extent cx="100" cy="200"></wp:extent><wp:effectExtent l="1" t="2" r="3" b="4"></wp:effectExtent><wp:wrapNone></wp:wrapNone><wp:docPr id="1" name="test"></wp:docPr><a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"></a:graphic></wp:anchor>`,
			xmlName:     "wp:anchor",
		},
	}

	for _, tt := range tests {
		t.Run(tt.xmlName, func(t *testing.T) {
			generatedXML, err := xml.Marshal(tt.anchor)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			if string(generatedXML) != tt.expectedXML {
				t.Errorf("Expected XML:\n%s\nBut got:\n%s", tt.expectedXML, generatedXML)
			}
		})
	}
}

func TestUnmarshalAnchor(t *testing.T) {

	simplePos := 1

	tests := []struct {
		name     string
		inputXML string
		expected dml.Anchor
	}{
		{
			name: `Unmarshal Anchor`,
			inputXML: `<wp:anchor simplePos="1" distT="2" distB="3" distL="4" distR="5" ` +
				`layoutInCell="6" allowOverlap="7" relativeHeight="8" behindDoc="9" locked="10">` +
				`<wp:simplePos x="0" y="0"></wp:simplePos>` +
				`<wp:positionH relativeFrom="column"><wp:posOffset>0</wp:posOffset></wp:positionH>` +
				`<wp:positionV relativeFrom="line"><wp:posOffset>0</wp:posOffset></wp:positionV>` +
				`<wp:extent cx="100" cy="200"></wp:extent>` +
				`<wp:effectExtent l="1" t="2" r="3" b="4"></wp:effectExtent>` +
				`<wp:wrapNone></wp:wrapNone><wp:docPr></wp:docPr><a:graphic></a:graphic></wp:anchor>`,
			expected: dml.Anchor{
				SimplePosAttr:  &simplePos,
				DistT:          2,
				DistB:          3,
				DistL:          4,
				DistR:          5,
				LayoutInCell:   6,
				AllowOverlap:   7,
				RelativeHeight: 8,
				BehindDoc:      9,
				Locked:         10,
				Extent: dmlct.PSize2D{
					Width:  100,
					Height: 200,
				},
				PositionH: dml.PositionH{
					RelativeFrom: dmlst.RelFromHColumn,
				},
				PositionV: dml.PositionV{
					RelativeFrom: dmlst.RelFromVLine,
				},
				EffectExtent: &dml.EffectExtent{
					LeftEdge:   1,
					TopEdge:    2,
					RightEdge:  3,
					BottomEdge: 4,
				},
				WrapNone: &dml.WrapNone{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result dml.Anchor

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
