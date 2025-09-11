package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestFieldCharTypeFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.FieldCharType
	}{
		{"begin", wml.FieldCharTypeBegin},
		{"separate", wml.FieldCharTypeSeparate},
		{"end", wml.FieldCharTypeEnd},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.FieldCharTypeFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestFieldCharTypeFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.FieldCharTypeFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid FieldCharType value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestFieldCharType_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.FieldCharType
	}{
		{`<element val="begin"></element>`, wml.FieldCharTypeBegin},
		{`<element val="separate"></element>`, wml.FieldCharTypeSeparate},
		{`<element val="end"></element>`, wml.FieldCharTypeEnd},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name          `xml:"element"`
				Val     wml.FieldCharType `xml:"val,attr"`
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

func TestFieldCharType_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element val="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name          `xml:"element"`
		Val     wml.FieldCharType `xml:"val,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid FieldCharType value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
