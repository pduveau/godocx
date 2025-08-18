package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestThemeFontFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.ThemeFont
	}{
		{"majorEastAsia", stypes.ThemeFontMajorEastAsia},
		{"majorBidi", stypes.ThemeFontMajorBidi},
		{"majorAscii", stypes.ThemeFontMajorAscii},
		{"majorHAnsi", stypes.ThemeFontMajorHAnsi},
		{"minorEastAsia", stypes.ThemeFontMinorEastAsia},
		{"minorBidi", stypes.ThemeFontMinorBidi},
		{"minorAscii", stypes.ThemeFontMinorAscii},
		{"minorHAnsi", stypes.ThemeFontMinorHAnsi},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.ThemeFontFromStr(tt.input)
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

	result, err := stypes.ThemeFontFromStr(input)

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
		expected stypes.ThemeFont
	}{
		{`<element theme="majorEastAsia"></element>`, stypes.ThemeFontMajorEastAsia},
		{`<element theme="majorBidi"></element>`, stypes.ThemeFontMajorBidi},
		{`<element theme="majorAscii"></element>`, stypes.ThemeFontMajorAscii},
		{`<element theme="majorHAnsi"></element>`, stypes.ThemeFontMajorHAnsi},
		{`<element theme="minorEastAsia"></element>`, stypes.ThemeFontMinorEastAsia},
		{`<element theme="minorBidi"></element>`, stypes.ThemeFontMinorBidi},
		{`<element theme="minorAscii"></element>`, stypes.ThemeFontMinorAscii},
		{`<element theme="minorHAnsi"></element>`, stypes.ThemeFontMinorHAnsi},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name         `xml:"element"`
				Theme   stypes.ThemeFont `xml:"theme,attr"`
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
		XMLName xml.Name         `xml:"element"`
		Theme   stypes.ThemeFont `xml:"theme,attr"`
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
