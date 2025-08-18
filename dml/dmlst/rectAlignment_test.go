package dmlst_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/dml/dmlst"
)

func TestRectAlignmentFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected dmlst.RectAlignment
	}{
		{"tl", dmlst.RectAlignmentTopLeft},
		{"t", dmlst.RectAlignmentTop},
		{"tr", dmlst.RectAlignmentTopRight},
		{"l", dmlst.RectAlignmentLeft},
		{"ctr", dmlst.RectAlignmentCenter},
		{"r", dmlst.RectAlignmentRight},
		{"bl", dmlst.RectAlignmentBottomLeft},
		{"b", dmlst.RectAlignmentBottom},
		{"br", dmlst.RectAlignmentBottomRight},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := dmlst.RectAlignmentFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestRectAlignmentFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := dmlst.RectAlignmentFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid RectAlignment value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestRectAlignment_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected dmlst.RectAlignment
	}{
		{`<element val="tl"></element>`, dmlst.RectAlignmentTopLeft},
		{`<element val="t"></element>`, dmlst.RectAlignmentTop},
		{`<element val="tr"></element>`, dmlst.RectAlignmentTopRight},
		{`<element val="l"></element>`, dmlst.RectAlignmentLeft},
		{`<element val="ctr"></element>`, dmlst.RectAlignmentCenter},
		{`<element val="r"></element>`, dmlst.RectAlignmentRight},
		{`<element val="bl"></element>`, dmlst.RectAlignmentBottomLeft},
		{`<element val="b"></element>`, dmlst.RectAlignmentBottom},
		{`<element val="br"></element>`, dmlst.RectAlignmentBottomRight},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name            `xml:"element"`
				Val     dmlst.RectAlignment `xml:"val,attr"`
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

func TestRectAlignment_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element val="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name            `xml:"element"`
		Val     dmlst.RectAlignment `xml:"val,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid RectAlignment value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
