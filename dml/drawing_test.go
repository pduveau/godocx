package dml_test

import (
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/dml"
	"github.com/pduveau/godocx/dml/dmlct"
	"github.com/pduveau/godocx/dml/dmlst"
)

func TestMarshalDrawing(t *testing.T) {
	simplePos := 1

	layoutInCell := 6
	allowOverlap := 7
	relativeHeight := 8
	behindDoc := 9
	locked := 10

	tests := []struct {
		name        string
		drawing     *dml.Drawing
		expectedXML string
		xmlName     string
	}{
		{
			name: "",
			drawing: &dml.Drawing{
				Inline: []dml.Inline{
					{
						DistT: 2,
						DistB: 3,
						DistL: 4,
						DistR: 5,
						Extent: dmlct.PSize2D{
							Width:  100,
							Height: 200,
						},
						DocProp: dml.DocProp{
							ID:          1,
							Name:        "Document Property",
							Description: "This is a document property",
						},
						CNvGraphicFramePr: &dml.NonVisualGraphicFrameProp{
							GraphicFrameLocks: &dml.GraphicFrameLocks{
								NoChangeAspect: dmlst.NewOptBool(true),
							},
						},
						Graphic: *dml.DefaultGraphic(),
					},
				},
				Anchor: []*dml.Anchor{
					{
						SimplePosAttr:  &simplePos,
						DistT:          2,
						DistB:          3,
						DistL:          4,
						DistR:          5,
						LayoutInCell:   layoutInCell,
						AllowOverlap:   allowOverlap,
						RelativeHeight: relativeHeight,
						BehindDoc:      behindDoc,
						Locked:         locked,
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
				},
			},
			expectedXML: `<w:drawing><wp:anchor simplePos="1" distT="2" distB="3" distL="4" distR="5" layoutInCell="6" allowOverlap="7" relativeHeight="8" behindDoc="9" locked="10"><wp:simplePos x="0" y="0"></wp:simplePos><wp:positionH relativeFrom="column"><wp:posOffset>0</wp:posOffset></wp:positionH><wp:positionV relativeFrom="line"><wp:posOffset>0</wp:posOffset></wp:positionV><wp:extent cx="100" cy="200"></wp:extent><wp:effectExtent l="1" t="2" r="3" b="4"></wp:effectExtent><wp:wrapNone></wp:wrapNone><wp:docPr id="1" name="test"></wp:docPr><a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"></a:graphic></wp:anchor><wp:inline xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture" distT="2" distB="3" distL="4" distR="5"><wp:extent cx="100" cy="200"></wp:extent><wp:docPr id="1" name="Document Property" descr="This is a document property"></wp:docPr><wp:cNvGraphicFramePr><a:graphicFrameLocks xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" noChangeAspect="1"></a:graphicFrameLocks></wp:cNvGraphicFramePr><a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"></a:graphic></wp:inline></w:drawing>`,
			xmlName:     "w:drawing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generatedXML, err := xml.Marshal(tt.drawing)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			if string(generatedXML) != tt.expectedXML {
				t.Errorf("Expected XML:\n%s\nBut got:\n%s", tt.expectedXML, generatedXML)
			}
		})
	}
}

func TestUnmarshalDrawing(t *testing.T) {
	var simplePos int = 1
	var layoutInCell int = 6
	var allowOverlap int = 7
	var relativeHeight int = 8
	var behindDoc int = 9
	var locked int = 10

	tests := []struct {
		name     string
		inputXML string
		expected dml.Drawing
	}{
		{
			name:     "Unmarshal Drawing",
			inputXML: `<w:drawing xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"><wp:inline distT="2" distB="3" distL="4" distR="5"><wp:extent cx="100" cy="200"></wp:extent><wp:docPr id="1" name="Document Property" descr="This is a document property"></wp:docPr><wp:cNvGraphicFramePr><a:graphicFrameLocks  noChangeAspect="1"></a:graphicFrameLocks></wp:cNvGraphicFramePr><a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"></a:graphic></wp:inline><wp:anchor behindDoc="9" distT="2" distB="3" distL="4" distR="5" simplePos="1" locked="10" layoutInCell="6" allowOverlap="7" relativeHeight="8"><wp:extent cx="100" cy="200"></wp:extent><wp:effectExtent l="1" t="2" r="3" b="4"></wp:effectExtent><wp:wrapNone></wp:wrapNone></wp:anchor></w:drawing>`,
			expected: dml.Drawing{
				Inline: []dml.Inline{
					{
						DistT: 2,
						DistB: 3,
						DistL: 4,
						DistR: 5,
						Extent: dmlct.PSize2D{
							Width:  100,
							Height: 200,
						},
						DocProp: dml.DocProp{
							ID:          1,
							Name:        "Document Property",
							Description: "This is a document property",
						},
						CNvGraphicFramePr: &dml.NonVisualGraphicFrameProp{
							GraphicFrameLocks: &dml.GraphicFrameLocks{
								NoChangeAspect: dmlst.NewOptBool(true),
							},
						},
						Graphic: *dml.DefaultGraphic(),
					},
				},
				Anchor: []*dml.Anchor{
					{
						SimplePosAttr:  &simplePos,
						DistT:          2,
						DistB:          3,
						DistL:          4,
						DistR:          5,
						LayoutInCell:   layoutInCell,
						AllowOverlap:   allowOverlap,
						RelativeHeight: relativeHeight,
						BehindDoc:      behindDoc,
						Locked:         locked,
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
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result dml.Drawing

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
