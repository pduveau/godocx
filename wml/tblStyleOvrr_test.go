package wml_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml"
)

func TestTblStyleOverrideTypeFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected wml.TblStyleOverrideType
	}{
		{"wholeTable", wml.TblStyleOverrideWholeTable},
		{"firstRow", wml.TblStyleOverrideFirstRow},
		{"lastRow", wml.TblStyleOverrideLastRow},
		{"firstCol", wml.TblStyleOverrideFirstCol},
		{"lastCol", wml.TblStyleOverrideLastCol},
		{"band1Vert", wml.TblStyleOverrideBand1Vert},
		{"band2Vert", wml.TblStyleOverrideBand2Vert},
		{"band1Horz", wml.TblStyleOverrideBand1Horz},
		{"band2Horz", wml.TblStyleOverrideBand2Horz},
		{"neCell", wml.TblStyleOverrideNeCell},
		{"nwCell", wml.TblStyleOverrideNwCell},
		{"seCell", wml.TblStyleOverrideSeCell},
		{"swCell", wml.TblStyleOverrideSwCell},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := wml.TblStyleOverrideTypeFromStr(tt.input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, result)
			}
		})
	}
}

func TestTblStyleOverrideTypeFromStr_InvalidValue(t *testing.T) {
	input := "invalidValue"

	result, err := wml.TblStyleOverrideTypeFromStr(input)

	if err == nil {
		t.Fatalf("Expected error for invalid value %s, but got none. Result: %s", input, result)
	}

	expectedError := "invalid TblStyleOverrideType value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}

func TestTblStyleOverrideType_UnmarshalXMLAttr_ValidValues(t *testing.T) {
	tests := []struct {
		inputXML string
		expected wml.TblStyleOverrideType
	}{
		{`<element type="wholeTable"></element>`, wml.TblStyleOverrideWholeTable},
		{`<element type="firstRow"></element>`, wml.TblStyleOverrideFirstRow},
		{`<element type="lastRow"></element>`, wml.TblStyleOverrideLastRow},
		{`<element type="firstCol"></element>`, wml.TblStyleOverrideFirstCol},
		{`<element type="lastCol"></element>`, wml.TblStyleOverrideLastCol},
		{`<element type="band1Vert"></element>`, wml.TblStyleOverrideBand1Vert},
		{`<element type="band2Vert"></element>`, wml.TblStyleOverrideBand2Vert},
		{`<element type="band1Horz"></element>`, wml.TblStyleOverrideBand1Horz},
		{`<element type="band2Horz"></element>`, wml.TblStyleOverrideBand2Horz},
		{`<element type="neCell"></element>`, wml.TblStyleOverrideNeCell},
		{`<element type="nwCell"></element>`, wml.TblStyleOverrideNwCell},
		{`<element type="seCell"></element>`, wml.TblStyleOverrideSeCell},
		{`<element type="swCell"></element>`, wml.TblStyleOverrideSwCell},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name                 `xml:"element"`
				Type    wml.TblStyleOverrideType `xml:"type,attr"`
			}

			var elem Element

			err := xml.Unmarshal([]byte(tt.inputXML), &elem)
			if err != nil {
				t.Fatalf("Error unmarshaling XML: %v", err)
			}

			if elem.Type != tt.expected {
				t.Errorf("Expected %s but got %s", tt.expected, elem.Type)
			}
		})
	}
}

func TestTblStyleOverrideType_UnmarshalXMLAttr_InvalidValue(t *testing.T) {
	inputXML := `<element type="invalidValue"></element>`

	type Element struct {
		XMLName xml.Name                 `xml:"element"`
		Type    wml.TblStyleOverrideType `xml:"type,attr"`
	}

	var elem Element

	err := xml.Unmarshal([]byte(inputXML), &elem)

	if err == nil {
		t.Fatalf("Expected error for invalid value, but got none")
	}

	expectedError := "invalid TblStyleOverrideType value"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s' but got '%s'", expectedError, err.Error())
	}
}
