package ctypes_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pduveau/godocx/wml/ctypes"
	"github.com/pduveau/godocx/wml/stypes"
)

func TestRunFontsMarshalXML(t *testing.T) {
	rf := ctypes.RunFonts{
		Hint:          stypes.FontTypeHintDefault,
		Ascii:         "Arial",
		HAnsi:         "Calibri",
		EastAsia:      "SimSun",
		CS:            "Arial",
		AsciiTheme:    stypes.ThemeFontMajorAscii,
		HAnsiTheme:    stypes.ThemeFontMajorHAnsi,
		EastAsiaTheme: stypes.ThemeFontMajorEastAsia,
		CSTheme:       stypes.ThemeFontMajorBidi,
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

	var rf ctypes.RunFonts
	err := xml.Unmarshal([]byte(input), &rf)
	if err != nil {
		t.Fatalf("Error unmarshaling XML: %v", err)
	}

	expected := ctypes.RunFonts{
		Hint:          stypes.FontTypeHintDefault,
		Ascii:         "Arial",
		HAnsi:         "Calibri",
		EastAsia:      "SimSun",
		CS:            "Arial",
		AsciiTheme:    stypes.ThemeFontMajorAscii,
		HAnsiTheme:    stypes.ThemeFontMajorHAnsi,
		EastAsiaTheme: stypes.ThemeFontMajorEastAsia,
		CSTheme:       stypes.ThemeFontMajorBidi,
	}

	reporter := DiffReporter{}
	if !cmp.Equal(expected, rf, cmp.Reporter(&reporter)) {
		t.Errorf("Comparison error:\n%s", reporter.String())
	}
}
