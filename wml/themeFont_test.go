package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestThemeFontFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.ThemeFont
	}{
		{"majorEastAsia", wml.ThemeFontMajorEastAsia},
		{"majorBidi", wml.ThemeFontMajorBidi},
		{"majorAscii", wml.ThemeFontMajorAscii},
		{"majorHAnsi", wml.ThemeFontMajorHAnsi},
		{"minorEastAsia", wml.ThemeFontMinorEastAsia},
		{"minorBidi", wml.ThemeFontMinorBidi},
		{"minorAscii", wml.ThemeFontMinorAscii},
		{"minorHAnsi", wml.ThemeFontMinorHAnsi},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.ThemeFontFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestThemeFontFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.ThemeFontFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid ThemeFont value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestThemeFont_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.ThemeFont
	}{
		{`<element theme="majorEastAsia"></element>`, wml.ThemeFontMajorEastAsia},
		{`<element theme="majorBidi"></element>`, wml.ThemeFontMajorBidi},
		{`<element theme="majorAscii"></element>`, wml.ThemeFontMajorAscii},
		{`<element theme="majorHAnsi"></element>`, wml.ThemeFontMajorHAnsi},
		{`<element theme="minorEastAsia"></element>`, wml.ThemeFontMinorEastAsia},
		{`<element theme="minorBidi"></element>`, wml.ThemeFontMinorBidi},
		{`<element theme="minorAscii"></element>`, wml.ThemeFontMinorAscii},
		{`<element theme="minorHAnsi"></element>`, wml.ThemeFontMinorHAnsi},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name      `xml:"element"`
				Theme   wml.ThemeFont `xml:"theme,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.Theme != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Theme)
			}
		})
	}
}

func TestThemeFont_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element theme="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name      `xml:"element"`
		Theme   wml.ThemeFont `xml:"theme,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid ThemeFont value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
