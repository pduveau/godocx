package dmlct_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/common/units"
	"github.com/pduveau/godocx/dml/dmlct"
)

func TestNewPSize2D(t *testing.T) {
	width := units.Emu(100)
	height := units.Emu(200)
	extent := dmlct.NewPostvSz2D(width, height)

	if extent.Width != uint64(width) {
		t.Errorf("Width does not match. Expected %d, got %d", width, extent.Width)
	}

	if extent.Height != uint64(height) {
		t.Errorf("Height does not match. Expected %d, got %d", height, extent.Height)
	}
}

func TestMarshalPSize2D(t *testing.T) {
	tests := []struct {
		extent      *dmlct.PSize2D
		expectedXML string
		xmlName     string
	}{
		{
			extent:      dmlct.NewPostvSz2D(units.Emu(100), units.Emu(200)),
			expectedXML: `<w:extent cx="100" cy="200"></w:extent>`,
			xmlName:     "w:extent",
		},
		{
			extent:      dmlct.NewPostvSz2D(units.Emu(150), units.Emu(250)),
			expectedXML: `<a:ext cx="150" cy="250"></a:ext>`,
			xmlName:     "a:ext",
		},
	}

	for _, tt := range tests {
		t.Run(tt.xmlName, func(t *testing.T) {
			var result strings.Builder
			encoder := xml.NewEncoder(&result)

			start := xml.StartElement{Name: xml.Name{Local: tt.xmlName}}
			err := tt.extent.MarshalXML(encoder, start)
			if err != nil {
				t.Fatalf("Error marshaling XML: %v", err)
			}

			err = encoder.Flush()
			if err != nil {
				t.Errorf("Error flushing encoder: %v", err)
			}

			if result.String() != tt.expectedXML {
				t.Errorf("Expected XML:\n%s\nBut got:\n%s", tt.expectedXML, result.String())
			}
		})
	}
}

func TestUnmarshalPSize2D(t *testing.T) {
	tests := []struct {
		inputXML string
		expected dmlct.PSize2D
	}{
		{
			inputXML: `<w:extent cx="100" cy="200"></w:extent>`,
			expected: dmlct.PSize2D{
				Width:  100,
				Height: 200,
			},
		},
		{
			inputXML: `<a:extent cx="150" cy="250"></a:extent>`,
			expected: dmlct.PSize2D{
				Width:  150,
				Height: 250,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			var result dmlct.PSize2D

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
