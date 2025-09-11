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
		{"lrTb", stypes.TextDirectionLeftToRightTopToBottom},
		{"tbRl", stypes.TextDirectionTopToBottomRightToLeft},
		{"btLr", stypes.TextDirectionBottomToTopLeftToRight},
		{"lrTbV", stypes.TextDirectionLeftToRightTopToBottomRotated},
		{"tbRlV", stypes.TextDirectionTopToBottomRightToLeftRotated},
		{"tbLrV", stypes.TextDirectionTopToBottomLeftToRightRotated},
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
		{`<element direction="lrTb"></element>`, stypes.TextDirectionLeftToRightTopToBottom},
		{`<element direction="tbRl"></element>`, stypes.TextDirectionTopToBottomRightToLeft},
		{`<element direction="btLr"></element>`, stypes.TextDirectionBottomToTopLeftToRight},
		{`<element direction="lrTbV"></element>`, stypes.TextDirectionLeftToRightTopToBottomRotated},
		{`<element direction="tbRlV"></element>`, stypes.TextDirectionTopToBottomRightToLeftRotated},
		{`<element direction="tbLrV"></element>`, stypes.TextDirectionTopToBottomLeftToRightRotated},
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
