package ctypes_test

import (
	"bytes"
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestCellBorders_MarshalXML(t *testing.T) {
	colorRed := "red"
	themeColorAccent1 := stypes.ThemeColor("accent1")
	themeTint := "80"
	themeShade := "20"
	space := "4"
	shadow := stypes.OnOff("true")
	frame := stypes.OnOff("false")

	borders := &ctypes.CellBorders{
		Top:     &ctypes.Border{Val: stypes.BorderStyleSingle, Color: &colorRed, ThemeColor: &themeColorAccent1, ThemeTint: &themeTint, ThemeShade: &themeShade, Space: &space, Shadow: &shadow, Frame: &frame},
		Left:    &ctypes.Border{Val: stypes.BorderStyleDouble},
		Bottom:  &ctypes.Border{Val: stypes.BorderStyleDashed},
		Right:   &ctypes.Border{Val: stypes.BorderStyleDotted},
		InsideH: &ctypes.Border{Val: stypes.BorderStyleSingle},
		InsideV: &ctypes.Border{Val: stypes.BorderStyleDouble},
		TL2BR:   &ctypes.Border{Val: stypes.BorderStyleThick},
		TR2BL:   &ctypes.Border{Val: stypes.BorderStyleThick},
	}

	xmlData, err := xml.Marshal(borders)
	if err != nil {
		t.Fatalf("Error marshaling CellBorders to XML: %v", err)
	}

	expectedXMLString := `<w:tcBorders>` +
		`<w:top w:val="single" w:space="4" w:color="red" w:themeColor="accent1" w:themeTint="80" w:themeShade="20" w:shadow="true" w:frame="false"></w:top>` +
		`<w:left w:val="double"></w:left>` +
		`<w:bottom w:val="dashed"></w:bottom>` +
		`<w:right w:val="dotted"></w:right>` +
		`<w:insideH w:val="single"></w:insideH>` +
		`<w:insideV w:val="double"></w:insideV>` +
		`<w:tl2br w:val="thick"></w:tl2br>` +
		`<w:tr2bl w:val="thick"></w:tr2bl>` +
		`</w:tcBorders>`

	if !bytes.Contains(xmlData, []byte(expectedXMLString)) {
		t.Errorf("Expected XML string %s, got %s", expectedXMLString, string(xmlData))
	}
}

func TestDefaultCellBorders_MarshalXML(t *testing.T) {
	borders := ctypes.DefaultCellBorders()

	xmlData, err := xml.Marshal(borders)
	if err != nil {
		t.Fatalf("Error marshaling DefaultCellBorders to XML: %v", err)
	}

	expectedXMLString := `<w:tcBorders></w:tcBorders>`
	if string(xmlData) != expectedXMLString {
		t.Errorf("Expected XML string %s, got %s", expectedXMLString, string(xmlData))
	}
}

func TestCellBorders_UnmarshalXML(t *testing.T) {
	xmlData := `
	<w:tcBorders xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
		<w:top w:val="single" w:color="red" w:themeColor="accent1" w:themeTint="80" w:themeShade="20" w:space="4" w:shadow="true" w:frame="false"></w:top>
		<w:left w:val="double"></w:left>
		<w:bottom w:val="dashed"></w:bottom>
		<w:right w:val="dotted"></w:right>
		<w:insideH w:val="single"></w:insideH>
		<w:insideV w:val="double"></w:insideV>
		<w:tl2br w:val="thick"></w:tl2br>
		<w:tr2bl w:val="thick"></w:tr2bl>
	</w:tcBorders>`

	expectedBorders := &ctypes.CellBorders{
		Top: &ctypes.Border{
			Val:        stypes.BorderStyleSingle,
			Color:      stypes.NewString("red"),
			ThemeColor: stypes.NewThemeColor(stypes.ThemeColor("accent1")),
			ThemeTint:  stypes.NewString("80"),
			ThemeShade: stypes.NewString("20"),
			Space:      stypes.NewString("4"),
			Shadow:     stypes.NewOnOff(stypes.OnOffTrue),
			Frame:      stypes.NewOnOff(stypes.OnOffFalse),
		},
		Left:    &ctypes.Border{Val: stypes.BorderStyleDouble},
		Bottom:  &ctypes.Border{Val: stypes.BorderStyleDashed},
		Right:   &ctypes.Border{Val: stypes.BorderStyleDotted},
		InsideH: &ctypes.Border{Val: stypes.BorderStyleSingle},
		InsideV: &ctypes.Border{Val: stypes.BorderStyleDouble},
		TL2BR:   &ctypes.Border{Val: stypes.BorderStyleThick},
		TR2BL:   &ctypes.Border{Val: stypes.BorderStyleThick},
	}

	var unmarshaledBorders ctypes.CellBorders

	err := xml.Unmarshal([]byte(xmlData), &unmarshaledBorders)
	if err != nil {
		t.Fatalf("Error unmarshaling XML to CellBorders: %v", err)
	}

	// Compare the decoded result with the expectedStruct
	reporter := DiffReporter{}
	if !cmp.Equal(&unmarshaledBorders, expectedBorders, cmp.Reporter(&reporter)) {
		t.Errorf("Comparison error:\n%s", reporter.String())
	}
}
