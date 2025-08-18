package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestWrapFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.Wrap
	}{
		{"auto", stypes.WrapAuto},
		{"notBeside", stypes.WrapNotBeside},
		{"around", stypes.WrapAround},
		{"tight", stypes.WrapTight},
		{"through", stypes.WrapThrough},
		{"none", stypes.WrapNone},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.WrapFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestWrapFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := stypes.WrapFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid Wrap value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestWrap_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected stypes.Wrap
	}{
		{`<element val="auto"></element>`, stypes.WrapAuto},
		{`<element val="notBeside"></element>`, stypes.WrapNotBeside},
		{`<element val="around"></element>`, stypes.WrapAround},
		{`<element val="tight"></element>`, stypes.WrapTight},
		{`<element val="through"></element>`, stypes.WrapThrough},
		{`<element val="none"></element>`, stypes.WrapNone},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name    `xml:"element"`
				Val     stypes.Wrap `xml:"val,attr"`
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

func TestWrap_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element val="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name    `xml:"element"`
		Val     stypes.Wrap `xml:"val,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid Wrap value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
