package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
)

func TestConfStyle_MarshalXML(t *testing.T) {
	tests := []struct {
		name     string
		prop     ctypes.ConfStyle
		expected string
	}{
		{
			name: "Basic Shd with Val",
			prop: ctypes.ConfStyle{
				Val: "cnfval",
			},
			expected: `<w:cnfStyle w:val="cnfval" w:firstRow="0" w:lastRow="0" w:firstColumn="0" w:lastColumn="0" w:oddVBand="0" w:evenVBand="0" w:oddHBand="0" w:evenHBand="0" w:firstRowFirstColumn="0" w:firstRowLastColumn="0" w:lastRowFirstColumn="0" w:lastRowLastColumn="0"></w:cnfStyle>`,
		},
		{
			name: "Shd with all attributes",
			prop: ctypes.ConfStyle{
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
		expected ctypes.ConfStyle
	}{
		{
			name:     "ConfStyle with attributes to default 0",
			inputXML: `<w:cnfStyle w:val="cnfval" w:firstRow="0" w:lastRow="0" w:firstColumn="0" w:lastColumn="0" w:oddVBand="0" w:evenVBand="0" w:oddHBand="0" w:evenHBand="0" w:firstRowFirstColumn="0" w:firstRowLastColumn="0" w:lastRowFirstColumn="0" w:lastRowLastColumn="0"></w:cnfStyle>`,
			expected: ctypes.ConfStyle{
				Val: "cnfval",
			},
		},
		{
			name:     "ConfStyle with all attributes",
			inputXML: `<w:cnfStyle w:val="cnfval" w:firstRow="1" w:lastRow="2" w:firstColumn="3" w:lastColumn="4" w:oddVBand="5" w:evenVBand="6" w:oddHBand="7" w:evenHBand="8" w:firstRowFirstColumn="9" w:firstRowLastColumn="10" w:lastRowFirstColumn="11" w:lastRowLastColumn="12"></w:cnfStyle>`,
			expected: ctypes.ConfStyle{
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
			var result ctypes.ConfStyle
			err := xml.Unmarshal([]byte(tt.inputXML), &result)

			if err != nil {
				t.Fatalf("Error during unmarshaling: %v", err)
			}

			// Compare the decoded result with the expectedStruct
			reporter := DiffReporter{}
			if !cmp.Equal(tt.expected, result, cmp.Reporter(&reporter)) {
				t.Errorf("Comparison error:\n%s", reporter.String())
			}
		})
	}
}
