package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestStyleTypeFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.StyleType
	}{
		{"paragraph", stypes.StyleTypeParagraph},
		{"character", stypes.StyleTypeCharacter},
		{"table", stypes.StyleTypeTable},
		{"numbering", stypes.StyleTypeNumbering},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.StyleTypeFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestStyleTypeFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := stypes.StyleTypeFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid StyleType value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestStyleType_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected stypes.StyleType
	}{
		{`<element type="paragraph"></element>`, stypes.StyleTypeParagraph},
		{`<element type="character"></element>`, stypes.StyleTypeCharacter},
		{`<element type="table"></element>`, stypes.StyleTypeTable},
		{`<element type="numbering"></element>`, stypes.StyleTypeNumbering},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name         `xml:"element"`
				Type    stypes.StyleType `xml:"type,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.Type != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Type)
			}
		})
	}
}

func TestStyleType_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element type="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name         `xml:"element"`
		Type    stypes.StyleType `xml:"type,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid StyleType value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
