package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestTextDirectionFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.TextDirection
	}{
		{"lrTb", stypes.TextDirectionLrTb},
		{"tbRl", stypes.TextDirectionTbRl},
		{"btLr", stypes.TextDirectionBtLr},
		{"lrTbV", stypes.TextDirectionLrTbV},
		{"tbRlV", stypes.TextDirectionTbRlV},
		{"tbLrV", stypes.TextDirectionTbLrV},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.TextDirectionFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestTextDirectionFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := stypes.TextDirectionFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid Text Direction"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestTextDirection_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected stypes.TextDirection
	}{
		{`<element direction="lrTb"></element>`, stypes.TextDirectionLrTb},
		{`<element direction="tbRl"></element>`, stypes.TextDirectionTbRl},
		{`<element direction="btLr"></element>`, stypes.TextDirectionBtLr},
		{`<element direction="lrTbV"></element>`, stypes.TextDirectionLrTbV},
		{`<element direction="tbRlV"></element>`, stypes.TextDirectionTbRlV},
		{`<element direction="tbLrV"></element>`, stypes.TextDirectionTbLrV},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName   xml.Name             `xml:"element"`
				Direction stypes.TextDirection `xml:"direction,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.Direction != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Direction)
			}
		})
	}
}

func TestTextDirection_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element direction="invalidValue"></element>`

	type Element struct {
		XMLName   xml.Name             `xml:"element"`
		Direction stypes.TextDirection `xml:"direction,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid Text Direction"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
