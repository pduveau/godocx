package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestPageOrientFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.PageOrient
	}{
		{"portrait", stypes.PageOrientPortrait},
		{"landscape", stypes.PageOrientLandscape},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.PageOrientFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestPageOrientFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := stypes.PageOrientFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid Orient Input"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestPageOrient_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected stypes.PageOrient
	}{
		{`<element orient="portrait"></element>`, stypes.PageOrientPortrait},
		{`<element orient="landscape"></element>`, stypes.PageOrientLandscape},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name          `xml:"element"`
				Orient  stypes.PageOrient `xml:"orient,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.Orient != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Orient)
			}
		})
	}
}

func TestPageOrient_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element orient="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name          `xml:"element"`
		Orient  stypes.PageOrient `xml:"orient,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid Orient Input"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
