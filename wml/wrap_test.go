package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestWrapFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.Wrap
	}{
		{"auto", wml.WrapAuto},
		{"notBeside", wml.WrapNotBeside},
		{"around", wml.WrapAround},
		{"tight", wml.WrapTight},
		{"through", wml.WrapThrough},
		{"none", wml.WrapNone},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.WrapFromStr(tt.input)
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

	result, err := wml.WrapFromStr(input)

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
		expected wml.Wrap
	}{
		{`<element val="auto"></element>`, wml.WrapAuto},
		{`<element val="notBeside"></element>`, wml.WrapNotBeside},
		{`<element val="around"></element>`, wml.WrapAround},
		{`<element val="tight"></element>`, wml.WrapTight},
		{`<element val="through"></element>`, wml.WrapThrough},
		{`<element val="none"></element>`, wml.WrapNone},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name `xml:"element"`
				Val     wml.Wrap `xml:"val,attr"`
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
		XMLName xml.Name `xml:"element"`
		Val     wml.Wrap `xml:"val,attr"`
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
