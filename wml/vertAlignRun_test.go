package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestVerticalAlignRunFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.VerticalAlignRun
	}{
		{"baseline", wml.VerticalAlignRunBaseline},
		{"superscript", wml.VerticalAlignRunSuperscript},
		{"subscript", wml.VerticalAlignRunSubscript},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.VerticalAlignRunFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestVerticalAlignRunFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.VerticalAlignRunFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid VerticalAlignRun Type"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestVerticalAlignRun_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.VerticalAlignRun
	}{
		{`<element verticalAlign="baseline"></element>`, wml.VerticalAlignRunBaseline},
		{`<element verticalAlign="superscript"></element>`, wml.VerticalAlignRunSuperscript},
		{`<element verticalAlign="subscript"></element>`, wml.VerticalAlignRunSubscript},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName       xml.Name             `xml:"element"`
				VerticalAlign wml.VerticalAlignRun `xml:"verticalAlign,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.VerticalAlign != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.VerticalAlign)
			}
		})
	}
}

func TestVerticalAlignRun_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element verticalAlign="invalidValue"></element>`

	type Element struct {
		XMLName       xml.Name             `xml:"element"`
		VerticalAlign wml.VerticalAlignRun `xml:"verticalAlign,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid VerticalAlignRun Type"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
