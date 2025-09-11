package wml_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml"
)

func TestRunFontsMarshalXML(t *testing.T) {
	rf := wml.RunFonts{
		Hint:          wml.FontTypeHintDefault,
		Ascii:         "Arial",
		HAnsi:         "Calibri",
		EastAsia:      "SimSun",
		CS:            "Arial",
		AsciiTheme:    wml.ThemeFontMajorAscii,
		HAnsiTheme:    wml.ThemeFontMajorHAnsi,
		EastAsiaTheme: wml.ThemeFontMajorEastAsia,
		CSTheme:       wml.ThemeFontMajorBidi,
	}

	var output strings.Builder
	encoder := xml.NewEncoder(&output)
	err := rf.MarshalXML(encoder, xml.StartElement{})
	if err != nil {
		t.Fatalf("Error marshaling XML: %v", err)
	}
	encoder.Flush()

	expected := `<w:rFonts w:eastAsia="SimSun" w:hint="default" w:ascii="Arial" w:hAnsi="Calibri" w:cs="Arial" w:asciiTheme="majorAscii" w:eastAsiaTheme="majorEastAsia" w:hAnsiTheme="majorHAnsi" w:cstheme="majorBidi"></w:rFonts>`
	if output.String() != expected {
		t.Errorf("Expected %s but got %s", expected, output.String())
	}
}

func TestRunFontsUnmarshalXML(t *testing.T) {
	input := `<w:rFonts w:eastAsia="SimSun" w:hint="default" w:ascii="Arial" w:hAnsi="Calibri" w:cs="Arial" w:asciiTheme="majorAscii" w:eastAsiaTheme="majorEastAsia" w:hAnsiTheme="majorHAnsi" w:cstheme="majorBidi"></w:rFonts>`

	var rf wml.RunFonts
	err := xml.Unmarshal([]byte(input), &rf)
	if err != nil {
		t.Fatalf("Error unmarshaling XML: %v", err)
	}

	expected := wml.RunFonts{
		Hint:          wml.FontTypeHintDefault,
		Ascii:         "Arial",
		HAnsi:         "Calibri",
		EastAsia:      "SimSun",
		CS:            "Arial",
		AsciiTheme:    wml.ThemeFontMajorAscii,
		HAnsiTheme:    wml.ThemeFontMajorHAnsi,
		EastAsiaTheme: wml.ThemeFontMajorEastAsia,
		CSTheme:       wml.ThemeFontMajorBidi,
	}

	reporter := DiffReporter{}
	if !cmp.Equal(expected, rf, cmp.Reporter(&reporter)) {
		t.Errorf("Comparison error:\n%s", reporter.String())
	}
}
