package stypes_test

import (
	"encoding/xml"
	"testing"

	"github.com/pduveau/godocx/wml/stypes"
)

func TestTblStyleOverrideTypeFromStr_ValidValues(t *testing.T) {
	tests := []struct {
		input    string
		expected stypes.TblStyleOverrideType
	}{
		{"wholeTable", stypes.TblStyleOverrideWholeTable},
		{"firstRow", stypes.TblStyleOverrideFirstRow},
		{"lastRow", stypes.TblStyleOverrideLastRow},
		{"firstCol", stypes.TblStyleOverrideFirstCol},
		{"lastCol", stypes.TblStyleOverrideLastCol},
		{"band1Vert", stypes.TblStyleOverrideBand1Vert},
		{"band2Vert", stypes.TblStyleOverrideBand2Vert},
		{"band1Horz", stypes.TblStyleOverrideBand1Horz},
		{"band2Horz", stypes.TblStyleOverrideBand2Horz},
		{"neCell", stypes.TblStyleOverrideNeCell},
		{"nwCell", stypes.TblStyleOverrideNwCell},
		{"seCell", stypes.TblStyleOverrideSeCell},
		{"swCell", stypes.TblStyleOverrideSwCell},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := stypes.TblStyleOverrideTypeFromStr(tt.input)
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

	result, err := stypes.TblStyleOverrideTypeFromStr(input)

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
		expected stypes.TblStyleOverrideType
	}{
		{`<element type="wholeTable"></element>`, stypes.TblStyleOverrideWholeTable},
		{`<element type="firstRow"></element>`, stypes.TblStyleOverrideFirstRow},
		{`<element type="lastRow"></element>`, stypes.TblStyleOverrideLastRow},
		{`<element type="firstCol"></element>`, stypes.TblStyleOverrideFirstCol},
		{`<element type="lastCol"></element>`, stypes.TblStyleOverrideLastCol},
		{`<element type="band1Vert"></element>`, stypes.TblStyleOverrideBand1Vert},
		{`<element type="band2Vert"></element>`, stypes.TblStyleOverrideBand2Vert},
		{`<element type="band1Horz"></element>`, stypes.TblStyleOverrideBand1Horz},
		{`<element type="band2Horz"></element>`, stypes.TblStyleOverrideBand2Horz},
		{`<element type="neCell"></element>`, stypes.TblStyleOverrideNeCell},
		{`<element type="nwCell"></element>`, stypes.TblStyleOverrideNwCell},
		{`<element type="seCell"></element>`, stypes.TblStyleOverrideSeCell},
		{`<element type="swCell"></element>`, stypes.TblStyleOverrideSwCell},
	}

	for _, tt := range tests {
		t.Run(tt.inputXML, func(t *testing.T) {
			type Element struct {
				XMLName xml.Name                    `xml:"element"`
				Type    stypes.TblStyleOverrideType `xml:"type,attr"`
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
		XMLName xml.Name                    `xml:"element"`
		Type    stypes.TblStyleOverrideType `xml:"type,attr"`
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
