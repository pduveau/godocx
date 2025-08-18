package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestRowProperty_MarshalXML(t *testing.T) {
	tests := []struct {
		name        string
		input       ctypes.RowProperty
		expectFail  bool   // Whether marshaling is expected to fail
		expectedXML string // Expected XML output for validation
	}{
		{
			name: "Only Cnf populated",
			input: ctypes.RowProperty{
				ConfStyle: &ctypes.ConfStyle{
					Val: "cnfval",
				},
			},
			expectFail:  false,
			expectedXML: `<w:trPr><w:cnfStyle w:val="cnfval" w:firstRow="0" w:lastRow="0" w:firstColumn="0" w:lastColumn="0" w:oddVBand="0" w:evenVBand="0" w:oddHBand="0" w:evenHBand="0" w:firstRowFirstColumn="0" w:firstRowLastColumn="0" w:lastRowFirstColumn="0" w:lastRowLastColumn="0"></w:cnfStyle></w:trPr>`,
		},
		{
			name: "Only DivId populated",
			input: ctypes.RowProperty{
				DivId: &ctypes.DecimalNum{},
			},
			expectFail:  false,
			expectedXML: `<w:trPr><w:divId w:val="0"></w:divId></w:trPr>`,
		},
		{
			name: "All fields populated",
			input: ctypes.RowProperty{
				ConfStyle: &ctypes.ConfStyle{
					Val:              "cnftest",
					FirstRow:         1,
					LastRow:          1,
					FirstCol:         1,
					LastCol:          1,
					OddVBand:         1,
					EvenVBand:        1,
					OddHBand:         1,
					EvenHBand:        1,
					FirstRowFirstCol: 1,
					FirstRowLastCol:  1,
					LastRowFirstCol:  1,
					LastRowLastCol:   1,
				},
				DivId:       &ctypes.DecimalNum{},
				GridBefore:  &ctypes.DecimalNum{},
				GridAfter:   &ctypes.DecimalNum{},
				WidthBefore: ctypes.NewTableWidth(500, "pct"),
				WidthAfter:  ctypes.NewTableWidth(300, "dxa"),
				CantSplit:   ctypes.NewOnOffStruct(stypes.OnOffTrue),
				Height:      ctypes.NewTableRowHeight(500, "atLeast"),
				Header:      ctypes.NewOnOffStruct(stypes.OnOffTrue),
				CellSpacing: ctypes.NewTableWidth(100, "dxa"),
				JC:          ctypes.NewGenSingleStrVal(stypes.JustificationCenter),
				Hidden:      ctypes.NewOnOffStruct(stypes.OnOffFalse),
			},
			expectFail:  false,
			expectedXML: `<w:trPr><w:cnfStyle w:val="cnftest" w:firstRow="1" w:lastRow="1" w:firstColumn="1" w:lastColumn="1" w:oddVBand="1" w:evenVBand="1" w:oddHBand="1" w:evenHBand="1" w:firstRowFirstColumn="1" w:firstRowLastColumn="1" w:lastRowFirstColumn="1" w:lastRowLastColumn="1"></w:cnfStyle><w:divId w:val="0"></w:divId><w:gridBefore w:val="0"></w:gridBefore><w:gridAfter w:val="0"></w:gridAfter><w:tblWBefore w:w="500" w:type="pct"></w:tblWBefore><w:tblWAfter w:w="300" w:type="dxa"></w:tblWAfter><w:cantSplit w:val="true"></w:cantSplit><w:trHeight w:val="500" w:hRule="atLeast"></w:trHeight><w:tblHeader w:val="true"></w:tblHeader><w:tblCellSpacing w:w="100" w:type="dxa"></w:tblCellSpacing><w:jc w:val="center"></w:jc><w:hidden w:val="false"></w:hidden></w:trPr>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)

			start := xml.StartElement{Name: xml.Name{Local: "w:trPr"}}
			err := tt.input.MarshalXML(encoder, start)

			encoder.Flush()

			if tt.expectFail {
				if err == nil {
					t.Error("Expected error but got none")
				} else {
					expectedErrorMsg := "incomplete table row property, missing choice elements"
					if !strings.Contains(err.Error(), expectedErrorMsg) {
						t.Errorf("Expected error message to contain '%s' but got '%s'", expectedErrorMsg, err.Error())
					}
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error during marshaling: %v", err)
				} else {
					// Check the generated XML against expected XML
					generatedXML := result.String()
					if generatedXML != tt.expectedXML {
						t.Errorf("Generated XML does not match expected XML.\nExpected:\n%s\n\nGot:\n%s", tt.expectedXML, generatedXML)
					}
				}
			}
		})
	}
}

func TestRowProperty_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name       string
		inputXML   string
		expected   ctypes.RowProperty
		expectFail bool // Whether unmarshaling is expected to fail
	}{
		{
			name: "Only Cnf populated",
			inputXML: `<w:trPr>
						<w:cnfStyle val="cnftest" 
							w:firstRow="1" 
							w:lastRow="1" 
							w:firstColumn="1" 
							w:lastColumn="1" 
							w:oddVBand="1" 
							w:evenVBand="1" 
							w:oddHBand="1" 
							w:evenHBand="1" 
							w:firstRowFirstColumn="1" 
							w:firstRowLastColumn="1" 
							w:lastRowFirstColumn="1" 
							w:lastRowLastColumn="1">
						</w:cnfStyle>
					   </w:trPr>`,
			expected: ctypes.RowProperty{
				ConfStyle: &ctypes.ConfStyle{
					Val:              "cnftest",
					FirstRow:         1,
					LastRow:          1,
					FirstCol:         1,
					LastCol:          1,
					OddVBand:         1,
					EvenVBand:        1,
					OddHBand:         1,
					EvenHBand:        1,
					FirstRowFirstCol: 1,
					FirstRowLastCol:  1,
					LastRowFirstCol:  1,
					LastRowLastCol:   1,
				},
			},
		},
		{
			name: "Only DivId populated",
			inputXML: `<w:trPr>
						<w:divId></w:divId>
					   </w:trPr>`,
			expected: ctypes.RowProperty{
				DivId: &ctypes.DecimalNum{},
			},
		},
		{
			name: "All fields populated",
			inputXML: `<w:trPr>
						<w:cnfStyle val="cnftest"
 							w:firstRow="1" 
							w:lastRow="1" 
							w:firstColumn="1" 
							w:lastColumn="1" 
							w:oddVBand="1" 
							w:evenVBand="1" 
							w:oddHBand="1" 
							w:evenHBand="1" 
							w:firstRowFirstColumn="1" 
							w:firstRowLastColumn="1" 
							w:lastRowFirstColumn="1" 
							w:lastRowLastColumn="1">
						</w:cnfStyle>
						<w:divId></w:divId>
						<w:gridBefore w:val="2"></w:gridBefore>
						<w:gridAfter w:val="3"></w:gridAfter>
						<w:tblWBefore w:type="pct" w:w="500"></w:tblWBefore>
						<w:tblWAfter w:type="dxa" w:w="300"></w:tblWAfter>
						<w:cantSplit w:val="on"></w:cantSplit>
						<w:trHeight w:val="500" w:hRule="atLeast"></w:trHeight>
						<w:tblHeader w:val="on"></w:tblHeader>
						<w:tblCellSpacing w:type="dxa" w:w="100"></w:tblCellSpacing>
						<w:jc w:val="center"></w:jc>
						<w:hidden w:val="off"></w:hidden>
					   </w:trPr>`,
			expected: ctypes.RowProperty{
				ConfStyle: &ctypes.ConfStyle{
					Val:              "cnftest",
					FirstRow:         1,
					LastRow:          1,
					FirstCol:         1,
					LastCol:          1,
					OddVBand:         1,
					EvenVBand:        1,
					OddHBand:         1,
					EvenHBand:        1,
					FirstRowFirstCol: 1,
					FirstRowLastCol:  1,
					LastRowFirstCol:  1,
					LastRowLastCol:   1,
				},
				DivId:       &ctypes.DecimalNum{},
				GridBefore:  &ctypes.DecimalNum{Val: 2},
				GridAfter:   &ctypes.DecimalNum{Val: 3},
				WidthBefore: ctypes.NewTableWidth(500, "pct"),
				WidthAfter:  ctypes.NewTableWidth(300, "dxa"),
				CantSplit:   ctypes.NewOnOffStruct(stypes.OnOffOn),
				Height:      ctypes.NewTableRowHeight(500, "atLeast"),
				Header:      ctypes.NewOnOffStruct(stypes.OnOffOn),
				CellSpacing: ctypes.NewTableWidth(100, "dxa"),
				JC:          ctypes.NewGenSingleStrVal(stypes.JustificationCenter),
				Hidden:      ctypes.NewOnOffStruct(stypes.OnOffOff),
			},
			expectFail: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ctypes.RowProperty

			err := xml.Unmarshal([]byte(tt.inputXML), &result)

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
