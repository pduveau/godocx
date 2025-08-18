package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestDocGridTypeFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.DocGridType
	}{
		{"default", stypes.DocGridDefault},
		{"lines", stypes.DocGridLines},
		{"linesAndChars", stypes.DocGridLinesAndChars},
		{"snapToChars", stypes.DocGridSnapToChars},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.DocGridTypeFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestDocGridTypeFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := stypes.DocGridTypeFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid Docgrid Type"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestDocGridType_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected stypes.DocGridType
	}{
		{`<element gridType="default"></element>`, stypes.DocGridDefault},
		{`<element gridType="lines"></element>`, stypes.DocGridLines},
		{`<element gridType="linesAndChars"></element>`, stypes.DocGridLinesAndChars},
		{`<element gridType="snapToChars"></element>`, stypes.DocGridSnapToChars},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName  xml.Name           `xml:"element"`
				GridType stypes.DocGridType `xml:"gridType,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.GridType != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.GridType)
			}
		})
	}
}

func TestDocGridType_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element gridType="invalidValue"></element>`

	type Element struct {
		XMLName  xml.Name           `xml:"element"`
		GridType stypes.DocGridType `xml:"gridType,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid Docgrid Type"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
