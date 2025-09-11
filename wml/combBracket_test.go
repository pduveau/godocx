package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestCombineBracketsFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.CombineBrackets
	}{
		{"none", wml.CombineBracketsNone},
		{"round", wml.CombineBracketsRound},
		{"square", wml.CombineBracketsSquare},
		{"angle", wml.CombineBracketsAngle},
		{"curly", wml.CombineBracketsCurly},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.CombineBracketsFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestCombineBracketsFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.CombineBracketsFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid CombineBrackets value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestCombineBrackets_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.CombineBrackets
	}{
		{`<element val="none"></element>`, wml.CombineBracketsNone},
		{`<element val="round"></element>`, wml.CombineBracketsRound},
		{`<element val="square"></element>`, wml.CombineBracketsSquare},
		{`<element val="angle"></element>`, wml.CombineBracketsAngle},
		{`<element val="curly"></element>`, wml.CombineBracketsCurly},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name            `xml:"element"`
				Val     wml.CombineBrackets `xml:"val,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.Val != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Val)
			}
		})
	}
}

func TestCombineBrackets_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element val="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name            `xml:"element"`
		Val     wml.CombineBrackets `xml:"val,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid CombineBrackets value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
