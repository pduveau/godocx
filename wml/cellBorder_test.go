package wml_test

import (
	"bytes"
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestCellBorders_MarshalXML(t *testing.T) {
	colorRed := "red"
	themeColorAccent1 := wml.ThemeColor("accent1")
	themeTint := "80"
	themeShade := "20"
	space := "4"
	shadow := wml.OnOffAttr("true")
	frame := wml.OnOffAttr("false")

	borders := &wml.CellBorders{
		Top:     &wml.Border{Val: wml.BorderStyleSingle, Color: &colorRed, ThemeColor: &themeColorAccent1, ThemeTint: &themeTint, ThemeShade: &themeShade, Space: &space, Shadow: &shadow, Frame: &frame},
		Left:    &wml.Border{Val: wml.BorderStyleDouble},
		Bottom:  &wml.Border{Val: wml.BorderStyleDashed},
		Right:   &wml.Border{Val: wml.BorderStyleDotted},
		InsideH: &wml.Border{Val: wml.BorderStyleSingle},
		InsideV: &wml.Border{Val: wml.BorderStyleDouble},
		TL2BR:   &wml.Border{Val: wml.BorderStyleThick},
		TR2BL:   &wml.Border{Val: wml.BorderStyleThick},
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
	borders := wml.DefaultCellBorders()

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

	expectedBorders := &wml.CellBorders{
		Top: &wml.Border{
			Val:        wml.BorderStyleSingle,
			Color:      wml.NewString("red"),
			ThemeColor: wml.NewThemeColor(wml.ThemeColor("accent1")),
			ThemeTint:  wml.NewString("80"),
			ThemeShade: wml.NewString("20"),
			Space:      wml.NewString("4"),
			Shadow:     wml.NewOnOff(wml.OnOffTrue),
			Frame:      wml.NewOnOff(wml.OnOffFalse),
		},
		Left:    &wml.Border{Val: wml.BorderStyleDouble},
		Bottom:  &wml.Border{Val: wml.BorderStyleDashed},
		Right:   &wml.Border{Val: wml.BorderStyleDotted},
		InsideH: &wml.Border{Val: wml.BorderStyleSingle},
		InsideV: &wml.Border{Val: wml.BorderStyleDouble},
		TL2BR:   &wml.Border{Val: wml.BorderStyleThick},
		TR2BL:   &wml.Border{Val: wml.BorderStyleThick},
	}

	var unmarshaledBorders wml.CellBorders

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
