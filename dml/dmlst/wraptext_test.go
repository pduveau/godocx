package dmlst_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/dml/dmlst"
)

func TestWrapTextFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected dmlst.WrapText
	}{
		{"bothSides", dmlst.WrapTextBothSides},
		{"left", dmlst.WrapTextLeft},
		{"right", dmlst.WrapTextRight},
		{"largest", dmlst.WrapTextLargest},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := dmlst.WrapTextFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestWrapTextFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := dmlst.WrapTextFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid WrapText value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestWrapText_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected dmlst.WrapText
	}{
		{`<element val="bothSides"></element>`, dmlst.WrapTextBothSides},
		{`<element val="left"></element>`, dmlst.WrapTextLeft},
		{`<element val="right"></element>`, dmlst.WrapTextRight},
		{`<element val="largest"></element>`, dmlst.WrapTextLargest},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name       `xml:"element"`
				Val     dmlst.WrapText `xml:"val,attr"`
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

func TestWrapText_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element val="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name       `xml:"element"`
		Val     dmlst.WrapText `xml:"val,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid WrapText value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
