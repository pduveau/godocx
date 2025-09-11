package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestTableProp_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.TableProp
		expected string
	}{
		{
			name:     "Empty ctypes.TableProp",
			input:    ctypes.TableProp{},
			expected: `<w:tblPr></w:tblPr>`,
		},
		{
			name: "With Style",
			input: ctypes.TableProp{
				Style_v: ctypes.NewCTString("TestStyle"),
			},
			expected: `<w:tblPr><w:tblStyle w:val="TestStyle"></w:tblStyle></w:tblPr>`,
		},
		{
			name: "With Justification",
			input: ctypes.TableProp{
				Justification_v: ctypes.NewGenSingleStrVal(stypes.JustificationCenter),
			},
			expected: `<w:tblPr><w:jc w:val="center"></w:jc></w:tblPr>`,
		},
		{
			name: "With All Fields",
			input: ctypes.TableProp{
				Style_v: ctypes.NewCTString("TestStyle"),
				FloatPos_v: &ctypes.FloatPos{
					LeftFromText: stypes.NewUint64(10),
				},
				Overlap_v:           ctypes.NewGenSingleStrVal(stypes.TblOverlapNever),
				BidiVisual_v:        ctypes.NewOnOffStruct(stypes.OnOffOne),
				RowCountInRowBand_v: ctypes.NewDecimalNum(1),
				RowCountInColBand_v: ctypes.NewDecimalNum(2),
				Width_v:             ctypes.NewTableWidth(10, stypes.TableWidthAuto),
				Justification_v:     ctypes.NewGenSingleStrVal(stypes.JustificationCenter),
				CellSpacing_v:       ctypes.NewTableWidth(20, stypes.TableWidthDxa),
				Indent_v:            ctypes.NewTableWidth(30, stypes.TableWidthPct),
				Borders_v: &ctypes.TableBorders{
					Top: &ctypes.Border{Val: stypes.BorderStyleApples},
				},
				Shading_v:    &ctypes.Shading{Val: "clear"},
				Layout_v:     &ctypes.TableLayout{LayoutType: stypes.NewTableLayout(stypes.TableLayoutAutoFit)},
				CellMargin_v: &ctypes.CellMargins{Top: ctypes.NewTableWidth(40, stypes.TableWidthDxa)},
				Look_v:       ctypes.DefaultTableLook(),
			},
			expected: `<w:tblPr>` +
				`<w:tblStyle w:val="TestStyle"></w:tblStyle>` +
				`<w:tblpPr w:leftFromText="10"></w:tblpPr>` +
				`<w:tblOverlap w:val="never"></w:tblOverlap>` +
				`<w:bidiVisual w:val="1"></w:bidiVisual>` +
				`<w:tblStyleRowBandSize w:val="1"></w:tblStyleRowBandSize>` +
				`<w:tblStyleColBandSize w:val="2"></w:tblStyleColBandSize>` +
				`<w:tblW w:w="10" w:type="auto"></w:tblW>` +
				`<w:jc w:val="center"></w:jc>` +
				`<w:blCellSpacing w:w="20" w:type="dxa"></w:blCellSpacing>` +
				`<w:tblInd w:w="30" w:type="pct"></w:tblInd>` +
				`<w:tblBorders><w:top w:val="apples"></w:top></w:tblBorders>` +
				`<w:shd w:val="clear"></w:shd>` +
				`<w:tblLayout w:type="autofit"></w:tblLayout>` +
				`<w:tblCellMar><w:top w:w="40" w:type="dxa"></w:top></w:tblCellMar>` +
				`<w:tblLook w:val="0600" w:firstRow="0" w:lastRow="0" w:firstColumn="0" w:lastColumn="0" w:noHBand="1" w:noVBand="1"></w:tblLook>` +
				`</w:tblPr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)

			start := xml.StartElement{Name: xml.Name{Local: "w:tblPr"}}
			if err := tt.input.MarshalXML(encoder, start); err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			// Finalize encoding
			encoder.Flush()

			got := strings.TrimSpace(result.String())
			if got != tt.expected {
				t.Errorf("Expected XML:\n%s\nGot:\n%s", tt.expected, got)
			}
		})
	}
}
func TestTableProp_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name       string
		inputXML   string
		expected   ctypes.TableProp
		expectFail bool // Whether unmarshalling is expected to fail
	}{
		{
			name:     "Empty TableProp",
			inputXML: `<w:tblPr></w:tblPr>`,
			expected: ctypes.TableProp{},
		},
		{
			name: "With Style",
			inputXML: `<w:tblPr>
						<w:tblStyle w:val="TestStyle"></w:tblStyle>
						</w:tblPr>`,
			expected: ctypes.TableProp{
				Style_v: ctypes.NewCTString("TestStyle"),
			},
		},
		{
			name: "With Justification",
			inputXML: `<w:tblPr>
						<w:jc w:val="center"></w:jc>
						</w:tblPr>`,
			expected: ctypes.TableProp{
				Justification_v: ctypes.NewGenSingleStrVal(stypes.JustificationCenter),
			},
		},
		{
			name: "With All Fields",
			inputXML: `<w:tblPr>` +
				`<w:tblStyle w:val="TestStyle"></w:tblStyle>` +
				`<w:tblpPr w:leftFromText="10"></w:tblpPr>` +
				`<w:tblOverlap w:val="never"></w:tblOverlap>` +
				`<w:bidiVisual w:val="1"></w:bidiVisual>` +
				`<w:tblStyleRowBandSize w:val="1"></w:tblStyleRowBandSize>` +
				`<w:tblStyleColBandSize w:val="2"></w:tblStyleColBandSize>` +
				`<w:tblW w:w="10" w:type="auto"></w:tblW>` +
				`<w:jc w:val="center"></w:jc>` +
				`<w:blCellSpacing w:w="20" w:type="dxa"></w:blCellSpacing>` +
				`<w:tblInd w:w="30" w:type="pct"></w:tblInd>` +
				`<w:tblBorders><w:top w:val="apples"></w:top></w:tblBorders>` +
				`<w:shd w:val="clear"></w:shd>` +
				`<w:tblLayout w:type="autofit"></w:tblLayout>` +
				`<w:tblCellMar><w:top w:w="40" w:type="dxa"></w:top></w:tblCellMar>` +
				`<w:tblLook w:val="001"></w:tblLook>` +
				`</w:tblPr>`,
			expected: ctypes.TableProp{
				Style_v: ctypes.NewCTString("TestStyle"),
				FloatPos_v: &ctypes.FloatPos{
					LeftFromText: stypes.NewUint64(10),
				},
				Overlap_v:           ctypes.NewGenSingleStrVal(stypes.TblOverlapNever),
				BidiVisual_v:        ctypes.NewOnOffStruct(stypes.OnOffOne),
				RowCountInRowBand_v: ctypes.NewDecimalNum(1),
				RowCountInColBand_v: ctypes.NewDecimalNum(2),
				Width_v:             ctypes.NewTableWidth(10, stypes.TableWidthAuto),
				Justification_v:     ctypes.NewGenSingleStrVal(stypes.JustificationCenter),
				CellSpacing_v:       ctypes.NewTableWidth(20, stypes.TableWidthDxa),
				Indent_v:            ctypes.NewTableWidth(30, stypes.TableWidthPct),
				Borders_v: &ctypes.TableBorders{
					Top: &ctypes.Border{Val: stypes.BorderStyleApples},
				},
				Shading_v:    &ctypes.Shading{Val: "clear"},
				Layout_v:     &ctypes.TableLayout{LayoutType: stypes.NewTableLayout(stypes.TableLayoutAutoFit)},
				CellMargin_v: &ctypes.CellMargins{Top: ctypes.NewTableWidth(40, stypes.TableWidthDxa)},
				Look_v:       &ctypes.TableLook{Val: "001"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decoder := xml.NewDecoder(strings.NewReader(tt.inputXML))
			var result ctypes.TableProp

			err := decoder.Decode(&result)

			if tt.expectFail {
				if err == nil {
					t.Error("Expected unmarshaling to fail but it did not")
				}
				return
			}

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
