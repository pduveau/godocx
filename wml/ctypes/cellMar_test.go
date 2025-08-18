package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestCellMarginsMarshalXML(t *testing.T) {
	testCases := []struct {
		input    ctypes.CellMargins
		expected string
	}{
		{
			input: ctypes.CellMargins{
				Top:    ctypes.NewTableWidth(0, stypes.TableWidthDxa),
				Left:   ctypes.NewTableWidth(55, stypes.TableWidthDxa),
				Bottom: ctypes.NewTableWidth(0, stypes.TableWidthDxa),
				Right:  ctypes.NewTableWidth(55, stypes.TableWidthDxa),
			},
			expected: `<w:tblCellMar><w:top w:w="0" w:type="dxa"></w:top><w:left w:w="55" w:type="dxa"></w:left><w:bottom w:w="0" w:type="dxa"></w:bottom><w:right w:w="55" w:type="dxa"></w:right></w:tblCellMar>`,
		},
		{
			input:    ctypes.DefaultCellMargins(),
			expected: `<w:tblCellMar></w:tblCellMar>`,
		},
	}

	for _, tc := range testCases {
		var result strings.Builder
		encoder := xml.NewEncoder(&result)

		start := xml.StartElement{Name: xml.Name{Local: "w:tblCellMar"}}
		err := tc.input.MarshalXML(encoder, start)

		if err != nil {
			t.Errorf("Error during MarshalXML: %v", err)
		}

		err = encoder.Flush()
		if err != nil {
			t.Errorf("Error flushing encoder: %v", err)
		}

		if result.String() != tc.expected {
			t.Errorf("Expected XML:\n%s\n\nActual XML:\n%s", tc.expected, result.String())
		}
	}
}

func TestCellMarginsUnmarshalXML(t *testing.T) {
	testCases := []struct {
		input    string
		expected ctypes.CellMargins
	}{
		{
			input: `<w:tblCellMar xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:top w:w="0" w:type="dxa"></w:top><w:left w:w="55" w:type="dxa"></w:left><w:bottom w:w="0" w:type="dxa"></w:bottom><w:right w:w="55" w:type="dxa"></w:right></w:tblCellMar>`,
			expected: ctypes.CellMargins{
				Top:    ctypes.NewTableWidth(0, stypes.TableWidthDxa),
				Left:   ctypes.NewTableWidth(55, stypes.TableWidthDxa),
				Bottom: ctypes.NewTableWidth(0, stypes.TableWidthDxa),
				Right:  ctypes.NewTableWidth(55, stypes.TableWidthDxa),
			},
		},
	}

	for _, tc := range testCases {
		var result ctypes.CellMargins

		err := xml.Unmarshal([]byte(tc.input), &result)
		if err != nil {
			t.Fatalf("Error unmarshaling XML: %v", err)
		}

		if result.Top == nil {
			t.Errorf("Got nil value for Top")
		}

		if result.Bottom == nil {
			t.Errorf("Got nil value for Bottom")
		}

		if result.Left == nil {
			t.Errorf("Got nil value for Left")
		}

		if result.Right == nil {
			t.Errorf("Got nil value for Right")
		}

		// Compare the decoded result with the expectedStruct
		reporter := DiffReporter{}
		if !cmp.Equal(tc.expected, result, cmp.Reporter(&reporter)) {
			t.Errorf("Comparison error:\n%s", reporter.String())
		}
	}
}
