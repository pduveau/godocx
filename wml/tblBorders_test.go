package wml_test

import (
	"bytes"
	"encoding/xml"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestTableBorders_MarshalXML(t *testing.T) {
	colorRed := "red"
	themeColorAccent1 := wml.ThemeColor("accent1")
	themeTint := "80"
	themeShade := "20"
	space := "4"
	shadow := wml.OnOffAttr("true")
	frame := wml.OnOffAttr("false")

	borders := &wml.TableBorders{
		Top:     &wml.Border{Val: wml.BorderStyleSingle, Color: &colorRed, ThemeColor: &themeColorAccent1, ThemeTint: &themeTint, ThemeShade: &themeShade, Space: &space, Shadow: &shadow, Frame: &frame},
		Left:    &wml.Border{Val: wml.BorderStyleDouble},
		Bottom:  &wml.Border{Val: wml.BorderStyleDashed},
		Right:   &wml.Border{Val: wml.BorderStyleDotted},
		InsideH: &wml.Border{Val: wml.BorderStyleSingle},
		InsideV: &wml.Border{Val: wml.BorderStyleDouble},
	}

	xmlData, err := xml.Marshal(borders)
	if err != nil {
		t.Fatalf("Error marshaling TableBorders to XML: %v", err)
	}

	expectedXMLString := `<w:tblBorders>` +
		`<w:top w:val="single" w:space="4" w:color="red" w:themeColor="accent1" w:themeTint="80" w:themeShade="20" w:shadow="true" w:frame="false"></w:top>` +
		`<w:left w:val="double"></w:left>` +
		`<w:bottom w:val="dashed"></w:bottom>` +
		`<w:right w:val="dotted"></w:right>` +
		`<w:insideH w:val="single"></w:insideH>` +
		`<w:insideV w:val="double"></w:insideV>` +
		`</w:tblBorders>`

	if !bytes.Contains(xmlData, []byte(expectedXMLString)) {
		t.Errorf("Expected XML string\n%s, got\n%s", expectedXMLString, string(xmlData))
	}
}

func TestDefaultTableBorders_MarshalXML(t *testing.T) {
	borders := wml.DefaultTableBorders()

	xmlData, err := xml.Marshal(borders)
	if err != nil {
		t.Fatalf("Error marshaling DefaultTableBorders to XML: %v", err)
	}

	expectedXMLString := `<w:tblBorders></w:tblBorders>`
	if string(xmlData) != expectedXMLString {
		t.Errorf("Expected XML string %s, got %s", expectedXMLString, string(xmlData))
	}
}

func TestTableBorders_UnmarshalXML_Valid(t *testing.T) {
	xmlData := `
	<w:tblBorders xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
		<w:top w:val="single"></w:top>
		<w:left w:val="double"></w:left>
		<w:bottom w:val="dashed"></w:bottom>
		<w:right w:val="dotted"></w:right>
		<w:insideH w:val="single"></w:insideH>
		<w:insideV w:val="double"></w:insideV>
	</w:tblBorders>`

	expectedBorders := &wml.TableBorders{
		Top:     &wml.Border{Val: wml.BorderStyleSingle},
		Left:    &wml.Border{Val: wml.BorderStyleDouble},
		Bottom:  &wml.Border{Val: wml.BorderStyleDashed},
		Right:   &wml.Border{Val: wml.BorderStyleDotted},
		InsideH: &wml.Border{Val: wml.BorderStyleSingle},
		InsideV: &wml.Border{Val: wml.BorderStyleDouble},
	}

	var unmarshaledBorders wml.TableBorders

	err := xml.Unmarshal([]byte(xmlData), &unmarshaledBorders)
	if err != nil {
		t.Fatalf("Error unmarshaling XML to TableBorders: %v", err)
	}

	// Compare the decoded result with the expectedStruct
	reporter := DiffReporter{}
	if !cmp.Equal(expectedBorders, &unmarshaledBorders, cmp.Reporter(&reporter)) {
		t.Errorf("Comparison error:\n%s", reporter.String())
	}
}
