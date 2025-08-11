package ctypes

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestConfStyle_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		prop     ConfStyle
		expected string
	}{
		{
			name: "Basic Shd with Val",
			prop: ConfStyle{
				Val: "cnfval",
			},
			expected: `<w:cnfStyle w:val="cnfval" w:firstRow="0" w:lastRow="0" w:firstColumn="0" w:lastColumn="0" w:oddVBand="0" w:evenVBand="0" w:oddHBand="0" w:evenHBand="0" w:firstRowFirstColumn="0" w:firstRowLastColumn="0" w:lastRowFirstColumn="0" w:lastRowLastColumn="0"></w:cnfStyle>`,
		},
		{
			name: "Shd with all attributes",
			prop: ConfStyle{
				Val:              "cnfval",
				FirstRow:         1,
				LastRow:          2,
				FirstCol:         3,
				LastCol:          4,
				OddVBand:         5,
				EvenVBand:        6,
				OddHBand:         7,
				EvenHBand:        8,
				FirstRowFirstCol: 9,
				FirstRowLastCol:  10,
				LastRowFirstCol:  11,
				LastRowLastCol:   12,
			},
			expected: `<w:cnfStyle w:val="cnfval" w:firstRow="1" w:lastRow="2" w:firstColumn="3" w:lastColumn="4" w:oddVBand="5" w:evenVBand="6" w:oddHBand="7" w:evenHBand="8" w:firstRowFirstColumn="9" w:firstRowLastColumn="10" w:lastRowFirstColumn="11" w:lastRowLastColumn="12"></w:cnfStyle>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			enc := xml.NewEncoder(&b)
			start := xml.StartElement{Name: xml.Name{Local: "w:confStyle"}}
			err := tt.prop.MarshalXML(enc, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			enc.Flush()

			result := b.String()
			if result != tt.expected {
				t.Errorf("Expected XML:\n%s\nBut got:\n%s", tt.expected, result)
			}
		})
	}
}

func TestConfStyle_UnmarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		inputXML string
		expected ConfStyle
	}{
		{
			name:     "ConfStyle with attributes to default 0",
			inputXML: `<w:cnfStyle w:val="cnfval" w:firstRow="0" w:lastRow="0" w:firstColumn="0" w:lastColumn="0" w:oddVBand="0" w:evenVBand="0" w:oddHBand="0" w:evenHBand="0" w:firstRowFirstColumn="0" w:firstRowLastColumn="0" w:lastRowFirstColumn="0" w:lastRowLastColumn="0"></w:cnfStyle>`,
			expected: ConfStyle{
				Val: "cnfval",
			},
		},
		{
			name:     "ConfStyle with all attributes",
			inputXML: `<w:cnfStyle w:val="cnfval" w:firstRow="1" w:lastRow="2" w:firstColumn="3" w:lastColumn="4" w:oddVBand="5" w:evenVBand="6" w:oddHBand="7" w:evenHBand="8" w:firstRowFirstColumn="9" w:firstRowLastColumn="10" w:lastRowFirstColumn="11" w:lastRowLastColumn="12"></w:cnfStyle>`,
			expected: ConfStyle{
				Val:              "cnfval",
				FirstRow:         1,
				LastRow:          2,
				FirstCol:         3,
				LastCol:          4,
				OddVBand:         5,
				EvenVBand:        6,
				OddHBand:         7,
				EvenHBand:        8,
				FirstRowFirstCol: 9,
				FirstRowLastCol:  10,
				LastRowFirstCol:  11,
				LastRowLastCol:   12,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ConfStyle
			err := xml.Unmarshal([]byte(tt.inputXML), &result)

			if err != nil {
				t.Fatalf("Error during unmarshaling: %v", err)
			}

			// Check Shd struct fields
			if result.Val != tt.expected.Val {
				t.Errorf("Expected Val %s but got %s", tt.expected.Val, result.Val)
			}
			if result.FirstCol != tt.expected.FirstCol {
				t.Errorf("Expected FirstCol %v but got %v", tt.expected.FirstCol, result.FirstCol)
			}
			if result.FirstRow != tt.expected.FirstRow {
				t.Errorf("Expected FirstRow %v but got %v", tt.expected.FirstRow, result.FirstRow)
			}
			if result.LastCol != tt.expected.LastCol {
				t.Errorf("Expected LastCol %v but got %v", tt.expected.LastCol, result.LastCol)
			}
			if result.LastRow != tt.expected.LastRow {
				t.Errorf("Expected LastRow %v but got %v", tt.expected.LastRow, result.LastRow)
			}
			if result.OddHBand != tt.expected.OddHBand {
				t.Errorf("Expected OddHBand %v but got %v", tt.expected.OddHBand, result.OddHBand)
			}
			if result.EvenHBand != tt.expected.EvenHBand {
				t.Errorf("Expected EvenHBand %v but got %v", tt.expected.EvenHBand, result.EvenHBand)
			}
			if result.OddVBand != tt.expected.OddVBand {
				t.Errorf("Expected OddVBand %v but got %v", tt.expected.OddVBand, result.OddVBand)
			}
			if result.EvenVBand != tt.expected.EvenVBand {
				t.Errorf("Expected EvenVBand %v but got %v", tt.expected.EvenVBand, result.EvenVBand)
			}
			if result.FirstRowFirstCol != tt.expected.FirstRowFirstCol {
				t.Errorf("Expected FirstRowFirstCol %v but got %v", tt.expected.FirstRowFirstCol, result.FirstRowFirstCol)
			}
			if result.FirstRowLastCol != tt.expected.FirstRowLastCol {
				t.Errorf("Expected FirstRowLastCol %v but got %v", tt.expected.FirstRowLastCol, result.FirstRowLastCol)
			}
			if result.LastRowFirstCol != tt.expected.LastRowFirstCol {
				t.Errorf("Expected LastRowFirstCol %v but got %v", tt.expected.LastRowFirstCol, result.LastRowFirstCol)
			}
			if result.LastRowLastCol != tt.expected.LastRowLastCol {
				t.Errorf("Expected LastRowLastCol %v but got %v", tt.expected.LastRowLastCol, result.LastRowLastCol)
			}
		})
	}
}
