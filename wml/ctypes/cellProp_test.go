package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestCellProperty_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    ctypes.CellProperty
		expected string
	}{
		{
			name:     "Empty ctypes.CellProperty",
			input:    ctypes.CellProperty{},
			expected: ``,
		},
		{
			name: "With Width",
			input: ctypes.CellProperty{
				Width_v: ctypes.NewTableWidth(100, stypes.TableWidthDxa),
			},
			expected: `<w:tcPr><w:tcW w:w="100" w:type="dxa"></w:tcW></w:tcPr>`,
		},
		{
			name: "With Shading",
			input: ctypes.CellProperty{
				Shading_v: &ctypes.Shading{Val: "clear"},
			},
			expected: `<w:tcPr><w:shd w:val="clear"></w:shd></w:tcPr>`,
		},
		{
			name: "With All Fields",
			input: ctypes.CellProperty{
				//				ConfStyle:     see Row test
				Width_v:         ctypes.NewTableWidth(100, stypes.TableWidthDxa),
				GridSpan_v:      &ctypes.DecimalNum{Val: 2},
				HMerge_v:        ctypes.NewGenOptStrVal(stypes.MergeCellContinue),
				VMerge_v:        ctypes.NewGenOptStrVal(stypes.MergeCellRestart),
				Borders_v:       &ctypes.CellBorders{},
				Shading_v:       &ctypes.Shading{Val: "clear"},
				NoWrap_v:        &ctypes.OnOff{Val: stypes.NewOnOff(stypes.OnOffTrue)},
				Margins_v:       &ctypes.CellMargins{},
				TextDirection_v: ctypes.NewGenSingleStrVal(stypes.TextDirectionBottomToTopLeftToRight),
				FitText_v:       &ctypes.OnOff{Val: stypes.NewOnOff(stypes.OnOffTrue)},
				VAlign_v:        ctypes.NewGenSingleStrVal(stypes.VerticalJcCenter),
				HideMark_v:      &ctypes.OnOff{Val: stypes.NewOnOff(stypes.OnOffTrue)},
				PrChange_v:      &ctypes.TCPrChange{ID: 1, Author: "Author", Date: nil},
			},
			expected: `<w:tcPr>` +
				`<w:tcW w:w="100" w:type="dxa"></w:tcW>` +
				`<w:gridSpan w:val="2"></w:gridSpan>` +
				`<w:hMerge w:val="continue"></w:hMerge>` +
				`<w:vMerge w:val="restart"></w:vMerge>` +
				`<w:tcBorders></w:tcBorders>` +
				`<w:shd w:val="clear"></w:shd>` +
				`<w:noWrap w:val="true"></w:noWrap>` +
				`<w:tcMar></w:tcMar>` +
				`<w:textDirection w:val="btLr"></w:textDirection>` +
				`<w:tcFitText w:val="true"></w:tcFitText>` +
				`<w:vAlign w:val="center"></w:vAlign>` +
				`<w:hideMark w:val="true"></w:hideMark>` +
				`<w:tcPrChange w:id="1" w:author="Author"></w:tcPrChange>` +
				`</w:tcPr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)

			start := xml.StartElement{Name: xml.Name{Local: "w:tcPr"}}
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

func TestCellProperty_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name       string
		inputXML   string
		expected   ctypes.CellProperty
		expectFail bool // Whether unmarshalling is expected to fail
	}{
		{
			name:     "Empty ctypes.CellProperty",
			inputXML: `<w:tcPr></w:tcPr>`,
			expected: ctypes.CellProperty{},
		},
		{
			name: "With Width",
			inputXML: `<w:tcPr>
						<w:tcW w:w="100" w:type="dxa"></w:tcW>
						</w:tcPr>`,
			expected: ctypes.CellProperty{
				Width_v: ctypes.NewTableWidth(100, stypes.TableWidthDxa),
			},
		},
		{
			name: "With Shading",
			inputXML: `<w:tcPr>
						<w:shd w:val="clear"></w:shd>
						</w:tcPr>`,
			expected: ctypes.CellProperty{
				Shading_v: &ctypes.Shading{Val: "clear"},
			},
		},
		{
			name: "With All Fields",
			inputXML: `<w:tcPr>` +
				`<w:cnfStyle w:val="TestCnfStyle"></w:cnfStyle>` +
				`<w:tcW w:w="100" w:type="dxa"></w:tcW>` +
				`<w:gridSpan w:val="2"></w:gridSpan>` +
				`<w:hMerge w:val="continue"></w:hMerge>` +
				`<w:vMerge w:val="restart"></w:vMerge>` +
				`<w:tcBorders></w:tcBorders>` +
				`<w:shd w:val="clear"></w:shd>` +
				`<w:noWrap w:val="1"></w:noWrap>` +
				`<w:tcMar></w:tcMar>` +
				`<w:textDirection w:val="btLr"></w:textDirection>` +
				`<w:tcFitText w:val="1"></w:tcFitText>` +
				`<w:vAlign w:val="center"></w:vAlign>` +
				`<w:hideMark w:val="1"></w:hideMark>` +
				`<w:cellIns w:id="1" w:author="Author"></w:cellIns>` +
				`<w:tcPrChange w:id="1" w:author="Author"><w:tcPr></w:tcPr></w:tcPrChange>` +
				`</w:tcPr>`,
			expected: ctypes.CellProperty{
				ConfStyle_v:     &ctypes.ConfStyle{Val: "TestCnfStyle"},
				Width_v:         ctypes.NewTableWidth(100, stypes.TableWidthDxa),
				GridSpan_v:      &ctypes.DecimalNum{Val: 2},
				HMerge_v:        ctypes.NewGenOptStrVal(stypes.MergeCellContinue),
				VMerge_v:        ctypes.NewGenOptStrVal(stypes.MergeCellRestart),
				Borders_v:       &ctypes.CellBorders{},
				Shading_v:       &ctypes.Shading{Val: "clear"},
				NoWrap_v:        &ctypes.OnOff{Val: stypes.NewOnOff(stypes.OnOffOne)},
				Margins_v:       &ctypes.CellMargins{},
				TextDirection_v: ctypes.NewGenSingleStrVal(stypes.TextDirectionBottomToTopLeftToRight),
				FitText_v:       &ctypes.OnOff{Val: stypes.NewOnOff(stypes.OnOffOne)},
				VAlign_v:        ctypes.NewGenSingleStrVal(stypes.VerticalJcCenter),
				HideMark_v:      &ctypes.OnOff{Val: stypes.NewOnOff(stypes.OnOffOne)},
				CellInsertion_v: &ctypes.TrackChange{
					ID:     1,
					Author: "Author",
				},
				PrChange_v: &ctypes.TCPrChange{ID: 1, Author: "Author", Date: nil},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decoder := xml.NewDecoder(strings.NewReader(tt.inputXML))
			var result ctypes.CellProperty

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

			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})

	}
}
