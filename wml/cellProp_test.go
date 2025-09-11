package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestCellProperty_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		input    wml.CellProperty
		expected string
	}{
		{
			name:     "Empty wml.CellProperty",
			input:    wml.CellProperty{},
			expected: ``,
		},
		{
			name: "With Width",
			input: wml.CellProperty{
				Width_v: wml.NewTableWidth(100, wml.TableWidthDxa),
			},
			expected: `<w:tcPr><w:tcW w:w="100" w:type="dxa"></w:tcW></w:tcPr>`,
		},
		{
			name: "With Shading",
			input: wml.CellProperty{
				Shading_v: &wml.ShadingStruct{Val: "clear"},
			},
			expected: `<w:tcPr><w:shd w:val="clear"></w:shd></w:tcPr>`,
		},
		{
			name: "With All Fields",
			input: wml.CellProperty{
				//				ConfStyle:     see Row test
				Width_v:         wml.NewTableWidth(100, wml.TableWidthDxa),
				GridSpan_v:      &wml.DecimalNum{Val: 2},
				HMerge_v:        wml.NewGenOptStrVal(wml.MergeCellContinue),
				VMerge_v:        wml.NewGenOptStrVal(wml.MergeCellRestart),
				Borders_v:       &wml.CellBorders{},
				Shading_v:       &wml.ShadingStruct{Val: "clear"},
				NoWrap_v:        &wml.OnOff{Val: wml.NewOnOff(wml.OnOffTrue)},
				Margins_v:       &wml.CellMargins{},
				TextDirection_v: wml.NewGenSingleStrVal(wml.TextDirectionBottomToTopLeftToRight),
				FitText_v:       &wml.OnOff{Val: wml.NewOnOff(wml.OnOffTrue)},
				VAlign_v:        wml.NewGenSingleStrVal(wml.VerticalJcCenter),
				HideMark_v:      &wml.OnOff{Val: wml.NewOnOff(wml.OnOffTrue)},
				PrChange_v:      &wml.TCPrChange{ID: 1, Author: "Author", Date: nil},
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
		expected   wml.CellProperty
		expectFail bool // Whether unmarshalling is expected to fail
	}{
		{
			name:     "Empty wml.CellProperty",
			inputXML: `<w:tcPr></w:tcPr>`,
			expected: wml.CellProperty{},
		},
		{
			name: "With Width",
			inputXML: `<w:tcPr>
						<w:tcW w:w="100" w:type="dxa"></w:tcW>
						</w:tcPr>`,
			expected: wml.CellProperty{
				Width_v: wml.NewTableWidth(100, wml.TableWidthDxa),
			},
		},
		{
			name: "With Shading",
			inputXML: `<w:tcPr>
						<w:shd w:val="clear"></w:shd>
						</w:tcPr>`,
			expected: wml.CellProperty{
				Shading_v: &wml.ShadingStruct{Val: "clear"},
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
			expected: wml.CellProperty{
				ConfStyle_v:     &wml.ConfStyle{Val: "TestCnfStyle"},
				Width_v:         wml.NewTableWidth(100, wml.TableWidthDxa),
				GridSpan_v:      &wml.DecimalNum{Val: 2},
				HMerge_v:        wml.NewGenOptStrVal(wml.MergeCellContinue),
				VMerge_v:        wml.NewGenOptStrVal(wml.MergeCellRestart),
				Borders_v:       &wml.CellBorders{},
				Shading_v:       &wml.ShadingStruct{Val: "clear"},
				NoWrap_v:        &wml.OnOff{Val: wml.NewOnOff(wml.OnOffOne)},
				Margins_v:       &wml.CellMargins{},
				TextDirection_v: wml.NewGenSingleStrVal(wml.TextDirectionBottomToTopLeftToRight),
				FitText_v:       &wml.OnOff{Val: wml.NewOnOff(wml.OnOffOne)},
				VAlign_v:        wml.NewGenSingleStrVal(wml.VerticalJcCenter),
				HideMark_v:      &wml.OnOff{Val: wml.NewOnOff(wml.OnOffOne)},
				CellInsertion_v: &wml.TrackChange{
					ID:     1,
					Author: "Author",
				},
				PrChange_v: &wml.TCPrChange{ID: 1, Author: "Author", Date: nil},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decoder := xml.NewDecoder(strings.NewReader(tt.inputXML))
			var result wml.CellProperty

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
