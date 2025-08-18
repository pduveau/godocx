package dmlst_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/dml/dmlst"
)

func TestTileFlipModeFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected dmlst.TileFlipMode
	}{
		{"none", dmlst.TileFlipModeNone},
		{"x", dmlst.TileFlipModeHorizontal},
		{"y", dmlst.TileFlipModeVertical},
		{"xy", dmlst.TileFlipModeBoth},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := dmlst.TileFlipModeFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestTileFlipModeFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := dmlst.TileFlipModeFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid TileFlipMode value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestTileFlipMode_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected dmlst.TileFlipMode
	}{
		{`<element val="none"></element>`, dmlst.TileFlipModeNone},
		{`<element val="x"></element>`, dmlst.TileFlipModeHorizontal},
		{`<element val="y"></element>`, dmlst.TileFlipModeVertical},
		{`<element val="xy"></element>`, dmlst.TileFlipModeBoth},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name           `xml:"element"`
				Val     dmlst.TileFlipMode `xml:"val,attr"`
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

func TestTileFlipMode_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element val="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name           `xml:"element"`
		Val     dmlst.TileFlipMode `xml:"val,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid TileFlipMode value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
