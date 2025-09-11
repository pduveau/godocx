package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestDocGridTypeFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.DocGridType
	}{
		{"default", wml.DocGridDefault},
		{"lines", wml.DocGridLines},
		{"linesAndChars", wml.DocGridLinesAndChars},
		{"snapToChars", wml.DocGridSnapToChars},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.DocGridTypeFromStr(tt.input)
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

	result, err := wml.DocGridTypeFromStr(input)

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
		expected wml.DocGridType
	}{
		{`<element gridType="default"></element>`, wml.DocGridDefault},
		{`<element gridType="lines"></element>`, wml.DocGridLines},
		{`<element gridType="linesAndChars"></element>`, wml.DocGridLinesAndChars},
		{`<element gridType="snapToChars"></element>`, wml.DocGridSnapToChars},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName  xml.Name        `xml:"element"`
				GridType wml.DocGridType `xml:"gridType,attr"`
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
		XMLName  xml.Name        `xml:"element"`
		GridType wml.DocGridType `xml:"gridType,attr"`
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
