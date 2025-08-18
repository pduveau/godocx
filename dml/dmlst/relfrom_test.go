package dmlst_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/dml/dmlst"
)

func TestRelFromHFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected dmlst.RelFromH
	}{
		{"character", dmlst.RelFromHCharacter},
		{"column", dmlst.RelFromHColumn},
		{"insideMargin", dmlst.RelFromHInsideMargin},
		{"leftMargin", dmlst.RelFromHLeftMargin},
		{"margin", dmlst.RelFromHMargin},
		{"outsizeMargin", dmlst.RelFromHOutsizeMargin},
		{"page", dmlst.RelFromHPage},
		{"rightMargin", dmlst.RelFromHRightMargin},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := dmlst.RelFromHFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestRelFromHFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := dmlst.RelFromHFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid RelFromH value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestRelFromH_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected dmlst.RelFromH
	}{
		{`<element val="character"></element>`, dmlst.RelFromHCharacter},
		{`<element val="column"></element>`, dmlst.RelFromHColumn},
		{`<element val="insideMargin"></element>`, dmlst.RelFromHInsideMargin},
		{`<element val="leftMargin"></element>`, dmlst.RelFromHLeftMargin},
		{`<element val="margin"></element>`, dmlst.RelFromHMargin},
		{`<element val="outsizeMargin"></element>`, dmlst.RelFromHOutsizeMargin},
		{`<element val="page"></element>`, dmlst.RelFromHPage},
		{`<element val="rightMargin"></element>`, dmlst.RelFromHRightMargin},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name       `xml:"element"`
				Val     dmlst.RelFromH `xml:"val,attr"`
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

func TestRelFromH_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element val="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name       `xml:"element"`
		Val     dmlst.RelFromH `xml:"val,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid RelFromH value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestRelFromVFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected dmlst.RelFromV
	}{
		{"bottomMargin", dmlst.RelFromVBottomMargin},
		{"insideMargin", dmlst.RelFromVInsideMargin},
		{"line", dmlst.RelFromVLine},
		{"margin", dmlst.RelFromVMargin},
		{"outsizeMargin", dmlst.RelFromVOutsizeMargin},
		{"page", dmlst.RelFromVPage},
		{"paragraph", dmlst.RelFromVParagraph},
		{"topMargin", dmlst.RelFromVTopMargin},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := dmlst.RelFromVFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestRelFromVFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := dmlst.RelFromVFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid RelFromV value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestRelFromV_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected dmlst.RelFromV
	}{
		{`<element val="bottomMargin"></element>`, dmlst.RelFromVBottomMargin},
		{`<element val="insideMargin"></element>`, dmlst.RelFromVInsideMargin},
		{`<element val="line"></element>`, dmlst.RelFromVLine},
		{`<element val="margin"></element>`, dmlst.RelFromVMargin},
		{`<element val="outsizeMargin"></element>`, dmlst.RelFromVOutsizeMargin},
		{`<element val="page"></element>`, dmlst.RelFromVPage},
		{`<element val="paragraph"></element>`, dmlst.RelFromVParagraph},
		{`<element val="topMargin"></element>`, dmlst.RelFromVTopMargin},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name       `xml:"element"`
				Val     dmlst.RelFromV `xml:"val,attr"`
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

func TestRelFromV_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element val="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name       `xml:"element"`
		Val     dmlst.RelFromV `xml:"val,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid RelFromV value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
