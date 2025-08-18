package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestFieldCharTypeFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.FieldCharType
	}{
		{"begin", stypes.FieldCharTypeBegin},
		{"separate", stypes.FieldCharTypeSeparate},
		{"end", stypes.FieldCharTypeEnd},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.FieldCharTypeFromStr(tt.input)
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

	result, err := stypes.FieldCharTypeFromStr(input)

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
		expected stypes.FieldCharType
	}{
		{`<element val="begin"></element>`, stypes.FieldCharTypeBegin},
		{`<element val="separate"></element>`, stypes.FieldCharTypeSeparate},
		{`<element val="end"></element>`, stypes.FieldCharTypeEnd},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name             `xml:"element"`
				Val     stypes.FieldCharType `xml:"val,attr"`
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
		XMLName xml.Name             `xml:"element"`
		Val     stypes.FieldCharType `xml:"val,attr"`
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
